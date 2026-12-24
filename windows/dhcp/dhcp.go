// Package dhcp provides a Go library for handling Windows DHCP Server resources.
// The functions are related to the Powershell DhcpServer cmdlets provided by Windows.
//
// https://learn.microsoft.com/en-us/powershell/module/dhcpserver/?view=windowsserver2022-ps
package dhcp

import (
	"context"
	"encoding/json"
	"net/netip"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/d-strobel/gowindows/v2/internal/pwsh"
)

// addressString is used to unmarshal the JSON output of an IP address object represented by a string.
type addressString struct {
	Address netip.Addr `json:"IPAddressToString"`
}

// ipv4List is used to unmarshal IPv4 address objects represented by bytes.
// Depending on the number of addresses the output is a single object, an array or
// an object with the array in the field "value".
type ipv4List []netip.Addr

// UnmarshalJSON implements the json.Unmarshaler interface.
func (l *ipv4List) UnmarshalJSON(b []byte) error {
	type address struct {
		Address *parsing.CimIpAddress `json:"Address"`
		Value   json.RawMessage       `json:"value"`
	}

	var list []address
	if len(b) > 0 && b[0] == '[' {
		if err := json.Unmarshal(b, &list); err != nil {
			return err
		}
	} else {
		var a address
		if err := json.Unmarshal(b, &a); err != nil {
			return err
		}
		if a.Value != nil {
			return l.UnmarshalJSON(a.Value)
		}
		list = []address{a}
	}

	for _, a := range list {
		if a.Address != nil {
			*l = append(*l, a.Address.Addr)
		}
	}

	return nil
}

// Client represents a client for handling DHCP server functions.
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

// run runs a PowerShell command and unmarshals the output into v, see pwsh.Run.
func run(ctx context.Context, c *Client, cmd string, v any) error {
	return pwsh.Run(ctx, c.Connection, c.decodeCLIXMLErr, cmd, v)
}
