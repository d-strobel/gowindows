package ssh

import (
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"github.com/d-strobel/gowindows/v2/internal/krb5"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Default values for SSH configuration.
const (
	defaultPort    int           = 22
	defaultTimeout time.Duration = 30 * time.Second
	// The default of the OpenSSH server setting MaxSessions.
	defaultMaxConcurrentCommands int = 10
)

// Config represents the configuration details for establishing an SSH connection.
type Config struct {
	// Host is the hostname or IP address of the remote server. Required.
	Host string
	// Port is the SSH port of the remote server. Defaults to 22.
	Port int
	// Username is the user to authenticate as. Required.
	Username string
	// Password is used for password authentication.
	// One of Password, PrivateKey or PrivateKeyPath is required, unless Kerberos is set.
	// With Kerberos it is only sent to the KDC, never to the server.
	Password string
	// PrivateKey is a PEM encoded private key used for public key authentication.
	// Takes precedence over PrivateKeyPath.
	PrivateKey string
	// PrivateKeyPath is the path to a PEM encoded private key file used for public key authentication.
	PrivateKeyPath string
	// PrivateKeyPassphrase decrypts a passphrase protected PrivateKey or PrivateKeyPath.
	// Setting it for an unprotected key is an error.
	PrivateKeyPassphrase string
	// Kerberos enables Kerberos authentication (gssapi-with-mic) instead of all other methods.
	// The server needs "GSSAPIAuthentication yes" (Windows Server 2022 or later).
	// The host key is still verified. Requests to the KDC are not covered by Timeout.
	// Nil disables Kerberos.
	Kerberos *kerberos.Config
	// HostKey is the expected public host key in authorized_keys format,
	// e.g. "ssh-ed25519 AAAAC3...". Takes precedence over HostKeyFingerprint and KnownHostsPath.
	HostKey string
	// HostKeyFingerprint is the expected SHA256 host key fingerprint as printed by
	// ssh-keygen -l, e.g. "SHA256:uwhOzK...". Takes precedence over KnownHostsPath.
	HostKeyFingerprint string
	// KnownHostsPath defaults to ~/.ssh/known_hosts. It is ignored if Insecure, HostKey or
	// HostKeyFingerprint is set.
	KnownHostsPath string
	// Insecure disables host key verification. Do not use in production.
	// Takes precedence over HostKey, HostKeyFingerprint and KnownHostsPath.
	Insecure bool
	// Timeout is the maximum time for establishing the TCP connection and the SSH handshake.
	// Defaults to 30s.
	Timeout time.Duration
	// KeepAliveInterval sends a keepalive request at this interval. If a request fails or is not
	// answered within the interval, the connection is closed so that subsequent Run calls fail fast instead of hanging.
	// Zero disables keepalive.
	KeepAliveInterval time.Duration
	// MaxConcurrentCommands limits how many commands this connection runs at the same time.
	// Further calls of Run wait for a free slot or until their context is done.
	// The OpenSSH server limits the sessions per connection (MaxSessions, default 10).
	// Defaults to 10.
	MaxConcurrentCommands int
	// OnCommand is called after every command execution. Optional.
	OnCommand connection.CommandHook
}

// validate validates the SSH configuration parameters.
func (config *Config) validate() error {
	if config.Timeout < 0 {
		return errors.New("ssh: Config parameter 'Timeout' must not be negative")
	}

	// 0 selects the default port.
	if config.Port < 0 || config.Port > math.MaxUint16 {
		return errors.New("ssh: Config parameter 'Port' must be between 0 and 65535")
	}

	if config.Kerberos != nil {
		if config.Host == "" || config.Username == "" {
			return fmt.Errorf("ssh: Config parameter 'Host' and 'Username' must be set")
		}
		if config.PrivateKey != "" || config.PrivateKeyPath != "" {
			return fmt.Errorf("ssh: Config parameter 'Kerberos' can't be used with 'PrivateKey' or 'PrivateKeyPath'")
		}
		if err := krb5.Validate(config.Kerberos, config.Host, config.Password); err != nil {
			return fmt.Errorf("ssh: Config parameter 'Kerberos': %w", err)
		}
	} else if (config.Host == "" || config.Username == "") || (config.Password == "" && config.PrivateKey == "" && config.PrivateKeyPath == "") {
		return fmt.Errorf("ssh: Config parameter 'Host', 'Username' and one of 'Password', 'PrivateKey', 'PrivateKeyPath' must be set")
	}

	if config.PrivateKeyPassphrase != "" && config.PrivateKey == "" && config.PrivateKeyPath == "" {
		return fmt.Errorf("ssh: Config parameter 'PrivateKeyPassphrase' requires 'PrivateKey' or 'PrivateKeyPath'")
	}

	if config.HostKeyFingerprint != "" && !strings.HasPrefix(config.HostKeyFingerprint, "SHA256:") {
		return fmt.Errorf("ssh: Config parameter 'HostKeyFingerprint' must start with 'SHA256:'")
	}

	if config.KeepAliveInterval < 0 {
		return fmt.Errorf("ssh: Config parameter 'KeepAliveInterval' must not be negative")
	}

	if config.MaxConcurrentCommands < 0 {
		return fmt.Errorf("ssh: Config parameter 'MaxConcurrentCommands' must not be negative")
	}

	return nil
}

// defaults sets the default values for the SSH configuration.
func (config *Config) defaults() error {
	if config.Port == 0 {
		config.Port = defaultPort
	}

	if config.MaxConcurrentCommands == 0 {
		config.MaxConcurrentCommands = defaultMaxConcurrentCommands
	}

	if config.Timeout == 0 {
		config.Timeout = defaultTimeout
	}

	return nil
}

// knownHostCallback generates a host key callback based on the SSH configuration.
func (config *Config) knownHostCallback() (ssh.HostKeyCallback, error) {

	// Ignore host key
	if config.Insecure {
		return ssh.InsecureIgnoreHostKey(), nil //nolint:gosec // explicitly requested
	}

	// Pinned host key
	if config.HostKey != "" {
		key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(config.HostKey))
		if err != nil {
			return nil, fmt.Errorf("parse HostKey: %w", err)
		}
		return ssh.FixedHostKey(key), nil
	}

	// Pinned host key fingerprint
	if config.HostKeyFingerprint != "" {
		want := config.HostKeyFingerprint
		return func(_ string, _ net.Addr, key ssh.PublicKey) error {
			if got := ssh.FingerprintSHA256(key); got != want {
				return fmt.Errorf("host key fingerprint mismatch: got %s, want %s", got, want)
			}
			return nil
		}, nil
	}

	// Resolve the home dir only here, it may not exist in containers with arbitrary UIDs.
	path := config.KnownHostsPath
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		path = filepath.Join(home, ".ssh", "known_hosts")
	}

	// Create the callback from the known hosts file
	callback, err := knownhosts.New(path)
	if err != nil {
		return nil, err
	}

	return callback, nil
}

