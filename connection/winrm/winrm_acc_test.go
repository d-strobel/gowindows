package winrm_test

import (
	"context"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/d-strobel/gowindows/v2/connection/winrm"
	"github.com/stretchr/testify/suite"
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
				"Domain Host + Username + Password + Port + http + insecure",
				&winrm.Config{
					Host:     suite.adHost,
					Username: suite.adUsername,
					Password: suite.adPassword,
					Port:     suite.adHttpPort,
					UseTLS:   false,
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
				"NTLM + Domain Host + http",
				&winrm.Config{
					Host:     suite.adHost,
					Username: suite.adUsername,
					Password: suite.adPassword,
					Port:     suite.adHttpPort,
					UseTLS:   false,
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

	tcs := []struct {
		description string
		port        int
		useTLS      bool
	}{
		{"http", suite.adHttpPort, false},
		{"https", suite.adHttpsPort, true},
	}
	for _, tc := range tcs {
		suite.Run(tc.description, func() {
			conn, err := winrm.NewConnection(&winrm.Config{
				Host:     suite.adHost,
				Username: suite.adUsername,
				Password: suite.adPassword,
				Port:     tc.port,
				UseTLS:   tc.useTLS,
				Insecure: true,
				UseNTLM:  true,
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
						suite.Contains(result.StdOut, strings.ToLower(suite.adUsername))
					}
				}()
			}
			wg.Wait()
		})
	}
}
