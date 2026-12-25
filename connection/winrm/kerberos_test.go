package winrm

import (
	"context"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"github.com/d-strobel/gowindows/v2/winerror"
	"github.com/jcmturner/gokrb5/v8/gssapi"
	"github.com/jcmturner/gokrb5/v8/spnego"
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
	body := "response"
	endpoint := suite.tlsServer(func(w http.ResponseWriter, r *http.Request) {
		requests++
		suite.Equal("Negotiate token", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", soapContentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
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

	suite.Run("should reject a too large response", func() {
		for _, status = range []int{http.StatusOK, http.StatusServiceUnavailable} {
			body = strings.Repeat("x", maxResponseSize+1)
			response, err := transport.Post(nil, soap.NewMessage())
			suite.ErrorIs(err, errResponseTooLarge)
			suite.False(winerror.IsTransient(err))
			suite.Empty(response)
		}
		body = "response"
	})

	suite.Run("should not send a request if the authorization fails", func() {
		authorizeErr = errors.New("no ticket")
		requests = 0
		_, err := transport.Post(nil, soap.NewMessage())
		suite.ErrorIs(err, authorizeErr)
		suite.Zero(requests)
	})
}

// fakeContext is a securityContext without cryptography.
type fakeContext struct{ serverToken string }

func (c *fakeContext) Accept(token []byte) error {
	if string(token) != c.serverToken {
		return errors.New("mutual authentication failed")
	}
	return nil
}
func (c *fakeContext) Wrap(message []byte) ([]byte, error) { return fakeWrap(message) }
func (c *fakeContext) Unwrap(token []byte) ([]byte, error) { return fakeUnwrap(token) }

// negotiateServer is a WinRM server over HTTP which authenticates TCP connections.
type negotiateServer struct {
	suite *WinRMUnitTestSuite

	mu            sync.Mutex
	authenticated map[string]bool // by remote address
	handshakes    int
	requests      int

	// Behavior.
	status      int
	plain       bool // answer without encryption
	forget      bool // forget the context before the next request
	alwaysLost  bool // never remember a context
	tooLarge    bool // answer with a too large body
	serverToken string
}

func (s *negotiateServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	body, err := io.ReadAll(r.Body)
	s.suite.NoError(err)

	if header := r.Header.Get("Authorization"); header != "" {
		s.handshakes++
		s.suite.Empty(body)

		b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(header, "Negotiate "))
		s.suite.NoError(err)
		var init spnego.SPNEGOToken
		s.suite.NoError(init.Unmarshal(b))
		s.suite.Equal("ap-req", string(init.NegTokenInit.MechTokenBytes))

		answer := spnego.NegTokenResp{SupportedMech: gssapi.OIDKRB5.OID(), ResponseToken: []byte(s.serverToken)}
		b, err = answer.Marshal()
		s.suite.NoError(err)
		s.authenticated[r.RemoteAddr] = !s.alwaysLost
		w.Header().Set("WWW-Authenticate", "Negotiate "+base64.StdEncoding.EncodeToString(b))
		return
	}

	if s.forget {
		s.forget = false
		clear(s.authenticated)
	}
	if !s.authenticated[r.RemoteAddr] {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	s.requests++
	s.suite.Equal(encryptedContentType, r.Header.Get("Content-Type"))
	message, err := decryptMessage(fakeUnwrap, body)
	s.suite.NoError(err)

	if s.tooLarge {
		w.Header().Set("Content-Type", encryptedContentType)
		w.WriteHeader(s.status)
		_, _ = w.Write(make([]byte, maxResponseSize+1))
		return
	}
	if s.plain {
		w.Header().Set("Content-Type", soapContentType)
		w.WriteHeader(s.status)
		_, _ = w.Write([]byte("response"))
		return
	}
	response, err := encryptMessage(fakeWrap, append([]byte("response to "), message...))
	s.suite.NoError(err)
	w.Header().Set("Content-Type", encryptedContentType)
	w.WriteHeader(s.status)
	_, _ = w.Write(response)
}

// negotiate starts a negotiateServer and returns a transport for it.
func (suite *WinRMUnitTestSuite) negotiate() (*negotiateServer, *kerberosTransport) {
	handler := &negotiateServer{suite: suite, authenticated: map[string]bool{}, status: http.StatusOK, serverToken: "ap-rep"}
	server := httptest.NewServer(handler)
	suite.T().Cleanup(server.Close)

	host, portString, err := net.SplitHostPort(server.Listener.Addr().String())
	suite.Require().NoError(err)
	port, err := strconv.Atoi(portString)
	suite.Require().NoError(err)

	transport := &kerberosTransport{
		newContext: func() (securityContext, []byte, error) {
			return &fakeContext{serverToken: "ap-rep"}, []byte("ap-req"), nil
		},
		destroy: func() {},
	}
	suite.Require().NoError(transport.Transport(winrm.NewEndpoint(host, port, false, false, nil, nil, nil, 0)))
	suite.T().Cleanup(transport.close)

	return handler, transport
}

func (suite *WinRMUnitTestSuite) TestKerberosEncryption() {
	message := soap.NewMessage()
	want := "response to " + message.String()

	suite.Run("should authenticate once and encrypt the messages", func() {
		server, transport := suite.negotiate()
		for range 3 {
			response, err := transport.Post(nil, message)
			suite.NoError(err)
			suite.Equal(want, response)
		}
		suite.Equal(1, server.handshakes)
		suite.Equal(3, server.requests)
	})

	suite.Run("should authenticate every concurrent connection", func() {
		server, transport := suite.negotiate()
		var wg sync.WaitGroup
		for range 10 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 5 {
					response, err := transport.Post(nil, message)
					suite.NoError(err)
					suite.Equal(want, response)
				}
			}()
		}
		wg.Wait()
		suite.Equal(50, server.requests)
		suite.LessOrEqual(server.handshakes, 10)
	})

	suite.Run("should authenticate again if the server lost the context", func() {
		server, transport := suite.negotiate()
		_, err := transport.Post(nil, message)
		suite.Require().NoError(err)

		server.forget = true
		response, err := transport.Post(nil, message)
		suite.NoError(err)
		suite.Equal(want, response)
		suite.Equal(2, server.handshakes)
		suite.Equal(2, server.requests)
	})

	suite.Run("should retry only once", func() {
		server, transport := suite.negotiate()
		server.alwaysLost = true
		_, err := transport.Post(nil, message)
		suite.ErrorIs(err, errUnauthorized)
		suite.Equal(2, server.handshakes)
	})

	suite.Run("should return encrypted errors and keep the context", func() {
		server, transport := suite.negotiate()
		server.status = http.StatusInternalServerError
		_, err := transport.Post(nil, message)
		suite.EqualError(err, "http error 500: "+want)
		server.status = http.StatusOK
		_, err = transport.Post(nil, message)
		suite.NoError(err)
		suite.Equal(1, server.handshakes)
	})

	suite.Run("should reject unencrypted responses", func() {
		server, transport := suite.negotiate()
		server.plain = true
		response, err := transport.Post(nil, message)
		suite.ErrorContains(err, "response is not encrypted")
		suite.Empty(response)

		// The context is dropped.
		server.plain = false
		_, err = transport.Post(nil, message)
		suite.NoError(err)
		suite.Equal(2, server.handshakes)
	})

	suite.Run("should reject a too large response", func() {
		server, transport := suite.negotiate()
		server.tooLarge, server.status = true, http.StatusServiceUnavailable
		_, err := transport.Post(nil, message)
		suite.ErrorIs(err, errResponseTooLarge)
		suite.False(winerror.IsTransient(err))
		suite.Equal(1, server.requests)
	})

	suite.Run("should not send the message to an unverified server", func() {
		server, transport := suite.negotiate()
		server.serverToken = "forged"
		_, err := transport.Post(nil, message)
		suite.ErrorContains(err, "mutual authentication failed")
		suite.Zero(server.requests)
	})
}

func (suite *WinRMUnitTestSuite) TestKerberosTransportInvalidCACert() {
	transport := &kerberosTransport{}
	err := transport.Transport(&winrm.Endpoint{HTTPS: true, CACert: []byte("invalid")})
	suite.ErrorContains(err, "unable to read CA certificate")
}

// The password must only be sent to the KDC, never to the server.
func (suite *WinRMUnitTestSuite) TestKerberosUnreachableKDC() {
	var requests int
	handler := func(http.ResponseWriter, *http.Request) { requests++ }
	httpServer := httptest.NewServer(http.HandlerFunc(handler))
	suite.T().Cleanup(httpServer.Close)

	// A closed port as KDC.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	suite.Require().NoError(err)
	kdc := listener.Addr().String()
	suite.Require().NoError(listener.Close())

	for name, endpoint := range map[string]*winrm.Endpoint{
		"http":  winrm.NewEndpoint("127.0.0.1", httpServer.Listener.Addr().(*net.TCPAddr).Port, false, false, nil, nil, nil, 0),
		"https": suite.tlsServer(handler),
	} {
		suite.Run(name, func() {
			conn, err := NewConnection(&Config{
				Host:     endpoint.Host,
				Port:     endpoint.Port,
				Username: "u",
				Password: "secret",
				UseTLS:   endpoint.HTTPS,
				Insecure: true,
				Kerberos: &kerberos.Config{KDCs: []string{kdc}, Realm: "EXAMPLE.COM", SPN: "HTTP/win.example.com"},
			})
			suite.Require().NoError(err)

			_, err = conn.Run(context.Background(), "whoami")
			suite.ErrorContains(err, "winrm: kerberos:")
			suite.NotContains(err.Error(), "secret")
			suite.Zero(requests)
			suite.NoError(conn.Close())
		})
	}
}
