package winrm

import "github.com/d-strobel/gowindows/v2/connection/kerberos"

func (suite *WinRMUnitTestSuite) TestValidate() {

	suite.Run("should be a valide WinRM config", func() {
		tcs := []struct {
			description string
			config      *Config
		}{
			{
				"Basic over HTTP with AllowUnencrypted",
				&Config{Host: "test", Username: "test", Password: "test", AllowUnencrypted: true},
			},
			{
				"NTLM over HTTP with AllowUnencrypted",
				&Config{Host: "test", Username: "test", Password: "test", UseNTLM: true, AllowUnencrypted: true},
			},
			{
				"NTLM over HTTPS",
				&Config{Host: "test", Username: "test", Password: "test", UseNTLM: true, UseTLS: true},
			},
			{
				"Host + Username + Password + Port + UseTLS + Insecure + Timeout",
				&Config{
					Host:     "test",
					Username: "test",
					Password: "test",
					Port:     5543,
					UseTLS:   true,
					Insecure: false,
					Timeout:  0,
				},
			},
			{
				"Host + ClientCert + ClientKey + UseTLS",
				&Config{Host: "test", ClientCert: "cert", ClientKey: "key", UseTLS: true},
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			err := tc.config.validate()
			suite.NoError(err)
		}
	})

	suite.Run("should return an Error", func() {
		tcs := []struct {
			description string
			config      *Config
		}{
			{
				"Host + Username",
				&Config{
					Host:     "test",
					Username: "test",
				},
			},
			{
				"Host + Password",
				&Config{
					Host:     "test",
					Password: "test",
				},
			},
			{
				"Basic over HTTP without AllowUnencrypted",
				&Config{Host: "test", Username: "test", Password: "test"},
			},
			{
				"NTLM over HTTP without AllowUnencrypted",
				&Config{Host: "test", Username: "test", Password: "test", UseNTLM: true},
			},
			{
				"ClientCert without ClientKey",
				&Config{Host: "test", ClientCert: "cert", UseTLS: true},
			},
			{
				"ClientKey without ClientCert",
				&Config{Host: "test", Username: "test", Password: "test", ClientKey: "key", UseTLS: true},
			},
			{
				"ClientCert without UseTLS",
				&Config{Host: "test", ClientCert: "cert", ClientKey: "key"},
			},
			{
				"ClientCert + UseNTLM",
				&Config{Host: "test", ClientCert: "cert", ClientKey: "key", UseTLS: true, UseNTLM: true},
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			err := tc.config.validate()
			suite.Error(err)
		}
	})
}

func (suite *WinRMUnitTestSuite) TestValidateKerberos() {
	krb := func(modify func(*kerberos.Config)) *kerberos.Config {
		config := &kerberos.Config{KDCs: []string{"kdc"}, Realm: "EXAMPLE.COM"}
		if modify != nil {
			modify(config)
		}
		return config
	}
	valid := func(modify func(*Config)) *Config {
		config := &Config{Host: "win.example.com", Username: "u", Password: "p", UseTLS: true, Kerberos: krb(nil)}
		modify(config)
		return config
	}

	suite.Run("should be a valid config", func() {
		for name, config := range map[string]*Config{
			"password": valid(func(*Config) {}),
			"http":     valid(func(c *Config) { c.UseTLS = false }),
			"keytab with Kerberos.Username": valid(func(c *Config) {
				c.Username, c.Password = "", ""
				c.Kerberos = krb(func(k *kerberos.Config) { k.Username, k.KeytabPath = "u", "kt" })
			}),
			"ccache without username": valid(func(c *Config) {
				c.Username, c.Password = "", ""
				c.Kerberos = krb(func(k *kerberos.Config) { k.CCachePath = "cc" })
			}),
			"IP with SPN": valid(func(c *Config) {
				c.Host = "10.0.0.1"
				c.Kerberos = krb(func(k *kerberos.Config) { k.SPN = "HTTP/win.example.com" })
			}),
		} {
			suite.NoError(config.validate(), name)
		}
	})

	suite.Run("should return an error", func() {
		for name, tc := range map[string]struct {
			config *Config
			want   string
		}{
			"no Host":     {valid(func(c *Config) { c.Host = "" }), "'Host' must be set"},
			"no Username": {valid(func(c *Config) { c.Username = "" }), "'Username' or 'Kerberos.Username'"},
			"UseNTLM":     {valid(func(c *Config) { c.UseNTLM = true }), "can't be used with"},
			"ClientCert":  {valid(func(c *Config) { c.ClientCert = "cert" }), "can't be used with"},
			"ClientKey":   {valid(func(c *Config) { c.ClientKey = "key" }), "can't be used with"},
			"no password": {valid(func(c *Config) { c.Password = "" }), "exactly one of 'Password'"},
			"IP":          {valid(func(c *Config) { c.Host = "10.0.0.1" }), "fully qualified"},
		} {
			suite.ErrorContains(tc.config.validate(), tc.want, name)
		}
	})
}

func (suite *WinRMUnitTestSuite) TestDefaults() {

	suite.Run("should set the default values", func() {
		tcs := []struct {
			description string
			input       *Config
			expected    *Config
		}{
			{
				"minimal config",
				&Config{
					Host:     "test",
					Username: "test",
					Password: "test",
				},
				&Config{
					Host:     "test",
					Username: "test",
					Password: "test",
					UseTLS:   false,
					Insecure: false,
					Port:     5985,
					Timeout:  0,

					MaxConcurrentCommands: 10,
				},
			},
			{
				"minimal config + TLS",
				&Config{
					Host:     "test",
					Username: "test",
					Password: "test",
					UseTLS:   true,
				},
				&Config{
					Host:     "test",
					Username: "test",
					Password: "test",
					UseTLS:   true,
					Insecure: false,
					Port:     5986,
					Timeout:  0,

					MaxConcurrentCommands: 10,
				},
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			err := tc.input.defaults()
			suite.NoError(err)
			suite.Equal(tc.expected, tc.input)
		}
	})

	suite.Run("should not overwrite user input", func() {
		tcs := []struct {
			description string
			input       *Config
			expected    *Config
		}{
			{
				"TLS + Port",
				&Config{
					Host:     "test",
					Username: "test",
					Password: "test",
					UseTLS:   true,
					Port:     5555,
				},
				&Config{
					Host:     "test",
					Username: "test",
					Password: "test",
					UseTLS:   true,
					Insecure: false,
					Port:     5555,
					Timeout:  0,

					MaxConcurrentCommands: 10,
				},
			},
			{
				"all",
				&Config{
					Host:     "test",
					Username: "test",
					Password: "test",
					UseTLS:   true,
					Port:     5555,
					Insecure: true,
					Timeout:  5,

					MaxConcurrentCommands: 20,
				},
				&Config{
					Host:     "test",
					Username: "test",
					Password: "test",
					UseTLS:   true,
					Port:     5555,
					Insecure: true,
					Timeout:  5,

					MaxConcurrentCommands: 20,
				},
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			err := tc.input.defaults()
			suite.NoError(err)
			suite.Equal(tc.expected, tc.input)
		}
	})
}
