// Package pwshtest contains test helpers for the PowerShell command builders.
package pwshtest

import (
	"reflect"
	"strings"
	"testing"

	"github.com/d-strobel/gowindows/v2/internal/parsing"
)

// marker is part of every payload, it must only show up inside of quoted strings.
const marker = "Remove-Item"

// Fill sets every string field of the struct that params points to with a value
// that tries to break out of a PowerShell string. It returns the values.
func Fill(params any) []string {
	var payloads []string

	v := reflect.ValueOf(params).Elem()
	for i := range v.NumField() {
		f := v.Field(i)
		payload := v.Type().Field(i).Name + `'; ` + marker + ` x; ‘’‚‛ "$(` + marker + `)` + "`"

		switch {
		case f.Kind() == reflect.String:
			f.SetString(payload)
		case f.Kind() == reflect.Pointer && f.Type().Elem().Kind() == reflect.String:
			f.Set(reflect.New(f.Type().Elem()))
			f.Elem().SetString(payload)
		default:
			continue
		}
		payloads = append(payloads, payload)
	}

	return payloads
}

// AssertQuoted fails the test if any of the payloads is not quoted in cmd.
func AssertQuoted(t testing.TB, cmd string, payloads []string) {
	t.Helper()

	rest := cmd
	for _, p := range payloads {
		rest = strings.ReplaceAll(rest, parsing.QuotePwshString(p), "")
	}

	if strings.Contains(rest, marker) {
		t.Errorf("unquoted input in command: %s", cmd)
	}
	if len(payloads) > 0 && rest == cmd {
		t.Errorf("no input in command: %s", cmd)
	}
}
