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

// RecordPTR represents a DNS PTR-Record.
type RecordPTR struct {
	DistinguishedName string
	Name              string
	PTR               string
	// Timestamp is nil for static records that do not age.
	Timestamp  *time.Time
	TimeToLive time.Duration
}

// convertOutput converts the unmarshaled JSON output from the recordObject to a RecordPTR object.
func (r *RecordPTR) convertOutput(o recordObject) {
	r.DistinguishedName = o.DistinguishedName
	r.Name = o.Name
	r.Timestamp = o.Timestamp.TimePtr()
	r.TimeToLive = o.TimeToLive.Duration
	r.PTR = o.RecordData.CimInstanceProperties["PtrDomainName"]
}

// pwshGetRecordPTR returns the PowerShell command to read the only PTR-Record of a name into $r.
// DNS permits several PTR-Records per name, which is not supported.
func pwshGetRecordPTR(name, zone string) string {
	return fmt.Sprintf("$r=@(Get-DnsServerResourceRecord -RRType 'PTR' -Node -Name %s -ZoneName %s)"+
		" ;if($r.Count -gt 1){Write-Error -Category InvalidResult -ErrorId 'MultiplePTRRecords' -Message 'multiple PTR records found'}"+
		" ;$r=$r[0]",
		parsing.QuotePwshString(name), parsing.QuotePwshString(zone))
}

// RecordPTRReadParams represents parameters for the PTR-Record read function.
type RecordPTRReadParams struct {
	// Specifies the name of the Record.
	Name string

	// Specifies the zone in which the record is located.
	Zone string
}

// pwshCommand returns the PowerShell command to read a PTR-Record.
func (params RecordPTRReadParams) pwshCommand() string {
	return pwshGetRecordPTR(params.Name, params.Zone) + " ;$r | ConvertTo-Json -Compress"
}

// RecordPTRRead gets a PTR-Record. It returns a RecordPTR object.
// It fails with the WinError.ErrorID "MultiplePTRRecords" if the name has more than one PTR-Record.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) RecordPTRRead(ctx context.Context, params RecordPTRReadParams) (RecordPTR, error) {
	var r RecordPTR
	var o recordObject

	// Assert needed parameters
	if params.Name == "" || params.Zone == "" {
		return r, errors.New("windows.dns.RecordPTRRead: record parameters 'Name' and 'Zone' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return r, winerror.Errorf(cmd, "windows.dns.RecordPTRRead: %w", err)
	}

	// Convert the output to a RecordPTR object.
	r.convertOutput(o)

	return r, nil
}

// RecordPTRCreateParams represents parameters for the PTR-Record create function.
type RecordPTRCreateParams struct {
	// Specifies the name of the Record.
	Name string

	// Specifies the zone in which the record is located.
	Zone string

	// Specifies the canonical name this record will point to.
	PTR string

	// Specifies the time to live (TTL) of the record in seconds.
	// If not provided, the default is 86400 seconds.
	// A TTL of 0 is not allowed.
	TimeToLive time.Duration
}

