// Package dns provides a Go library for handling Windows DNS Server.
// The functions are related to the Powershell dns server cmdlets provided by Windows.
//
// https://learn.microsoft.com/en-us/powershell/module/dnsserver/?view=windowsserver2022-ps
package dns

import (
	"context"
	"time"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/d-strobel/gowindows/v2/internal/pwsh"
)

// Default Windows DNS TTL.
// https://learn.microsoft.com/en-us/windows/win32/ad/configuration-of-ttl-limits?source=recommendations
var defaultTimeToLive time.Duration = time.Second * 86400

// recordObject contains the unmarshaled json of the powershell record object.
type recordObject struct {
	DistinguishedName string                  `json:"DistinguishedName"`
	Name              string                  `json:"HostName"`
	RecordData        recordRecordData        `json:"RecordData"`
	RecordType        string                  `json:"RecordType"`
	Timestamp         parsing.DotnetTime      `json:"Timestamp"`
	Type              int8                    `json:"Type"`
	TimeToLive        parsing.CimTimeDuration `json:"TimeToLive"`
}
type recordRecordData struct {
	CimInstanceProperties parsing.CimClassKeyVal `json:"CimInstanceProperties"`
}

// Client represents a client for handling DNS server functions.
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
