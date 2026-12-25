package kerberos

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		for name, config := range map[string]Config{
			"KDCs":                      {KDCs: []string{"kdc"}, Realm: "EXAMPLE.COM"},
			"Krb5Conf":                  {Krb5Conf: "[libdefaults]"},
			"Krb5ConfPath":              {Krb5ConfPath: "/etc/krb5.conf"},
			"Username and Keytab":       {Krb5Conf: "x", Username: "u", Keytab: []byte("kt")},
			"KeytabPath":                {Krb5Conf: "x", KeytabPath: "kt"},
			"CCachePath":                {Krb5Conf: "x", CCachePath: "cc"},
			"Realm override and an SPN": {Krb5Conf: "x", Realm: "EXAMPLE.COM", SPN: "host/win"},
		} {
			assert.NoError(t, config.Validate(), name)
		}
	})

	t.Run("invalid", func(t *testing.T) {
		for name, tc := range map[string]struct {
			config Config
			want   string
		}{
			"no environment":             {Config{}, "exactly one of 'KDCs'"},
			"KDCs and Krb5Conf":          {Config{KDCs: []string{"kdc"}, Realm: "R", Krb5Conf: "x"}, "exactly one of 'KDCs'"},
			"Krb5Conf and Krb5ConfPath":  {Config{Krb5Conf: "x", Krb5ConfPath: "y"}, "exactly one of 'KDCs'"},
			"KDCs without Realm":         {Config{KDCs: []string{"kdc"}}, "'KDCs' requires 'Realm'"},
			"empty KDC":                  {Config{KDCs: []string{"kdc", ""}, Realm: "R"}, "'KDCs[1]' must not be empty"},
			"Keytab and KeytabPath":      {Config{Krb5Conf: "x", Keytab: []byte("kt"), KeytabPath: "kt"}, "only one of 'Keytab'"},
			"Keytab and CCachePath":      {Config{Krb5Conf: "x", Keytab: []byte("kt"), CCachePath: "cc"}, "only one of 'Keytab'"},
			"KeytabPath and CCachePath":  {Config{Krb5Conf: "x", KeytabPath: "kt", CCachePath: "cc"}, "only one of 'Keytab'"},
			"Username with a CCachePath": {Config{Krb5Conf: "x", Username: "u", CCachePath: "cc"}, "'Username' must not be set"},
		} {
			assert.ErrorContains(t, tc.config.Validate(), tc.want, name)
		}
	})
}
