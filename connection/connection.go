// Package connection defines an interface and utilities for establishing and managing generic connections to remote systems.
// It provides an abstraction layer for executing commands and managing the lifecycle of connections, facilitating interoperability with various connection types such as WinRM and SSH.
package connection

import (
	"context"
	"time"
)

// Connection defines the interface for a connection.
// Every connection type must implement this interface.
type Connection interface {
	// Run runs a command using the configured connection and context.
	// It returns the result of the command execution.
	Run(ctx context.Context, cmd string) (CmdResult, error)

	// RunWithPowershell runs a command using the configured connection and context via Powershell.
	// It returns the result of the command execution.
	RunWithPowershell(ctx context.Context, cmd string) (CmdResult, error)

	// Close closes any open connection.
	Close() error
}

// CmdResult represents the result of executing a Cmd command, including stdout, stderr and the exit code.
type CmdResult struct {
	// StdOut contains the standard output of the command.
	StdOut string

	// StdErr contains the standard error output of the command.
	StdErr string

	// ExitCode contains the exit code of the command.
	ExitCode int
}

// CommandInfo describes a finished command execution.
// It intentionally does not contain the command or its output, as both may contain secrets.
type CommandInfo struct {
	// Duration is the time the execution took.
	Duration time.Duration

	// ExitCode is the exit code of the command. Only meaningful if Err is nil.
	// A failed PowerShell command shows up as a non-zero ExitCode, not as Err.
	ExitCode int

	// Err is the error returned by Run, e.g. a transport error or a canceled context.
	Err error
}

// CommandHook is called after every command execution, e.g. for logging or metrics.
// It is called synchronously and may be called concurrently.
// Every Connection implementation must report its executions to the hook.
type CommandHook func(ctx context.Context, info CommandInfo)

// Observe calls run and reports the result to the hook. A nil hook only calls run.
func (h CommandHook) Observe(ctx context.Context, run func() (CmdResult, error)) (CmdResult, error) {
	if h == nil {
		return run()
	}

	start := time.Now()
	r, err := run()
	h(ctx, CommandInfo{Duration: time.Since(start), ExitCode: r.ExitCode, Err: err})

	return r, err
}
