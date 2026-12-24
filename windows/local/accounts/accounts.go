// Package accounts provides a Go library for handling local Windows accounts.
// The functions are related to the Powershell local accounts cmdlets provided by Windows.
//
// https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.localaccounts/?view=powershell-5.1
package accounts

import (
	"context"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/d-strobel/gowindows/v2/internal/pwsh"
)

// Client represents a client for handling local Windows functions.
type Client struct {
	// Connection represents a connection.Connection object.
	Connection connection.Connection

	// decodeCLIXMLErr represents a function that decodes a CLIXML error and returns aa  human readable string.
	decodeCLIXMLErr func(string) (string, error)
}

// NewClient returns a new instance of the Client.
func NewClient(conn connection.Connection) *Client {
	return NewClientWithParser(conn, parsing.DecodeCLIXMLErr)
}

// NewClientWithParser returns a new instance of the Client.
// It requires a connection and parsing as input parameters.
func NewClientWithParser(conn connection.Connection, parsing func(string) (string, error)) *Client {
	return &Client{Connection: conn, decodeCLIXMLErr: parsing}
}

// sidObject contains the unmarshaled json of the powershell SID object.
type sidObject struct {
	Value string `json:"Value"`
}

// run runs a PowerShell command and unmarshals the output into v, see pwsh.Run.
func run(ctx context.Context, c *Client, cmd string, v any) error {
	return pwsh.Run(ctx, c.Connection, c.decodeCLIXMLErr, cmd, v)
}
