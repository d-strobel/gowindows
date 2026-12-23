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