// authenticationMethod generates authentication methods based on the SSH configuration.
// The returned cleanup function must be called after the handshake.
func (config *Config) authenticationMethod() ([]ssh.AuthMethod, func(), error) {
	// Kerberos is exclusive, the password must not reach the server.
	if config.Kerberos != nil {
		client, err := krb5.NewClient(config.Kerberos, config.Username, config.Password)
		if err != nil {
			return nil, nil, fmt.Errorf("kerberos: %w", err)
		}

		spn := config.Kerberos.SPN
		if spn == "" {
			spn = "host/" + config.Host
		}
		gssapi := &gssapiClient{context: krb5.NewContext(client, spn)}

		return []ssh.AuthMethod{ssh.GSSAPIWithMICAuthMethod(gssapi, config.Host)}, client.Destroy, nil
	}

	authMethod := []ssh.AuthMethod{}

	// Private key authentication
	if config.PrivateKey != "" || config.PrivateKeyPath != "" {
		signer, err := config.signer()
		if err != nil {
			return nil, nil, err
		}

		authMethod = append(authMethod, ssh.PublicKeys(signer))
	}

	// Password authentication
	if config.Password != "" {
		authMethod = append(authMethod, ssh.Password(config.Password))
	}

	return authMethod, func() {}, nil
}

// signer parses the private key from PrivateKey or PrivateKeyPath.
func (config *Config) signer() (ssh.Signer, error) {
	privateKey := []byte(config.PrivateKey)
	if config.PrivateKey == "" {
		var err error
		if privateKey, err = os.ReadFile(config.PrivateKeyPath); err != nil {
			return nil, err
		}
	}

	if config.PrivateKeyPassphrase != "" {
		return ssh.ParsePrivateKeyWithPassphrase(privateKey, []byte(config.PrivateKeyPassphrase))
	}

	return ssh.ParsePrivateKey(privateKey)
}
