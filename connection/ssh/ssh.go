// Package ssh offers utilities for creating and managing SSH (Secure Shell) connections, enabling secure communication with Windows operating systems.
// It allows executing commands on remote hosts securely and efficiently.
//
// Key Features:
//   - Establishes SSH connections with remote hosts based on provided configuration.
//   - Handles authentication mechanisms such as password-based and privatekey-based authentication,
//     including passphrase protected private keys, and Kerberos.
//   - Supports execution of commands including cmd and powershell commands.
package ssh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/internal/limiter"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"golang.org/x/crypto/ssh"
)

// Retries of a rejected session, about 4.5s in total.
const (
	sessionAttempts   = 10
	sessionRetryDelay = 100 * time.Millisecond
)

// Connection represents an SSH connection.
// It holds a client object for interacting with the remote system.
//
// A Connection does not reconnect. If the underlying connection breaks, every Run returns an
// error; close it and create a new one with NewConnection.
type Connection struct {
	// Client is the underlying SSH client. It is exported for advanced use, do not replace it.
	Client *ssh.Client

	onCommand connection.CommandHook
	limiter   limiter.Limiter
}

// NewConnection creates a new SSH client based on the provided configuration.
func NewConnection(config *Config) (*Connection, error) {
	if config == nil {
		return nil, errors.New("ssh: Config must not be nil")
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

	// Parse SSH host string. JoinHostPort adds the brackets of IPv6 addresses itself.
	sshHost := net.JoinHostPort(strings.Trim(config.Host, "[]"), strconv.Itoa(config.Port))

	// Check known host key callback
	knownHostCallback, err := config.knownHostCallback()
	if err != nil {
		return nil, fmt.Errorf("ssh: known host callback failed with error: %w", err)
	}

	// Authentication method
	authMethod, cleanup, err := config.authenticationMethod()
	if err != nil {
		return nil, fmt.Errorf("ssh: authentication method failed with error: %w", err)
	}
	defer cleanup()

	// Configuration
	sshConfig := &ssh.ClientConfig{
		User:            config.Username,
		Auth:            authMethod,
		HostKeyCallback: knownHostCallback,
	}

	// Connect to the remote server and perform the SSH handshake
	client, err := dial(sshHost, sshConfig, config.Timeout)
	if err != nil {
		return nil, fmt.Errorf("ssh: %w", err)
	}

	if config.KeepAliveInterval > 0 {
		go keepAlive(client, config.KeepAliveInterval)
	}

	return &Connection{Client: client, onCommand: config.OnCommand, limiter: limiter.New(config.MaxConcurrentCommands)}, nil
}

// dial is like ssh.Dial, but the timeout covers the handshake too and not only the TCP connect.
func dial(addr string, config *ssh.ClientConfig, timeout time.Duration) (*ssh.Client, error) {
	deadline := time.Now().Add(timeout)

	conn, err := (&net.Dialer{Deadline: deadline}).Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	if err := conn.SetDeadline(deadline); err != nil {
		_ = conn.Close()
		return nil, err
	}

	c, chans, reqs, err := ssh.NewClientConn(conn, addr, config)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	// The deadline must not apply to the commands.
	if err := conn.SetDeadline(time.Time{}); err != nil {
		_ = c.Close()
		return nil, err
	}

	return ssh.NewClient(c, chans, reqs), nil
}

// keepAlive sends keepalive requests until the client is closed.
// A failed or unanswered request closes the client, so callers notice the broken connection.
// The connection is not re-established, create a new one with NewConnection instead.
func keepAlive(client *ssh.Client, interval time.Duration) {
	closed := make(chan struct{})
	go func() {
		_ = client.Wait()
		close(closed)
	}()

	t := time.NewTicker(interval)
	defer t.Stop()

	for {
		select {
		case <-closed:
			return
		case <-t.C:
			// SendRequest has no timeout and blocks if the connection is silently dropped.
			// Closing the client unblocks it, together with a hanging NewSession.
			reply := make(chan error, 1)
			go func() {
				// A rejected request (false, nil) still proves the connection is alive.
				_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
				reply <- err
			}()

			select {
			case err := <-reply:
				if err == nil {
					continue
				}
			case <-time.After(interval):
			}
			_ = client.Close()
			return
		}
	}
}

// Close closes the SSH connection.
func (c *Connection) Close() error {
	return c.Client.Close()
}

// RunWithPowershell runs a command using the configured SSH connection and context via Powershell.
func (c *Connection) RunWithPowershell(ctx context.Context, cmd string) (connection.CmdResult, error) {
	// Prepare powershell command.
	pwshCmd, err := parsing.EncodePwshCmd(cmd)
	if err != nil {
		return connection.CmdResult{}, err
	}

	return c.Run(ctx, pwshCmd)
}

// Run runs a command using the configured SSH connection and context.
// It returns the result of the command execution, including stdout, stderr and the exit code.
// A non-zero exit code is not treated as an error.
func (c *Connection) Run(ctx context.Context, cmd string) (connection.CmdResult, error) {
	// Waiting for a free slot is not part of the duration reported to the hook.
	if err := c.limiter.Acquire(ctx); err != nil {
		return connection.CmdResult{}, err
	}
	defer c.limiter.Release()

	return c.onCommand.Observe(ctx, func() (connection.CmdResult, error) { return c.run(ctx, cmd) })
}

// newSession opens a session and retries if the server rejects it. Windows OpenSSH counts a
// finished session against MaxSessions for a short moment, so a rejection is often temporary.
// Retrying is safe because no command has been sent yet.
func (c *Connection) newSession(ctx context.Context) (*ssh.Session, error) {
	for attempt := 1; ; attempt++ {
		s, err := c.Client.NewSession()

		var openErr *ssh.OpenChannelError
		if !errors.As(err, &openErr) || openErr.Reason != ssh.ConnectionFailed || attempt == sessionAttempts {
			return s, err
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt) * sessionRetryDelay):
		}
	}
}

// run executes the command without calling the hook.
func (c *Connection) run(ctx context.Context, cmd string) (connection.CmdResult, error) {
	var r connection.CmdResult

	s, err := c.newSession(ctx)
	if err != nil {
		return r, err
	}
	defer func() { _ = s.Close() }()

	var stdout, stderr bytes.Buffer
	s.Stdout = &stdout
	s.Stderr = &stderr

	// Buffered, so the goroutine never blocks if we return early on ctx.Done().
	done := make(chan error, 1)
	go func() { done <- s.Run(cmd) }()

	select {
	case <-ctx.Done():
		// Windows OpenSSH ignores signals, closing the session stops the command
		// and unblocks s.Run.
		_ = s.Close()
		return r, ctx.Err()
	case err := <-done:
		r.StdOut = stdout.String()
		r.StdErr = stderr.String()

		var exitErr *ssh.ExitError
		if errors.As(err, &exitErr) {
			r.ExitCode = exitErr.ExitStatus()
			return r, nil
		}
		// x/crypto puts the whole command, including encoded secrets, into this error.
		if err != nil && err.Error() == fmt.Sprintf("ssh: command %v failed", cmd) {
			err = errors.New("ssh: server rejected the command")
		}
		return r, err
	}
}
