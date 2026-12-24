package pwshtest

import (
	"testing"

	"github.com/d-strobel/gowindows/v2/internal/parsing"
)

// recorder records whether AssertQuoted reported a failure.
type recorder struct {
	testing.TB
	failed bool
}

func (r *recorder) Helper()               {}
func (r *recorder) Errorf(string, ...any) { r.failed = true }

// TestAssertQuoted makes sure that the quoting tests are able to fail at all.
func TestAssertQuoted(t *testing.T) {
	var params struct{ Name string }
	payloads := Fill(&params)

	for _, tc := range []struct {
		name   string
		cmd    string
		failed bool
	}{
		{"quoted", "Get-Item " + parsing.QuotePwshString(params.Name), false},
		{"unquoted", "Get-Item " + params.Name, true},
		{"naive quoting", "Get-Item '" + params.Name + "'", true},
		{"input missing", "Get-Item", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &recorder{TB: t}
			AssertQuoted(r, tc.cmd, payloads)
			if r.failed != tc.failed {
				t.Errorf("failed = %v, want %v", r.failed, tc.failed)
			}
		})
	}
}
