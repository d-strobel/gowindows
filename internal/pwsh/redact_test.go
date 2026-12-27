package pwsh

import (
	"testing"

	"github.com/d-strobel/gowindows/v2/winerror"
	"github.com/stretchr/testify/assert"
)

func TestRedactSecretKeepsClassification(t *testing.T) {
	pe := winerror.FromPwsh("New-LocalUser -Password 'secret' failed\n" +
		"CategoryInfo          : ResourceExists: (u:String) [New-LocalUser], UserExistsException\n" +
		"FullyQualifiedErrorId : UserExists,Microsoft.PowerShell.Commands.NewLocalUserCommand")
	err := winerror.Errorf("cmd", "op: %w", RedactSecret(pe, "secret"))

	assert.NotContains(t, err.Error(), "secret'")
	assert.ErrorIs(t, err, winerror.ErrAlreadyExists)
	assert.Equal(t, "UserExists", err.ErrorID)
}
