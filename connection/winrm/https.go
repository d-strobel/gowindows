package winrm

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/masterzen/winrm"
	"github.com/masterzen/winrm/soap"
)

// HTTP helpers shared by the own transports.

const soapContentType = "application/soap+xml"

// maxResponseSize limits the body of a response. WinRM splits the output of a command, the client
// requests envelopes of 150 KiB, so this is far above any legitimate response.
const maxResponseSize = 4 << 20

// errResponseTooLarge must not be wrapped with the HTTP status, it is not transient.
var errResponseTooLarge = errors.New("winrm: response exceeds 4 MiB")

// readBody reads a response body of at most maxResponseSize bytes.
func readBody(body io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, maxResponseSize+1))
	if len(data) > maxResponseSize {
		return nil, errResponseTooLarge
	}
	return data, err
}

// idleConnTimeout is the one of http.DefaultTransport.
const idleConnTimeout = 90 * time.Second

// newTLSConfig returns the server verification settings of the endpoint.
func newTLSConfig(endpoint *winrm.Endpoint) (*tls.Config, error) {
	tlsConfig := &tls.Config{
		InsecureSkipVerify: endpoint.Insecure, //nolint:gosec // opt-in by the user
	}

	if len(endpoint.CACert) > 0 {
		tlsConfig.RootCAs = x509.NewCertPool()
		if !tlsConfig.RootCAs.AppendCertsFromPEM(endpoint.CACert) {
			return nil, errors.New("winrm: unable to read CA certificate")
		}
	}

	return tlsConfig, nil
}

func newHTTPClient(endpoint *winrm.Endpoint, tlsConfig *tls.Config) *http.Client {
	return &http.Client{Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSClientConfig:       tlsConfig,
		ResponseHeaderTimeout: endpoint.Timeout,
		IdleConnTimeout:       idleConnTimeout,
	}}
}

func wsmanURL(endpoint *winrm.Endpoint) string {
	scheme := "http"
	if endpoint.HTTPS {
		scheme = "https"
	}
	// JoinHostPort adds the brackets of IPv6 addresses itself.
	return scheme + "://" + net.JoinHostPort(strings.Trim(endpoint.Host, "[]"), strconv.Itoa(endpoint.Port)) + "/wsman"
}

func newSOAPRequest(url string, message *soap.SoapMessage) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(message.String()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", soapContentType+";charset=UTF-8")
	return req, nil
}

// doSOAP sends the request and returns the SOAP response.
// The error messages match the ones of the library, winerror.IsTransient relies on them.
func doSOAP(client *http.Client, req *http.Request) (string, error) {
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("unknown error %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if !strings.Contains(resp.Header.Get("Content-Type"), soapContentType) {
		return "", fmt.Errorf("http response error: %d - invalid content type", resp.StatusCode)
	}

	body, err := readBody(resp.Body)
	if errors.Is(err, errResponseTooLarge) {
		return "", err
	}
	if err != nil {
		return "", fmt.Errorf("http response error: %d - %w", resp.StatusCode, err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("http error %d: %s", resp.StatusCode, body)
	}

	return string(body), nil
}
