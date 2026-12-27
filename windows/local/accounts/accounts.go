// Package accounts provides a Go library for handling local Windows accounts.
// The functions are related to the Powershell local accounts cmdlets provided by Windows.
//
// https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.localaccounts/?view=powershell-5.1
package accounts

import (
	"context"
	"strings"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/d-strobel/gowindows/v2/internal/pwsh"
)

// Client represents a client for handling local Windows functions.
type Client struct {
	// Connection runs the commands. It is exported so it can be closed.
	Connection connection.Connection

	// decodeCLIXMLErr represents a function that decodes a CLIXML error and returns a human readable string.
	decodeCLIXMLErr func(string) (string, error)
}

// NewClient returns a new instance of the Client.
func NewClient(conn connection.Connection) *Client {
	return &Client{Connection: conn, decodeCLIXMLErr: parsing.DecodeCLIXMLErr}
}

// sidObject contains the unmarshaled json of the powershell SID object.
type sidObject struct {
	Value string `json:"Value"`
}

// hasWildcard reports whether a name contains a wildcard of the read cmdlets.
// None of these characters is valid in a user or group name.
func hasWildcard(name string) bool {
	return strings.ContainsAny(name, "*?[]")
}

// run runs a PowerShell command and unmarshals the output into v, see pwsh.Run.
func run(ctx context.Context, c *Client, cmd string, v any) error {
	return pwsh.Run(ctx, c.Connection, c.decodeCLIXMLErr, cmd, v)
}
