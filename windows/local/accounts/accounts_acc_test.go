package accounts_test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/d-strobel/gowindows/v2/connection/ssh"
	"github.com/d-strobel/gowindows/v2/connection/winrm"
	"github.com/d-strobel/gowindows/v2/windows/local/accounts"
	"github.com/d-strobel/gowindows/v2/winerror"
	"github.com/stretchr/testify/suite"
)

// Acceptance test suite for all local functions.
type LocalAccTestSuite struct {
	suite.Suite

	// Fixtures
	host      string
	username  string
	password  string
	winRMPort int
	sshPort   int
	clients   []accounts.Client
}

// SetupSuite setups the acceptance test suite for all local functions.
// We ensure that all commands return the same output with WinRM and SSH.
func (suite *LocalAccTestSuite) SetupSuite() {
	var err error

	// Load environment variables
	suite.host = os.Getenv("GOWINDOWS_TEST_HOST")
	suite.Require().NotEmpty(suite.host, "Environment variable not set: GOWINDOWS_TEST_HOST")

	suite.username = os.Getenv("GOWINDOWS_TEST_USERNAME")
	suite.Require().NotEmpty(suite.username, "Environment variable not set: GOWINDOWS_TEST_USERNAME")

	suite.password = os.Getenv("GOWINDOWS_TEST_PASSWORD")
	suite.Require().NotEmpty(suite.password, "Environment variable not set: GOWINDOWS_TEST_PASSWORD")

	suite.winRMPort, err = strconv.Atoi(os.Getenv("GOWINDOWS_TEST_WINRM_HTTP_PORT"))
	suite.Require().NoError(err)

	suite.sshPort, err = strconv.Atoi(os.Getenv("GOWINDOWS_TEST_SSH_PORT"))
	suite.Require().NoError(err)

	// Setup WinRM connection
	winRMConfig := &winrm.Config{
		Host:     suite.host,
		Username: suite.username,
		Password: suite.password,
		UseTLS:   false,
		Insecure: true,
		Port:     suite.winRMPort,

		AllowUnencrypted: true,
	}
	winRMConn, err := winrm.NewConnection(winRMConfig)
	suite.Require().NoError(err)
	suite.clients = append(suite.clients, *accounts.NewClient(winRMConn))

	// Setup SSH connection
	sshConfig := &ssh.Config{
		Host:     suite.host,
		Username: suite.username,
		Password: suite.password,
		Port:     suite.sshPort,
		Insecure: true,
	}
	sshConn, err := ssh.NewConnection(sshConfig)
	suite.Require().NoError(err)
	suite.clients = append(suite.clients, *accounts.NewClient(sshConn))
}

func (suite *LocalAccTestSuite) TearDownSuite() {
	// Close connections
	for _, c := range suite.clients {
		_ = c.Connection.Close()
	}
}

func TestLocalAccTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	suite.Run(t, &LocalAccTestSuite{})
}

// TestRunErrorHandling checks the error handling of run() against a real Windows host.
func (suite *LocalAccTestSuite) TestRunErrorHandling() {
	ctx := context.Background()

	for i := range suite.clients {
		c := &suite.clients[i]
		name := fmt.Sprintf("%T", c.Connection)

		suite.Run(name+": error record is returned as error", func() {
			_, err := c.UserRead(ctx, accounts.UserReadParams{Name: "gowindows-does-not-exist"})
			suite.Require().Error(err)
			suite.Contains(err.Error(), "gowindows-does-not-exist")
			suite.ErrorIs(err, winerror.ErrNotFound)
		})

		suite.Run(name+": existing object is classified as already exists", func() {
			_, err := c.GroupCreate(ctx, accounts.GroupCreateParams{Name: "Administrators"})
			suite.Require().Error(err)
			suite.ErrorIs(err, winerror.ErrAlreadyExists)
		})

		suite.Run(name+": warning does not fail the command", func() {
			var u accounts.User
			cmd := "Write-Warning 'gowindows warning'; Get-LocalUser -Name Administrator | ConvertTo-Json -Compress"
			err := accounts.RunUser(ctx, c, cmd, &u)
			suite.Require().NoError(err)
			suite.Equal("Administrator", u.Name)
		})

		suite.Run(name+": non-zero exit code without stderr fails", func() {
			var u accounts.User
			err := accounts.RunUser(ctx, c, "exit 3", &u)
			suite.EqualError(err, "command failed with exit code 3")
		})

		suite.Run(name+": stops on first error", func() {
			group := fmt.Sprintf("gowindows-stop-test-%d", i)
			// Make sure the group doesn't exist before and is removed afterwards.
			_ = c.GroupDelete(ctx, accounts.GroupDeleteParams{Name: group})
			defer func() { _ = c.GroupDelete(ctx, accounts.GroupDeleteParams{Name: group}) }()

			var u accounts.User
			cmd := "Get-LocalUser -Name gowindows-does-not-exist; New-LocalGroup -Name '" + group + "' | Out-Null"
			err := accounts.RunUser(ctx, c, cmd, &u)
			suite.Require().Error(err)

			_, err = c.GroupRead(ctx, accounts.GroupReadParams{Name: group})
			suite.Error(err, "second command must not run")
		})
	}
}
