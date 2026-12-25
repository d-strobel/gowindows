package winrm

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/d-strobel/gowindows/v2/internal/krb5"
	"github.com/jcmturner/gokrb5/v8/spnego"
	"github.com/masterzen/winrm"
	"github.com/masterzen/winrm/soap"
)

// kerberosTransport is a WinRM transport with Kerberos (SPNEGO) authentication over HTTPS.
// It replaces winrm.ClientKerberos, which supports neither keytabs nor an in-memory krb5.conf.
type kerberosTransport struct {
	// authorize sets the Authorization header, each request needs a new one.
	authorize func(*http.Request) error
	// destroy releases the Kerberos client.
	destroy func()

	url    string
	client *http.Client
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
		destroy: func() {
			mu.Lock()
			defer mu.Unlock()
			client.Destroy()
		},
	}, nil
}

// Transport configures the transport for the endpoint. Implements winrm.Transporter.
func (t *kerberosTransport) Transport(endpoint *winrm.Endpoint) error {
	tlsConfig, err := newTLSConfig(endpoint)
	if err != nil {
		return err
	}

	t.url = wsmanURL(endpoint)
	t.client = newHTTPClient(endpoint, tlsConfig)

	return nil
}

// Post sends a SOAP message. Implements winrm.Transporter.
func (t *kerberosTransport) Post(_ *winrm.Client, message *soap.SoapMessage) (string, error) {
	req, err := newSOAPRequest(t.url, message)
	if err != nil {
		return "", err
	}
	if err := t.authorize(req); err != nil {
		return "", fmt.Errorf("winrm: kerberos: %w", err)
	}

	return doSOAP(t.client, req)
}
