package winrm_test

import (
	"context"
	"io"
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
	"github.com/d-strobel/gowindows/v2/connection/winrm"
	"github.com/jcmturner/gokrb5/v8/iana/etypeID"
	"github.com/jcmturner/gokrb5/v8/keytab"
	"github.com/stretchr/testify/suite"
)

// Kerberos settings of the AD test machine, see docker/compose.yml and docker/krb5.conf.
const (
	adRealm     = "VAGRANT.LOCAL"
	adKDCPort   = "2088"
	adSPN       = "HTTP/win2022ad.vagrant.local"
	adPrincipal = "vagrant"
)

// Init acceptance test suite for SSH
type WinRMAccTestSuite struct {
	suite.Suite

	// Fixtures
	host        string
	username    string
	password    string
	httpPort    int
	httpsPort   int
	certPath    string
	keyPath     string
	adHost      string
	adUsername  string
	adPassword  string
	adHttpPort  int
	adHttpsPort int
}

// SetupSuite setups all neccessary fixtures for running the winrm tests.
func (suite *WinRMAccTestSuite) SetupSuite() {
	var err error

	// Load environment variables
	suite.host = os.Getenv("GOWINDOWS_TEST_HOST")
	suite.Require().NotEmpty(suite.host, "Environment variable not set: GOWINDOWS_TEST_HOST")

	suite.username = os.Getenv("GOWINDOWS_TEST_USERNAME")
	suite.Require().NotEmpty(suite.username, "Environment variable not set: GOWINDOWS_TEST_USERNAME")

	suite.password = os.Getenv("GOWINDOWS_TEST_PASSWORD")
	suite.Require().NotEmpty(suite.password, "Environment variable not set: GOWINDOWS_TEST_PASSWORD")

	suite.httpPort, err = strconv.Atoi(os.Getenv("GOWINDOWS_TEST_WINRM_HTTP_PORT"))
	suite.Require().NoError(err)

	suite.httpsPort, err = strconv.Atoi(os.Getenv("GOWINDOWS_TEST_WINRM_HTTPS_PORT"))
	suite.Require().NoError(err)

	suite.certPath = os.Getenv("GOWINDOWS_TEST_WINRM_CLIENT_CERT_PATH")
	suite.Require().NotEmpty(suite.certPath, "Environment variable not set: GOWINDOWS_TEST_WINRM_CLIENT_CERT_PATH")

	suite.keyPath = os.Getenv("GOWINDOWS_TEST_WINRM_CLIENT_KEY_PATH")
	suite.Require().NotEmpty(suite.keyPath, "Environment variable not set: GOWINDOWS_TEST_WINRM_CLIENT_KEY_PATH")

	suite.adHost = os.Getenv("GOWINDOWS_TEST_AD_HOST")
	suite.Require().NotEmpty(suite.host, "Environment variable not set: GOWINDOWS_TEST_AD_HOST")

	suite.adUsername = os.Getenv("GOWINDOWS_TEST_AD_USERNAME")
	suite.Require().NotEmpty(suite.username, "Environment variable not set: GOWINDOWS_TEST_AD_USERNAME")

	suite.adPassword = os.Getenv("GOWINDOWS_TEST_AD_PASSWORD")
	suite.Require().NotEmpty(suite.password, "Environment variable not set: GOWINDOWS_TEST_AD_PASSWORD")

	suite.adHttpPort, err = strconv.Atoi(os.Getenv("GOWINDOWS_TEST_AD_WINRM_HTTP_PORT"))
	suite.Require().NoError(err)

	suite.adHttpsPort, err = strconv.Atoi(os.Getenv("GOWINDOWS_TEST_AD_WINRM_HTTPS_PORT"))
	suite.Require().NoError(err)
}

// TestWinRMAccTestSuite runs the acceptance test suite for the winrm package.
// It will be skipped if the short flag is set.
func TestWinRMAccTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	suite.Run(t, &WinRMAccTestSuite{})
}

