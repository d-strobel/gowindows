package winrm

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// Unit test suite for all WinRM functions.
type WinRMUnitTestSuite struct {
	suite.Suite
}

func TestWinRMUnitTestSuite(t *testing.T) {
	suite.Run(t, &WinRMUnitTestSuite{})
}

func (suite *WinRMUnitTestSuite) TestNewConnectionDoesNotMutateConfig() {
	config := &Config{Host: "localhost", Username: "u", Password: "p"}
	want := *config

	_, err := NewConnection(config)
	suite.Require().NoError(err)
	suite.Equal(want, *config)
}

func (suite *WinRMUnitTestSuite) TestNewConnectionNilConfig() {
	_, err := NewConnection(nil)
	suite.Error(err)
}
