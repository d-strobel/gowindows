package parsing

import (
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/text/encoding/unicode"
)

// EncodePwshCmd encodes a powershell command to be executed on a Windows machine.
// It encodes the command to UTF-16-LE and then to base64.
// It returns a valid powershell.exe command with no profile and the encoded command.
func EncodePwshCmd(cmd string) (string, error) {
	// Stop on the first error, so a failing command doesn't leave partially applied changes,
	// and disable progress bars, which would be written to stderr.
	cmd = fmt.Sprintf("$ErrorActionPreference = 'Stop'; $ProgressPreference = 'SilentlyContinue'; %s", cmd)

	// Encode string to UTF16-LE.
	encoder := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewEncoder()
	encoded, err := encoder.String(cmd)
	if err != nil {
		return "", fmt.Errorf("parsing.EncodePwshCmd: %w", err)
	}

	// Finally make it base64 encoded which is required for powershell.
	cmd = base64.StdEncoding.EncodeToString([]byte(encoded))

	// Specify powershell.exe to run encoded command.
	return fmt.Sprintf("powershell.exe -NoProfile -EncodedCommand %s", cmd), nil
}

// pwshSingleQuoteReplacer doubles every character PowerShell treats as a single quote
// (ASCII ' and the Unicode variants ‘ ’ ‚ ‛), which escapes it inside a single-quoted string.
var pwshSingleQuoteReplacer = strings.NewReplacer(
	"'", "''",
	"\u2018", "\u2018\u2018",
	"\u2019", "\u2019\u2019",
	"\u201A", "\u201A\u201A",
	"\u201B", "\u201B\u201B",
)

// QuotePwshString returns s as a single-quoted PowerShell string literal.
// The result is always interpreted as one literal argument; no variable
// expansion or command execution takes place.
// Every user supplied string that is interpolated into a PowerShell command must use this.
func QuotePwshString(s string) string {
	return "'" + pwshSingleQuoteReplacer.Replace(s) + "'"
}
