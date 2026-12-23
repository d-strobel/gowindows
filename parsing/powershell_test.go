package parsing

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// Unit test suite for all Powershell parsing functions
type PowershellUnitTestSuite struct {
	suite.Suite
}

func TestPowershellUnitTestSuite(t *testing.T) {
	suite.Run(t, &PowershellUnitTestSuite{})
}

func (suite *PowershellUnitTestSuite) TestEncodePwshCmd() {
	suite.Run("should return the correct encoded powershell string", func() {
		cmd := "Get-LocalUser"
		expectedPwshCmd := "powershell.exe -NoProfile -EncodedCommand JABFAHIAcgBvAHIAQQBjAHQAaQBvAG4AUAByAGUAZgBlAHIAZQBuAGMAZQAgAD0AIAAnAFMAdABvAHAAJwA7ACAAJABQAHIAbwBnAHIAZQBzAHMAUAByAGUAZgBlAHIAZQBuAGMAZQAgAD0AIAAnAFMAaQBsAGUAbgB0AGwAeQBDAG8AbgB0AGkAbgB1AGUAJwA7ACAARwBlAHQALQBMAG8AYwBhAGwAVQBzAGUAcgA="
		actualPwshCmd, err := EncodePwshCmd(cmd)
		suite.NoError(err)
		suite.Equal(expectedPwshCmd, actualPwshCmd)
	})
}

func (suite *PowershellUnitTestSuite) TestQuotePwshString() {
	tcs := []struct {
		input    string
		expected string
	}{
		{"", "''"},
		{"plain", "'plain'"},
		{"it's", "'it''s'"},
		{"$env:USERNAME $(whoami) `n \"x\"", "'$env:USERNAME $(whoami) `n \"x\"'"},
		{"x'; Remove-Item C:\\ -Recurse -Force; '", "'x''; Remove-Item C:\\ -Recurse -Force; '''"},
		{"a\u2018b\u2019c\u201Ad\u201Be", "'a\u2018\u2018b\u2019\u2019c\u201A\u201Ad\u201B\u201Be'"},
	}
	for _, tc := range tcs {
		suite.Equal(tc.expected, QuotePwshString(tc.input), "input: %q", tc.input)
	}
}

// isPwshSingleQuote reports whether r is treated as a single quote by PowerShell.
func isPwshSingleQuote(r rune) bool {
	return r == '\'' || r == '\u2018' || r == '\u2019' || r == '\u201A' || r == '\u201B'
}

// FuzzQuotePwshString checks that the quoted output is a single, closed PowerShell
// single-quoted string literal that decodes back to the input.
func FuzzQuotePwshString(f *testing.F) {
	for _, s := range []string{"", "a", "'", "''", "x'; Remove-Item C:\\; '", "\u2019; calc; \u2018"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		q := []rune(QuotePwshString(s))
		if len(q) < 2 || q[0] != '\'' || q[len(q)-1] != '\'' {
			t.Fatalf("not wrapped in single quotes: %q", string(q))
		}
		// Tokenize like PowerShell: inside the literal, a quote must be followed by another quote.
		var decoded []rune
		body := q[1 : len(q)-1]
		for i := 0; i < len(body); i++ {
			if isPwshSingleQuote(body[i]) {
				if i+1 >= len(body) || !isPwshSingleQuote(body[i+1]) {
					t.Fatalf("literal terminated early in %q", string(q))
				}
				i++
			}
			decoded = append(decoded, body[i])
		}
		if string(decoded) != string([]rune(s)) {
			t.Fatalf("round trip mismatch: got %q want %q", string(decoded), s)
		}
	})
}
