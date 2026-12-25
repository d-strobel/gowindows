package ssh_test

import (
	"context"
	"crypto/ed25519"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/d-strobel/gowindows/v2/connection/ssh"
	"github.com/stretchr/testify/suite"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Throwaway key for the test machines, see docker/oem/authorized_keys.
const (
	encryptedKeyPath       = "./fixtures/ed25519_encrypted"
	encryptedKeyPassphrase = "gowindows"
)

// Init acceptance test suite for SSH
type SSHAccTestSuite struct {
	suite.Suite

	// Fixtures
	host                  string
	username              string
	password              string
	port                  int
	privateKeyPathED25519 string
	privateKeyED25519     string
	privateKeyPathRSA     string
	privateKeyRSA         string
	connection            *ssh.Connection
	adHost                string
	adUsernamePre2k       string
	adPassword            string
	adPort                int
}

// SetupSuite setups all neccessary fixtures for running the ssh tests.
func (suite *SSHAccTestSuite) SetupSuite() {
	var err error

	// Load environment variables
	suite.host = os.Getenv("GOWINDOWS_TEST_HOST")
	suite.Require().NotEmpty(suite.host, "Environment variable not set: GOWINDOWS_TEST_HOST")

	suite.username = os.Getenv("GOWINDOWS_TEST_USERNAME")
	suite.Require().NotEmpty(suite.username, "Environment variable not set: GOWINDOWS_TEST_USERNAME")

	suite.password = os.Getenv("GOWINDOWS_TEST_PASSWORD")
	suite.Require().NotEmpty(suite.password, "Environment variable not set: GOWINDOWS_TEST_PASSWORD")

	suite.port, err = strconv.Atoi(os.Getenv("GOWINDOWS_TEST_SSH_PORT"))
	suite.Require().NoError(err)

	suite.privateKeyPathED25519 = os.Getenv("GOWINDOWS_TEST_SSH_PRIVATE_KEY_ED25519_PATH")
	suite.Require().NotEmpty(suite.privateKeyPathED25519, "Environment variable not set: GOWINDOWS_TEST_SSH_PRIVATE_KEY_ED25519_PATH")

	suite.privateKeyPathRSA = os.Getenv("GOWINDOWS_TEST_SSH_PRIVATE_KEY_RSA_PATH")
	suite.Require().NotEmpty(suite.privateKeyPathRSA, "Environment variable not set: GOWINDOWS_TEST_SSH_PRIVATE_KEY_RSA_PATH")

	privateKeyRSA, err := os.ReadFile(suite.privateKeyPathRSA)
	suite.Require().NoError(err)
	suite.privateKeyRSA = string(privateKeyRSA)

	privateKeyED25519, err := os.ReadFile(suite.privateKeyPathED25519)
	suite.Require().NoError(err)
	suite.privateKeyED25519 = string(privateKeyED25519)

	suite.adHost = os.Getenv("GOWINDOWS_TEST_AD_HOST")
	suite.Require().NotEmpty(suite.host, "Environment variable not set: GOWINDOWS_TEST_AD_HOST")

	suite.adUsernamePre2k = os.Getenv("GOWINDOWS_TEST_AD_USERNAME_PRE2K")
	suite.Require().NotEmpty(suite.username, "Environment variable not set: GOWINDOWS_TEST_AD_USERNAME_PRE2K")

	suite.adPassword = os.Getenv("GOWINDOWS_TEST_AD_PASSWORD")
	suite.Require().NotEmpty(suite.password, "Environment variable not set: GOWINDOWS_TEST_AD_PASSWORD")

	suite.adPort, err = strconv.Atoi(os.Getenv("GOWINDOWS_TEST_AD_SSH_PORT"))
	suite.Require().NoError(err)

	// Setup SSH connection
	sshConfig := &ssh.Config{
		Host:     suite.host,
		Port:     suite.port,
		Username: suite.username,
		Password: suite.password,
		Insecure: true,
	}
	suite.connection, err = ssh.NewConnection(sshConfig)
	suite.Require().NoError(err)
}

// TearDownSuite closes all ssh connections after running the tests.
func (suite *SSHAccTestSuite) TearDownSuite() {
	// Close connections
	_ = suite.connection.Close()
}

// TestSSHAccTestSuite runs the acceptance test suite for the ssh package.
// It will be skipped if the short flag is set.
func TestSSHAccTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	suite.Run(t, &SSHAccTestSuite{})
}

