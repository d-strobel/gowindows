// Package winerror provides a custom error type for Windows client errors.
package winerror

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"strings"
	"syscall"
)

// Sentinel errors to classify a failed command, match them with errors.Is.
var (
	// ErrNotFound is matched if the requested object doesn't exist
	// (PowerShell category ObjectNotFound).
	ErrNotFound = errors.New("not found")

	// ErrAlreadyExists is matched if the object to create already exists
	// (PowerShell category ResourceExists).
	ErrAlreadyExists = errors.New("already exists")
)

var (
	categoryRe = regexp.MustCompile(`CategoryInfo\s*:\s*(\w+)`)
	errorIDRe  = regexp.MustCompile(`FullyQualifiedErrorId\s*:\s*([^,\n]+)`)
)

// pwshError carries a PowerShell error record from run() to New/Errorf,
// which copy its classification onto the WinError.
type pwshError struct {
	msg      string
	category string
	errorID  string
}

func (e *pwshError) Error() string {
	return e.msg
}

// FromPwsh creates an error from a decoded PowerShell error message and extracts
// the category and the error id. Wrap it with New or Errorf to expose them on WinError.
func FromPwsh(msg string) error {
	e := &pwshError{msg: msg}
	if m := categoryRe.FindStringSubmatch(msg); m != nil {
		e.category = m[1]
	}
	if m := errorIDRe.FindStringSubmatch(msg); m != nil {
		e.errorID = strings.TrimSpace(m[1])
	}
	return e
}

// WinError represents a custom error type for Windows client errors.
type WinError struct {
	Err error // Error message

	// Command is the executed PowerShell command, intended for debugging only.
	// Known secrets (e.g. passwords) are redacted, but it may still contain
	// sensitive data, so be careful when logging it.
	Command string

	// Category is the PowerShell error category, e.g. ObjectNotFound or ResourceExists.
	// Empty if the error didn't come from a PowerShell error record.
	Category string

	// ErrorID is the first part of the FullyQualifiedErrorId, e.g. UserNotFound or WIN32 9711.
	ErrorID string
}

// Error implements the error interface.
// It returns the error message.
func (e *WinError) Error() string {
	return e.Err.Error()
}

// Unwrap returns the wrapped error.
func (e *WinError) Unwrap() error {
	return e.Err
}

// Is maps the PowerShell error category to the sentinel errors.
func (e *WinError) Is(target error) bool {
	switch target {
	case ErrNotFound:
		return e.Category == "ObjectNotFound"
	case ErrAlreadyExists:
		return e.Category == "ResourceExists"
	}
	return false
}

// New creates a new WinError.
// If err wraps a PowerShell error record (see FromPwsh),
// its Category and ErrorID are copied onto the WinError.
func New(cmd string, err error) *WinError {
	we := &WinError{
		Err:     err,
		Command: cmd,
	}
	var pe *pwshError
	if errors.As(err, &pe) {
		we.Category = pe.category
		we.ErrorID = pe.errorID
	}
	return we
}

// Errorf creates a new WinError object from a formatted string.
func Errorf(cmd string, format string, a ...any) *WinError {
	return New(cmd, fmt.Errorf(format, a...))
}

// UnwrapCommand returns the Command of the first WinError in the error chain,
// or an empty string if there is none.
func UnwrapCommand(err error) string {
	var e *WinError
	if errors.As(err, &e) {
		return e.Command
	}
	return ""
}

// transientMsgs are lower-case message fragments of errors that are worth a retry.
// The WinRM library only returns plain string errors, so matching the text is the only option.
var transientMsgs = []string{
	// WinRM HTTP status codes (masterzen/winrm: "http error 503: ..." / "http response error: 503 - ...").
	"http error 502", "http error 503", "http error 504",
	"http response error: 502", "http response error: 503", "http response error: 504",
	// WinRM shell / operation quota (MaxShellsPerUser, MaxConcurrentOperationsPerUser, ...).
	"concurrent shells",
	"concurrent operations",
	// Dropped connections.
	"connection reset by peer",
	"broken pipe",
	"connection refused",
}

// IsTransient reports whether err is likely temporary and the command may succeed on retry,
// e.g. connection resets, timeouts, WinRM HTTP 502/503/504 or WinRM shell quota errors.
// Context cancellation and deadlines are never transient, they are the caller's decision.
// The retry policy itself is left to the caller.
func IsTransient(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.EPIPE) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, m := range transientMsgs {
		if strings.Contains(msg, m) {
			return true
		}
	}
	return false
}
