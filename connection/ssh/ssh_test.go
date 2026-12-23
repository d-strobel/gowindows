package ssh

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// Unit test suite for all SSH functions.
type SSHUnitTestSuite struct {
	suite.Suite
}

func TestSSHUnitTestSuite(t *testing.T) {
	suite.Run(t, &SSHUnitTestSuite{})
}

func (suite *SSHUnitTestSuite) TestNewConnectionDoesNotMutateConfig() {
	// Port 1 on localhost is closed, so the dial fails fast after defaults() ran.
	config := &Config{Host: "127.0.0.1", Port: 1, Username: "u", Password: "p", Insecure: true}
	want := *config

	_, err := NewConnection(config)
	suite.Require().Error(err)
	suite.Equal(want, *config)
}

func (suite *SSHUnitTestSuite) TestNewConnectionNilConfig() {
	_, err := NewConnection(nil)
	suite.Error(err)
}
