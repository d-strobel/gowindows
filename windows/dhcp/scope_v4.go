package dhcp

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/d-strobel/gowindows/v2/winerror"
)

const (
	defaultScopeLeaseDuration   = 8 * 24 * time.Hour
	defaultScopeMaxBootpClients = 1<<32 - 1
	defaultScopeType            = "Dhcp"
)

// ScopeV4 represents an IPv4 DHCP scope.
type ScopeV4 struct {
	Name             string        `json:"Name"`
	Description      string        `json:"Description"`
	ScopeId          netip.Addr    `json:"ScopeId"`
	StartRange       netip.Addr    `json:"StartRange"`
	EndRange         netip.Addr    `json:"EndRange"`
	SubnetMask       netip.Addr    `json:"SubnetMask"`
	State            string        `json:"State"`
	MaxBootpClients  uint32        `json:"MaxBootpClients"`
	ActivatePolicies bool          `json:"ActivatePolicies"`
	NapEnable        bool          `json:"NapEnable"`
	NapProfile       string        `json:"NapProfile"`
	Delay            uint16        `json:"Delay"`
	LeaseDuration    time.Duration `json:"LeaseDuration"`
}

// scopeV4Object contains the unmarshaled json of the powershell ScopeV4 object.
type scopeV4Object struct {
	ScopeV4
	ScopeId       addressString           `json:"ScopeId"`
	StartRange    addressString           `json:"StartRange"`
	EndRange      addressString           `json:"EndRange"`
	SubnetMask    addressString           `json:"SubnetMask"`
	LeaseDuration parsing.CimTimeDuration `json:"LeaseDuration"`
}

// convert returns the ScopeV4 object.
func (o scopeV4Object) convert() ScopeV4 {
	v := o.ScopeV4
	v.ScopeId = o.ScopeId.Address
	v.StartRange = o.StartRange.Address
	v.EndRange = o.EndRange.Address
	v.SubnetMask = o.SubnetMask.Address
	v.LeaseDuration = o.LeaseDuration.Duration
	return v
}

// ScopeV4ReadParams represents parameters for the scope read function.
type ScopeV4ReadParams struct {
	// Specify the ID of the scope.
	// This is the scopes network address, e.g. 192.168.10.0.
	ScopeId netip.Addr
}

// pwshCommand returns the PowerShell command to read a DHCP scope.
func (params ScopeV4ReadParams) pwshCommand() string {
	// Base command
	return fmt.Sprintf("Get-DhcpServerv4Scope -ScopeId %s | ConvertTo-Json -Compress", parsing.QuotePwshString(params.ScopeId.String()))
}

// ScopeV4Read gets a DHCP scope. It returns a ScopeV4 object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) ScopeV4Read(ctx context.Context, params ScopeV4ReadParams) (ScopeV4, error) {
	var s ScopeV4
	var o scopeV4Object

	// Assert needed parameters
	if !params.ScopeId.Is4() {
		return s, errors.New("windows.dhcp.ScopeV4Read: scope parameter 'ScopeId' must be an IPv4 network address")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return s, winerror.Errorf(cmd, "windows.dhcp.ScopeV4Read: %w", err)
	}

	s = o.convert()

	return s, nil
}

