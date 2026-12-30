package dns

import (
	"context"
	"errors"
	"fmt"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"strings"
	"time"

	"github.com/d-strobel/gowindows/v2/winerror"
)

// RecordCNAME represents a DNS CName-Record.
type RecordCNAME struct {
	DistinguishedName string
	Name              string
	CNAME             string
	// Timestamp is nil for static records that do not age.
	Timestamp  *time.Time
	TimeToLive time.Duration
}

// convertOutput converts the unmarshaled JSON output from the recordObject to a RecordCNAME object.
func (r *RecordCNAME) convertOutput(o recordObject) {
	r.DistinguishedName = o.DistinguishedName
	r.Name = o.Name
	r.Timestamp = o.Timestamp.TimePtr()
	r.TimeToLive = o.TimeToLive.Duration
	r.CNAME = o.RecordData.CimInstanceProperties["HostNameAlias"]
}

// RecordCNAMEReadParams represents parameters for the CName-Record read function.
type RecordCNAMEReadParams struct {
	// Specifies the name of the Record.
	Name string

	// Specifies the zone in which the record is located.
	Zone string
}

// pwshCommand returns the PowerShell command to read a CName-Record.
func (params RecordCNAMEReadParams) pwshCommand() string {
	// Base command
	cmd := []string{"Get-DnsServerResourceRecord -RRType 'CName' -Node"}

	// Add parameters
	cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	cmd = append(cmd, fmt.Sprintf("-ZoneName %s", parsing.QuotePwshString(params.Zone)))

	// Ensure Json Output
	cmd = append(cmd, "| ConvertTo-Json -Compress")
	return strings.Join(cmd, " ")
}

// RecordCNAMERead gets a CName-Record. It returns a RecordCNAME object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) RecordCNAMERead(ctx context.Context, params RecordCNAMEReadParams) (RecordCNAME, error) {
	var r RecordCNAME
	var o recordObject

	// Assert needed parameters
	if params.Name == "" || params.Zone == "" {
		return r, errors.New("windows.dns.RecordCNAMERead: record parameters 'Name' and 'Zone' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return r, winerror.Errorf(cmd, "windows.dns.RecordCNAMERead: %w", err)
	}

	// Convert the output to a RecordCNAME object.
	r.convertOutput(o)

	return r, nil
}

// RecordCNAMECreateParams represents parameters for the CName-Record create function.
type RecordCNAMECreateParams struct {
	// Specifies the name of the Record.
	Name string

	// Specifies the zone in which the record is located.
	Zone string

	// Specifies the CName of the record.
	CNAME string

	// Specifies the time to live (TTL) of the record in seconds.
	// If not provided, the default is 86400 seconds.
	// A TTL of 0 is not allowed.
	TimeToLive time.Duration
}

// pwshCommand returns the PowerShell command to create a new CName-Record.
func (params RecordCNAMECreateParams) pwshCommand() string {
	// Base command
	cmd := []string{"Add-DnsServerResourceRecordCName -AllowUpdateAny:$false -AgeRecord:$false -Confirm:$false -PassThru"}

	// Add parameters
	cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	cmd = append(cmd, fmt.Sprintf("-ZoneName %s", parsing.QuotePwshString(params.Zone)))
	cmd = append(cmd, fmt.Sprintf("-HostNameAlias %s", parsing.QuotePwshString(params.CNAME)))

	// Set default TTL if not provided.
	// New-TimeSpan only allows int32 values.
	// https://learn.microsoft.com/de-de/powershell/module/microsoft.powershell.utility/new-timespan?view=powershell-7.4
	if params.TimeToLive == 0 {
		params.TimeToLive = defaultTimeToLive
	}
	seconds := int32(params.TimeToLive.Round(time.Second).Seconds())
	cmd = append(cmd, fmt.Sprintf("-TimeToLive %s", fmt.Sprintf("$(New-TimeSpan -Seconds %d)", seconds)))

	// Join the command and ensure Json Output
	cmd = append(cmd, "| ConvertTo-Json -Compress")

	return strings.Join(cmd, " ")
}

