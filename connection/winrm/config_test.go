package winrm

func (suite *WinRMUnitTestSuite) TestValidate() {

	suite.Run("should be a valide WinRM config", func() {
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
