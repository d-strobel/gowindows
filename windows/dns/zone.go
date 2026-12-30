package dns

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"strings"

	"github.com/d-strobel/gowindows/v2/internal/parsing"

	"github.com/d-strobel/gowindows/v2/winerror"
)

// Zone represents a Windows DNS server zone with its properties.
// Windows may return null for optional server lists and string properties; those
// values are represented as nil slices or empty strings.
type Zone struct {
	NotifyServers                     []netip.Addr `json:"NotifyServers"`
	SecondaryServers                  []netip.Addr `json:"SecondaryServers"`
	AllowedDcForNsRecordsAutoCreation []netip.Addr `json:"AllowedDcForNsRecordsAutoCreation"`
	DistinguishedName                 string       `json:"DistinguishedName"`
	IsAutoCreated                     bool         `json:"IsAutoCreated"`
	IsDsIntegrated                    bool         `json:"IsDsIntegrated"`
	IsPaused                          bool         `json:"IsPaused"`
	IsReadOnly                        bool         `json:"IsReadOnly"`
	IsReverseLookupZone               bool         `json:"IsReverseLookupZone"`
	IsShutdown                        bool         `json:"IsShutdown"`
	ZoneName                          string       `json:"ZoneName"`
	ZoneType                          string       `json:"ZoneType"`
	DirectoryPartitionName            string       `json:"DirectoryPartitionName"`
	DynamicUpdate                     string       `json:"DynamicUpdate"`
	IgnorePolicies                    bool         `json:"IgnorePolicies"`
	IsSigned                          bool         `json:"IsSigned"`
	IsWinsEnabled                     bool         `json:"IsWinsEnabled"`
	Notify                            string       `json:"Notify"`
	ReplicationScope                  string       `json:"ReplicationScope"`
	SecureSecondaries                 string       `json:"SecureSecondaries"`
	ZoneFile                          string       `json:"ZoneFile"`
}

// zoneSelect converts the server lists of a zone into comma separated strings.
// ConvertTo-Json would otherwise drop IPv6 addresses and change the shape with the number of servers.
const zoneSelect = "Select-Object -Property DistinguishedName,IsAutoCreated,IsDsIntegrated,IsPaused,IsReadOnly,IsReverseLookupZone,IsShutdown," +
	"ZoneName,ZoneType,DirectoryPartitionName,DynamicUpdate,IgnorePolicies,IsSigned,IsWinsEnabled,Notify,ReplicationScope," +
	"SecureSecondaries,ZoneFile," +
	"@{n='NotifyServers';e={$_.NotifyServers.IPAddressToString -join ','}}," +
	"@{n='SecondaryServers';e={$_.SecondaryServers.IPAddressToString -join ','}}," +
	"@{n='AllowedDcForNsRecordsAutoCreation';e={$_.AllowedDcForNsRecordsAutoCreation.IPAddressToString -join ','}}"

// joinedAddresses unmarshals a comma separated list of IP addresses.
type joinedAddresses []netip.Addr

// UnmarshalJSON implements the json.Unmarshaler interface.
func (a *joinedAddresses) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}

	if s == "" {
		return nil
	}

	for _, v := range strings.Split(s, ",") {
		addr, err := netip.ParseAddr(v)
		if err != nil {
			return err
		}
		*a = append(*a, addr)
	}

	return nil
}

// zoneObject contains the unmarshaled json of the powershell zone object.
type zoneObject struct {
	Zone
	NotifyServers                     joinedAddresses `json:"NotifyServers"`
	SecondaryServers                  joinedAddresses `json:"SecondaryServers"`
	AllowedDcForNsRecordsAutoCreation joinedAddresses `json:"AllowedDcForNsRecordsAutoCreation"`
}

// convert returns the Zone object.
func (o zoneObject) convert() Zone {
	z := o.Zone
	z.NotifyServers = o.NotifyServers
	z.SecondaryServers = o.SecondaryServers
	z.AllowedDcForNsRecordsAutoCreation = o.AllowedDcForNsRecordsAutoCreation
	return z
}

// ZoneReadParams represents parameters for the ZoneRead function.
type ZoneReadParams struct {
	// Specifies the name of the zone.
	Name string
}

// pwshCommand returns the PowerShell command to read a local group by SID or Name.
func (params ZoneReadParams) pwshCommand() string {
	// Base command
	cmd := []string{"Get-DnsServerZone"}

	// Add parameters
	cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))

	cmd = append(cmd, "|", zoneSelect, "| ConvertTo-Json -Compress")
	return strings.Join(cmd, " ")
}

// ZoneRead gets a DNS server zone by Name and returns a Zone object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) ZoneRead(ctx context.Context, params ZoneReadParams) (Zone, error) {
	var z Zone
	var o zoneObject

	// Assert needed parameters
	if params.Name == "" {
		return z, errors.New("windows.dns.server.ZoneRead: zone parameter 'Name' must be set")
	}

	// We want to retrieve exactly one zone.
	if strings.Contains(params.Name, "*") {
		return z, errors.New("windows.dns.server.ZoneRead: zone parameter 'Name' does not allow wildcards")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return z, winerror.Errorf(cmd, "windows.dns.server.ZoneRead: %w", err)
	}
	return o.convert(), nil
}

// ZoneList gets all DNS server zones returns a list of Zone objects.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) ZoneList(ctx context.Context) ([]Zone, error) {
	var z []Zone
	var o []zoneObject

	// Run command
	cmd := "ConvertTo-Json -InputObject @(Get-DnsServerZone | " + zoneSelect + ") -Compress"
	if err := run(ctx, c, cmd, &o); err != nil {
		return z, winerror.Errorf(cmd, "windows.dns.server.ZoneList: %w", err)
	}
	z = make([]Zone, len(o))
	for i := range o {
		z[i] = o[i].convert()
	}
	return z, nil
}
