package ssh

import (
	"github.com/d-strobel/gowindows/v2/internal/krb5"
	"golang.org/x/crypto/ssh"
)

var _ ssh.GSSAPIClient = (*gssapiClient)(nil)

// gssapiClient adapts a Kerberos security context to the gssapi-with-mic authentication.
type gssapiClient struct {
	context *krb5.Context
}

// InitSecContext ignores target, the context already has the SPN. x/crypto never requests
// delegation.
func (g *gssapiClient) InitSecContext(_ string, token []byte, _ bool) ([]byte, bool, error) {
	if token == nil {
		out, err := g.context.Init()
		return out, true, err
	}
	return nil, false, g.context.Accept(token)
}

// GetMIC fails if the server skipped mutual authentication.
func (g *gssapiClient) GetMIC(micField []byte) ([]byte, error) {
	return g.context.MIC(micField)
}

// DeleteSecContext has nothing to release, the Kerberos client is destroyed by NewConnection.
func (g *gssapiClient) DeleteSecContext() error {
	return nil
}
