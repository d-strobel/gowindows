package dns

import (
	"context"
	"fmt"
	"testing"

	"github.com/d-strobel/gowindows/v2/connection"
	mockConnection "github.com/d-strobel/gowindows/v2/connection/mocks"
	"github.com/d-strobel/gowindows/v2/internal/pwshtest"
	"github.com/stretchr/testify/suite"
)

// Unit test suite for all local functions
type DnsServerUnitTestSuite struct {
	suite.Suite
}

// Run all local unit tests
func TestDnsServerUnitTestSuite(t *testing.T) {
	suite.Run(t, &DnsServerUnitTestSuite{})
}

func (suite *DnsServerUnitTestSuite) TestNewClient() {
	suite.Run("should return a new dns server client", func() {
		mockConn := mockConnection.NewMockConnection(suite.T())
		actualClient := NewClient(mockConn)
		suite.Equal(mockConn, actualClient.Connection)
		suite.NotNil(actualClient.decodeCLIXMLErr)
	})
}

func (suite *DnsServerUnitTestSuite) TestDnsServerRun() {

	suite.Run("should return a zone", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		cmd := "Get-DnsServerZone -Name Test | ConvertTo-Json -Compress"
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{StdOut: zone, StdErr: ""}, nil)
		var z Zone
		err := run(ctx, c, cmd, &z)
		suite.NoError(err)
		suite.Equal(expectedZone, z)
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
		var v Zone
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
		var v Zone
		err := run(ctx, c, cmd, &v)
		suite.EqualError(err, "command failed with exit code 1")
	})
}

func quotingCase[P interface{ pwshCommand() string }](t *testing.T) {
	var p P
	t.Run(fmt.Sprintf("%T", p), func(t *testing.T) {
		payloads := pwshtest.Fill(&p)
		pwshtest.AssertQuoted(t, p.pwshCommand(), payloads)
	})
}

// TestPwshCommandQuoting checks that no user input can break out of its string literal.
func (suite *DnsServerUnitTestSuite) TestPwshCommandQuoting() {
	for _, tc := range []func(*testing.T){
		quotingCase[RecordAReadParams],
		quotingCase[RecordACreateParams],
		quotingCase[RecordAUpdateParams],
		quotingCase[RecordADeleteParams],
		quotingCase[RecordAAAAReadParams],
		quotingCase[RecordAAAACreateParams],
		quotingCase[RecordAAAAUpdateParams],
		quotingCase[RecordAAAADeleteParams],
		quotingCase[RecordCNAMEReadParams],
		quotingCase[RecordCNAMECreateParams],
		quotingCase[RecordCNAMEUpdateParams],
		quotingCase[RecordCNAMEDeleteParams],
		quotingCase[RecordPTRReadParams],
		quotingCase[RecordPTRCreateParams],
		quotingCase[RecordPTRUpdateParams],
		quotingCase[RecordPTRDeleteParams],
		quotingCase[ZoneReadParams],
	} {
		tc(suite.T())
	}
}
