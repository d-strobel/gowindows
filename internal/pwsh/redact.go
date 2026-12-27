package pwsh

import (
	"strings"

	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// RedactedSecret replaces secrets in commands and error messages.
const RedactedSecret = "***"

// RedactSecret replaces every quoted occurrence of secret in the error message.
// PowerShell echoes the failing script line in its error output, which would leak the secret.
// If nothing is redacted the original error is returned, so errors.Is/As keep working
// (e.g. context.DeadlineExceeded). Otherwise a flat error is returned on purpose:
// unwrapping to the original would expose the secret again.
func RedactSecret(err error, secret string) error {
	if secret == "" {
		return err
	}
	msg := err.Error()
	redacted := strings.ReplaceAll(msg, parsing.QuotePwshString(secret), parsing.QuotePwshString(RedactedSecret))
	if redacted == msg {
		return err
	}
	// Flat error on purpose so Unwrap can't leak the secret,
	// re-parsed to keep the PowerShell error classification.
	return winerror.FromPwsh(redacted)
}
