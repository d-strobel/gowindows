// Package winrm provides functionality for establishing and managing WinRM (Windows Remote Management) connections.
// It facilitates executing commands on remote Windows machines securely over HTTP(S) using the WinRM protocol.
//
// Key Features:
//   - Establishes WinRM connections based on provided configuration.
//   - Handles authentication and secure communication with remote Windows hosts.
//   - Supports execution of commands including cmd and powershell commands.
package winrm

import (
	"context"
	"errors"
	"strings"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/internal/limiter"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/masterzen/winrm"
)

// Connection represents a WinRM connection.
type Connection struct {
	// Client is the underlying WinRM client. It is exported for advanced use, do not replace it.
	Client *winrm.Client

	onCommand connection.CommandHook
	limiter   limiter.Limiter
	// closer releases the resources of the authentication method, nil if there are none.
	closer func()
}

// NewConnection creates a new WinRM client based on the provided WinRM configuration.
func NewConnection(config *Config) (*Connection, error) {
	if config == nil {
		return nil, errors.New("winrm: Config must not be nil")
	}

	// Work on a copy so the caller's Config is not mutated by defaults().
	cfgCopy := *config
	config = &cfgCopy

	// Validate configuration
	if err := config.validate(); err != nil {
		return nil, err
	}

	// Set default values
	if err := config.defaults(); err != nil {
		return nil, err
	}

	// The library builds the URL with "host:port", so IPv6 addresses need brackets.
	host := config.Host
	if strings.Contains(host, ":") {
		host = "[" + strings.Trim(host, "[]") + "]"
	}

	// WinRM connection
	winRMEndpoint := winrm.NewEndpoint(
		host,
		config.Port,
		config.UseTLS,
		config.Insecure,
		[]byte(config.CACert),
		[]byte(config.ClientCert),
		[]byte(config.ClientKey),
		config.Timeout,
	)

	// Create a new WinRM client.
	// Copy the default parameters to not modify the global variable of the library.
	params := *winrm.DefaultParameters
	params.TransportDecorator = transportDecorator(config)

	var closer func()
	if config.ClientCert != "" {
		transport := &certTransport{}
		params.TransportDecorator = func() winrm.Transporter { return transport }
		closer = transport.close
	}
	if config.Kerberos != nil {
		transport, err := newKerberosTransport(config)
		if err != nil {
			return nil, err
		}
		params.TransportDecorator = func() winrm.Transporter { return transport }
		closer = transport.close
	}

	client, err := winrm.NewClientWithParameters(winRMEndpoint, config.Username, config.Password, &params)
	if err != nil {
		if closer != nil {
			closer()
		}
		return nil, err
	}

	return &Connection{Client: client, onCommand: config.OnCommand, limiter: limiter.New(config.MaxConcurrentCommands), closer: closer}, nil
}

// transportDecorator returns the transport for NTLM or Basic authentication.
// Nil selects the library default, which is Basic authentication.
func transportDecorator(config *Config) func() winrm.Transporter {
	if config.UseNTLM {
		return func() winrm.Transporter { return &ntlmTransport{} }
	}
	return nil
}

// Close closes the WinRM connection.
// Idle connections of Basic and NTLM authentication belong to the underlying library and stay open.
// Satisfies the Connection interface.
func (c *Connection) Close() error {
	if c.closer != nil {
		c.closer()
	}
	return nil
}

// RunWithPowershell runs a command using the configured WinRM connection and context via Powershell.
// It returns the result of the command execution, including stdout and stderr.
func (c *Connection) RunWithPowershell(ctx context.Context, cmd string) (connection.CmdResult, error) {
	// Prepare powershell command.
	pwshCmd, err := parsing.EncodePwshCmd(cmd)
	if err != nil {
		return connection.CmdResult{}, err
	}

	return c.Run(ctx, pwshCmd)
}

// Run runs a command using the configured WinRM connection and context.
// It returns a connection.CMDResult object, including stdout and stderr.
func (c *Connection) Run(ctx context.Context, cmd string) (connection.CmdResult, error) {
	// Waiting for a free slot is not part of the duration reported to the hook.
	if err := c.limiter.Acquire(ctx); err != nil {
		return connection.CmdResult{}, err
	}
	defer c.limiter.Release()

	return c.onCommand.Observe(ctx, func() (connection.CmdResult, error) { return c.run(ctx, cmd) })
}

// run executes the command without calling the hook.
func (c *Connection) run(ctx context.Context, cmd string) (connection.CmdResult, error) {
	var r connection.CmdResult

	stdout, stderr, exitCode, err := c.Client.RunWithContextWithString(ctx, cmd, "")
	if err != nil {
		return r, err
	}

	r.StdErr = stderr
	r.StdOut = stdout
	r.ExitCode = exitCode

	return r, nil
}