func (suite *SSHAccTestSuite) TestNewConnection() {
	suite.Run("should establish a connection via password", func() {
		sshConfig := ssh.Config{
			Host:     suite.host,
			Port:     suite.port,
			Username: suite.username,
			Password: suite.password,
			Insecure: true,
		}

		conn, err := ssh.NewConnection(&sshConfig)
		suite.NoError(err)
		_ = conn.Close()
	})

	suite.Run("should establish a connection via privatekey path with ed25519", func() {
		sshConfig := ssh.Config{
			Host:           suite.host,
			Port:           suite.port,
			Username:       suite.username,
			PrivateKeyPath: suite.privateKeyPathED25519,
			Insecure:       true,
		}

		conn, err := ssh.NewConnection(&sshConfig)
		suite.NoError(err)
		_ = conn.Close()
	})

	suite.Run("should establish a connection via privatekey path with rsa", func() {
		sshConfig := ssh.Config{
			Host:           suite.host,
			Port:           suite.port,
			Username:       suite.username,
			PrivateKeyPath: suite.privateKeyPathRSA,
			Insecure:       true,
		}

		conn, err := ssh.NewConnection(&sshConfig)
		suite.NoError(err)
		_ = conn.Close()
	})

	suite.Run("should establish a connection via privatekey with ed25519", func() {
		sshConfig := ssh.Config{
			Host:       suite.host,
			Port:       suite.port,
			Username:   suite.username,
			PrivateKey: suite.privateKeyED25519,
			Insecure:   true,
		}
		conn, err := ssh.NewConnection(&sshConfig)
		suite.NoError(err)
		_ = conn.Close()
	})

	suite.Run("should establish a connection via privatekey with rsa", func() {
		sshConfig := ssh.Config{
			Host:       suite.host,
			Port:       suite.port,
			Username:   suite.username,
			PrivateKey: suite.privateKeyRSA,
			Insecure:   true,
		}

		conn, err := ssh.NewConnection(&sshConfig)
		suite.NoError(err)
		_ = conn.Close()
	})

	suite.Run("should establish a connection via passphrase protected privatekey", func() {
		sshConfig := ssh.Config{
			Host:                 suite.host,
			Port:                 suite.port,
			Username:             suite.username,
			PrivateKeyPath:       encryptedKeyPath,
			PrivateKeyPassphrase: encryptedKeyPassphrase,
			Insecure:             true,
		}

		conn, err := ssh.NewConnection(&sshConfig)
		suite.Require().NoError(err)
		_ = conn.Close()
	})

	// Domaincontroller tests
	suite.Run("domain: should establish a connection via password", func() {
		sshConfig := ssh.Config{
			Host:     suite.adHost,
			Port:     suite.adPort,
			Username: suite.adUsernamePre2k,
			Password: suite.adPassword,
			Insecure: true,
		}

		conn, err := ssh.NewConnection(&sshConfig)
		suite.NoError(err)
		_ = conn.Close()
	})
}

func (suite *SSHAccTestSuite) TestRunWithPowershell() {
	suite.Run("should return a valid output", func() {
		ctx := context.Background()
		result, err := suite.connection.RunWithPowershell(ctx, "Get-LocalUser")
		suite.NoError(err)
		suite.NotEmpty(result.StdOut)
		suite.Empty(result.StdErr)
	})

	suite.Run("should return a non valid output", func() {
		ctx := context.Background()
		result, err := suite.connection.RunWithPowershell(ctx, "Get-ocalser")
		suite.NoError(err)
		suite.Empty(result.StdOut)
		suite.NotEmpty(result.StdErr)
	})

	suite.Run("should return error with context canceled", func() {
		ctx, cancel := context.WithCancel(context.Background())
		// Cancel the context immediately
		cancel()
		result, err := suite.connection.RunWithPowershell(ctx, "Start-Sleep -Seconds 20")
		suite.ErrorContains(err, "context canceled")
		suite.Empty(result.StdOut)
		suite.Empty(result.StdErr)
	})
}

func (suite *SSHAccTestSuite) TestRun() {
	suite.Run("should return a valid output", func() {
		ctx := context.Background()
		result, err := suite.connection.Run(ctx, "ipconfig")
		suite.NoError(err)
		suite.NotEmpty(result.StdOut)
		suite.Empty(result.StdErr)
	})

	suite.Run("should return a non valid output", func() {
		ctx := context.Background()
		result, err := suite.connection.RunWithPowershell(ctx, "asdawe")
		suite.NoError(err)
		suite.Empty(result.StdOut)
		suite.NotEmpty(result.StdErr)
	})

	suite.Run("should return error with context canceled", func() {
		ctx, cancel := context.WithCancel(context.Background())
		// Cancel the context immediately
		cancel()
		result, err := suite.connection.RunWithPowershell(ctx, "Start-Sleep -Seconds 20")
		suite.ErrorContains(err, "context canceled")
		suite.Empty(result.StdOut)
		suite.Empty(result.StdErr)
	})
}

