package accounts

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/d-strobel/gowindows/v2/connection"
	mockConnection "github.com/d-strobel/gowindows/v2/connection/mocks"
	"github.com/d-strobel/gowindows/v2/internal/pwshtest"
	"github.com/d-strobel/gowindows/v2/winerror"
	"github.com/stretchr/testify/suite"
)

// Unit test suite for all local functions
type LocalUnitTestSuite struct {
	suite.Suite
}

// Run all local unit tests
func TestLocalUnitTestSuite(t *testing.T) {
	suite.Run(t, &LocalUnitTestSuite{})
}

func (suite *LocalUnitTestSuite) TestNewClient() {
	suite.Run("should return a new local client", func() {
		mockConn := mockConnection.NewMockConnection(suite.T())
		actualClient := NewClient(mockConn)
		suite.Equal(mockConn, actualClient.Connection)
		suite.NotNil(actualClient.decodeCLIXMLErr)
	})
}

func (suite *LocalUnitTestSuite) TestLocalRun() {

	suite.Run("should return the user group", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		cmd := "Get-LocalGroup -Name Users | ConvertTo-Json -Compress"
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{StdOut: usersGroup, StdErr: ""}, nil)
		var o groupObject
		err := run(ctx, c, cmd, &o)
		suite.NoError(err)
		suite.Equal(expectedUsersGroup, o.convert())
	})

	suite.Run("should return a slice of groups", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		cmd := "Get-LocalGroup | ConvertTo-Json"
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{StdOut: groupList, StdErr: ""}, nil)
		var o []groupObject
		err := run(ctx, c, cmd, &o)
		suite.NoError(err)
		suite.Require().Len(o, len(expectedGroupList))
		for i := range o {
			suite.Equal(expectedGroupList[i], o[i].convert())
		}
	})

	suite.Run("should not error when no stdout is empty string", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		cmd := "Remove-LocalGroup -Name Test"
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{StdOut: "", StdErr: ""}, nil)
		var g Group
		var expectedGroup Group
		err := run(ctx, c, cmd, &g)
		suite.NoError(err)
		suite.Equal(expectedGroup, g)
	})

	suite.Run("should error when connection run errors", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		cmd := "Remove-LocalGroup -Name Test"
		expectedErr := errors.New("test-error")
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{}, expectedErr)
		var g Group
		err := run(ctx, c, cmd, &g)
		suite.Error(err)
		suite.Equal(expectedErr, err)
	})

	suite.Run("should return powershell error", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		cmd := "Get-LocalGroup -name Userrs"
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{StdOut: "", StdErr: "test-error"}, nil)
		var g Group
		err := run(ctx, c, cmd, &g)
		suite.Equal(winerror.FromPwsh("test-error"), err)
	})

	suite.Run("should return error from json unmarshal with incorrect json", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		cmd := "Get-LocalGroup -name Users"
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{StdOut: groupList}, nil)
		var g Group
		err := run(ctx, c, cmd, &g)
		suite.Error(err)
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
		var v Group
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
		var v Group
		err := run(ctx, c, cmd, &v)
		suite.EqualError(err, "command failed with exit code 1")
	})
}

func quotingCase[P interface{ pwshCommand() string }](t *testing.T) {
	var p P
	t.Run(fmt.Sprintf("%T", p), func(t *testing.T) {
		payloads := pwshtest.Fill(&p)
		pwshtest.AssertQuoted(t, p.pwshCommand(), payloads)

		// SID takes precedence over Name, so check again without it.
		if sid := reflect.ValueOf(&p).Elem().FieldByName("SID"); sid.IsValid() {
			sid.SetString("")
			pwshtest.AssertQuoted(t, p.pwshCommand(), payloads)
		}
	})
}

// TestPwshCommandQuoting checks that no user input can break out of its string literal.
func (suite *LocalUnitTestSuite) TestPwshCommandQuoting() {
	for _, tc := range []func(*testing.T){
		quotingCase[GroupReadParams],
		quotingCase[GroupCreateParams],
		quotingCase[GroupUpdateParams],
		quotingCase[GroupDeleteParams],
		quotingCase[GroupMemberReadParams],
		quotingCase[GroupMemberListParams],
		quotingCase[GroupMemberCreateParams],
		quotingCase[GroupMemberDeleteParams],
		quotingCase[UserReadParams],
		quotingCase[UserCreateParams],
		quotingCase[UserUpdateParams],
		quotingCase[UserDeleteParams],
	} {
		tc(suite.T())
	}
}

func (suite *LocalUnitTestSuite) TestRejectWildcards() {
	// The mock fails the test if a command is run.
	c := NewClient(mockConnection.NewMockConnection(suite.T()))
	ctx := context.Background()

	suite.Run("should reject wildcards in all reads", func() {
		for _, name := range []string{"vagran?", "*agr*", "[v]agrant"} {
			_, err := c.UserRead(ctx, UserReadParams{Name: name})
			suite.ErrorContains(err, "wildcards")

			_, err = c.GroupRead(ctx, GroupReadParams{Name: name})
			suite.ErrorContains(err, "wildcards")

			_, err = c.GroupMemberRead(ctx, GroupMemberReadParams{Name: name, Member: "vagrant"})
			suite.ErrorContains(err, "wildcards")

			_, err = c.GroupMemberRead(ctx, GroupMemberReadParams{Name: "Users", Member: name})
			suite.ErrorContains(err, "wildcards")

			_, err = c.GroupMemberList(ctx, GroupMemberListParams{Name: name})
			suite.ErrorContains(err, "wildcards")
		}
	})
}
