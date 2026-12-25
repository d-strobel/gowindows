package krb5

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"time"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"github.com/jcmturner/gofork/encoding/asn1"
	"github.com/jcmturner/gokrb5/v8/asn1tools"
	"github.com/jcmturner/gokrb5/v8/client"
	"github.com/jcmturner/gokrb5/v8/crypto"
	"github.com/jcmturner/gokrb5/v8/gssapi"
	"github.com/jcmturner/gokrb5/v8/iana/asnAppTag"
	"github.com/jcmturner/gokrb5/v8/iana/etypeID"
	"github.com/jcmturner/gokrb5/v8/iana/keyusage"
	"github.com/jcmturner/gokrb5/v8/iana/msgtype"
	"github.com/jcmturner/gokrb5/v8/messages"
	"github.com/jcmturner/gokrb5/v8/spnego"
	"github.com/jcmturner/gokrb5/v8/types"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func key(b byte) types.EncryptionKey {
	return types.EncryptionKey{KeyType: etypeID.AES256_CTS_HMAC_SHA1_96, KeyValue: bytes.Repeat([]byte{b}, 32)}
}

// apRep answers an AP-REQ token like the server does.
func apRep(t testing.TB, apReq []byte, sessionKey types.EncryptionKey, modify func(*messages.EncAPRepPart)) []byte {
	t.Helper()

	var token spnego.KRB5Token
	require.NoError(t, token.Unmarshal(apReq))
	require.NoError(t, token.APReq.DecryptAuthenticator(sessionKey))
	auth := token.APReq.Authenticator

	part := messages.EncAPRepPart{CTime: auth.CTime, Cusec: auth.Cusec, SequenceNumber: 42}
	if modify != nil {
		modify(&part)
	}
	plain, err := asn1.Marshal(part)
	require.NoError(t, err)
	encPart, err := crypto.GetEncryptedData(asn1tools.AddASNAppTag(plain, asnAppTag.EncAPRepPart), sessionKey, keyusage.AP_REP_ENCPART, 0)
	require.NoError(t, err)
	return apRepToken(t, encPart)
}

// apRepToken builds the GSS-API token of an AP-REP.
func apRepToken(t testing.TB, encPart types.EncryptedData) []byte {
	t.Helper()

	rep, err := asn1.Marshal(messages.APRep{PVNO: 5, MsgType: msgtype.KRB_AP_REP, EncPart: encPart})
	require.NoError(t, err)

	b, err := asn1.Marshal(gssapi.OIDKRB5.OID())
	require.NoError(t, err)
	tokenID, _ := hex.DecodeString(spnego.TOK_ID_KRB_AP_REP)
	b = append(append(b, tokenID...), asn1tools.AddASNAppTag(rep, asnAppTag.APREP)...)
	return asn1tools.AddASNAppTag(b, 0)
}

// acceptorWrap builds the wrap token of the server like Windows does.
func acceptorWrap(t testing.TB, k types.EncryptionKey, flags byte, seq uint64, payload []byte) []byte {
	t.Helper()

	header := []byte{0x05, 0x04, flags, 0xff, 0, 0, 0, 0}
	header = binary.BigEndian.AppendUint64(header, seq)
	etype, err := crypto.GetEtype(k.KeyType)
	require.NoError(t, err)
	_, encrypted, err := etype.EncryptMessage(k.KeyValue, append(bytes.Clone(payload), header...), keyusage.GSSAPI_ACCEPTOR_SEAL)
	require.NoError(t, err)

	header[7] = 28 // RRC
	return append(header, append(bytes.Clone(encrypted[len(encrypted)-28:]), encrypted[:len(encrypted)-28]...)...)
}

// Unit test suite for the security context
type ContextUnitTestSuite struct {
	suite.Suite
	sessionKey types.EncryptionKey
	client     *client.Client
}

func TestContextUnitTestSuite(t *testing.T) {
	suite.Run(t, &ContextUnitTestSuite{})
}

func (suite *ContextUnitTestSuite) SetupSuite() {
	suite.sessionKey = key(1)
	path := writeCCache(suite.T(), time.Now().Add(time.Hour), suite.sessionKey, "krbtgt/"+realm, spn)

	cl, err := NewClient(&kerberos.Config{KDCs: kdcs.KDCs, Realm: realm, CCachePath: "FILE:" + path}, "ignored", "")
	suite.Require().NoError(err)
	suite.client = cl
}

