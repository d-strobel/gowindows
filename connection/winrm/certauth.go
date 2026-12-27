package winrm

import (
	"crypto/tls"
	"net/http"

	"github.com/masterzen/winrm"
	"github.com/masterzen/winrm/soap"
)

// certTransport is a WinRM transport with client certificate authentication.
//
// It replaces winrm.ClientAuthRequest, which fails with TLS 1.3 (Windows Server 2022 and later):
// WinRM requests the client certificate after the handshake, which Go only supports up to TLS 1.2.
type certTransport struct {
	url    string
	client *http.Client
}

// Transport configures the transport for the endpoint. Implements winrm.Transporter.
func (t *certTransport) Transport(endpoint *winrm.Endpoint) error {
	cert, err := tls.X509KeyPair(endpoint.Cert, endpoint.Key)
	if err != nil {
		return err
	}

	tlsConfig, err := newTLSConfig(endpoint)
	if err != nil {
		return err
	}
	tlsConfig.Certificates = []tls.Certificate{cert}
	tlsConfig.MaxVersion = tls.VersionTLS12
	tlsConfig.Renegotiation = tls.RenegotiateOnceAsClient

	t.url = wsmanURL(endpoint)
	t.client = newHTTPClient(endpoint, tlsConfig)

	return nil
}

// close closes the idle connections.
func (t *certTransport) close() {
	if t.client != nil {
		t.client.CloseIdleConnections()
	}
}

// Post sends a SOAP message. Implements winrm.Transporter.
func (t *certTransport) Post(_ *winrm.Client, message *soap.SoapMessage) (string, error) {
	req, err := newSOAPRequest(t.url, message)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "http://schemas.dmtf.org/wbem/wsman/1/wsman/secprofile/https/mutual")

	return doSOAP(t.client, req)
}
