package ssh_test

import (
	"context"
	"crypto/ed25519"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"github.com/d-strobel/gowindows/v2/connection/ssh"
	"github.com/jcmturner/gokrb5/v8/iana/etypeID"
	"github.com/jcmturner/gokrb5/v8/keytab"
	"github.com/stretchr/testify/suite"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Throwaway key for the test machines, see docker/oem/authorized_keys.
const (
	encryptedKeyPath       = "./fixtures/ed25519_encrypted"
	encryptedKeyPassphrase = "gowindows"
)

// Kerberos settings of the AD test machine, see docker/compose.yml and docker/krb5.conf.
const (
	adRealm   = "VAGRANT.LOCAL"
	adKDCPort = "2088"
	adSPN     = "host/win2022ad.vagrant.local"
	// Login name for sshd and principal of the same user.
	adLogin     = "vagrant@vagrant.local"
	adPrincipal = "vagrant"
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

// TestKerberos verifies the Kerberos authentication against the AD test machine.
func (suite *SSHAccTestSuite) TestKerberos() {
	// The KDC runs on the same address as the other services of the test machine.
	content, err := os.ReadFile("../../docker/krb5.conf")
	suite.Require().NoError(err)
	krb5Conf := strings.ReplaceAll(string(content), "127.0.0.1", suite.adHost)
	krb5ConfPath := filepath.Join(suite.T().TempDir(), "krb5.conf")
	suite.Require().NoError(os.WriteFile(krb5ConfPath, []byte(krb5Conf), 0o600))

	kdcs := []string{suite.adHost + ":" + adKDCPort}

	// run connects and executes a command as the domain user.
	run := func(password string, config kerberos.Config) error {
		if config.SPN == "" {
			config.SPN = adSPN
		}
		conn, err := ssh.NewConnection(&ssh.Config{
			Host:     suite.adHost,
			Port:     suite.adPort,
			Username: adLogin,
			Password: password,
			Kerberos: &config,
			Insecure: true,
		})
		if err != nil {
			return err
		}
		defer func() { _ = conn.Close() }()

		result, err := conn.Run(context.Background(), "whoami")
		if err != nil {
			return err
		}
		suite.Contains(result.StdOut, `vagrant\vagrant`)
		return nil
	}

	suite.Run("should connect with a password and KDCs", func() {
		suite.NoError(run(suite.adPassword, kerberos.Config{KDCs: kdcs, Realm: adRealm, Username: adPrincipal}))
	})

	suite.Run("should connect with a password and krb5.conf", func() {
		suite.NoError(run(suite.adPassword, kerberos.Config{Krb5ConfPath: krb5ConfPath, Username: adPrincipal}))
	})

	suite.Run("should connect with a keytab", func() {
		kt := keytab.New()
		// The key is derived with the salt "<realm><name>". The user of the test machine was a
		// local user before the promotion, its salt still contains the computer name.
		suite.Require().NoError(kt.AddEntry(adPrincipal, "WIN2022AD", suite.adPassword, time.Now(), 1, etypeID.AES256_CTS_HMAC_SHA1_96))
		kt.Entries[0].Principal.Realm = adRealm
		b, err := kt.Marshal()
		suite.Require().NoError(err)

		suite.NoError(run("", kerberos.Config{Krb5Conf: krb5Conf, Username: adPrincipal, Keytab: b}))
	})

	suite.Run("should connect with a credential cache", func() {
		if _, err := exec.LookPath("kinit"); err != nil {
			suite.T().Skip("kinit is not installed")
		}
		ccache := "FILE:" + filepath.Join(suite.T().TempDir(), "ccache")
		cmd := exec.Command("kinit", "-c", ccache, adPrincipal+"@"+adRealm) //nolint:gosec // test fixtures
		cmd.Env = append(os.Environ(), "KRB5_CONFIG="+krb5ConfPath)
		cmd.Stdin = strings.NewReader(suite.adPassword)
		out, err := cmd.CombinedOutput()
		suite.Require().NoError(err, string(out))

		suite.NoError(run("", kerberos.Config{Krb5ConfPath: krb5ConfPath, CCachePath: ccache}))
	})

	suite.Run("should fail with a wrong password", func() {
		err := run("wrong", kerberos.Config{KDCs: kdcs, Realm: adRealm, Username: adPrincipal})
		suite.ErrorContains(err, "krb5: login")
	})

	suite.Run("should fail with an unknown SPN", func() {
		err := run(suite.adPassword, kerberos.Config{KDCs: kdcs, Realm: adRealm, Username: adPrincipal, SPN: "host/unknown.vagrant.local"})
		suite.ErrorContains(err, "service ticket")
	})
}