func (suite *ContextUnitTestSuite) TearDownSuite() {
	suite.client.Destroy()
}

// start returns an initialized context and its AP-REQ token.
func (suite *ContextUnitTestSuite) start() (*Context, []byte) {
	c := NewContext(suite.client, spn)
	apReq, err := c.Init()
	suite.Require().NoError(err)
	return c, apReq
}

func (suite *ContextUnitTestSuite) TestContext() {
	for name, subkey := range map[string]types.EncryptionKey{"acceptor subkey": key(2), "session key": {}} {
		suite.Run("MIC with "+name, func() {
			c, apReq := suite.start()
			suite.Require().NoError(c.Accept(apRep(suite.T(), apReq, suite.sessionKey, func(p *messages.EncAPRepPart) { p.Subkey = subkey })))

			b, err := c.MIC([]byte("payload"))
			suite.Require().NoError(err)

			var mic gssapi.MICToken
			suite.Require().NoError(mic.Unmarshal(b, false))
			mic.Payload = []byte("payload")

			want, flags := suite.sessionKey, byte(0)
			if subkey.KeyType != 0 {
				want, flags = subkey, gssapi.MICTokenFlagAcceptorSubkey
			}
			suite.Equal(flags, mic.Flags)
			suite.Equal(uint64(c.authenticator.SeqNumber), mic.SndSeqNum) //nolint:gosec // never negative
			ok, err := mic.Verify(want, keyusage.GSSAPI_INITIATOR_SIGN)
			suite.NoError(err)
			suite.True(ok)
		})
	}

	suite.Run("rejects an AP-REP which does not match", func() {
		c, apReq := suite.start()
		err := c.Accept(apRep(suite.T(), apReq, suite.sessionKey, func(p *messages.EncAPRepPart) { p.Cusec++ }))
		suite.ErrorContains(err, "mutual authentication failed")
		_, err = c.MIC([]byte("payload"))
		suite.ErrorContains(err, "not established")
	})

	suite.Run("rejects an AP-REP of another key", func() {
		c, apReq := suite.start()
		rep := apRep(suite.T(), apReq, suite.sessionKey, nil)
		c.sessionKey = key(3)
		suite.ErrorContains(c.Accept(rep), "decrypt AP-REP")
	})

	suite.Run("rejects a short cipher text without panic", func() {
		for _, etype := range []int32{
			etypeID.AES128_CTS_HMAC_SHA1_96, etypeID.AES256_CTS_HMAC_SHA1_96,
			etypeID.AES128_CTS_HMAC_SHA256_128, etypeID.AES256_CTS_HMAC_SHA384_192,
			etypeID.DES3_CBC_SHA1_KD, etypeID.RC4_HMAC,
		} {
			e, err := crypto.GetEtype(etype)
			suite.Require().NoError(err)
			c := Context{sessionKey: types.EncryptionKey{KeyType: etype, KeyValue: make([]byte, e.GetKeyByteSize())}}
			for length := range 64 {
				suite.Error(c.Accept(apRepToken(suite.T(), types.EncryptedData{EType: etype, Cipher: make([]byte, length)})), "etype %d, length %d", etype, length)
			}
		}
	})

	suite.Run("rejects other tokens", func() {
		c, apReq := suite.start()
		suite.Error(c.Accept(apReq))
		suite.Error(c.Accept([]byte("garbage")))
	})

	suite.Run("fails without a service ticket", func() {
		_, err := NewContext(suite.client, "host/other.example.com").Init()
		suite.ErrorContains(err, `service ticket for "host/other.example.com"`)
	})
}

