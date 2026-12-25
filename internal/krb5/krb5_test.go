package krb5

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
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
	"github.com/jcmturner/gokrb5/v8/keytab"
	"github.com/jcmturner/gokrb5/v8/messages"
	"github.com/jcmturner/gokrb5/v8/spnego"
	"github.com/jcmturner/gokrb5/v8/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"
)

const (
	realm = "EXAMPLE.COM"
	spn   = "host/win.example.com"
)

var kdcs = &kerberos.Config{KDCs: []string{"127.0.0.1:1"}, Realm: realm}

func key(b byte) types.EncryptionKey {
	return types.EncryptionKey{KeyType: etypeID.AES256_CTS_HMAC_SHA1_96, KeyValue: bytes.Repeat([]byte{b}, 32)}
}

// writeCCache writes a version 4 credential cache of user@EXAMPLE.COM with a ticket per service.
// gokrb5 can only read them.
func writeCCache(t *testing.T, endTime time.Time, sessionKey types.EncryptionKey, services ...string) string {
	t.Helper()

	b := []byte{5, 4, 0, 0} // version 4 without header fields
	u16 := func(v int32) { b = binary.BigEndian.AppendUint16(b, uint16(v)) }
	u32 := func(v int64) { b = binary.BigEndian.AppendUint32(b, uint32(v)) }
	data := func(v []byte) { u32(int64(len(v))); b = append(b, v...) }
	principal := func(name string) {
		p, _ := types.ParseSPNString(name)
		u32(int64(p.NameType))
		u32(int64(len(p.NameString)))
		data([]byte(realm))
		for _, s := range p.NameString {
			data([]byte(s))
		}
	}

	principal("user")
	for _, service := range services {
		name, _ := types.ParseSPNString(service)
		ticket := messages.Ticket{TktVNO: 5, Realm: realm, SName: name, EncPart: types.EncryptedData{Cipher: []byte("x")}}
		ticketBytes, err := ticket.Marshal()
		require.NoError(t, err)

		principal("user")
		principal(service)
		u16(sessionKey.KeyType)
		data(sessionKey.KeyValue)
		for _, ts := range []time.Time{time.Now().Add(-time.Hour), time.Now().Add(-time.Hour), endTime, endTime} {
			u32(ts.Unix())
		}
		b = append(b, 0)    // is_skey
		u32(0)              // flags
		u32(0)              // addresses
		u32(0)              // authdata
		data(ticketBytes)   // ticket
		data([]byte("any")) // second ticket
	}

	path := filepath.Join(t.TempDir(), "ccache")
	require.NoError(t, os.WriteFile(path, b, 0o600))
	return path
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

func TestContext(t *testing.T) {
	sessionKey := key(1)
	path := writeCCache(t, time.Now().Add(time.Hour), sessionKey, "krbtgt/"+realm, spn)

	cl, err := NewClient(&kerberos.Config{KDCs: kdcs.KDCs, Realm: realm, CCachePath: "FILE:" + path}, "ignored", "")
	require.NoError(t, err)
	defer cl.Destroy()

	start := func(t *testing.T) (*Context, []byte) {
		t.Helper()
		c := NewContext(cl, spn)
		apReq, err := c.Init()
		require.NoError(t, err)
		return c, apReq
	}

	for name, subkey := range map[string]types.EncryptionKey{"acceptor subkey": key(2), "session key": {}} {
		t.Run("MIC with "+name, func(t *testing.T) {
			c, apReq := start(t)
			require.NoError(t, c.Accept(apRep(t, apReq, sessionKey, func(p *messages.EncAPRepPart) { p.Subkey = subkey })))

			b, err := c.MIC([]byte("payload"))
			require.NoError(t, err)

			var mic gssapi.MICToken
			require.NoError(t, mic.Unmarshal(b, false))
			mic.Payload = []byte("payload")

			want, flags := sessionKey, byte(0)
			if subkey.KeyType != 0 {
				want, flags = subkey, gssapi.MICTokenFlagAcceptorSubkey
			}
			assert.Equal(t, flags, mic.Flags)
			assert.Equal(t, uint64(c.authenticator.SeqNumber), mic.SndSeqNum) //nolint:gosec // never negative
			ok, err := mic.Verify(want, keyusage.GSSAPI_INITIATOR_SIGN)
			assert.NoError(t, err)
			assert.True(t, ok)
		})
	}

	t.Run("rejects an AP-REP which does not match", func(t *testing.T) {
		c, apReq := start(t)
		err := c.Accept(apRep(t, apReq, sessionKey, func(p *messages.EncAPRepPart) { p.Cusec++ }))
		assert.ErrorContains(t, err, "mutual authentication failed")
		_, err = c.MIC([]byte("payload"))
		assert.ErrorContains(t, err, "not established")
	})

	t.Run("rejects an AP-REP of another key", func(t *testing.T) {
		c, apReq := start(t)
		rep := apRep(t, apReq, sessionKey, nil)
		c.sessionKey = key(3)
		assert.ErrorContains(t, c.Accept(rep), "decrypt AP-REP")
	})

	t.Run("rejects other tokens", func(t *testing.T) {
		c, apReq := start(t)
		assert.Error(t, c.Accept(apReq))
		assert.Error(t, c.Accept([]byte("garbage")))
	})
}

func TestValidate(t *testing.T) {
	with := func(modify func(*kerberos.Config)) *kerberos.Config {
		c := *kdcs
		modify(&c)
		return &c
	}
	keytabPath := with(func(c *kerberos.Config) { c.KeytabPath = "kt" })

	assert.NoError(t, Validate(kdcs, "win.example.com", "secret"))
	assert.NoError(t, Validate(keytabPath, "win.example.com", ""))
	assert.NoError(t, Validate(with(func(c *kerberos.Config) { c.SPN = spn }), "10.0.0.1", "secret"))

	for want, tc := range map[string]struct {
		config   *kerberos.Config
		host     string
		password string
	}{
		"'Krb5ConfPath' must be set":  {&kerberos.Config{}, "h", "p"},
		"exactly one of 'Password'":   {kdcs, "h", ""},
		"'CCachePath' must be set":    {keytabPath, "h", "p"},
		"fully qualified domain name": {kdcs, "::1", "p"},
	} {
		assert.ErrorContains(t, Validate(tc.config, tc.host, tc.password), want)
	}
}

func TestNewClient(t *testing.T) {
	// The renewal goroutines of gokrb5 are only stopped by Destroy.
	t.Cleanup(func() { goleak.VerifyNone(t) })

	newClient := func(t *testing.T, config kerberos.Config) *client.Client {
		t.Helper()
		cl, err := NewClient(&config, "login", "secret")
		require.NoError(t, err)
		t.Cleanup(cl.Destroy)
		return cl
	}

	t.Run("KDCs", func(t *testing.T) {
		cl := newClient(t, kerberos.Config{KDCs: []string{"kdc1", "kdc2:2088", "::1"}, Realm: realm})
		assert.Equal(t, []string{"kdc1:88", "kdc2:2088", "[::1]:88"}, cl.Config.Realms[0].KDC)
		assert.Equal(t, 1, cl.Config.LibDefaults.UDPPreferenceLimit)
		assert.Equal(t, "login", cl.Credentials.UserName())
		assert.Equal(t, realm, cl.Credentials.Domain())
	})

	// A krb5.conf like distributions ship it.
	const krb5Conf = `includedir /etc/krb5.conf.d/

[logging]
    default = FILE:/var/log/krb5libs.log

[libdefaults]
    default_realm = DEFAULT.COM
    spake_preauth_groups = edwards25519
    default_ccache_name = KEYRING:persistent:%{uid}
    pkinit_anchors = FILE:/etc/pki/tls/certs/ca-bundle.crt
    fcc-mit-ticketflags = true

[realms]
 EXAMPLE.COM = {
     kdc = kdc.example.com
 }
`

	t.Run("Krb5Conf", func(t *testing.T) {
		cl := newClient(t, kerberos.Config{Krb5Conf: krb5Conf, Username: "principal"})
		assert.Equal(t, "principal", cl.Credentials.UserName())
		assert.Equal(t, "DEFAULT.COM", cl.Credentials.Domain())
		assert.Equal(t, []string{"kdc.example.com:88"}, cl.Config.Realms[0].KDC)
	})

	t.Run("Krb5ConfPath with Realm", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "krb5.conf")
		require.NoError(t, os.WriteFile(path, []byte(krb5Conf), 0o600))
		cl := newClient(t, kerberos.Config{Krb5ConfPath: path, Realm: realm})
		assert.Equal(t, realm, cl.Credentials.Domain())
	})

	t.Run("Keytab and KeytabPath", func(t *testing.T) {
		kt := keytab.New()
		require.NoError(t, kt.AddEntry("login", realm, "secret", time.Now(), 1, etypeID.AES256_CTS_HMAC_SHA1_96))
		b, err := kt.Marshal()
		require.NoError(t, err)
		path := filepath.Join(t.TempDir(), "keytab")
		require.NoError(t, os.WriteFile(path, b, 0o600))

		for _, config := range []kerberos.Config{{Keytab: b}, {KeytabPath: path}} {
			config.KDCs, config.Realm = kdcs.KDCs, realm
			assert.True(t, newClient(t, config).Credentials.HasKeytab())
		}
	})

	t.Run("errors", func(t *testing.T) {
		truncated := filepath.Join(t.TempDir(), "truncated")
		require.NoError(t, os.WriteFile(truncated, []byte{5, 4, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0x7f, 0xff, 0xff, 0xff}, 0o600))

		for want, config := range map[string]kerberos.Config{
			"no realm":                     {Krb5Conf: "[libdefaults]\n"},
			"load config":                  {Krb5ConfPath: "/does/not/exist"},
			"load keytab":                  {Keytab: []byte{5}},
			`type "KEYRING" is not`:        {CCachePath: "KEYRING:persistent:1000"},
			"load credential cache":        {CCachePath: truncated},
			"no ticket granting ticket":    {CCachePath: writeCCache(t, time.Now().Add(time.Hour), key(1), spn)},
			"in the credential cache expi": {CCachePath: writeCCache(t, time.Now().Add(-time.Minute), key(1), "krbtgt/"+realm)},
		} {
			if len(config.KDCs) == 0 && config.Krb5Conf == "" && config.Krb5ConfPath == "" {
				config.KDCs, config.Realm = kdcs.KDCs, realm
			}
			_, err := NewClient(&config, "login", "")
			assert.ErrorContains(t, err, want)
		}
	})
}
