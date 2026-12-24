package accounts

import (
	"fmt"
	"testing"

	"github.com/d-strobel/gowindows/v2/internal/pwshtest"
)

func quotingCase[P interface{ pwshCommand() string }](t *testing.T) {
	var p P
	t.Run(fmt.Sprintf("%T", p), func(t *testing.T) {
		payloads := pwshtest.Fill(&p)
		pwshtest.AssertQuoted(t, p.pwshCommand(), payloads)
	})
}

// TestPwshCommandQuoting checks that no user input can break out of its string literal.
func TestPwshCommandQuoting(t *testing.T) {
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
		tc(t)
	}
}
