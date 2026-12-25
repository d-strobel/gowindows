package krb5

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/jcmturner/gokrb5/v8/client"
	"github.com/jcmturner/gokrb5/v8/crypto"
	"github.com/jcmturner/gokrb5/v8/crypto/etype"
	"github.com/jcmturner/gokrb5/v8/gssapi"
	"github.com/jcmturner/gokrb5/v8/iana/etypeID"
	"github.com/jcmturner/gokrb5/v8/iana/flags"
	"github.com/jcmturner/gokrb5/v8/iana/keyusage"
	"github.com/jcmturner/gokrb5/v8/messages"
	"github.com/jcmturner/gokrb5/v8/spnego"
	"github.com/jcmturner/gokrb5/v8/types"
)

// wrapRRC is the right rotation count of the sealed wrap tokens of Windows: the encrypted copy of
// the header (16 bytes) plus the HMAC (12 bytes).
const wrapRRC = gssapi.HdrLen + 12

// Context is the initiator side of a GSS-API Kerberos V5 security context with mutual
// authentication. Call Init, then Accept with the answer of the server.
// It is not safe for concurrent use.
type Context struct {
	client *client.Client
	spn    string

	sessionKey    types.EncryptionKey
	authenticator types.Authenticator

	// Set by Accept.
	established bool
	key         types.EncryptionKey
	micFlags    byte
	sendSeq     uint64
	recvSeq     uint64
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
		[]int{gssapi.ContextFlagMutual, gssapi.ContextFlagInteg, gssapi.ContextFlagConf,
			gssapi.ContextFlagReplay, gssapi.ContextFlagSequence}, []int{flags.APOptionMutualRequired})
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

	// gokrb5 panics on a too short cipher text.
	sessionEtype, err := crypto.GetEtype(c.sessionKey.KeyType)
	if err != nil {
		return fmt.Errorf("krb5: decrypt AP-REP: %w", err)
	}
	if len(token.APRep.EncPart.Cipher) < sessionEtype.GetConfounderByteSize()+sessionEtype.GetHMACBitLength()/8 {
		return errors.New("krb5: decrypt AP-REP: cipher text is too short")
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
	c.sendSeq = uint64(c.authenticator.SeqNumber)   //nolint:gosec // never negative
	c.recvSeq = uint64(uint32(part.SequenceNumber)) //nolint:gosec // 32 bit value, may be encoded signed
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

// Wrap encrypts payload into a sealed RFC 4121 wrap token with the layout of Windows
// (EC=0, RRC=28). The token is len(payload)+60 bytes long and ends with the encrypted payload.
func (c *Context) Wrap(payload []byte) ([]byte, error) {
	etype, err := c.sealEtype()
	if err != nil {
		return nil, err
	}

	flags := gssapi.MICTokenFlagSealed | c.micFlags // same flag bits as MIC tokens
	header := wrapHeader(byte(flags), 0, c.sendSeq)

	// The header is encrypted along with the payload to protect it.
	plain := append(append(make([]byte, 0, len(payload)+len(header)), payload...), header...)
	_, encrypted, err := etype.EncryptMessage(c.key.KeyValue, plain, keyusage.GSSAPI_INITIATOR_SEAL)
	if err != nil {
		return nil, fmt.Errorf("krb5: wrap: %w", err)
	}

	// Rotate right by RRC.
	n := len(encrypted) - wrapRRC
	token := append(wrapHeader(byte(flags), wrapRRC, c.sendSeq), encrypted[n:]...)
	c.sendSeq++
	return append(token, encrypted[:n]...), nil
}

// Unwrap decrypts and verifies the next wrap token of the server.
func (c *Context) Unwrap(token []byte) ([]byte, error) {
	etype, err := c.sealEtype()
	if err != nil {
		return nil, err
	}
	// Header, confounder, encrypted header and HMAC.
	if len(token) < gssapi.HdrLen+etype.GetConfounderByteSize()+wrapRRC {
		return nil, errors.New("krb5: wrap token is too short")
	}

	flags := byte(gssapi.MICTokenFlagSentByAcceptor | gssapi.MICTokenFlagSealed | c.micFlags)
	if !bytes.Equal(token[:gssapi.HdrLen], wrapHeader(flags, wrapRRC, c.recvSeq)) {
		return nil, fmt.Errorf("krb5: unexpected wrap token header %x, sequence number %d expected",
			token[:gssapi.HdrLen], c.recvSeq)
	}

	// Rotate left by RRC.
	rotated := token[gssapi.HdrLen:]
	encrypted := append(append(make([]byte, 0, len(rotated)), rotated[wrapRRC:]...), rotated[:wrapRRC]...)
	plain, err := etype.DecryptMessage(c.key.KeyValue, encrypted, keyusage.GSSAPI_ACCEPTOR_SEAL)
	if err != nil {
		return nil, fmt.Errorf("krb5: unwrap: %w", err)
	}

	n := len(plain) - gssapi.HdrLen
	if !bytes.Equal(plain[n:], wrapHeader(flags, 0, c.recvSeq)) {
		return nil, errors.New("krb5: wrap token header was modified")
	}
	c.recvSeq++
	return plain[:n], nil
}

// sealEtype returns the encryption type of the context key for wrap tokens.
func (c *Context) sealEtype() (etype.EType, error) {
	if !c.established {
		return nil, errors.New("krb5: security context is not established")
	}
	switch c.key.KeyType {
	case etypeID.AES128_CTS_HMAC_SHA1_96, etypeID.AES256_CTS_HMAC_SHA1_96:
		return crypto.GetEtype(c.key.KeyType)
	default:
		return nil, fmt.Errorf("krb5: encryption type %d is not supported for message encryption, only AES-SHA1", c.key.KeyType)
	}
}

// wrapHeader returns the header of a wrap token with EC=0.
func wrapHeader(flags byte, rrc uint16, seq uint64) []byte {
	header := []byte{0x05, 0x04, flags, gssapi.FillerByte, 0, 0}
	header = binary.BigEndian.AppendUint16(header, rrc)
	return binary.BigEndian.AppendUint64(header, seq)
}
