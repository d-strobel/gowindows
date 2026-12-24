package dns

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
		quotingCase[RecordAReadParams],
		quotingCase[RecordACreateParams],
		quotingCase[RecordAUpdateParams],
		quotingCase[RecordADeleteParams],
		quotingCase[RecordAAAAReadParams],
		quotingCase[RecordAAAACreateParams],
		quotingCase[RecordAAAAUpdateParams],
		quotingCase[RecordAAAADeleteParams],
		quotingCase[RecordCNAMEReadParams],
		quotingCase[RecordCNAMECreateParams],
		quotingCase[RecordCNAMEUpdateParams],
		quotingCase[RecordCNAMEDeleteParams],
		quotingCase[RecordPTRReadParams],
		quotingCase[RecordPTRCreateParams],
		quotingCase[RecordPTRUpdateParams],
		quotingCase[RecordPTRDeleteParams],
		quotingCase[ZoneReadParams],
	} {
		tc(t)
	}
}
