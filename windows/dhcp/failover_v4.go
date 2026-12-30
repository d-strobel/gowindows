package dhcp

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/d-strobel/gowindows/v2/internal/pwsh"
	"github.com/d-strobel/gowindows/v2/winerror"
)

const (
	defaultFailoverLoadBalancePercent uint32 = 50
	defaultFailoverMaxClientLeadTime         = time.Hour
	defaultFailoverReservePercent     uint32 = 5
	defaultFailoverServerRole                = "Active"
)

// FailoverV4 represents an IPv4 failover object.
type FailoverV4 struct {
	Name                string        `json:"Name"`
	ScopeId             []netip.Addr  `json:"ScopeId"`
	PrimaryServerIp     netip.Addr    `json:"PrimaryServerIP"`
	PrimaryServerName   string        `json:"PrimaryServerName"`
	SecondaryServerIp   netip.Addr    `json:"SecondaryServerIP"`
	SecondaryServerName string        `json:"SecondaryServerName"`
	AutoStateTransition bool          `json:"AutoStateTransition"`
	EnableAuth          bool          `json:"EnableAuth"`
	LoadBalancePercent  uint32        `json:"LoadBalancePercent"`
	MaxClientLeadTime   time.Duration `json:"MaxClientLeadTime"`
	Mode                string        `json:"Mode"`
	// ReservePercent is nil in LoadBalance mode.
	ReservePercent *uint32 `json:"ReservePercent"`
	// ServerRole is nil in LoadBalance mode.
	ServerRole *string `json:"ServerRole"`
	ServerType string  `json:"ServerType"`
	State      string  `json:"State"`
	// StateSwitchInterval is nil if no state switch interval is set.
	StateSwitchInterval *time.Duration `json:"StateSwitchInterval"`
}

// failoverV4Object contains the unmarshaled json of the powershell FailoverV4 object.
type failoverV4Object struct {
	FailoverV4
	ScopeId             ipv4List                `json:"ScopeId"`
	PrimaryServerIp     addressString           `json:"PrimaryServerIP"`
	SecondaryServerIp   addressString           `json:"SecondaryServerIP"`
	MaxClientLeadTime   parsing.CimTimeDuration `json:"MaxClientLeadTime"`
	StateSwitchInterval parsing.CimTimeDuration `json:"StateSwitchInterval"`
}

// convert returns the FailoverV4 object.
func (o failoverV4Object) convert() FailoverV4 {
	v := o.FailoverV4
	v.ScopeId = o.ScopeId
	v.PrimaryServerIp = o.PrimaryServerIp.Address
	v.SecondaryServerIp = o.SecondaryServerIp.Address
	v.MaxClientLeadTime = o.MaxClientLeadTime.Duration
	v.StateSwitchInterval = o.StateSwitchInterval.DurationPtr()
	return v
}

// FailoverV4ReadParams represents the parameters for the FailoverV4Read function.
type FailoverV4ReadParams struct {
	// Specifies the name of a failover relationship for which the properties are returned.
	Name string
}

// pwshCommand returns the PowerShell command to create an IPv4 Failover.
func (params FailoverV4ReadParams) pwshCommand() string {
	return fmt.Sprintf(
		"Get-DhcpServerv4Failover -Name %s | ConvertTo-Json -Compress",
		parsing.QuotePwshString(params.Name),
	)
}

