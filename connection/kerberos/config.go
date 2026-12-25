// Package kerberos holds the Kerberos configuration shared by the connection packages.
// It is not a connection type on its own, set the Kerberos field of a connection Config.
package kerberos

import (
	"errors"
	"fmt"
)

// Config configures Kerberos authentication.
//
// Exactly one of KDCs, Krb5Conf and Krb5ConfPath describes the Kerberos environment.
// The credential is the Password of the connection Config, a keytab or a credential cache,
// exactly one of them must be set.
type Config struct {
	// KDCs are the key distribution centers as "host" or "host:port", the port defaults to 88.
	// They are contacted over TCP and require Realm. Only one realm is supported,
	// use a krb5.conf for trusts.
	KDCs []string
	// Krb5Conf is the content of a krb5.conf.
	Krb5Conf string
	// Krb5ConfPath is the path to a krb5.conf. Files referenced by include or includedir are not read.
	Krb5ConfPath string

	// Realm is required with KDCs, otherwise it overrides default_realm of the krb5.conf.
	Realm string
	// Username is the principal without the realm. Defaults to the Username of the connection.
	// It must not be set with CCachePath, the principal is taken from the cache.
	Username string
	// SPN is the service principal name of the server.
	// Defaults to "host/<Host>" for SSH and "HTTP/<Host>" for WinRM, Host must then be a fully qualified domain name.
	SPN string

	// Keytab is the content of a keytab file.
	Keytab []byte
	// KeytabPath is the path to a keytab file.
	KeytabPath string
	// CCachePath is the path to a credential cache file, e.g. created by kinit, with or without
	// the "FILE:" prefix. Other cache types like KEYRING or KCM are not supported.
	// An expired ticket is not renewed.
	CCachePath string
}

// Validate checks the configuration for missing and conflicting fields.
// The connection packages call it and additionally check the credential against their Password.
func (c *Config) Validate() error {
	if count(len(c.KDCs) > 0, c.Krb5Conf != "", c.Krb5ConfPath != "") != 1 {
		return errors.New("exactly one of 'KDCs', 'Krb5Conf', 'Krb5ConfPath' must be set")
	}
	if len(c.KDCs) > 0 && c.Realm == "" {
		return errors.New("'KDCs' requires 'Realm'")
	}
	for i, kdc := range c.KDCs {
		if kdc == "" {
			return fmt.Errorf("'KDCs[%d]' must not be empty", i)
		}
	}
	if count(len(c.Keytab) > 0, c.KeytabPath != "", c.CCachePath != "") > 1 {
		return errors.New("only one of 'Keytab', 'KeytabPath', 'CCachePath' must be set")
	}
	if c.CCachePath != "" && c.Username != "" {
		return errors.New("'Username' must not be set with 'CCachePath'")
	}
	return nil
}

func count(set ...bool) int {
	n := 0
	for _, s := range set {
		if s {
			n++
		}
	}
	return n
}
