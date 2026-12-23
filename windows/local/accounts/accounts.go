// Package accounts provides a Go library for handling local Windows accounts.
// The functions are related to the Powershell local accounts cmdlets provided by Windows.
//
// https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.localaccounts/?view=powershell-5.1
package accounts

import (
	"context"

	"github.com/d-strobel/gowindows/connection"
	"github.com/d-strobel/gowindows/internal/pwsh"
	"github.com/d-strobel/gowindows/parsing"
)

// Client represents a client for handling local Windows functions.
type Client struct {
	// Connection represents a connection.Connection object.
	Connection connection.Connection

	// decodeCliXmlErr represents a function that decodes a CLIXML error and returns aa  human readable string.
	decodeCliXmlErr func(string) (string, error)
}

// NewClient returns a new instance of the Client.
func NewClient(conn connection.Connection) *Client {
	return NewClientWithParser(conn, parsing.DecodeCliXmlErr)
}

// NewClientWithParser returns a new instance of the Client.
// It requires a connection and parsing as input parameters.
func NewClientWithParser(conn connection.Connection, parsing func(string) (string, error)) *Client {
	return &Client{Connection: conn, decodeCliXmlErr: parsing}
}

// SID represents the Security Identifier (SID) of a security principal.
// The Value field contains the actual SID value.
type SID struct {
	Value string `json:"Value"`
}

// run runs a PowerShell command and unmarshals the output into v, see pwsh.Run.
func run(ctx context.Context, c *Client, cmd string, v any) error {
	return pwsh.Run(ctx, c.Connection, c.decodeCliXmlErr, cmd, v)
}
