package winrm

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/d-strobel/gowindows/v2/internal/krb5"
	"github.com/jcmturner/gofork/encoding/asn1"
	"github.com/jcmturner/gokrb5/v8/gssapi"
	"github.com/jcmturner/gokrb5/v8/spnego"
	"github.com/masterzen/winrm"
	"github.com/masterzen/winrm/soap"
)

// errUnauthorized is returned if the server doesn't know the security context of a request.
var errUnauthorized = errors.New("http error 401: unauthorized")

// securityContext is the part of krb5.Context used for message encryption.
type securityContext interface {
	Accept(token []byte) error
	Wrap(message []byte) ([]byte, error)
	Unwrap(token []byte) ([]byte, error)
}

// kerberosTransport is a WinRM transport with Kerberos (SPNEGO) authentication.
// Over HTTPS every request is authenticated on its own. Over HTTP a security context
// authenticates the TCP connection once and encrypts the messages.
// It replaces winrm.ClientKerberos, which supports neither keytabs nor an in-memory krb5.conf.
type kerberosTransport struct {
	// authorize sets the Authorization header, each request needs a new one. Used with HTTPS.
	authorize func(*http.Request) error
	// newContext returns a new security context and its AP-REQ token. Used with HTTP.
	newContext func() (securityContext, []byte, error)
	// destroy releases the Kerberos client.
	destroy func()

	endpoint *winrm.Endpoint
	url      string
	client   *http.Client           // HTTPS
	sessions pool[*kerberosSession] // HTTP
}

// kerberosSession is a TCP connection with its security context.
type kerberosSession struct {
	client  *http.Client
	context securityContext // nil if not authenticated
}

// newKerberosTransport creates the transport from a validated configuration.
// No request is sent to the KDC.
func newKerberosTransport(config *Config) (*kerberosTransport, error) {
	client, err := krb5.NewClient(config.Kerberos, config.Username, config.Password)
	if err != nil {
		return nil, fmt.Errorf("winrm: kerberos: %w", err)
	}

	spn := config.Kerberos.SPN
	if spn == "" {
		spn = "HTTP/" + config.Host
	}

	// The login of the gokrb5 client is not safe for concurrent use.
	var mu sync.Mutex

	return &kerberosTransport{
		authorize: func(req *http.Request) error {
			mu.Lock()
			defer mu.Unlock()
			return spnego.SetSPNEGOHeader(client, req, spn)
		},
		newContext: func() (securityContext, []byte, error) {
			mu.Lock()
			defer mu.Unlock()
			context := krb5.NewContext(client, spn)
			token, err := context.Init()
			return context, token, err
		},
		destroy: func() {
			mu.Lock()
			defer mu.Unlock()
			client.Destroy()
		},
	}, nil
}

// close closes the idle connections and releases the Kerberos client.
func (t *kerberosTransport) close() {
	for _, session := range t.sessions.drain() {
		session.client.CloseIdleConnections()
	}
	if t.client != nil {
		t.client.CloseIdleConnections()
	}
	t.destroy()
}

// Transport configures the transport for the endpoint. Implements winrm.Transporter.
func (t *kerberosTransport) Transport(endpoint *winrm.Endpoint) error {
	t.endpoint = endpoint
	t.url = wsmanURL(endpoint)

	if !endpoint.HTTPS {
		return nil
	}

	tlsConfig, err := newTLSConfig(endpoint)
	if err != nil {
		return err
	}
	t.client = newHTTPClient(endpoint, tlsConfig)

	return nil
}

// Post sends a SOAP message. Implements winrm.Transporter.
func (t *kerberosTransport) Post(_ *winrm.Client, message *soap.SoapMessage) (string, error) {
	if !t.endpoint.HTTPS {
		return t.postEncrypted(message.String())
	}

	req, err := newSOAPRequest(t.url, message)
	if err != nil {
		return "", err
	}
	if err := t.authorize(req); err != nil {
		return "", fmt.Errorf("winrm: kerberos: %w", err)
	}

	return doSOAP(t.client, req)
}

// postEncrypted sends an encrypted SOAP message over an authenticated connection.
func (t *kerberosTransport) postEncrypted(message string) (string, error) {
	session, err := t.sessions.get(t.newSession)
	if err != nil {
		return "", err
	}
	defer func() {
		// The connection was closed while the request was running.
		if !t.sessions.put(session) {
			session.client.CloseIdleConnections()
		}
	}()

	response, err := t.exchange(session, message)
	// The server doesn't know the context anymore, e.g. because the connection was closed.
	// It has not executed the request, so it is safe to send it again.
	if errors.Is(err, errUnauthorized) {
		response, err = t.exchange(session, message)
	}
	return response, err
}