// TestConcurrentRun runs more commands in parallel than the server allows sessions per connection.
func (suite *SSHAccTestSuite) TestConcurrentRun() {
	conn, err := ssh.NewConnection(&ssh.Config{
		Host:     suite.host,
		Port:     suite.port,
		Username: suite.username,
		Password: suite.password,
		Insecure: true,
	})
	suite.Require().NoError(err)
	defer func() { _ = conn.Close() }()

	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := conn.Run(context.Background(), "whoami")
			suite.NoError(err)
		}()
	}
	wg.Wait()
}

// readHostKey returns the host key of the test machine,
// it changes with every installation.
func (suite *SSHAccTestSuite) readHostKey() gossh.PublicKey {
	address := net.JoinHostPort(suite.host, strconv.Itoa(suite.port))

	var hostKey gossh.PublicKey
	// Without credentials the dial fails, but only after the host key was received.
	_, err := gossh.Dial("tcp", address, &gossh.ClientConfig{
		HostKeyCallback: func(_ string, _ net.Addr, key gossh.PublicKey) error {
			hostKey = key
			return nil
		},
	})
	suite.Require().NotNil(hostKey, "no host key received: %v", err)

	return hostKey
}

// otherHostKey returns a key that doesn't belong to the test machine.
func (suite *SSHAccTestSuite) otherHostKey() gossh.PublicKey {
	public, _, err := ed25519.GenerateKey(nil)
	suite.Require().NoError(err)
	key, err := gossh.NewPublicKey(public)
	suite.Require().NoError(err)

	return key
}

// TestKnownHosts verifies the host key check against a known_hosts file,
// independent of the known_hosts file of the machine running the test.
func (suite *SSHAccTestSuite) TestKnownHosts() {
	address := net.JoinHostPort(suite.host, strconv.Itoa(suite.port))

	hostKey := suite.readHostKey()

	connect := func(key gossh.PublicKey) error {
		path := filepath.Join(suite.T().TempDir(), "known_hosts")
		line := knownhosts.Line([]string{address}, key)
		suite.Require().NoError(os.WriteFile(path, []byte(line+"\n"), 0o600))

		conn, err := ssh.NewConnection(&ssh.Config{
			Host:           suite.host,
			Port:           suite.port,
			Username:       suite.username,
			Password:       suite.password,
			KnownHostsPath: path,
		})
		if err != nil {
			return err
		}
		return conn.Close()
	}

	suite.Run("should connect if the host key is known", func() {
		suite.NoError(connect(hostKey))
	})

	suite.Run("should fail if the host key does not match", func() {
		var keyErr *knownhosts.KeyError
		suite.ErrorAs(connect(suite.otherHostKey()), &keyErr)
	})
}

// TestPinnedHostKey verifies the host key check with HostKey and HostKeyFingerprint.
func (suite *SSHAccTestSuite) TestPinnedHostKey() {
	hostKey := suite.readHostKey()
	otherKey := suite.otherHostKey()

	connect := func(config ssh.Config) error {
		config.Host = suite.host
		config.Port = suite.port
		config.Username = suite.username
		config.Password = suite.password

		conn, err := ssh.NewConnection(&config)
		if err != nil {
			return err
		}
		return conn.Close()
	}

	suite.Run("should connect with the correct HostKey", func() {
		suite.NoError(connect(ssh.Config{HostKey: string(gossh.MarshalAuthorizedKey(hostKey))}))
	})

	suite.Run("should fail with a wrong HostKey", func() {
		err := connect(ssh.Config{HostKey: string(gossh.MarshalAuthorizedKey(otherKey))})
		suite.ErrorContains(err, "host key mismatch")
	})

	suite.Run("should connect with the correct HostKeyFingerprint", func() {
		suite.NoError(connect(ssh.Config{HostKeyFingerprint: gossh.FingerprintSHA256(hostKey)}))
	})

	suite.Run("should fail with a wrong HostKeyFingerprint", func() {
		err := connect(ssh.Config{HostKeyFingerprint: gossh.FingerprintSHA256(otherKey)})
		suite.ErrorContains(err, "host key fingerprint mismatch")
	})
}
