package winerror

import (
	"context"
	"errors"
	"fmt"
	"github.com/stretchr/testify/suite"
	"io"
	"net"
	"syscall"
	"testing"
)

// Unit test suite for all WinError functions
type WinErrorUnitTestSuite struct {
	suite.Suite
}

func TestWinErrorUnitTestSuite(t *testing.T) {
	suite.Run(t, &WinErrorUnitTestSuite{})
}

func (suite *WinErrorUnitTestSuite) TestError() {
	suite.Run("should return the error message from the WinError object", func() {
		err := &WinError{
			Command: "test-command",
			Err:     errors.New("error-message"),
		}
		suite.Error(err)
		suite.Equal(err.Error(), "error-message")
	})
}

func (suite *WinErrorUnitTestSuite) TestUnwrap() {
	suite.Run("should return the unwraped error message from the WinError object", func() {
		err := &WinError{
			Command: "test-command",
			Err:     errors.New("error-message"),
		}
		suite.Equal(err.Unwrap(), errors.New("error-message"))
	})
}

func (suite *WinErrorUnitTestSuite) TestNew() {
	suite.Run("should create a new WinError object", func() {
		expectedErr := &WinError{
			Command: "test-command",
			Err:     errors.New("error-message"),
		}
		err := New("test-command", errors.New("error-message"))
		suite.Error(err)
		suite.Equal(expectedErr, err)
	})
}

func (suite *WinErrorUnitTestSuite) TestErrorf() {

	suite.Run("should create a new WinError with default string", func() {
		expectedErr := &WinError{
			Command: "test-command",
			Err:     errors.New("error-message"),
		}
		err := Errorf("test-command", "error-message")
		suite.Error(err)
		suite.Equal(expectedErr, err)
	})

	suite.Run("should create a new WinError with format string", func() {
		expectedErr := &WinError{
			Command: "test-command",
			Err:     errors.New("error-message test"),
		}
		err := Errorf("test-command", "error-message %s", "test")
		suite.Error(err)
		suite.Equal(expectedErr, err)
	})

	suite.Run("should create a new WinError with format string and multiple values", func() {
		expectedErr := &WinError{
			Command: "test-command",
			Err:     errors.New("error-message test test2"),
		}
		err := Errorf("test-command", "error-message %s %s", "test", "test2")
		suite.Error(err)
		suite.Equal(expectedErr, err)
	})
}

func (suite *WinErrorUnitTestSuite) TestUnwrapCommand() {

	suite.Run("should return the unwrapped command from the WinError object", func() {
		err := &WinError{
			Command: "test-command",
			Err:     errors.New("error-message"),
		}
		suite.Equal(UnwrapCommand(err), "test-command")
	})

	suite.Run("should return empty string when error is not a WinError object", func() {
		err := errors.New("error-message")
		suite.Equal(UnwrapCommand(err), "")
	})
}

func (suite *WinErrorUnitTestSuite) TestErrorfWrap() {
	suite.Run("should keep the error chain with %w", func() {
		err := Errorf("test-command", "op: %w", context.DeadlineExceeded)
		suite.ErrorIs(err, context.DeadlineExceeded)
		suite.EqualError(err, "op: context deadline exceeded")
	})
}

func (suite *WinErrorUnitTestSuite) TestUnwrapCommandWrapped() {
	err := fmt.Errorf("outer: %w", New("test-command", errors.New("error-message")))
	suite.Equal("test-command", UnwrapCommand(err))
}

func (suite *WinErrorUnitTestSuite) TestFromPwsh() {
	tcs := []struct {
		name     string
		msg      string
		category string
		errorID  string
		notFound bool
		exists   bool
	}{
		{
			name: "not found",
			msg: "Get-LocalUser : User test was not found.\nAt line:1 char:1\n" +
				"CategoryInfo          : ObjectNotFound: (test:String) [Get-LocalUser], UserNotFoundException\n" +
				"FullyQualifiedErrorId : UserNotFound,Microsoft.PowerShell.Commands.GetLocalUserCommand",
			category: "ObjectNotFound",
			errorID:  "UserNotFound",
			notFound: true,
		},
		{
			name: "already exists",
			msg: "Add-DnsServerResourceRecordPTR : Failed to create resource record.\n" +
				"CategoryInfo          : ResourceExists: (terratest:root/Microsoft/...ResourceRecordPTR) [Add-DnsServerResourceRecordPTR], CimException\n" +
				"FullyQualifiedErrorId : WIN32 9711,Add-DnsServerResourceRecordPTR",
			category: "ResourceExists",
			errorID:  "WIN32 9711",
			exists:   true,
		},
		{
			name: "other category",
			msg: "CategoryInfo          : InvalidArgument: (:) [Set-ADOrganizationalUnit], ParameterBindingException\n" +
				"FullyQualifiedErrorId : NamedParameterNotFound,Microsoft.ActiveDirectory ",
			category: "InvalidArgument",
			errorID:  "NamedParameterNotFound",
		},
		{
			name: "no error record fields",
			msg:  "something failed",
		},
	}

	for _, tc := range tcs {
		suite.Run(tc.name, func() {
			// Same shape as the windows/** packages: run() error wrapped by Errorf, then by the caller.
			err := fmt.Errorf("outer: %w", Errorf("cmd", "op: %w", FromPwsh(tc.msg)))
			suite.EqualError(err, "outer: op: "+tc.msg)
			suite.Equal(tc.notFound, errors.Is(err, ErrNotFound))
			suite.Equal(tc.exists, errors.Is(err, ErrAlreadyExists))

			var we *WinError
			suite.Require().True(errors.As(err, &we))
			suite.Equal("cmd", we.Command)
			suite.Equal(tc.category, we.Category)
			suite.Equal(tc.errorID, we.ErrorID)
		})
	}
}

func (suite *WinErrorUnitTestSuite) TestSentinelWrapped() {
	// Errors created without PowerShell (e.g. empty results) wrap the sentinel directly.
	err := Errorf("cmd", "record %w", ErrNotFound)
	suite.ErrorIs(err, ErrNotFound)
	suite.NotErrorIs(err, ErrAlreadyExists)
	suite.Empty(err.Category)
}

func (suite *WinErrorUnitTestSuite) TestIsTransient() {
	tcs := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"plain", errors.New("boom"), false},
		{"not found", Errorf("cmd", "op: %w", ErrNotFound), false},
		{"canceled", fmt.Errorf("op: %w", context.Canceled), false},
		{"deadline", Errorf("cmd", "op: %w", context.DeadlineExceeded), false},
		{"conn reset", fmt.Errorf("op: %w", syscall.ECONNRESET), true},
		{"broken pipe", Errorf("cmd", "op: %w", syscall.EPIPE), true},
		{"unexpected eof", fmt.Errorf("op: %w", io.ErrUnexpectedEOF), true},
		{"net timeout", &net.OpError{Op: "dial", Err: timeoutErr{}}, true},
		{"winrm 503", errors.New("http error 503: Service Unavailable"), true},
		{"winrm 500", errors.New("http error 500: <s:Fault>bad</s:Fault>"), false},
		{"winrm 401", errors.New("http error 401: "), false},
		{"shell quota", errors.New("http error 500: This user is allowed a maximum number of 30 concurrent shells, which has been exceeded."), true},
		{"redacted string", errors.New("op: read tcp 1.2.3.4:5985: connection reset by peer"), true},
	}
	for _, tc := range tcs {
		suite.Run(tc.name, func() {
			suite.Equal(tc.want, IsTransient(tc.err))
		})
	}
}

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }
