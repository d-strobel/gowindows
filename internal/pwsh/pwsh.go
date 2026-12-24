// Package pwsh contains the PowerShell execution logic shared by the windows subpackages.
package pwsh

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// Run runs a PowerShell command against a Windows system, handles the command results,
// and unmarshals the JSON output into v, which must be a pointer.
// v is left untouched if the command has no output.
func Run(ctx context.Context, conn connection.Connection, decodeCLIXMLErr func(string) (string, error), cmd string, v any) error {
	// Run the command
	result, err := conn.RunWithPowershell(ctx, cmd)
	if err != nil {
		return err
	}

	// Handle stderr
	if result.StdErr != "" {
		stderr, err := decodeCLIXMLErr(result.StdErr)
		if err != nil {
			return err
		}

		if stderr != "" {
			return winerror.FromPwsh(stderr)
		}
	}

	// Handle a failure without an error record on stderr
	if result.ExitCode != 0 {
		return fmt.Errorf("command failed with exit code %d", result.ExitCode)
	}

	if result.StdOut == "" {
		return nil
	}

	// Unmarshal stdout
	return json.Unmarshal([]byte(result.StdOut), v)
}
