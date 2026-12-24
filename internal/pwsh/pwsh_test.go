package pwsh

import (
	"context"
	"errors"
	"testing"

	"github.com/d-strobel/gowindows/v2/connection"
	mockConnection "github.com/d-strobel/gowindows/v2/connection/mocks"
	"github.com/stretchr/testify/assert"
)

func TestRun(t *testing.T) {
	errConn := errors.New("connection error")
	errDecode := errors.New("decode error")

	tests := []struct {
		name      string
		result    connection.CmdResult
		connErr   error
		decodeErr error
		want      []string
		wantErr   string
	}{
		{name: "unmarshals stdout", result: connection.CmdResult{StdOut: `["a","b"]`}, want: []string{"a", "b"}},
		{name: "no output", result: connection.CmdResult{}},
		{name: "connection error", connErr: errConn, wantErr: "connection error"},
		{name: "decode error", result: connection.CmdResult{StdErr: "x"}, decodeErr: errDecode, wantErr: "decode error"},
		{name: "error record on stderr", result: connection.CmdResult{StdErr: "boom", StdOut: `["a"]`}, wantErr: "boom"},
		{name: "exit code without stderr", result: connection.CmdResult{ExitCode: 1}, wantErr: "command failed with exit code 1"},
		{name: "invalid json", result: connection.CmdResult{StdOut: `{`}, wantErr: "unexpected end of JSON input"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			conn := mockConnection.NewMockConnection(t)
			conn.EXPECT().RunWithPowershell(ctx, "cmd").Return(tt.result, tt.connErr)
			decode := func(s string) (string, error) { return s, tt.decodeErr }

			var got []string
			err := Run(ctx, conn, decode, "cmd", &got)

			if tt.wantErr != "" {
				assert.EqualError(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
