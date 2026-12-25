package winrm

import (
	"context"
	"encoding/pem"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"github.com/d-strobel/gowindows/v2/winerror"
	"github.com/masterzen/winrm"
	"github.com/masterzen/winrm/soap"
)

// tlsServer starts a HTTPS server and returns its endpoint with its CA certificate.
func (suite *WinRMUnitTestSuite) tlsServer(handler http.HandlerFunc) *winrm.Endpoint {
	server := httptest.NewTLSServer(handler)
	suite.T().Cleanup(server.Close)

	host, portString, err := net.SplitHostPort(server.Listener.Addr().String())
	suite.Require().NoError(err)
	port, err := strconv.Atoi(portString)
	suite.Require().NoError(err)
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})

	return winrm.NewEndpoint(host, port, true, false, ca, nil, nil, 0)
}

func (suite *WinRMUnitTestSuite) TestKerberosTransport() {
	var requests int
	status := http.StatusOK
	endpoint := suite.tlsServer(func(w http.ResponseWriter, r *http.Request) {
		requests++
		suite.Equal("Negotiate token", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", soapContentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte("response"))
	})

	var authorizeErr error
	transport := &kerberosTransport{authorize: func(req *http.Request) error {
		req.Header.Set("Authorization", "Negotiate token")
		return authorizeErr
	}}
	suite.Require().NoError(transport.Transport(endpoint))

	suite.Run("should verify the server with CACert and return the response", func() {
		response, err := transport.Post(nil, soap.NewMessage())
		suite.NoError(err)
		suite.Equal("response", response)
	})

	suite.Run("should return a transient http error", func() {
		status = http.StatusServiceUnavailable
		_, err := transport.Post(nil, soap.NewMessage())
		suite.EqualError(err, "http error 503: response")
		suite.True(winerror.IsTransient(err))
	})

	suite.Run("should not send a request if the authorization fails", func() {
		authorizeErr = errors.New("no ticket")
		requests = 0
		_, err := transport.Post(nil, soap.NewMessage())
		suite.ErrorIs(err, authorizeErr)
		suite.Zero(requests)
	})
}

func (suite *WinRMUnitTestSuite) TestKerberosTransportInvalidCACert() {
	transport := &kerberosTransport{}
	err := transport.Transport(&winrm.Endpoint{CACert: []byte("invalid")})
	suite.ErrorContains(err, "unable to read CA certificate")
}

// The password must only be sent to the KDC, never to the server.
func (suite *WinRMUnitTestSuite) TestKerberosUnreachableKDC() {
	var requests int
	endpoint := suite.tlsServer(func(http.ResponseWriter, *http.Request) { requests++ })

	// A closed port as KDC.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	suite.Require().NoError(err)
	kdc := listener.Addr().String()
	suite.Require().NoError(listener.Close())

	conn, err := NewConnection(&Config{
		Host:     endpoint.Host,
		Port:     endpoint.Port,
		Username: "u",
		Password: "secret",
		UseTLS:   true,
		Insecure: true,
		Kerberos: &kerberos.Config{KDCs: []string{kdc}, Realm: "EXAMPLE.COM", SPN: "HTTP/win.example.com"},
	})
	suite.Require().NoError(err)

	_, err = conn.Run(context.Background(), "whoami")
	suite.ErrorContains(err, "winrm: kerberos:")
	suite.NotContains(err.Error(), "secret")
	suite.Zero(requests)
	suite.NoError(conn.Close())
}