// ScopeV4CreateParams represents parameters for the scope create function.
type ScopeV4CreateParams struct {
	// Specifies the enabled state of the policy enforcement on the scope that is added.
	// Nil uses the library default, which is true.
	ActivatePolicies *bool

	// Specifies the number of milliseconds by which the DHCP server service should wait before
	// responding to the client requests. Specify this parameter if the scope is part of a split
	// scope deployment and this DHCP server service should act as a secondary DHCP server service
	// for the scope being added. Defaults to 0.
	Delay uint16

	// Specifies the description string for the IPv4 scope that is added.
	// Defaults to an empty string.
	Description string

	// Specify if the scope is enabled.
	// Nil uses the library default, which is active.
	Enabled *bool

	// Specifies the ending IP address of the range in the subnet from which IP addresses should
	// be leased by the DHCP server service.
	EndRange netip.Addr

	// Specifies the time interval for which an IP address should be leased to a client in this scope.
	// Defaults to 8 days.
	LeaseDuration time.Duration

	// Specifies, if the scope type is specified as Both to allow for both DHCP and BootP clients,
	// the maximum number of BootP clients which should be leased an IP address from this scope.
	// Defaults to 4294967295.
	MaxBootpClients uint32

	// Specifies the name of the IPv4 scope that is added.
	Name string

	// Specifies the enabled state of Network Access Protection (NAP) for this scope.
	// If NAP is enabled, then the DHCP server service passes the statement of health (SoH) received
	// from the client to the network policy server (NPS). Based on the NAP profile set,
	// the NPS determines the network access to grant to the client. Defaults to false.
	NapEnable bool

	// Specifies that the NAP profile should be set only if NAP is enabled on the scope.
	// The NAP profile refers to the MS Service Class which is a condition used in network policies on NPS.
	// Defaults to an empty string.
	NapProfile string

	// Specifies the starting IP address of the range in the subnet from which IP addresses should be leased
	// by the DHCP server service.
	StartRange netip.Addr

	// Specifies the subnet mask for the scope specified in IP address format. For example: 255.255.255.0.
	SubnetMask netip.Addr

	// Specifies the name of the superscope to which the scope is added.
	// Defaults to no superscope (empty string).
	Superscope string

	// Specifies the type of clients to be serviced by the scope.
	// The type of the scope determines whether the DHCP server service responds to only DHCP client requests,
	// only BootP client requests, or Both types of clients.
	//
	// The acceptable values for this parameter are:
	// "Dhcp", "Bootp", "Both". Defaults to "Dhcp".
	Type string
}

// pwshCommand returns the PowerShell command to create a DHCP scope.
func (params ScopeV4CreateParams) pwshCommand() string {
	// Base command
	cmd := []string{
		fmt.Sprintf("Add-DhcpServerv4Scope -PassThru -Confirm:$false -Name %s -StartRange %s -EndRange %s -SubnetMask %s",
			parsing.QuotePwshString(params.Name),
			parsing.QuotePwshString(params.StartRange.String()),
			parsing.QuotePwshString(params.EndRange.String()),
			parsing.QuotePwshString(params.SubnetMask.String()),
		),
	}

	// Add optional parameters with explicit library defaults.
	cmd = append(cmd, fmt.Sprintf("-Description %s", parsing.QuotePwshString(params.Description)))

	enabled := true
	if params.Enabled != nil {
		enabled = *params.Enabled
	}
	state := "InActive"
	if enabled {
		state = "Active"
	}
	cmd = append(cmd, fmt.Sprintf("-State '%s'", state))

	maxBootpClients := params.MaxBootpClients
	if maxBootpClients == 0 {
		maxBootpClients = defaultScopeMaxBootpClients
	}
	cmd = append(cmd, fmt.Sprintf("-MaxBootpClients %d", maxBootpClients))

	activatePolicies := true
	if params.ActivatePolicies != nil {
		activatePolicies = *params.ActivatePolicies
	}
	cmd = append(cmd, fmt.Sprintf("-ActivatePolicies:$%t", activatePolicies))

	cmd = append(cmd, fmt.Sprintf("-NapEnable:$%t", params.NapEnable))
	cmd = append(cmd, fmt.Sprintf("-NapProfile %s", parsing.QuotePwshString(params.NapProfile)))
	cmd = append(cmd, fmt.Sprintf("-Delay %d", params.Delay))

	leaseDuration := params.LeaseDuration
	if leaseDuration == 0 {
		leaseDuration = defaultScopeLeaseDuration
	}
	cmd = append(cmd, fmt.Sprintf("-LeaseDuration %s", parsing.PwshTimespanString(leaseDuration)))

	scopeType := params.Type
	if scopeType == "" {
		scopeType = defaultScopeType
	}
	cmd = append(cmd, fmt.Sprintf("-Type %s", parsing.QuotePwshString(scopeType)))
	cmd = append(cmd, fmt.Sprintf("-SuperscopeName %s", parsing.QuotePwshString(params.Superscope)))

	// Convert output to json
	cmd = append(cmd, "| ConvertTo-Json -Compress")

	// Return the full command
	return strings.Join(cmd, " ")
}

