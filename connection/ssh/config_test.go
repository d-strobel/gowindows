package ssh

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"time"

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
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			err := tc.config.validate()
			suite.Error(err)
		}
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
