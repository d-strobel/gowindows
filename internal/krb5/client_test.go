package krb5

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"github.com/jcmturner/gokrb5/v8/client"
	"github.com/jcmturner/gokrb5/v8/iana/etypeID"
	"github.com/jcmturner/gokrb5/v8/keytab"
	"github.com/jcmturner/gokrb5/v8/messages"
	"github.com/jcmturner/gokrb5/v8/types"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.uber.org/goleak"
)

const (
	realm = "EXAMPLE.COM"
	spn   = "host/win.example.com"
)

var kdcs = &kerberos.Config{KDCs: []string{"127.0.0.1:1"}, Realm: realm}

// writeCCache writes a version 4 credential cache of user@EXAMPLE.COM with a ticket per service.
// gokrb5 can only read them.
func writeCCache(t testing.TB, endTime time.Time, sessionKey types.EncryptionKey, services ...string) string {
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

// Unit test suite for the Kerberos client
type ClientUnitTestSuite struct {
	suite.Suite
}

func TestClientUnitTestSuite(t *testing.T) {
	// The renewal goroutines of gokrb5 are only stopped by Destroy.
	t.Cleanup(func() { goleak.VerifyNone(t) })
	suite.Run(t, &ClientUnitTestSuite{})
}

func (suite *ClientUnitTestSuite) TestValidate() {
	with := func(modify func(*kerberos.Config)) *kerberos.Config {
		c := *kdcs
		modify(&c)
		return &c
	}
	keytabPath := with(func(c *kerberos.Config) { c.KeytabPath = "kt" })

	suite.NoError(Validate(kdcs, "win.example.com", "secret"))
	suite.NoError(Validate(keytabPath, "win.example.com", ""))
	suite.NoError(Validate(with(func(c *kerberos.Config) { c.SPN = spn }), "10.0.0.1", "secret"))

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
		suite.ErrorContains(Validate(tc.config, tc.host, tc.password), want)
	}
}

func (suite *ClientUnitTestSuite) TestNewClient() {
	newClient := func(config kerberos.Config) *client.Client {
		t := suite.T()
		t.Helper()
		cl, err := NewClient(&config, "login", "secret")
		suite.Require().NoError(err)
		t.Cleanup(cl.Destroy)
		return cl
	}

	suite.Run("KDCs", func() {
		cl := newClient(kerberos.Config{KDCs: []string{"kdc1", "kdc2:2088", "::1"}, Realm: realm})
		suite.Equal([]string{"kdc1:88", "kdc2:2088", "[::1]:88"}, cl.Config.Realms[0].KDC)
		suite.Equal(1, cl.Config.LibDefaults.UDPPreferenceLimit)
		suite.Equal("login", cl.Credentials.UserName())
		suite.Equal(realm, cl.Credentials.Domain())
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

	suite.Run("Krb5Conf", func() {
		cl := newClient(kerberos.Config{Krb5Conf: krb5Conf, Username: "principal"})
		suite.Equal("principal", cl.Credentials.UserName())
		suite.Equal("DEFAULT.COM", cl.Credentials.Domain())
		suite.Equal([]string{"kdc.example.com:88"}, cl.Config.Realms[0].KDC)
	})

	suite.Run("Krb5ConfPath with Realm", func() {
		path := filepath.Join(suite.T().TempDir(), "krb5.conf")
		suite.Require().NoError(os.WriteFile(path, []byte(krb5Conf), 0o600))
		cl := newClient(kerberos.Config{Krb5ConfPath: path, Realm: realm})
		suite.Equal(realm, cl.Credentials.Domain())
	})

	suite.Run("Keytab and KeytabPath", func() {
		kt := keytab.New()
		suite.Require().NoError(kt.AddEntry("login", realm, "secret", time.Now(), 1, etypeID.AES256_CTS_HMAC_SHA1_96))
		b, err := kt.Marshal()
		suite.Require().NoError(err)
		path := filepath.Join(suite.T().TempDir(), "keytab")
		suite.Require().NoError(os.WriteFile(path, b, 0o600))

		for _, config := range []kerberos.Config{{Keytab: b}, {KeytabPath: path}} {
			config.KDCs, config.Realm = kdcs.KDCs, realm
			suite.True(newClient(config).Credentials.HasKeytab())
		}
	})

	suite.Run("errors", func() {
		truncated := filepath.Join(suite.T().TempDir(), "truncated")
		suite.Require().NoError(os.WriteFile(truncated, []byte{5, 4, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0x7f, 0xff, 0xff, 0xff}, 0o600))

		for want, config := range map[string]kerberos.Config{
			"no realm":                     {Krb5Conf: "[libdefaults]\n"},
			"load config":                  {Krb5ConfPath: "/does/not/exist"},
			"load keytab":                  {Keytab: []byte{5}},
			"load keytab: open":            {KeytabPath: "/does/not/exist"},
			`type "KEYRING" is not`:        {CCachePath: "KEYRING:persistent:1000"},
			"load credential cache":        {CCachePath: truncated},
			"no ticket granting ticket":    {CCachePath: writeCCache(suite.T(), time.Now().Add(time.Hour), key(1), spn)},
			"in the credential cache expi": {CCachePath: writeCCache(suite.T(), time.Now().Add(-time.Minute), key(1), "krbtgt/"+realm)},
		} {
			if len(config.KDCs) == 0 && config.Krb5Conf == "" && config.Krb5ConfPath == "" {
				config.KDCs, config.Realm = kdcs.KDCs, realm
			}
			_, err := NewClient(&config, "login", "")
			suite.ErrorContains(err, want)
		}
	})
}
