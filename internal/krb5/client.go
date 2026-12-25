// Package krb5 implements the Kerberos parts shared by the SSH and WinRM connections.
package krb5

import (
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"github.com/jcmturner/gokrb5/v8/client"
	"github.com/jcmturner/gokrb5/v8/config"
	"github.com/jcmturner/gokrb5/v8/credentials"
	"github.com/jcmturner/gokrb5/v8/iana/nametype"
	"github.com/jcmturner/gokrb5/v8/keytab"
	"github.com/jcmturner/gokrb5/v8/types"
)

// cacheType matches the type prefix of a credential cache name, but no Windows drive letter.
var cacheType = regexp.MustCompile(`^[A-Z_-]{2,}:`)

// Validate checks the Kerberos configuration together with the host and password of a connection.
func Validate(cfg *kerberos.Config, host, password string) error {
	if err := cfg.Validate(); err != nil {
		return err
	}

	other := len(cfg.Keytab) > 0 || cfg.KeytabPath != "" || cfg.CCachePath != ""
	if (password != "") == other {
		return errors.New("exactly one of 'Password', 'Keytab', 'KeytabPath', 'CCachePath' must be set")
	}

	if cfg.SPN == "" && net.ParseIP(host) != nil {
		return errors.New("'Host' must be a fully qualified domain name or 'SPN' must be set")
	}
	return nil
}

// NewClient creates a Kerberos client from a validated configuration.
// The username is used if cfg.Username is empty. The caller must call Destroy on the client.
// No request is sent to the KDC.
func NewClient(cfg *kerberos.Config, username, password string) (*client.Client, error) {
	krb5Conf, err := loadConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	if cfg.CCachePath != "" {
		return newCCacheClient(cfg.CCachePath, krb5Conf)
	}

	if cfg.Username != "" {
		username = cfg.Username
	}
	realm := krb5Conf.LibDefaults.DefaultRealm
	if realm == "" {
		return nil, errors.New("no realm: set 'Realm' or default_realm in the krb5.conf")
	}

	// Active Directory does not support FAST negotiation of gokrb5.
	settings := client.DisablePAFXFAST(true)

	if len(cfg.Keytab) == 0 && cfg.KeytabPath == "" {
		return client.NewWithPassword(username, realm, password, krb5Conf, settings), nil
	}

	kt, err := loadKeytab(cfg)
	if err != nil {
		return nil, fmt.Errorf("load keytab: %w", err)
	}
	return client.NewWithKeytab(username, realm, kt, krb5Conf, settings), nil
}

func loadConfig(cfg *kerberos.Config) (*config.Config, error) {
	if len(cfg.KDCs) > 0 {
		c := config.New()
		c.LibDefaults.DefaultRealm = cfg.Realm
		c.LibDefaults.UDPPreferenceLimit = 1 // TCP only

		realm := config.Realm{Realm: cfg.Realm}
		for _, kdc := range cfg.KDCs {
			if _, _, err := net.SplitHostPort(kdc); err != nil {
				kdc = net.JoinHostPort(strings.Trim(kdc, "[]"), "88")
			}
			realm.KDC = append(realm.KDC, kdc)
		}
		c.Realms = []config.Realm{realm}
		return c, nil
	}

	content := cfg.Krb5Conf
	if cfg.Krb5ConfPath != "" {
		b, err := os.ReadFile(cfg.Krb5ConfPath)
		if err != nil {
			return nil, err
		}
		content = string(b)
	}

	c, err := config.NewFromString(content)
	// Unsupported directives (Kerberos 4) are skipped by gokrb5, the config is usable.
	if err != nil && !errors.As(err, &config.UnsupportedDirective{}) {
		return nil, err
	}
	if cfg.Realm != "" {
		c.LibDefaults.DefaultRealm = cfg.Realm
	}
	return c, nil
}

func loadKeytab(cfg *kerberos.Config) (kt *keytab.Keytab, err error) {
	b := cfg.Keytab
	if cfg.KeytabPath != "" {
		if b, err = os.ReadFile(cfg.KeytabPath); err != nil {
			return nil, err
		}
	}

	defer recoverParse(&err)
	kt = keytab.New()
	return kt, kt.Unmarshal(b)
}

func newCCacheClient(path string, krb5Conf *config.Config) (*client.Client, error) {
	if p, ok := strings.CutPrefix(path, "FILE:"); ok {
		path = p
	} else if t := cacheType.FindString(path); t != "" {
		return nil, fmt.Errorf("credential cache type %q is not supported, only FILE", strings.TrimSuffix(t, ":"))
	}

	cc, err := loadCCache(path)
	if err != nil {
		return nil, fmt.Errorf("load credential cache: %w", err)
	}

	realm := cc.GetClientRealm()
	tgt, ok := cc.GetEntry(types.PrincipalName{NameType: nametype.KRB_NT_SRV_INST, NameString: []string{"krbtgt", realm}})
	if !ok {
		return nil, fmt.Errorf("no ticket granting ticket for realm %q in the credential cache", realm)
	}
	if time.Now().After(tgt.EndTime) {
		return nil, fmt.Errorf("ticket granting ticket in the credential cache expired at %s", tgt.EndTime.UTC().Format(time.RFC3339))
	}

	return client.NewFromCCache(cc, krb5Conf, client.DisablePAFXFAST(true))
}

func loadCCache(path string) (cc *credentials.CCache, err error) {
	defer recoverParse(&err)
	return credentials.LoadCCache(path)
}

// recoverParse turns a panic into an error, the gokrb5 file parsers don't check bounds.
func recoverParse(err *error) {
	if r := recover(); r != nil {
		*err = errors.New("invalid or truncated file")
	}
}