// TestNewConnection tests the NewConnection method.
// It needs to execute the Run() method to test the connection.
// This is neccessary because the winrm library is designed to
// open a connection only when a command is run.
func (suite *WinRMAccTestSuite) TestNewConnection() {
	suite.Run("should create a valid connection", func() {
		tcs := []struct {
			description string
			config      *winrm.Config
		}{
			{
				"Host + Username + Password + Port + http + insecure",
				&winrm.Config{
					Host:     suite.host,
					Username: suite.username,
					Password: suite.password,
					Port:     suite.httpPort,
					UseTLS:   false,
					Insecure: true,

					AllowUnencrypted: true,
				},
			},
			{
				"Host + Username + Password + Port + https + insecure",
				&winrm.Config{
					Host:     suite.host,
					Username: suite.username,
					Password: suite.password,
					Port:     suite.httpsPort,
					UseTLS:   true,
					Insecure: true,
				},
			},
			{
				"Domain Host + Username + Password + Port + https + insecure",
				&winrm.Config{
					Host:     suite.adHost,
					Username: suite.adUsername,
					Password: suite.adPassword,
					Port:     suite.adHttpsPort,
					UseTLS:   true,
					Insecure: true,
				},
			},
			{
				"NTLM + http",
				&winrm.Config{
					Host:     suite.host,
					Username: suite.username,
					Password: suite.password,
					Port:     suite.httpPort,
					UseTLS:   false,
					Insecure: true,
					UseNTLM:  true,

					AllowUnencrypted: true,
				},
			},
			{
				"NTLM + https",
				&winrm.Config{
					Host:     suite.host,
					Username: suite.username,
					Password: suite.password,
					Port:     suite.httpsPort,
					UseTLS:   true,
					Insecure: true,
					UseNTLM:  true,
				},
			},
			{
				"NTLM + Domain Host + https",
				&winrm.Config{
					Host:     suite.adHost,
					Username: suite.adUsername,
					Password: suite.adPassword,
					Port:     suite.adHttpsPort,
					UseTLS:   true,
					Insecure: true,
					UseNTLM:  true,
				},
			},
		}
		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			conn, err := winrm.NewConnection(tc.config)
			suite.NoError(err)
			defer func() { _ = conn.Close() }()
			// We run a command to test the connection.
			_, err = conn.Run(context.Background(), "ipconfig")
			// We only need to know that the connection has no errors.
			suite.NoError(err)
		}
	})

	suite.Run("should fail to create a valid connection", func() {
		tcs := []struct {
			description string
			config      *winrm.Config
		}{
			{
				"UseTLS + http",
				&winrm.Config{
					Host:     suite.host,
					Username: suite.username,
					Password: suite.password,
					Port:     suite.httpPort,
					UseTLS:   true,
					Insecure: true,
				},
			},
			{
				"Without TLS + https",
				&winrm.Config{
					Host:     suite.host,
					Username: suite.username,
					Password: suite.password,
					Port:     suite.httpsPort,
					UseTLS:   false,
					Insecure: true,

					AllowUnencrypted: true,
				},
			},
			{
				"cannot validate certificate",
				&winrm.Config{
					Host:     suite.host,
					Username: suite.username,
					Password: suite.password,
					Port:     suite.httpsPort,
					UseTLS:   true,
					Insecure: false,
				},
			},
		}
		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			conn, err := winrm.NewConnection(tc.config)
			suite.NoError(err)
			defer func() { _ = conn.Close() }()
			// We run a command to test the connection.
			_, err = conn.Run(context.Background(), "ipconfig")
			// We only need to know that the connection has errors.
			suite.Error(err)
		}
	})
}

// TestRun tests the Run method.
func (suite *WinRMAccTestSuite) TestRun() {
	suite.Run("should run the command successfully and return stdout", func() {
		winRMConfig := &winrm.Config{
			Host:     suite.host,
			Username: suite.username,
			Password: suite.password,
			Port:     suite.httpPort,
			UseTLS:   false,
			Insecure: true,

			AllowUnencrypted: true,
		}
		conn, err := winrm.NewConnection(winRMConfig)
		suite.NoError(err)
		defer func() { _ = conn.Close() }()
		result, err := conn.Run(context.Background(), "ipconfig")
		suite.NoError(err)
		suite.NotEmpty(result.StdOut)
		suite.Empty(result.StdErr)
	})

	suite.Run("should get an stderr result", func() {
		winRMConfig := &winrm.Config{
			Host:     suite.host,
			Username: suite.username,
			Password: suite.password,
			Port:     suite.httpPort,
			UseTLS:   false,
			Insecure: true,

			AllowUnencrypted: true,
		}
		conn, err := winrm.NewConnection(winRMConfig)
		suite.NoError(err)
		defer func() { _ = conn.Close() }()
		result, err := conn.Run(context.Background(), "iipconfig")
		suite.NoError(err)
		suite.Empty(result.StdOut)
		suite.NotEmpty(result.StdErr)
	})
}

