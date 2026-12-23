// Package dhcp provides a Go library for handling Windows DHCP Server resources.
// The functions are related to the Powershell DhcpServer cmdlets provided by Windows.
//
// https://learn.microsoft.com/en-us/powershell/module/dhcpserver/?view=windowsserver2022-ps
package dhcp

import (
	"context"
	"net/netip"

	"github.com/d-strobel/gowindows/connection"
	"github.com/d-strobel/gowindows/internal/pwsh"
	"github.com/d-strobel/gowindows/parsing"
)

// addressString is used to unmarshal the JSON output of an IP address object represented by a string.
type addressString struct {
	Address netip.Addr `json:"IPAddressToString"`
}

// addressBytes is used to unmarshal the JSON output of an IP address object represented by bytes.
type addressBytes struct {
	Address parsing.CimIpAddress `json:"Address"`
}

// scopeIdVal represents a scopeId object for the IPv4 failover JSON unmarshal.
// The output here differs from the typical scopeId output. Therefore we made a new type of it.
type scopeIdVal struct {
	Value []addressBytes `json:"value"`
}

// Client represents a client for handling DHCP server functions.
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

// run runs a PowerShell command and unmarshals the output into v, see pwsh.Run.
func run(ctx context.Context, c *Client, cmd string, v any) error {
	return pwsh.Run(ctx, c.Connection, c.decodeCliXmlErr, cmd, v)
}
