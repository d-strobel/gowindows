package krb5

import (
	"bytes"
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
func apRep(t *testing.T, apReq []byte, sessionKey types.EncryptionKey, modify func(*messages.EncAPRepPart)) []byte {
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
	rep, err := asn1.Marshal(messages.APRep{PVNO: 5, MsgType: msgtype.KRB_AP_REP, EncPart: encPart})
	require.NoError(t, err)

	b, err := asn1.Marshal(gssapi.OIDKRB5.OID())
	require.NoError(t, err)
	tokenID, _ := hex.DecodeString(spnego.TOK_ID_KRB_AP_REP)
	b = append(append(b, tokenID...), asn1tools.AddASNAppTag(rep, asnAppTag.APREP)...)
	return asn1tools.AddASNAppTag(b, 0)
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