// TestClientCertificate tests the client certificate authentication.
// The test machine maps the certificate to the local test user (see docker/oem/setup.ps1).
// There is no test against the AD host because WinRM can only map local accounts.
func (suite *WinRMAccTestSuite) TestClientCertificate() {
	cert, err := os.ReadFile(suite.certPath)
	suite.Require().NoError(err)
	key, err := os.ReadFile(suite.keyPath)
	suite.Require().NoError(err)

	conn, err := winrm.NewConnection(&winrm.Config{
		Host:       suite.host,
		Port:       suite.httpsPort,
		UseTLS:     true,
		Insecure:   true,
		ClientCert: string(cert),
		ClientKey:  string(key),
	})
	suite.Require().NoError(err)
	defer func() { _ = conn.Close() }()

	result, err := conn.Run(context.Background(), "whoami")
	suite.Require().NoError(err)
	suite.Contains(result.StdOut, strings.ToLower(suite.username))
}

// TestConcurrentNTLM runs commands in parallel over one NTLM connection.
// NTLM authenticates the TCP connection, while the HTTP transport shares its connections
// between all goroutines.
func (suite *WinRMAccTestSuite) TestConcurrentNTLM() {
	const goroutines, runs = 10, 5

	// The AD host refuses unencrypted messages, therefore HTTP runs against the other machine.
	tcs := []struct {
		description string
		host        string
		username    string
		password    string
		port        int
		useTLS      bool
	}{
		{"http", suite.host, suite.username, suite.password, suite.httpPort, false},
		{"https", suite.adHost, suite.adUsername, suite.adPassword, suite.adHttpsPort, true},
	}
	for _, tc := range tcs {
		suite.Run(tc.description, func() {
			conn, err := winrm.NewConnection(&winrm.Config{
				Host:     tc.host,
				Username: tc.username,
				Password: tc.password,
				Port:     tc.port,
				UseTLS:   tc.useTLS,
				Insecure: true,
				UseNTLM:  true,

				AllowUnencrypted: !tc.useTLS,
			})
			suite.Require().NoError(err)
			defer func() { _ = conn.Close() }()

			var wg sync.WaitGroup
			for range goroutines {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for range runs {
						result, err := conn.Run(context.Background(), "whoami")
						suite.NoError(err)
						suite.Contains(result.StdOut, strings.ToLower(tc.username))
					}
				}()
			}
			wg.Wait()
		})
	}
}

// TestUnencryptedRefused verifies that the AD test machine runs with AllowUnencrypted=false,
// the Windows default. Without this the Kerberos tests over HTTP don't prove the encryption.
func (suite *WinRMAccTestSuite) TestUnencryptedRefused() {
	conn, err := winrm.NewConnection(&winrm.Config{
		Host:     suite.adHost,
		Username: suite.adUsername,
		Password: suite.adPassword,
		Port:     suite.adHttpPort,
		UseNTLM:  true,

		AllowUnencrypted: true,
	})
	suite.Require().NoError(err)
	defer func() { _ = conn.Close() }()

	_, err = conn.Run(context.Background(), "whoami")
	// The credentials are valid, see "NTLM + Domain Host + https".
	suite.ErrorContains(err, "401")
}

// TestKerberos verifies the Kerberos authentication against the AD test machine.
// Over HTTP the messages are encrypted.
func (suite *WinRMAccTestSuite) TestKerberos() {
	suite.Run("https", func() { suite.testKerberos(suite.adHttpsPort, true) })
	suite.Run("http", func() { suite.testKerberos(suite.adHttpPort, false) })
}

