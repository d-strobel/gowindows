package winrm

import (
	"errors"
	"github.com/d-strobel/gowindows/v2/connection"
	"time"
)

// Default values for WinRM configuration.
const (
	defaultPort     int           = 5985
	defaultPortTLS  int           = 5986
	defaultUseTLS   bool          = false
	defaultInsecure bool          = false
	defaultTimeout  time.Duration = 0
	// Well below the default of the WinRM server setting MaxShellsPerUser (30).
	defaultMaxConcurrentCommands int = 10
)

// Config represents the configuration details for establishing a WinRM connection.
//
// The authentication method is chosen as follows: client certificate if ClientCert and ClientKey
// are set, NTLM if UseNTLM is set, Basic otherwise.
//
// Warning: Basic authentication (the default) over HTTP (UseTLS is false, the default) sends the
// username and password in clear text, and the commands and their output are not encrypted either.
// Use UseTLS in production.
type Config struct {
	// Host is the hostname or IP address of the remote server. Required.
	Host string
	// Port is the WinRM port of the remote server. Defaults to 5985, or 5986 if UseTLS is set.
	Port int
	// Username is the user to authenticate as.
	// Required unless client certificate authentication is used.
	Username string
	// Password of the user. Required unless client certificate authentication is used.
	Password string
	// UseTLS connects via HTTPS instead of HTTP.
	UseTLS bool
	// Insecure disables the server certificate verification. Do not use in production.
	// Takes precedence over CACert.
	Insecure bool
	// CACert is a PEM encoded CA certificate used to verify the server certificate.
	// Defaults to the system certificate pool. Only used if UseTLS is set.
	CACert string
	// ClientCert is a PEM encoded certificate used for client certificate authentication.
	// Requires ClientKey and UseTLS. The server must have certificate authentication enabled
	// and a matching certificate mapping.
	ClientCert string
	// ClientKey is the PEM encoded private key belonging to ClientCert.
	ClientKey string
	// UseNTLM authenticates with NTLM instead of Basic, so the password is not sent to the server.
	// NTLM message encryption is not supported: over HTTP the server must allow unencrypted
	// traffic (AllowUnencrypted), so prefer UseTLS.
	UseNTLM bool
	// Timeout is the maximum time to wait for the response headers of a single WinRM request.
	// Defaults to 60s. Use the context of Run to limit the duration of a command.
	Timeout time.Duration
	// MaxConcurrentCommands limits how many commands this connection runs at the same time.
	// Further calls of Run wait for a free slot or until their context is done.
	// The WinRM server limits the shells per user (MaxShellsPerUser) across all connections.
	// Defaults to 10.
	MaxConcurrentCommands int
	// OnCommand is called after every command execution. Optional.
	OnCommand connection.CommandHook
}

// validate validates the WinRM configuration.
func (config *Config) validate() error {
	if config.MaxConcurrentCommands < 0 {
		return errors.New("winrm: Config parameter 'MaxConcurrentCommands' must not be negative")
	}

	if config.ClientCert != "" || config.ClientKey != "" {
		if config.Host == "" || config.ClientCert == "" || config.ClientKey == "" {
			return errors.New("winrm: Config parameter 'Host', 'ClientCert', and 'ClientKey' must be set")
		}

		if !config.UseTLS {
			return errors.New("winrm: Config parameter 'ClientCert' requires 'UseTLS'")
		}

		if config.UseNTLM {
			return errors.New("winrm: Config parameters 'ClientCert' and 'UseNTLM' are mutually exclusive")
		}

		return nil
	}

	if config.Host == "" || config.Username == "" || config.Password == "" {
		return errors.New("winrm: Config parameter 'Host', 'Username', and 'Password' must be set")
	}

	return nil
}

// defaults sets the default values for the WinRM configuration.
func (config *Config) defaults() error {
	if !config.UseTLS {
		config.UseTLS = defaultUseTLS
	}

	if config.Port == 0 {
		config.Port = defaultPort

		// Set a different default port if TLS enabled
		if config.UseTLS {
			config.Port = defaultPortTLS
		}
	}

	if config.MaxConcurrentCommands == 0 {
		config.MaxConcurrentCommands = defaultMaxConcurrentCommands
	}

	if config.Timeout == 0 {
		config.Timeout = defaultTimeout
	}

	if !config.Insecure {
		config.Insecure = defaultInsecure
	}

	return nil
}
