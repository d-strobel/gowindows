package winrm

import (
	"sync"

	"github.com/masterzen/winrm"
	"github.com/masterzen/winrm/soap"
)

// ntlmTransport gives every concurrent request its own NTLM transport.
// NTLM authenticates the TCP connection with several requests. If concurrent requests share one
// http.Transport, the steps of a handshake end up on different connections and fail with 401.
type ntlmTransport struct {
	endpoint *winrm.Endpoint

	mu   sync.Mutex
	idle []*winrm.ClientNTLM // grows up to the peak number of concurrent requests
}

// Transport satisfies the winrm.Transporter interface.
func (t *ntlmTransport) Transport(endpoint *winrm.Endpoint) error {
	t.endpoint = endpoint

	// Create the first transport right away to report configuration errors early.
	c, err := t.get()
	if err != nil {
		return err
	}
	t.put(c)

	return nil
}

// Post satisfies the winrm.Transporter interface.
func (t *ntlmTransport) Post(client *winrm.Client, request *soap.SoapMessage) (string, error) {
	c, err := t.get()
	if err != nil {
		return "", err
	}
	defer t.put(c)

	return c.Post(client, request)
}

// get returns an idle transport or creates a new one.
func (t *ntlmTransport) get() (*winrm.ClientNTLM, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if n := len(t.idle); n > 0 {
		c := t.idle[n-1]
		t.idle = t.idle[:n-1]
		return c, nil
	}

	c := &winrm.ClientNTLM{}
	if err := c.Transport(t.endpoint); err != nil {
		return nil, err
	}

	return c, nil
}

// put makes a transport available for the next request.
func (t *ntlmTransport) put(c *winrm.ClientNTLM) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.idle = append(t.idle, c)
}