// ScopeV4Create creates a new DHCP IPv4 scope. It returns a ScopeV4 object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) ScopeV4Create(ctx context.Context, params ScopeV4CreateParams) (ScopeV4, error) {
	var s ScopeV4
	var o scopeV4Object

	// Assert needed parameters
	if params.Name == "" {
		return s, errors.New("windows.dhcp.ScopeV4Create: scope parameter 'Name' must be set")
	}

	if !params.StartRange.Is4() || !params.EndRange.Is4() || !params.SubnetMask.Is4() {
		return s, errors.New("windows.dhcp.ScopeV4Create: scope parameter 'StartRange', 'EndRange' and 'SubnetMask' must be a valid IPv4 address")
	}

	if params.Type != "" {
		if params.Type != "Dhcp" && params.Type != "Bootp" && params.Type != "Both" {
			return s, errors.New("windows.dhcp.ScopeV4Create: scope parameter 'Type' must be one of the following values: 'Dhcp', 'Bootp', 'Both'")
		}
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return s, winerror.Errorf(cmd, "windows.dhcp.ScopeV4Create: %w", err)
	}

	s = o.convert()

	return s, nil
}

// ScopeV4UpdateParams represents parameters for the scope update function.
// Only the fields that are set are changed: nil leaves a field unchanged.
type ScopeV4UpdateParams struct {
	// Specifies the enabled state for the policy enforcement on the scope.
	ActivatePolicies *bool

	// Specifies the time, in milliseconds, by which the DHCP server service should delay sending
	//a response to the clients. This parameter should be used on the secondary DHCP server service
	// in a split scope configuration.
	Delay *uint16

	// Specifies the description to set for the scope.
	Description *string

	// Specify if the scope is enabled.
	Enabled *bool

	// Specifies the ending address of the IPv4 range to set for the scope.
	// If a new IPv4 range is being set, then the previously set IPv4 range of the scope is discarded.
	EndRange *netip.Addr

	// Specifies the duration of the IPv4 address lease to give for the clients of the scope.
	LeaseDuration *time.Duration

	// Specifies the maximum number of Bootp clients permitted to get an IP address lease from the scope.
	// This parameter can only be used if the Type parameter value is Both.
	MaxBootpClients *uint32

	// Specifies the name for the scope.
	Name *string

	// Specifies the enabled state for network access protection (NAP) for the scope.
	NapEnable *bool

	// Specifies the name of the NAP profile for clients in the scope.
	// The NAP profile refers to the Microsoft Service Class which is a condition used in network policies
	// on the network policy server (NPS).
	//
	// This parameter can only be used if the NapEnable parameter value is true.
	NapProfile *string

	// Specifies the scope identifier (ID), in IPv4 address format, for which the properties are set.
	ScopeId netip.Addr

	// Specifies the starting address of the IPv4 range to set for the scope.
	// If a new IP range is being set, the previously set IP range of the scope is discarded.
	StartRange *netip.Addr

	// Specifies the name of the superscope to which this scope is added.
	Superscope *string

	// Specifies the type of the scope.
	// The type of the scope determines if the DHCP server service responds to only DHCP client requests,
	// only BootP client requests, or Both types of clients.
	//
	// The acceptable values for this parameter are:
	// "Dhcp", "Bootp", "Both".
	Type *string
}