// pwshCommand returns the PowerShell command to create a new PTR-Record.
func (params RecordPTRCreateParams) pwshCommand() string {
	// Windows adds further PTR-Records to an existing name, so check for one first.
	cmd := []string{fmt.Sprintf("if(Get-DnsServerResourceRecord -RRType 'PTR' -Node -Name %s -ZoneName %s -ErrorAction SilentlyContinue)"+
		"{Write-Error -Category ResourceExists -ErrorId 'PTRRecordExists' -Message 'a PTR record already exists'} ;",
		parsing.QuotePwshString(params.Name), parsing.QuotePwshString(params.Zone))}
	cmd = append(cmd, "Add-DnsServerResourceRecordPTR -AllowUpdateAny:$false -AgeRecord:$false -Confirm:$false -PassThru")

	// Add parameters
	cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	cmd = append(cmd, fmt.Sprintf("-ZoneName %s", parsing.QuotePwshString(params.Zone)))
	cmd = append(cmd, fmt.Sprintf("-PtrDomainName %s", parsing.QuotePwshString(params.PTR)))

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

// RecordPTRCreate creates a PTR-Record. It returns a RecordPTR object.
// It fails with winerror.ErrAlreadyExists if the name already has a PTR-Record.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) RecordPTRCreate(ctx context.Context, params RecordPTRCreateParams) (RecordPTR, error) {
	var r RecordPTR
	var o recordObject

	// Assert needed parameters
	if params.Name == "" || params.Zone == "" || params.PTR == "" {
		return r, errors.New("windows.dns.RecordPTRCreate: record parameters 'Name', 'Zone' and 'PTR' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return r, winerror.Errorf(cmd, "windows.dns.RecordPTRCreate: %w", err)
	}

	// Convert the output to a RecordPTR object.
	r.convertOutput(o)

	return r, nil
}

// RecordPTRUpdateParams represents parameters for the PTR-Record update function.
// The PTR and TimeToLive can be updated.
type RecordPTRUpdateParams struct {
	// Specifies the name of the Record.
	Name string

	// Specifies the zone in which the record is located.
	Zone string

	// Specifies the canonical name this record will point to.
	PTR string

	// Specifies the time to live (TTL) of the record in seconds.
	// Nil leaves it unchanged, a TTL of 0 is not allowed.
	TimeToLive *time.Duration
}

// pwshCommand returns the PowerShell command to update a PTR-Record.
func (params RecordPTRUpdateParams) pwshCommand() string {
	// Get command
	cmd := []string{pwshGetRecordPTR(params.Name, params.Zone)}

	// Add logic for handling TTL and PTR update.
	cmd = append(cmd, ";$n=[ciminstance]::new($r)")
	if params.TimeToLive != nil {
		// New-TimeSpan only allows int32 values.
		// https://learn.microsoft.com/de-de/powershell/module/microsoft.powershell.utility/new-timespan?view=powershell-7.4
		seconds := int32(params.TimeToLive.Round(time.Second).Seconds())
		cmd = append(cmd, fmt.Sprintf(";$n.TimeToLive=New-TimeSpan -Seconds %d", seconds))
	}
	cmd = append(cmd, fmt.Sprintf(";$n.RecordData.PtrDomainName=%s", parsing.QuotePwshString(params.PTR)))
	cmd = append(cmd, fmt.Sprintf(";Set-DnsServerResourceRecord -OldInputObject $r -NewInputObject $n -ZoneName %s -PassThru", parsing.QuotePwshString(params.Zone)))

	// Ensure Json Output
	cmd = append(cmd, "| ConvertTo-Json -Compress")

	// Return the full command.
	return strings.Join(cmd, " ")
}

// RecordPTRUpdate updates a PTR-Record. It returns a RecordPTR object.
// It changes nothing and fails with the WinError.ErrorID "MultiplePTRRecords"
// if the name has more than one PTR-Record.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) RecordPTRUpdate(ctx context.Context, params RecordPTRUpdateParams) (RecordPTR, error) {
	var r RecordPTR
	var o recordObject

	// Assert needed parameters
	if params.Name == "" || params.Zone == "" || params.PTR == "" {
		return r, errors.New("windows.dns.RecordPTRUpdate: record parameters 'Name', 'Zone' and 'PTR' must be set")
	}
	if params.TimeToLive != nil && *params.TimeToLive == 0 {
		return r, errors.New("windows.dns.RecordPTRUpdate: record parameter 'TimeToLive' must not be zero")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return r, winerror.Errorf(cmd, "windows.dns.RecordPTRUpdate: %w", err)
	}

	// Convert the output to a RecordPTR object.
	r.convertOutput(o)

	return r, nil
}

// RecordPTRDeleteParams represents parameters for the PTR-Record delete function.
type RecordPTRDeleteParams struct {
	// Specifies the name of the Record.
	Name string

	// Specifies the zone in which the record is located.
	Zone string
}

// pwshCommand returns the PowerShell command to delete a PTR-Record.
func (params RecordPTRDeleteParams) pwshCommand() string {
	// Base command
	return fmt.Sprintf("Remove-DnsServerResourceRecord -RRType 'PTR' -Force -Name %s -ZoneName %s", parsing.QuotePwshString(params.Name), parsing.QuotePwshString(params.Zone))
}

// RecordPTRDelete deletes all PTR-Records of the name.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) RecordPTRDelete(ctx context.Context, params RecordPTRDeleteParams) error {
	var o recordObject

	// Assert needed parameters
	if params.Name == "" || params.Zone == "" {
		return errors.New("windows.dns.RecordPTRDelete: record parameters 'Name' and 'Zone' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return winerror.Errorf(cmd, "windows.dns.RecordPTRDelete: %w", err)
	}

	return nil
}