// newSession returns a session which uses at most one TCP connection.
func (t *kerberosTransport) newSession() (*kerberosSession, error) {
	client := newHTTPClient(t.endpoint, nil)
	client.Transport.(*http.Transport).MaxConnsPerHost = 1
	return &kerberosSession{client: client}, nil
}

// exchange sends the message, authenticating the session first if necessary.
// The context is dropped if it can't be used anymore.
func (t *kerberosTransport) exchange(session *kerberosSession, message string) (response string, err error) {
	// status is set if an encrypted response was received, the context is intact then.
	var status int
	defer func() {
		if err != nil && status == 0 {
			session.context = nil
			session.client.CloseIdleConnections()
		}
	}()

	if session.context == nil {
		if err := t.authenticate(session); err != nil {
			return "", err
		}
	}

	body, err := encryptMessage(session.context.Wrap, []byte(message))
	if err != nil {
		return "", fmt.Errorf("winrm: kerberos: %w", err)
	}
	resp, data, err := t.do(session, body, encryptedContentType, "")
	if err != nil {
		return "", err
	}

	// Never accept a plain text response, anyone could have sent it.
	if !isEncrypted(resp.Header.Get("Content-Type")) {
		if resp.StatusCode == http.StatusUnauthorized {
			return "", errUnauthorized
		}
		return "", fmt.Errorf("http response error: %d - response is not encrypted", resp.StatusCode)
	}

	plain, err := decryptMessage(session.context.Unwrap, data)
	if err != nil {
		return "", fmt.Errorf("winrm: kerberos: http status %d: %w", resp.StatusCode, err)
	}
	status = resp.StatusCode

	if status != http.StatusOK {
		return "", fmt.Errorf("http error %d: %s", status, plain)
	}
	return string(plain), nil
}

// authenticate establishes a security context on the connection of the session.
func (t *kerberosTransport) authenticate(session *kerberosSession) error {
	context, token, err := t.newContext()
	if err != nil {
		return fmt.Errorf("winrm: kerberos: %w", err)
	}

	init := spnego.SPNEGOToken{Init: true, NegTokenInit: spnego.NegTokenInit{
		MechTypes:      []asn1.ObjectIdentifier{gssapi.OIDKRB5.OID()},
		MechTokenBytes: token,
	}}
	b, err := init.Marshal()
	if err != nil {
		return fmt.Errorf("winrm: kerberos: %w", err)
	}

	resp, body, err := t.do(session, nil, soapContentType+";charset=UTF-8", "Negotiate "+base64.StdEncoding.EncodeToString(b))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("http error %d: %s", resp.StatusCode, body)
	}

	// The answer of the server proves its identity.
	challenge, ok := strings.CutPrefix(resp.Header.Get("WWW-Authenticate"), "Negotiate ")
	if !ok {
		return errors.New("winrm: kerberos: server did not answer with a Negotiate token")
	}
	b, err = base64.StdEncoding.DecodeString(challenge)
	if err != nil {
		return fmt.Errorf("winrm: kerberos: server token: %w", err)
	}
	var answer spnego.SPNEGOToken
	if err := answer.Unmarshal(b); err != nil {
		return fmt.Errorf("winrm: kerberos: server token: %w", err)
	}
	if !answer.Resp {
		return errors.New("winrm: kerberos: server token is not a SPNEGO response")
	}
	if err := context.Accept(answer.NegTokenResp.ResponseToken); err != nil {
		return fmt.Errorf("winrm: kerberos: %w", err)
	}

	session.context = context
	return nil
}

// do sends a request over the connection of the session and reads the response.
func (t *kerberosTransport) do(session *kerberosSession, body []byte, contentType, authorization string) (*http.Response, []byte, error) {
	req, err := http.NewRequest(http.MethodPost, t.url, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", contentType)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}

	resp, err := session.client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("unknown error %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := readBody(resp.Body)
	if errors.Is(err, errResponseTooLarge) {
		return nil, nil, err
	}
	if err != nil {
		return nil, nil, fmt.Errorf("http response error: %d - %w", resp.StatusCode, err)
	}
	return resp, data, nil
}