// pwshCommand returns the PowerShell command to update a DHCP scope.
func (params ScopeV4UpdateParams) pwshCommand() string {
	// Base command
	cmd := []string{fmt.Sprintf("Set-DhcpServerv4Scope -PassThru -Confirm:$false -ScopeId %s", parsing.QuotePwshString(params.ScopeId.String()))}

	// Add optional parameters
	if params.Name != nil {
		cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(*params.Name)))
	}

	if params.StartRange != nil {
		cmd = append(cmd, fmt.Sprintf("-StartRange %s", parsing.QuotePwshString(params.StartRange.String())))
	}

	if params.EndRange != nil {
		cmd = append(cmd, fmt.Sprintf("-EndRange %s", parsing.QuotePwshString(params.EndRange.String())))
	}

	if params.Description != nil {
		cmd = append(cmd, fmt.Sprintf("-Description %s", parsing.QuotePwshString(*params.Description)))
	}

	if params.Enabled != nil {
		state := "InActive"
		if *params.Enabled {
			state = "Active"
		}
		cmd = append(cmd, fmt.Sprintf("-State '%s'", state))
	}

	if params.MaxBootpClients != nil {
		cmd = append(cmd, fmt.Sprintf("-MaxBootpClients %d", *params.MaxBootpClients))
	}

	if params.ActivatePolicies != nil {
		cmd = append(cmd, fmt.Sprintf("-ActivatePolicies:$%t", *params.ActivatePolicies))
	}

	if params.NapEnable != nil {
		cmd = append(cmd, fmt.Sprintf("-NapEnable:$%t", *params.NapEnable))
	}

	if params.NapProfile != nil {
		cmd = append(cmd, fmt.Sprintf("-NapProfile %s", parsing.QuotePwshString(*params.NapProfile)))
	}

	if params.Delay != nil {
		cmd = append(cmd, fmt.Sprintf("-Delay %d", *params.Delay))
	}

	if params.LeaseDuration != nil {
		cmd = append(cmd, fmt.Sprintf("-LeaseDuration %s", parsing.PwshTimespanString(*params.LeaseDuration)))
	}

	if params.Type != nil {
		cmd = append(cmd, fmt.Sprintf("-Type %s", parsing.QuotePwshString(*params.Type)))
	}

	if params.Superscope != nil {
		cmd = append(cmd, fmt.Sprintf("-SuperscopeName %s", parsing.QuotePwshString(*params.Superscope)))
	}

	// Convert output to json
	cmd = append(cmd, "| ConvertTo-Json -Compress")

	// Return the full command
	return strings.Join(cmd, " ")
}

// ScopeV4Update updates a DHCP IPv4 scope. It returns a ScopeV4 object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) ScopeV4Update(ctx context.Context, params ScopeV4UpdateParams) (ScopeV4, error) {
	var s ScopeV4
	var o scopeV4Object

	// Assert needed parameters
	if !params.ScopeId.Is4() {
		return s, errors.New("windows.dhcp.ScopeV4Update: scope parameter 'ScopeId' must be a valid IPv4 address")
	}

	// Set-DhcpServerv4Scope fails without any optional parameter.
	if params == (ScopeV4UpdateParams{ScopeId: params.ScopeId}) {
		return s, errors.New("windows.dhcp.ScopeV4Update: at least one optional scope parameter must be set")
	}

	// Assert optional parameters
	if params.Type != nil {
		if *params.Type != "Dhcp" && *params.Type != "Bootp" && *params.Type != "Both" {
			return s, errors.New("windows.dhcp.ScopeV4Update: scope parameter 'Type' must be one of the following values: 'Dhcp', 'Bootp', 'Both'")
		}
	}
	if (params.StartRange != nil && !params.StartRange.Is4()) || (params.EndRange != nil && !params.EndRange.Is4()) {
		return s, errors.New("windows.dhcp.ScopeV4Update: scope parameter 'StartRange' and 'EndRange' must be IPv4 addresses")
	}
	if (params.StartRange != nil) != (params.EndRange != nil) {
		return s, errors.New("windows.dhcp.ScopeV4Update: scope parameter 'StartRange' and 'EndRange' must be set together")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return s, winerror.Errorf(cmd, "windows.dhcp.ScopeV4Update: %w", err)
	}

	s = o.convert()

	return s, nil
}

// ScopeV4DeleteParams represents parameters for the scope delete function.
type ScopeV4DeleteParams struct {
	// Specifies the scope identifier (ID), in IPv4 address format, to delete.
	ScopeId netip.Addr
}

// pwshCommand returns the PowerShell command to delete a DHCP scope.
func (params ScopeV4DeleteParams) pwshCommand() string {
	// Base command
	return fmt.Sprintf("Remove-DhcpServerv4Scope -Confirm:$false -ScopeId %s", parsing.QuotePwshString(params.ScopeId.String()))
}

// ScopeV4Delete removes a DHCP IPv4 scope.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) ScopeV4Delete(ctx context.Context, params ScopeV4DeleteParams) error {
	var o scopeV4Object

	// Assert needed parameters
	if !params.ScopeId.Is4() {
		return errors.New("windows.dhcp.ScopeV4Delete: scope parameter 'ScopeId' must be a valid IPv4 address")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return winerror.Errorf(cmd, "windows.dhcp.ScopeV4Delete: %w", err)
	}

	return nil
}
