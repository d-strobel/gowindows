package winrm

import (
	"github.com/masterzen/winrm"
	"github.com/masterzen/winrm/soap"
)

// ntlmTransport gives every concurrent request its own NTLM transport.
// NTLM authenticates the TCP connection with several requests. If concurrent requests share one
// http.Transport, the steps of a handshake end up on different connections and fail with 401.
type ntlmTransport struct {
	endpoint *winrm.Endpoint
	pool     pool[*winrm.ClientNTLM]
}

// Transport satisfies the winrm.Transporter interface.
func (t *ntlmTransport) Transport(endpoint *winrm.Endpoint) error {
	t.endpoint = endpoint

	// Create the first transport right away to report configuration errors early.
	c, err := t.pool.get(t.newClient)
	if err != nil {
		return err
	}
	t.pool.put(c)

	return nil
}

// Post satisfies the winrm.Transporter interface.
func (t *ntlmTransport) Post(client *winrm.Client, request *soap.SoapMessage) (string, error) {
	c, err := t.pool.get(t.newClient)
	if err != nil {
		return "", err
	}
	defer t.pool.put(c)

	return c.Post(client, request)
}

// newClient returns a NTLM transport for the endpoint.
func (t *ntlmTransport) newClient() (*winrm.ClientNTLM, error) {
	c := &winrm.ClientNTLM{}
	if err := c.Transport(t.endpoint); err != nil {
		return nil, err
	}
	return c, nil
}
