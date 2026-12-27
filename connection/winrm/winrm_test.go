package winrm

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/masterzen/winrm"
	"github.com/stretchr/testify/suite"
)

// Unit test suite for all WinRM functions.
type WinRMUnitTestSuite struct {
	suite.Suite

	// TLS state of the last request against the test server.
	tlsVersion  uint16
	clientCerts int
}

func TestWinRMUnitTestSuite(t *testing.T) {
	suite.Run(t, &WinRMUnitTestSuite{})
}

func (suite *WinRMUnitTestSuite) TestNewConnectionDoesNotMutateConfig() {
	config := &Config{Host: "localhost", Username: "u", Password: "p", AllowUnencrypted: true}
	want := *config

	_, err := NewConnection(config)
	suite.Require().NoError(err)
	suite.Equal(want, *config)
}

func (suite *WinRMUnitTestSuite) TestNewConnectionNilConfig() {
	_, err := NewConnection(nil)
	suite.Error(err)
}

// testKeyPair returns a PEM encoded self-signed certificate and its key.
func (suite *WinRMUnitTestSuite) testKeyPair() (string, string) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	suite.Require().NoError(err)

	template := &x509.Certificate{SerialNumber: big.NewInt(1)}
	cert, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	suite.Require().NoError(err)

	keyDER, err := x509.MarshalECPrivateKey(key)
	suite.Require().NoError(err)

	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert})),
		string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}))
}

// authHeader runs a command against a test server and returns the Authorization headers it received.
func (suite *WinRMUnitTestSuite) authHeader(config *Config, useTLS bool) ([]string, error) {
	var headers []string

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers = append(headers, r.Header.Get("Authorization"))
		w.Header().Set("WWW-Authenticate", "Negotiate")
		w.WriteHeader(http.StatusUnauthorized)
	}))
	if useTLS {
		// Request a client certificate and record the negotiated TLS version.
		server.TLS = &tls.Config{
			ClientAuth: tls.RequestClientCert,
			VerifyConnection: func(state tls.ConnectionState) error {
				suite.tlsVersion = state.Version
				suite.clientCerts = len(state.PeerCertificates)
				return nil
			},
		}
		server.StartTLS()
		if config.CACert == "server" {
			config.CACert = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}))
		}
	} else {
		server.Start()
	}
	defer server.Close()

	host, port, err := net.SplitHostPort(server.Listener.Addr().String())
	suite.Require().NoError(err)
	config.Host = host
	config.Port, err = strconv.Atoi(port)
	suite.Require().NoError(err)
	config.UseTLS = useTLS
	config.AllowUnencrypted = !useTLS

	conn, err := NewConnection(config)
	suite.Require().NoError(err)
	_, err = conn.Run(context.Background(), "ipconfig")

	return headers, err
}

func (suite *WinRMUnitTestSuite) TestAuthentication() {
	suite.Run("should use Basic authentication by default", func() {
		headers, err := suite.authHeader(&Config{Username: "u", Password: "p"}, false)
		suite.Error(err)
		suite.Require().NotEmpty(headers)
		suite.True(strings.HasPrefix(headers[0], "Basic "))
	})

	suite.Run("should use NTLM and never send Basic credentials", func() {
		headers, err := suite.authHeader(&Config{Username: "u", Password: "p", UseNTLM: true}, false)
		suite.Error(err)
		suite.Require().Greater(len(headers), 1)
		suite.True(strings.HasPrefix(headers[1], "Negotiate "))
		for _, header := range headers {
			suite.NotContains(header, "Basic")
		}
	})

	suite.Run("should verify the server with CACert and use certificate authentication", func() {
		cert, key := suite.testKeyPair()
		headers, err := suite.authHeader(&Config{CACert: "server", ClientCert: cert, ClientKey: key}, true)
		suite.Error(err)
		suite.Require().NotEmpty(headers)
		suite.Contains(headers[0], "https/mutual")
		suite.Equal(uint16(tls.VersionTLS12), suite.tlsVersion)
		suite.Equal(1, suite.clientCerts)
	})

	suite.Run("should reject a server not signed by CACert", func() {
		cert, _ := suite.testKeyPair()
		headers, err := suite.authHeader(&Config{Username: "u", Password: "p", CACert: cert}, true)
		suite.ErrorContains(err, "certificate")
		suite.Empty(headers)
	})
}

