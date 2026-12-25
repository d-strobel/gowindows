package ssh

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"time"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"golang.org/x/crypto/ssh"
)

func (suite *SSHUnitTestSuite) TestValidate() {
	suite.Run("should be a valide SSH config", func() {
		tcs := []struct {
			description string
			config      *Config
		}{
			{
				"Host + Username + Password",
				&Config{
					Host:     "test",
					Username: "test",
					Password: "test",
				},
			},
			{
				"Host + Username + PrivateKey",
				&Config{
					Host:       "test",
					Username:   "test",
					PrivateKey: "test",
				},
			},
			{
				"Host + Username + PrivateKeyPath",
				&Config{
					Host:           "test",
					Username:       "test",
					PrivateKeyPath: "/test/test",
				},
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			err := tc.config.validate()
			suite.NoError(err)
		}
	})

	suite.Run("should return an error", func() {
		tcs := []struct {
			description string
			config      *Config
		}{
			{
				"Host",
				&Config{
					Host: "test",
				},
			},
			{
				"Host + Username",
				&Config{
					Host:     "test",
					Username: "test",
				},
			},
			{
				"Host + PrivateKey",
				&Config{
					Host:       "test",
					PrivateKey: "test",
				},
			},
			{
				"Username + Password",
				&Config{
					Username: "test",
					Password: "test",
				},
			},
			{
				"HostKeyFingerprint without SHA256 prefix",
				&Config{
					Host:               "test",
					Username:           "test",
					Password:           "test",
					HostKeyFingerprint: "uwhOzK",
				},
			},
			{
				"negative KeepAliveInterval",
				&Config{
					Host:              "test",
					Username:          "test",
					Password:          "test",
					KeepAliveInterval: -time.Second,
				},
			},
			{
				"PrivateKeyPassphrase without key",
				&Config{
					Host:                 "test",
					Username:             "test",
					Password:             "test",
					PrivateKeyPassphrase: "test",
				},
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			err := tc.config.validate()
			suite.Error(err)
		}
	})
}

func (suite *SSHUnitTestSuite) TestAuthenticationMethodPrivateKey() {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	suite.Require().NoError(err)

	const passphrase = "secret"
	encode := func(block *pem.Block, err error) string {
		suite.Require().NoError(err)
		return string(pem.EncodeToMemory(block))
	}

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	suite.Require().NoError(err)
	// Deprecated because it is insecure, but such keys still exist.
	legacyBlock, err := x509.EncryptPEMBlock(rand.Reader, "RSA PRIVATE KEY", //nolint:staticcheck
		x509.MarshalPKCS1PrivateKey(rsaKey), []byte(passphrase), x509.PEMCipherAES256)

	encrypted := map[string]string{
		"OpenSSH": encode(ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte(passphrase))),
		"PEM":     encode(legacyBlock, err),
	}
	unencrypted := encode(ssh.MarshalPrivateKey(priv, ""))

	// authenticate runs authenticationMethod with the key as content and as file.
	authenticate := func(key, passphrase string, check func(error)) {
		path := filepath.Join(suite.T().TempDir(), "key")
		suite.Require().NoError(os.WriteFile(path, []byte(key), 0o600))

		for _, config := range []*Config{
			{PrivateKey: key, PrivateKeyPassphrase: passphrase},
			{PrivateKeyPath: path, PrivateKeyPassphrase: passphrase},
		} {
			_, _, err := config.authenticationMethod()
			check(err)
		}
	}

	for format, key := range encrypted {
		suite.Run(format+": correct passphrase", func() {
			authenticate(key, passphrase, func(err error) { suite.NoError(err) })
		})

		suite.Run(format+": wrong passphrase", func() {
			authenticate(key, "wrong", func(err error) { suite.ErrorIs(err, x509.IncorrectPasswordError) })
		})

		suite.Run(format+": missing passphrase", func() {
			authenticate(key, "", func(err error) {
				var missing *ssh.PassphraseMissingError
				suite.ErrorAs(err, &missing)
			})
		})
	}

	suite.Run("passphrase for an unprotected key", func() {
		authenticate(unencrypted, passphrase, func(err error) { suite.Error(err) })
	})
}

func (suite *SSHUnitTestSuite) TestDefaults() {

	suite.Run("should set the default values", func() {
		input := &Config{
			Host:     "test",
			Username: "test",
			Password: "test",
		}
		expected := &Config{
			Host:     "test",
			Username: "test",
			Password: "test",
			Port:     22,
			Timeout:  30 * time.Second,

			MaxConcurrentCommands: 10,
		}
		err := input.defaults()
		suite.NoError(err)
		suite.EqualValues(input, expected)
	})

	suite.Run("should not overwrite user input", func() {
		input := &Config{
			Host:           "test",
			Username:       "test",
			Password:       "test",
			Port:           2222,
			KnownHostsPath: "/home/test/.ssh/known_hosts",
			Timeout:        5 * time.Second,

			MaxConcurrentCommands: 20,
		}
		expected := &Config{
			Host:           "test",
			Username:       "test",
			Password:       "test",
			Port:           2222,
			KnownHostsPath: "/home/test/.ssh/known_hosts",
			Timeout:        5 * time.Second,

			MaxConcurrentCommands: 20,
		}
		err := input.defaults()
		suite.NoError(err)
		suite.EqualValues(input, expected)
	})
}

func (suite *SSHUnitTestSuite) TestKnownHostCallback() {
	suite.Run("should not need a home dir if insecure", func() {
		suite.T().Setenv("HOME", "")
		cb, err := (&Config{Insecure: true}).knownHostCallback()
		suite.NoError(err)
		suite.NotNil(cb)
	})

	suite.Run("should not need a home dir if KnownHostsPath is set", func() {
		path := filepath.Join(suite.T().TempDir(), "known_hosts")
		suite.Require().NoError(os.WriteFile(path, nil, 0o600))
		suite.T().Setenv("HOME", "")
		cb, err := (&Config{KnownHostsPath: path}).knownHostCallback()
		suite.NoError(err)
		suite.NotNil(cb)
	})

	suite.Run("should default to ~/.ssh/known_hosts", func() {
		home := suite.T().TempDir()
		suite.Require().NoError(os.MkdirAll(filepath.Join(home, ".ssh"), 0o700))
		suite.Require().NoError(os.WriteFile(filepath.Join(home, ".ssh", "known_hosts"), nil, 0o600))
		suite.T().Setenv("HOME", home)
		cb, err := (&Config{}).knownHostCallback()
		suite.NoError(err)
		suite.NotNil(cb)
	})

	suite.Run("should fail without a home dir", func() {
		suite.T().Setenv("HOME", "")
		_, err := (&Config{}).knownHostCallback()
		suite.Error(err)
	})
}

func (suite *SSHUnitTestSuite) TestPinnedHostKeyCallback() {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	suite.Require().NoError(err)
	signer, err := ssh.NewSignerFromKey(priv)
	suite.Require().NoError(err)
	key := signer.PublicKey()

	_, otherPriv, err := ed25519.GenerateKey(rand.Reader)
	suite.Require().NoError(err)
	otherSigner, err := ssh.NewSignerFromKey(otherPriv)
	suite.Require().NoError(err)
	other := otherSigner.PublicKey()

	tcs := []struct {
		description string
		config      *Config
	}{
		{"HostKey", &Config{HostKey: string(ssh.MarshalAuthorizedKey(key))}},
		{"HostKeyFingerprint", &Config{HostKeyFingerprint: ssh.FingerprintSHA256(key)}},
	}

	for _, tc := range tcs {
		suite.Run(tc.description, func() {
			suite.T().Setenv("HOME", "")
			cb, err := tc.config.knownHostCallback()
			suite.Require().NoError(err)
			suite.NoError(cb("host:22", nil, key))
			suite.Error(cb("host:22", nil, other))
		})
	}

	suite.Run("invalid HostKey", func() {
		_, err := (&Config{HostKey: "garbage"}).knownHostCallback()
		suite.Error(err)
	})
}

func (suite *SSHUnitTestSuite) TestKerberos() {
	config := func() *Config {
		return &Config{
			Host:     "win.example.com",
			Username: "user",
			Password: "secret",
			Kerberos: &kerberos.Config{KDCs: []string{"kdc"}, Realm: "EXAMPLE.COM"},
		}
	}

	suite.Run("should only use gssapi-with-mic", func() {
		c := config()
		suite.Require().NoError(c.validate())

		methods, cleanup, err := c.authenticationMethod()
		suite.Require().NoError(err)
		defer cleanup()
		suite.Len(methods, 1)
	})

	suite.Run("should not allow a private key", func() {
		c := config()
		c.PrivateKeyPath = "key"
		suite.ErrorContains(c.validate(), "can't be used with")
	})

	suite.Run("should require a username", func() {
		c := config()
		c.Username = ""
		suite.ErrorContains(c.validate(), "Username")
	})

	suite.Run("should validate the Kerberos config", func() {
		c := config()
		c.Kerberos.Realm = ""
		suite.ErrorContains(c.validate(), "requires 'Realm'")
	})
}
