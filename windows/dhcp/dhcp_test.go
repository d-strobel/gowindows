package dhcp

import (
	"context"
	"testing"

	"github.com/d-strobel/gowindows/v2/connection"
	mockConnection "github.com/d-strobel/gowindows/v2/connection/mocks"
	"github.com/stretchr/testify/suite"
)

// Unit test suite for all dhcp functions
type DhcpServerUnitTestSuite struct {
	suite.Suite
}

// Run all dhcp unit tests
func TestDhcpServerUnitTestSuite(t *testing.T) {
	suite.Run(t, &DhcpServerUnitTestSuite{})
}

func (suite *DhcpServerUnitTestSuite) TestNewClient() {
	suite.Run("should return a new dhcp client", func() {
		mockConn := mockConnection.NewMockConnection(suite.T())
		mockDecodeCLIXMLErr := func(s string) (string, error) { return "", nil }
		actualClient := NewClientWithParser(mockConn, mockDecodeCLIXMLErr)
		expectedClient := &Client{Connection: mockConn, decodeCLIXMLErr: mockDecodeCLIXMLErr}
		suite.IsType(expectedClient, actualClient)
		suite.Equal(expectedClient.Connection, actualClient.Connection)
	})
}

func (suite *DhcpServerUnitTestSuite) TestDhcpRun() {
	suite.Run("should return an unmarshalled scope object", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		cmd := "Get-DhcpServerv4Scope -ScopeId '192.168.10.0' | ConvertTo-Json -Compress"
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{StdOut: scopeV4Json}, nil)
		var o scopeV4Object
		err := run(ctx, c, cmd, &o)
		suite.NoError(err)
		suite.Equal(expectedScopeV4, o.convert())
	})

	suite.Run("should ignore stderr without error records", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		cmd := "Some-Command"
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{StdErr: "#< CLIXML warning only"}, nil)
		var v scopeV4Object
		err := run(ctx, c, cmd, &v)
		suite.NoError(err)
	})

	suite.Run("should error on non-zero exit code with empty stderr", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		cmd := "Some-Command"
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{ExitCode: 1}, nil)
		var v scopeV4Object
		err := run(ctx, c, cmd, &v)
		suite.EqualError(err, "command failed with exit code 1")
	})
}
