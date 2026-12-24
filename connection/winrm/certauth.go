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

	"github.com/masterzen/winrm"
	"github.com/masterzen/winrm/soap"
)

const soapContentType = "application/soap+xml"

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

	tlsConfig := &tls.Config{
		Certificates:       []tls.Certificate{cert},
		InsecureSkipVerify: endpoint.Insecure, //nolint:gosec // opt-in by the user
		MaxVersion:         tls.VersionTLS12,
		Renegotiation:      tls.RenegotiateOnceAsClient,
	}

	if len(endpoint.CACert) > 0 {
		tlsConfig.RootCAs = x509.NewCertPool()
		if !tlsConfig.RootCAs.AppendCertsFromPEM(endpoint.CACert) {
			return errors.New("winrm: unable to read CA certificate")
		}
	}

	t.url = "https://" + net.JoinHostPort(endpoint.Host, strconv.Itoa(endpoint.Port)) + "/wsman"
	t.client = &http.Client{Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSClientConfig:       tlsConfig,
		ResponseHeaderTimeout: endpoint.Timeout,
	}}

	return nil
}

// Post sends a SOAP message. Implements winrm.Transporter.
// The error messages match the ones of the library, winerror.IsTransient relies on them.
func (t *certTransport) Post(_ *winrm.Client, message *soap.SoapMessage) (string, error) {
	req, err := http.NewRequest(http.MethodPost, t.url, strings.NewReader(message.String()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", soapContentType+";charset=UTF-8")
	req.Header.Set("Authorization", "http://schemas.dmtf.org/wbem/wsman/1/wsman/secprofile/https/mutual")

	resp, err := t.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("unknown error %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if !strings.Contains(resp.Header.Get("Content-Type"), soapContentType) {
		return "", fmt.Errorf("http response error: %d - invalid content type", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("http response error: %d - %w", resp.StatusCode, err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("http error %d: %s", resp.StatusCode, body)
	}

	return string(body), nil
}