func (suite *WinRMAccTestSuite) testKerberos(port int, useTLS bool) {
	// The KDC runs on the same address as the other services of the test machine.
	content, err := os.ReadFile("../../docker/krb5.conf")
	suite.Require().NoError(err)
	krb5Conf := strings.ReplaceAll(string(content), "127.0.0.1", suite.adHost)
	krb5ConfPath := filepath.Join(suite.T().TempDir(), "krb5.conf")
	suite.Require().NoError(os.WriteFile(krb5ConfPath, []byte(krb5Conf), 0o600))

	kdcs := []string{suite.adHost + ":" + adKDCPort}

	connect := func(username, password string, config kerberos.Config) *winrm.Connection {
		if config.SPN == "" {
			config.SPN = adSPN
		}
		conn, err := winrm.NewConnection(&winrm.Config{
			Host:     suite.adHost,
			Port:     port,
			Username: username,
			Password: password,
			UseTLS:   useTLS,
			Insecure: true,
			Kerberos: &config,
		})
		suite.Require().NoError(err)
		suite.T().Cleanup(func() { _ = conn.Close() })
		return conn
	}
	whoami := func(conn *winrm.Connection) {
		result, err := conn.Run(context.Background(), "whoami")
		suite.NoError(err)
		suite.Contains(result.StdOut, `vagrant\vagrant`)
	}

	suite.Run("should connect with a password and KDCs", func() {
		whoami(connect(adPrincipal, suite.adPassword, kerberos.Config{KDCs: kdcs, Realm: adRealm}))
	})

	suite.Run("should connect with a password and krb5.conf", func() {
		whoami(connect(adPrincipal, suite.adPassword, kerberos.Config{Krb5ConfPath: krb5ConfPath}))
	})

	suite.Run("should connect with a keytab", func() {
		kt := keytab.New()
		// The key is derived with the salt "<realm><name>". The user of the test machine was a
		// local user before the promotion, its salt still contains the computer name.
		suite.Require().NoError(kt.AddEntry(adPrincipal, "WIN2022AD", suite.adPassword, time.Now(), 1, etypeID.AES256_CTS_HMAC_SHA1_96))
		kt.Entries[0].Principal.Realm = adRealm
		b, err := kt.Marshal()
		suite.Require().NoError(err)

		whoami(connect(adPrincipal, "", kerberos.Config{Krb5Conf: krb5Conf, Keytab: b}))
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

		whoami(connect("", "", kerberos.Config{Krb5ConfPath: krb5ConfPath, CCachePath: ccache}))
	})

	suite.Run("should run commands in parallel", func() {
		conn := connect(adPrincipal, suite.adPassword, kerberos.Config{KDCs: kdcs, Realm: adRealm})
		var wg sync.WaitGroup
		for range 10 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 5 {
					whoami(conn)
				}
			}()
		}
		wg.Wait()
	})

	suite.Run("should return a large output", func() {
		conn := connect(adPrincipal, suite.adPassword, kerberos.Config{KDCs: kdcs, Realm: adRealm})
		result, err := conn.RunWithPowershell(context.Background(), "'x' * 1MB")
		suite.NoError(err)
		suite.Equal(strings.Repeat("x", 1<<20), strings.TrimSpace(result.StdOut))
	})

	suite.Run("should reconnect after the connection was closed", func() {
		proxyPort, drop := suite.proxy(net.JoinHostPort(suite.adHost, strconv.Itoa(port)))
		conn, err := winrm.NewConnection(&winrm.Config{
			Host:     "127.0.0.1",
			Port:     proxyPort,
			Username: adPrincipal,
			Password: suite.adPassword,
			UseTLS:   useTLS,
			Insecure: true,
			Kerberos: &kerberos.Config{KDCs: kdcs, Realm: adRealm, SPN: adSPN},
		})
		suite.Require().NoError(err)
		defer func() { _ = conn.Close() }()

		whoami(conn)
		drop()
		whoami(conn)
	})

	suite.Run("should fail with a wrong password", func() {
		conn := connect(adPrincipal, "wrong", kerberos.Config{KDCs: kdcs, Realm: adRealm})
		_, err := conn.Run(context.Background(), "whoami")
		suite.ErrorContains(err, "winrm: kerberos:")
	})
}

// proxy forwards TCP connections to addr. It returns its port and a function which closes all
// connections, like an idle timeout does.
func (suite *WinRMAccTestSuite) proxy(addr string) (int, func()) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	suite.Require().NoError(err)

	var mu sync.Mutex
	var conns []net.Conn
	drop := func() {
		mu.Lock()
		defer mu.Unlock()
		for _, c := range conns {
			_ = c.Close()
		}
		conns = nil
		// Give the client time to notice.
		time.Sleep(100 * time.Millisecond)
	}
	suite.T().Cleanup(func() {
		_ = listener.Close()
		drop()
	})

	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			server, err := net.Dial("tcp", addr)
			if err != nil {
				_ = client.Close()
				continue
			}
			mu.Lock()
			conns = append(conns, client, server)
			mu.Unlock()
			go func() { _, _ = io.Copy(server, client) }()
			go func() { _, _ = io.Copy(client, server) }()
		}
	}()

	return listener.Addr().(*net.TCPAddr).Port, drop
}