// FailoverV4Read returns a FailoverV4 object.
func (c *Client) FailoverV4Read(ctx context.Context, params FailoverV4ReadParams) (FailoverV4, error) {
	var f FailoverV4
	var o failoverV4Object

	// Assert needed parameters.
	if params.Name == "" {
		return f, errors.New("windows.dhcp.FailoverV4Read: failover parameter 'Name' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return f, winerror.Errorf(cmd, "windows.dhcp.FailoverV4Read: %w", err)
	}

	f = o.convert()

	return f, nil
}

// FailoverV4CreateParams represents the parameters for the FailoverV4Create function.
type FailoverV4CreateParams struct {
	// Specifies the percentage of DHCP client requests which should be served by the
	// local DHCP server service or the DHCP server service that runs on the computer
	// specified in the ComputerName parameter. The remaining requests would be served
	// by the partner DHCP server service.
	//
	// Defaults to 50%.
	LoadBalancePercent uint32

	// Specifies the maximum client lead time for the failover relationship.
	//
	// Defaults to 1 hour.
	MaxClientLeadTime time.Duration

	// Specifies the name of the failover relationship to create.
	Name string

	// Specifies the host name, of the partner DHCP server service
	// with which the failover relationship is created.
	PartnerServerName string

	// Specifies the IPv4 address of the partner DHCP server service
	// with which the failover relationship is created.
	PartnerServerIp netip.Addr

	// Specifies the percentage of free IPv4 addresses in the IPv4 address pool of
	// the scope which should be reserved on the standby DHCP server service.
	// In the case of a failover, the IPv4 address from this reserved pool on the
	// standby DHCP server service will be leased to new DHCP clients.
	//
	// Defaults to 5.
	ReservePercent uint32

	// Specifies the scope identifiers, in IPv4 address format,
	// which are to be added to the failover relationship.
	ScopeIds []netip.Addr

	// Specifies the role of the local DHCP server service in the hot standby mode.
	//
	// The acceptable values for this parameter are: Active or Standby.
	//
	// Defaults to Active for the local DHCP server service,
	// such that the partner DHCP server service that is specified will be a standby DHCP server service.
	ServerRole string

	// Specifies the shared secret to be used for message digest authentication.
	// Empty disables message digest authentication.
	SharedSecret string

	// Specifies the time interval for which the DHCP server service operates
	// in the COMMUNICATION INTERRUPTED state before transitioning to the PARTNER DOWN state.
	// It is only set when non-zero; zero leaves automatic state transition disabled.
	StateSwitchInterval time.Duration
}

// pwshCommand returns the PowerShell command to create an IPv4 Failover.
func (params FailoverV4CreateParams) pwshCommand() string {
	var scopeList []string

	// Create base command.
	cmd := []string{
		fmt.Sprintf("Add-DhcpServerv4Failover -PassThru -Confirm:$false -Name %s",
			parsing.QuotePwshString(params.Name),
		),
	}

	// Add additional required parameters.
	if params.PartnerServerName != "" {
		cmd = append(cmd, fmt.Sprintf("-PartnerServer %s", parsing.QuotePwshString(params.PartnerServerName)))
	} else if params.PartnerServerIp.Is4() {
		cmd = append(cmd, fmt.Sprintf("-PartnerServer %s", parsing.QuotePwshString(params.PartnerServerIp.String())))
	}

	// Add scopeIds with single quotes and join them with commas.
	for _, scope := range params.ScopeIds {
		scopeList = append(scopeList, parsing.QuotePwshString(scope.String()))
	}
	cmd = append(cmd, fmt.Sprintf("-ScopeId @(%s)", strings.Join(scopeList, ",")))

	// Add optional parameters with explicit library defaults.
	hotStandby := params.ReservePercent != 0 || params.ServerRole != ""
	if hotStandby {
		reservePercent := params.ReservePercent
		if reservePercent == 0 {
			reservePercent = defaultFailoverReservePercent
		}
		serverRole := params.ServerRole
		if serverRole == "" {
			serverRole = defaultFailoverServerRole
		}
		cmd = append(cmd, fmt.Sprintf("-ReservePercent %d", reservePercent))
		cmd = append(cmd, fmt.Sprintf("-ServerRole %s", parsing.QuotePwshString(serverRole)))
	} else {
		loadBalancePercent := params.LoadBalancePercent
		if loadBalancePercent == 0 {
			loadBalancePercent = defaultFailoverLoadBalancePercent
		}
		cmd = append(cmd, fmt.Sprintf("-LoadBalancePercent %d", loadBalancePercent))
	}

	maxClientLeadTime := params.MaxClientLeadTime
	if maxClientLeadTime == 0 {
		maxClientLeadTime = defaultFailoverMaxClientLeadTime
	}
	cmd = append(cmd, fmt.Sprintf("-MaxClientLeadTime %s", parsing.PwshTimespanString(maxClientLeadTime)))

	autoStateTransition := params.StateSwitchInterval != 0
	cmd = append(cmd, fmt.Sprintf("-AutoStateTransition $%t", autoStateTransition))

	if params.SharedSecret != "" {
		// -Force suppresses the confirmation for the secret, which fails in a non-interactive session.
		cmd = append(cmd, fmt.Sprintf("-SharedSecret %s -Force", parsing.QuotePwshString(params.SharedSecret)))
	}

	if params.StateSwitchInterval != 0 {
		cmd = append(cmd, fmt.Sprintf("-StateSwitchInterval %s", parsing.PwshTimespanString(params.StateSwitchInterval)))
	}

	cmd = append(cmd, "| ConvertTo-Json -Compress")

	// Return the full command.
	return strings.Join(cmd, " ")
}

// FailoverV4Create creates a new IPv4 failover and returns a FailoverV4 object.
func (c *Client) FailoverV4Create(ctx context.Context, params FailoverV4CreateParams) (FailoverV4, error) {
	var f FailoverV4
	var o failoverV4Object

	// Assert needed parameters.
	if params.Name == "" || len(params.ScopeIds) == 0 || (params.PartnerServerName == "" && !params.PartnerServerIp.Is4()) {
		return f, errors.New(
			"windows.dhcp.FailoverV4Create: failover parameters 'Name', 'ScopeIds' and one of 'PartnerServerName', 'PartnerServerIp' must be set",
		)
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		redacted := params
		if redacted.SharedSecret != "" {
			redacted.SharedSecret = pwsh.RedactedSecret
		}
		return f, winerror.Errorf(redacted.pwshCommand(), "windows.dhcp.FailoverV4Create: %w", pwsh.RedactSecret(err, params.SharedSecret))
	}

	f = o.convert()

	return f, nil
}

// FailoverV4UpdateParams represents the parameters for the FailoverV4Update function.
// Only the fields that are set are changed: nil leaves a field unchanged.
type FailoverV4UpdateParams struct {
	// Specifies whether the DHCP server service automatically transitions from the
	// COMMUNICATION INTERRUPTED state to the PARTNER DOWN state after StateSwitchInterval.
	AutoStateTransition *bool

	// Specifies the percentage of DHCP client requests which should be served by the
	// local DHCP server service. Only used in the LoadBalance mode.
	LoadBalancePercent *uint32

	// Specifies the maximum client lead time for the failover relationship.
	MaxClientLeadTime *time.Duration

	// Specifies the mode of the failover relationship.
	//
	// The acceptable values for this parameter are: LoadBalance or HotStandby.
	Mode *string

	// Specifies the name of the failover relationship to update.
	Name string

	// Specifies the percentage of free IPv4 addresses which should be reserved on the
	// standby DHCP server service. Only used in the HotStandby mode.
	ReservePercent *uint32

	// Specifies the shared secret to be used for message digest authentication.
	SharedSecret *string

	// Specifies the time interval for which the DHCP server service operates
	// in the COMMUNICATION INTERRUPTED state before transitioning to the PARTNER DOWN state.
	StateSwitchInterval *time.Duration
}

// pwshCommand returns the PowerShell command to update an IPv4 Failover.
func (params FailoverV4UpdateParams) pwshCommand() string {
	// Base command
	cmd := []string{
		fmt.Sprintf("Set-DhcpServerv4Failover -PassThru -Confirm:$false -Name %s",
			parsing.QuotePwshString(params.Name),
		),
	}

	// Add optional parameters
	if params.Mode != nil {
		cmd = append(cmd, fmt.Sprintf("-Mode %s", parsing.QuotePwshString(*params.Mode)))
	}

	if params.AutoStateTransition != nil {
		cmd = append(cmd, fmt.Sprintf("-AutoStateTransition $%t", *params.AutoStateTransition))
	}

	if params.LoadBalancePercent != nil {
		cmd = append(cmd, fmt.Sprintf("-LoadBalancePercent %d", *params.LoadBalancePercent))
	}

	if params.MaxClientLeadTime != nil {
		cmd = append(cmd, fmt.Sprintf("-MaxClientLeadTime %s", parsing.PwshTimespanString(*params.MaxClientLeadTime)))
	}

	if params.ReservePercent != nil {
		cmd = append(cmd, fmt.Sprintf("-ReservePercent %d", *params.ReservePercent))
	}

	if params.SharedSecret != nil {
		cmd = append(cmd, fmt.Sprintf("-SharedSecret %s", parsing.QuotePwshString(*params.SharedSecret)))
	}

	if params.StateSwitchInterval != nil {
		cmd = append(cmd, fmt.Sprintf("-StateSwitchInterval %s", parsing.PwshTimespanString(*params.StateSwitchInterval)))
	}

	// -Force suppresses the confirmation for a new secret or mode, which fails in a non-interactive session.
	if params.SharedSecret != nil || params.Mode != nil {
		cmd = append(cmd, "-Force")
	}

	// Convert output to json
	cmd = append(cmd, "| ConvertTo-Json -Compress")

	// Return the full command
	return strings.Join(cmd, " ")
}

// FailoverV4Update updates an IPv4 failover and returns a FailoverV4 object.
func (c *Client) FailoverV4Update(ctx context.Context, params FailoverV4UpdateParams) (FailoverV4, error) {
	var f FailoverV4
	var o failoverV4Object

	// Assert needed parameters.
	if params.Name == "" {
		return f, errors.New("windows.dhcp.FailoverV4Update: failover parameter 'Name' must be set")
	}

	if params == (FailoverV4UpdateParams{Name: params.Name}) {
		return f, errors.New("windows.dhcp.FailoverV4Update: at least one optional failover parameter must be set")
	}

	if params.Mode != nil && *params.Mode != "LoadBalance" && *params.Mode != "HotStandby" {
		return f, errors.New("windows.dhcp.FailoverV4Update: failover parameter 'Mode' must be one of the following values: 'LoadBalance', 'HotStandby'")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		redacted := params
		var secret string
		if redacted.SharedSecret != nil {
			secret = *redacted.SharedSecret
			redacted.SharedSecret = new(pwsh.RedactedSecret)
		}
		return f, winerror.Errorf(redacted.pwshCommand(), "windows.dhcp.FailoverV4Update: %w", pwsh.RedactSecret(err, secret))
	}

	f = o.convert()

	return f, nil
}

// FailoverV4DeleteParams represents the parameters for the FailoverV4Delete function.
type FailoverV4DeleteParams struct {
	// Specifies that the failover relationship is deleted from the local DHCP server service
	// even if the partner DHCP server service cannot be reached.
	Force bool

	// Specifies the name of the failover relationship to delete.
	Name string
}

// pwshCommand returns the PowerShell command to delete an IPv4 Failover.
func (params FailoverV4DeleteParams) pwshCommand() string {
	cmd := fmt.Sprintf("Remove-DhcpServerv4Failover -Confirm:$false -Name %s", parsing.QuotePwshString(params.Name))
	if params.Force {
		cmd += " -Force"
	}
	return cmd
}

// FailoverV4Delete removes an IPv4 failover.
// The scopes of the relationship are also removed from the partner server.
func (c *Client) FailoverV4Delete(ctx context.Context, params FailoverV4DeleteParams) error {
	var o failoverV4Object

	// Assert needed parameters.
	if params.Name == "" {
		return errors.New("windows.dhcp.FailoverV4Delete: failover parameter 'Name' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return winerror.Errorf(cmd, "windows.dhcp.FailoverV4Delete: %w", err)
	}

	return nil
}