// RecordCNAMECreate creates a CName-Record. It returns a RecordCNAME object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) RecordCNAMECreate(ctx context.Context, params RecordCNAMECreateParams) (RecordCNAME, error) {
	var r RecordCNAME
	var o recordObject

	// Assert needed parameters
	if params.Name == "" || params.Zone == "" || params.CNAME == "" {
		return r, errors.New("windows.dns.RecordCNAMECreate: record parameters 'Name', 'Zone' and 'CNAME' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return r, winerror.Errorf(cmd, "windows.dns.RecordCNAMECreate: %w", err)
	}

	// Convert the output to a RecordCNAME object.
	r.convertOutput(o)

	return r, nil
}

// RecordCNAMEUpdateParams represents parameters for the CName-Record update function.
// The CName and TimeToLive can be updated.
type RecordCNAMEUpdateParams struct {
	// Specifies the name of the Record.
	Name string

	// Specifies the zone in which the record is located.
	Zone string

	// Specifies the CName of the record.
	CNAME string

	// Specifies the time to live (TTL) of the record in seconds.
	// Nil leaves it unchanged, a TTL of 0 is not allowed.
	TimeToLive *time.Duration
}

// pwshCommand returns the PowerShell command to update a CName-Record.
func (params RecordCNAMEUpdateParams) pwshCommand() string {
	// Get command
	cmd := []string{"$r=Get-DnsServerResourceRecord -RRType 'CName' -Node"}
	cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	cmd = append(cmd, fmt.Sprintf("-ZoneName %s", parsing.QuotePwshString(params.Zone)))

	// Add logic for handling TTL and CName update.
	cmd = append(cmd, ";$n=[ciminstance]::new($r)")
	if params.TimeToLive != nil {
		// New-TimeSpan only allows int32 values.
		// https://learn.microsoft.com/de-de/powershell/module/microsoft.powershell.utility/new-timespan?view=powershell-7.4
		seconds := int32(params.TimeToLive.Round(time.Second).Seconds())
		cmd = append(cmd, fmt.Sprintf(";$n.TimeToLive=New-TimeSpan -Seconds %d", seconds))
	}
	cmd = append(cmd, fmt.Sprintf(";$n.RecordData.HostNameAlias=%s", parsing.QuotePwshString(params.CNAME)))
	cmd = append(cmd, fmt.Sprintf(";Set-DnsServerResourceRecord -OldInputObject $r -NewInputObject $n -ZoneName %s -PassThru", parsing.QuotePwshString(params.Zone)))

	// Ensure Json Output
	cmd = append(cmd, "| ConvertTo-Json -Compress")

	// Return the full command.
	return strings.Join(cmd, " ")
}

// RecordCNAMEUpdate updates a CName-Record. It returns a RecordCNAME object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) RecordCNAMEUpdate(ctx context.Context, params RecordCNAMEUpdateParams) (RecordCNAME, error) {
	var r RecordCNAME
	var o recordObject

	// Assert needed parameters
	if params.Name == "" || params.Zone == "" || params.CNAME == "" {
		return r, errors.New("windows.dns.RecordCNAMEUpdate: record parameters 'Name', 'Zone' and 'CNAME' must be set")
	}
	if params.TimeToLive != nil && *params.TimeToLive == 0 {
		return r, errors.New("windows.dns.RecordCNAMEUpdate: record parameter 'TimeToLive' must not be zero")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return r, winerror.Errorf(cmd, "windows.dns.RecordCNAMEUpdate: %w", err)
	}

	// Convert the output to a RecordCNAME object.
	r.convertOutput(o)

	return r, nil
}

// RecordCNAMEDeleteParams represents parameters for the CName-Record delete function.
type RecordCNAMEDeleteParams struct {
	// Specifies the name of the Record.
	Name string

	// Specifies the zone in which the record is located.
	Zone string
}

// pwshCommand returns the PowerShell command to delete a CName-Record.
func (params RecordCNAMEDeleteParams) pwshCommand() string {
	// Base command
	return fmt.Sprintf("Remove-DnsServerResourceRecord -RRType 'CName' -Force -Name %s -ZoneName %s", parsing.QuotePwshString(params.Name), parsing.QuotePwshString(params.Zone))
}

// RecordCNAMEDelete deletes a CName-Record.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) RecordCNAMEDelete(ctx context.Context, params RecordCNAMEDeleteParams) error {
	var o recordObject

	// Assert needed parameters
	if params.Name == "" || params.Zone == "" {
		return errors.New("windows.dns.RecordCNAMEDelete: record parameters 'Name' and 'Zone' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return winerror.Errorf(cmd, "windows.dns.RecordCNAMEDelete: %w", err)
	}

	return nil
}