func (suite *ContextUnitTestSuite) TestWrap() {
	const acceptorFlags = 0x07 // sent by acceptor, sealed, acceptor subkey
	subkey := key(2)
	payload := []byte("<s:Envelope>payload</s:Envelope>")

	established := func(subkey types.EncryptionKey) *Context {
		c, apReq := suite.start()
		suite.Require().NoError(c.Accept(apRep(suite.T(), apReq, suite.sessionKey,
			func(p *messages.EncAPRepPart) { p.Subkey = subkey })))
		return c
	}

	suite.Run("wraps with the layout of Windows", func() {
		c := established(subkey)
		seq := uint64(c.authenticator.SeqNumber) //nolint:gosec // never negative
		etype, err := crypto.GetEtype(subkey.KeyType)
		suite.Require().NoError(err)

		for i := range uint64(2) {
			token, err := c.Wrap(payload)
			suite.Require().NoError(err)
			suite.Require().Len(token, len(payload)+60)
			suite.Equal([]byte{0x05, 0x04, 0x06, 0xff, 0, 0, 0, 28}, token[:8])
			suite.Equal(seq+i, binary.BigEndian.Uint64(token[8:16]))

			plain, err := etype.DecryptMessage(subkey.KeyValue, append(bytes.Clone(token[44:]), token[16:44]...), keyusage.GSSAPI_INITIATOR_SEAL)
			suite.Require().NoError(err)
			suite.Equal(payload, plain[:len(payload)])
		}
	})

	suite.Run("unwraps the tokens of the server in order", func() {
		c := established(subkey)
		for seq := range uint64(2) {
			plain, err := c.Unwrap(acceptorWrap(suite.T(), subkey, acceptorFlags, 42+seq, payload))
			suite.Require().NoError(err)
			suite.Equal(payload, plain)
		}
	})

	suite.Run("rejects invalid tokens", func() {
		valid := acceptorWrap(suite.T(), subkey, acceptorFlags, 42, payload)
		modified := func(i int) []byte {
			b := bytes.Clone(valid)
			b[i] ^= 1
			return b
		}

		tokens := map[string][]byte{
			"empty":                 nil,
			"header only":           valid[:16],
			"truncated":             valid[:len(valid)-1],
			"modified flags":        modified(2),
			"modified EC":           modified(5),
			"modified RRC":          modified(7),
			"modified HMAC":         modified(35),
			"modified payload":      modified(len(valid) - 1),
			"wrong sequence number": acceptorWrap(suite.T(), subkey, acceptorFlags, 43, payload),
			"not from acceptor":     acceptorWrap(suite.T(), subkey, 0x06, 42, payload),
			"not sealed":            acceptorWrap(suite.T(), subkey, 0x05, 42, payload),
			"wrong key":             acceptorWrap(suite.T(), key(3), acceptorFlags, 42, payload),
		}
		c := established(subkey)
		for name, token := range tokens {
			_, err := c.Unwrap(token)
			suite.Error(err, name)
		}
		// Rejected tokens don't advance the sequence number.
		_, err := c.Unwrap(valid)
		suite.NoError(err)
		_, err = c.Unwrap(valid)
		suite.Error(err, "replay")
	})

	suite.Run("rejects other encryption types", func() {
		c := established(types.EncryptionKey{KeyType: etypeID.RC4_HMAC, KeyValue: make([]byte, 16)})
		_, err := c.Wrap(payload)
		suite.ErrorContains(err, "only AES-SHA1")
		_, err = c.Unwrap(make([]byte, 100))
		suite.ErrorContains(err, "only AES-SHA1")
	})

	suite.Run("fails without an established context", func() {
		c, _ := suite.start()
		_, err := c.Wrap(payload)
		suite.ErrorContains(err, "not established")
		_, err = c.Unwrap(payload)
		suite.ErrorContains(err, "not established")
	})
}

// The server token is read before the server is authenticated.
func FuzzAccept(f *testing.F) {
	sessionKey := key(1)
	path := writeCCache(f, time.Now().Add(time.Hour), sessionKey, "krbtgt/"+realm, spn)
	cl, err := NewClient(&kerberos.Config{KDCs: kdcs.KDCs, Realm: realm, CCachePath: "FILE:" + path}, "ignored", "")
	require.NoError(f, err)
	f.Cleanup(cl.Destroy)

	context := NewContext(cl, spn)
	apReq, err := context.Init()
	require.NoError(f, err)
	f.Add(apRep(f, apReq, sessionKey, nil))
	f.Add(apReq)

	f.Fuzz(func(_ *testing.T, token []byte) {
		c := *context
		_ = c.Accept(token)
	})
}

func FuzzUnwrap(f *testing.F) {
	k := key(2)
	context := Context{established: true, key: k}
	f.Add(acceptorWrap(f, k, 0x03, 0, []byte("<s:Envelope/>")))

	f.Fuzz(func(_ *testing.T, token []byte) {
		c := context
		_, _ = c.Unwrap(token)
	})
}
