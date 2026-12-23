package ssh

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Default values for SSH configuration.
const (
	defaultPort    int           = 22
	defaultTimeout time.Duration = 30 * time.Second
)

// Config represents the configuration details for establishing an SSH connection.
type Config struct {
	Host           string
	Port           int
	Username       string
	Password       string
	PrivateKey     string
	PrivateKeyPath string
	// HostKey is the expected public host key in authorized_keys format,
	// e.g. "ssh-ed25519 AAAAC3...". Takes precedence over HostKeyFingerprint and KnownHostsPath.
	HostKey string
	// HostKeyFingerprint is the expected SHA256 host key fingerprint as printed by
	// ssh-keygen -l, e.g. "SHA256:uwhOzK...". Takes precedence over KnownHostsPath.
	HostKeyFingerprint string
	// KnownHostsPath defaults to ~/.ssh/known_hosts. It is ignored if Insecure, HostKey or
	// HostKeyFingerprint is set.
	KnownHostsPath string
	Insecure       bool
	// Timeout is the maximum time for establishing the TCP connection and the SSH handshake.
	// Defaults to 30s.
	Timeout time.Duration
	// KeepAliveInterval sends a keepalive request at this interval. If a request fails,
	// the connection is closed so that subsequent Run calls fail fast instead of hanging.
	// Zero disables keepalive.
	KeepAliveInterval time.Duration
}

// validate validates the SSH configuration parameters.
func (config *Config) validate() error {
	if (config.Host == "" || config.Username == "") || (config.Password == "" && config.PrivateKey == "" && config.PrivateKeyPath == "") {
		return fmt.Errorf("ssh: Config parameter 'Host', 'Username' and one of 'Password', 'PrivateKey', 'PrivateKeyPath' must be set")
	}

	return nil
}

// defaults sets the default values for the SSH configuration.
func (config *Config) defaults() error {
	if config.Port == 0 {
		config.Port = defaultPort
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
				return fmt.Errorf("ssh: host key fingerprint mismatch: got %s, want %s", got, want)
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
func (config *Config) authenticationMethod() ([]ssh.AuthMethod, error) {
	authMethod := []ssh.AuthMethod{}

	// Private key authentication
	if config.PrivateKey != "" {
		signer, err := ssh.ParsePrivateKey([]byte(config.PrivateKey))
		if err != nil {
			return nil, err
		}

		authMethod = append(authMethod, ssh.PublicKeys(signer))
	} else if config.PrivateKeyPath != "" {
		privateKey, err := os.ReadFile(config.PrivateKeyPath)
		if err != nil {
			return nil, err
		}

		signer, err := ssh.ParsePrivateKey(privateKey)
		if err != nil {
			return nil, err
		}

		authMethod = append(authMethod, ssh.PublicKeys(signer))
	}

	// Password authentication
	if config.Password != "" {
		authMethod = append(authMethod, ssh.Password(config.Password))
	}

	return authMethod, nil
}
