package krb5

import (
	"errors"
	"fmt"

	"github.com/jcmturner/gokrb5/v8/client"
	"github.com/jcmturner/gokrb5/v8/crypto"
	"github.com/jcmturner/gokrb5/v8/gssapi"
	"github.com/jcmturner/gokrb5/v8/iana/flags"
	"github.com/jcmturner/gokrb5/v8/iana/keyusage"
	"github.com/jcmturner/gokrb5/v8/messages"
	"github.com/jcmturner/gokrb5/v8/spnego"
	"github.com/jcmturner/gokrb5/v8/types"
)

// Context is the initiator side of a GSS-API Kerberos V5 security context with mutual
// authentication. Call Init, then Accept with the answer of the server.
type Context struct {
	client *client.Client
	spn    string

	sessionKey    types.EncryptionKey
	authenticator types.Authenticator

	// Set by Accept.
	established bool
	key         types.EncryptionKey
	micFlags    byte
}

// NewContext returns a context for the service spn. The client is not destroyed by the context.
func NewContext(cl *client.Client, spn string) *Context {
	return &Context{client: cl, spn: spn}
}

// Init requests a ticket for the service and returns the AP-REQ token for the server.
func (c *Context) Init() ([]byte, error) {
	if err := c.client.AffirmLogin(); err != nil {
		return nil, fmt.Errorf("krb5: login: %w", err)
	}

	ticket, sessionKey, err := c.client.GetServiceTicket(c.spn)
	if err != nil {
		return nil, fmt.Errorf("krb5: service ticket for %q: %w", c.spn, err)
	}

	token, err := spnego.NewKRB5TokenAPREQ(c.client, ticket, sessionKey,
		[]int{gssapi.ContextFlagMutual, gssapi.ContextFlagInteg}, []int{flags.APOptionMutualRequired})
	if err != nil {
		return nil, fmt.Errorf("krb5: AP-REQ: %w", err)
	}
	// gokrb5 only keeps the encrypted authenticator, Accept needs its time and sequence number.
	if err := token.APReq.DecryptAuthenticator(sessionKey); err != nil {
		return nil, fmt.Errorf("krb5: AP-REQ: %w", err)
	}

	c.sessionKey = sessionKey
	c.authenticator = token.APReq.Authenticator

	return token.Marshal()
}

// Accept verifies the AP-REP token of the server, which proves its identity.
func (c *Context) Accept(b []byte) error {
	var token spnego.KRB5Token
	if err := token.Unmarshal(b); err != nil {
		return fmt.Errorf("krb5: server token: %w", err)
	}
	if token.IsKRBError() {
		return fmt.Errorf("krb5: server: %w", token.KRBError)
	}
	if !token.IsAPRep() {
		return errors.New("krb5: server token is not an AP-REP")
	}

	plain, err := crypto.DecryptEncPart(token.APRep.EncPart, c.sessionKey, keyusage.AP_REP_ENCPART)
	if err != nil {
		return fmt.Errorf("krb5: decrypt AP-REP: %w", err)
	}
	var part messages.EncAPRepPart
	if err := part.Unmarshal(plain); err != nil {
		return fmt.Errorf("krb5: AP-REP: %w", err)
	}
	if !part.CTime.Equal(c.authenticator.CTime) || part.Cusec != c.authenticator.Cusec {
		return errors.New("krb5: AP-REP does not match the AP-REQ, mutual authentication failed")
	}

	c.key, c.micFlags = c.sessionKey, 0
	if len(part.Subkey.KeyValue) > 0 {
		c.key, c.micFlags = part.Subkey, gssapi.MICTokenFlagAcceptorSubkey
	}
	c.established = true
	return nil
}

// MIC returns a RFC 4121 MIC token over payload. It does not advance the sequence number,
// SSH only needs one token per context.
func (c *Context) MIC(payload []byte) ([]byte, error) {
	if !c.established {
		return nil, errors.New("krb5: security context is not established")
	}

	token := gssapi.MICToken{
		Flags:     c.micFlags,
		SndSeqNum: uint64(c.authenticator.SeqNumber), //nolint:gosec // never negative
		Payload:   payload,
	}
	if err := token.SetChecksum(c.key, keyusage.GSSAPI_INITIATOR_SIGN); err != nil {
		return nil, fmt.Errorf("krb5: MIC: %w", err)
	}
	return token.Marshal()
}