func (suite *WinRMUnitTestSuite) TestNewConnectionInvalidPEM() {
	cert, key := suite.testKeyPair()
	tcs := []*Config{
		{Host: "h", Username: "u", Password: "p", UseTLS: true, CACert: "invalid"},
		{Host: "h", UseTLS: true, ClientCert: cert, ClientKey: "invalid"},
		{Host: "h", UseTLS: true, ClientCert: "invalid", ClientKey: key},
	}

	for _, config := range tcs {
		_, err := NewConnection(config)
		suite.Error(err)
	}
}

func (suite *WinRMUnitTestSuite) TestRunCallsCommandHook() {
	var got []connection.CommandInfo
	// Port 1 on localhost is closed, so Run fails with a transport error.
	conn, err := NewConnection(&Config{
		Host: "127.0.0.1", Port: 1, Username: "u", Password: "p", AllowUnencrypted: true,
		OnCommand: func(_ context.Context, info connection.CommandInfo) { got = append(got, info) },
	})
	suite.Require().NoError(err)

	_, err = conn.Run(context.Background(), "whoami")
	suite.Require().Error(err)
	suite.Require().Len(got, 1)
	suite.Equal(err, got[0].Err)
}

func (suite *WinRMUnitTestSuite) TestRunMaxConcurrentCommands() {
	c, err := NewConnection(&Config{Host: "localhost", Username: "u", Password: "p", UseTLS: true, MaxConcurrentCommands: 1})
	suite.Require().NoError(err)

	// Occupy the only slot, so Run must give up without contacting the server.
	suite.Require().NoError(c.limiter.Acquire(context.Background()))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err = c.Run(ctx, "whoami")
	suite.ErrorIs(err, context.DeadlineExceeded)
}

func (suite *WinRMUnitTestSuite) TestNewConnectionNegativeMaxConcurrentCommands() {
	_, err := NewConnection(&Config{Host: "localhost", Username: "u", Password: "p", MaxConcurrentCommands: -1})
	suite.ErrorContains(err, "MaxConcurrentCommands")
}

func (suite *WinRMUnitTestSuite) TestIPv6() {
	l, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		suite.T().Skipf("listen on [::1]: %v", err)
	}

	var requests int
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusUnauthorized)
	}))
	_ = server.Listener.Close()
	server.Listener = l
	server.Start()
	defer server.Close()

	suite.Run("should connect with and without brackets", func() {
		for _, host := range []string{"::1", "[::1]"} {
			for _, useNTLM := range []bool{false, true} {
				requests = 0
				conn, err := NewConnection(&Config{Host: host, Port: l.Addr().(*net.TCPAddr).Port, Username: "u", Password: "p", AllowUnencrypted: true, UseNTLM: useNTLM})
				suite.Require().NoError(err)

				_, err = conn.Run(context.Background(), "ipconfig")
				suite.ErrorContains(err, "401")
				suite.Positive(requests)
			}
		}
	})

	suite.Run("should build the URL of the own transports", func() {
		for _, host := range []string{"::1", "[::1]"} {
			suite.Equal("http://[::1]:5985/wsman", wsmanURL(&winrm.Endpoint{Host: host, Port: 5985}))
		}
	})
}

func (suite *WinRMUnitTestSuite) TestPoolDrain() {
	suite.Run("should not keep items after drain", func() {
		p := pool[int]{}
		suite.True(p.put(1))
		suite.Equal([]int{1}, p.drain())
		suite.False(p.put(2))
		suite.Empty(p.drain())
	})
}

func (suite *WinRMUnitTestSuite) TestNewConnectionInvalidTimeoutAndPort() {
	suite.Run("should reject a negative timeout and invalid ports", func() {
		for _, config := range []Config{{Timeout: -time.Second}, {Port: -1}, {Port: 65536}} {
			_, err := NewConnection(&config)
			suite.ErrorContains(err, "Config parameter")
			suite.Regexp("Timeout|Port", err.Error())
		}
	})
}
