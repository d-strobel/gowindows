package accounts

import (
	"context"
	"errors"
	"fmt"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"strings"

	"github.com/d-strobel/gowindows/v2/winerror"
)

// GroupMember represents a member of a local Windows group.
type GroupMember struct {
	Name        string `json:"Name"`
	SID         string `json:"SID"`
	ObjectClass string `json:"ObjectClass"`
}

// groupMemberObject contains the unmarshaled json of the powershell GroupMember object.
type groupMemberObject struct {
	GroupMember
	SID sidObject `json:"SID"`
}

// convert returns the GroupMember object.
func (o groupMemberObject) convert() GroupMember {
	v := o.GroupMember
	v.SID = o.SID.Value
	return v
}

// GroupMemberReadParams represent parameters for the GroupMemberRead function.
type GroupMemberReadParams struct {
	// Specifies the name of the security group.
	Name string

	// Specifies the security ID of the security group.
	SID string

	// Specifies a user or group of the security group.
	Member string
}

// pwshCommand returns a PowerShell command for reading a local group member.
func (params GroupMemberReadParams) pwshCommand() string {
	// Base command
	cmd := []string{"Get-LocalGroupMember"}

	// Add parameters
	// Prefer SID over Name
	if params.SID != "" {
		cmd = append(cmd, fmt.Sprintf("-SID %s", parsing.QuotePwshString(params.SID)))
	} else if params.Name != "" {
		cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	}

	cmd = append(cmd, fmt.Sprintf("-Member %s", parsing.QuotePwshString(params.Member)))
	cmd = append(cmd, "| ConvertTo-Json -Compress")
	return strings.Join(cmd, " ")
}

// GroupMemberRead retrieves information about a specific member in a local Windows group.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) GroupMemberRead(ctx context.Context, params GroupMemberReadParams) (GroupMember, error) {
	var gm GroupMember
	var o groupMemberObject

	// Assert needed parameters
	if params.Name == "" && params.SID == "" {
		return gm, errors.New("windows.local.accounts.GroupMemberRead: group member parameter 'Name' or 'SID' must be set")
	}

	if params.Member == "" {
		return gm, errors.New("windows.local.accounts.GroupMemberRead: group member parameter 'Member' must be set")
	}

	// We want to retrieve exactly the given group member.
	if hasWildcard(params.Name) || hasWildcard(params.Member) {
		return gm, errors.New("windows.local.accounts.GroupMemberRead: group member parameters 'Name' and 'Member' do not allow wildcards")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return gm, winerror.Errorf(cmd, "windows.local.accounts.GroupMemberRead: %w", err)
	}

	gm = o.convert()

	return gm, nil
}

// GroupMemberListParams represent parameters for the GroupMemberList function.
type GroupMemberListParams struct {
	// Specifies the name of the security group.
	Name string

	// Specifies the security ID of the security group.
	SID string
}

// pwshCommand returns a PowerShell command for listing members of a local group.
func (params GroupMemberListParams) pwshCommand() string {
	// Base command
	cmd := []string{"$gm=Get-LocalGroupMember"}

	// Add parameters
	// Prefer SID over Name
	if params.SID != "" {
		cmd = append(cmd, fmt.Sprintf("-SID %s", parsing.QuotePwshString(params.SID)))
	} else if params.Name != "" {
		cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	}

	// Ensure the output is always an array.
	cmd = append(cmd, ";ConvertTo-Json -InputObject @($gm) -Compress")
	return strings.Join(cmd, " ")
}

// GroupMemberList returns a list of members for a specific local Windows group.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) GroupMemberList(ctx context.Context, params GroupMemberListParams) ([]GroupMember, error) {
	var gm []GroupMember
	var o []groupMemberObject

	// Assert needed parameters
	if params.Name == "" && params.SID == "" {
		return gm, errors.New("windows.local.accounts.GroupMemberList: group member parameter 'Name' or 'SID' must be set")
	}

	// We want to retrieve exactly the given group.
	if hasWildcard(params.Name) {
		return gm, errors.New("windows.local.accounts.GroupMemberList: group member parameter 'Name' does not allow wildcards")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return gm, winerror.Errorf(cmd, "windows.local.accounts.GroupMemberList: %w", err)
	}

	gm = make([]GroupMember, len(o))
	for i := range o {
		gm[i] = o[i].convert()
	}

	return gm, nil
}

// GroupMemberCreateParams represent parameters for the GroupMemberCreate function.
type GroupMemberCreateParams struct {
	// Specifies the name of the security group.
	Name string

	// Specifies the security ID of the security group.
	SID string

	// Specifies a new user or group for the security group.
	Member string
}

// pwshCommand returns a PowerShell command for adding a new member to a local group.
func (params GroupMemberCreateParams) pwshCommand() string {
	// Base command
	cmd := []string{"Add-LocalGroupMember"}

	// Add parameters
	// Prefer SID over Name
	if params.SID != "" {
		cmd = append(cmd, fmt.Sprintf("-SID %s", parsing.QuotePwshString(params.SID)))
	} else if params.Name != "" {
		cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	}

	cmd = append(cmd, fmt.Sprintf("-Member %s", parsing.QuotePwshString(params.Member)))
	return strings.Join(cmd, " ")
}

// GroupMemberCreate adds a new member to a local Windows group.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) GroupMemberCreate(ctx context.Context, params GroupMemberCreateParams) error {
	var o groupMemberObject

	// Assert needed parameters
	if params.Name == "" && params.SID == "" {
		return errors.New("windows.local.accounts.GroupMemberCreate: group member parameter 'Name' or 'SID' must be set")
	}

	if params.Member == "" {
		return errors.New("windows.local.accounts.GroupMemberCreate: group member parameter 'Member' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return winerror.Errorf(cmd, "windows.local.accounts.GroupMemberCreate: %w", err)
	}

	return nil
}

// GroupMemberDeleteParams represent parameters for the GroupMemberDelete function.
type GroupMemberDeleteParams struct {
	// Specifies the name of the security group.
	Name string

	// Specifies the security ID of the security group.
	SID string

	// Specifies a user or group of the security group.
	Member string
}

// pwshCommand returns a PowerShell command for removing a member from a local group.
func (params GroupMemberDeleteParams) pwshCommand() string {
	// Base command
	cmd := []string{"Remove-LocalGroupMember"}

	// Add parameters
	// Prefer SID over Name
	if params.SID != "" {
		cmd = append(cmd, fmt.Sprintf("-SID %s", parsing.QuotePwshString(params.SID)))
	} else if params.Name != "" {
		cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	}
	cmd = append(cmd, fmt.Sprintf("-Member %s", parsing.QuotePwshString(params.Member)))

	return strings.Join(cmd, " ")
}

// GroupMemberDelete removes a member from a local Windows group.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) GroupMemberDelete(ctx context.Context, params GroupMemberDeleteParams) error {
	var o groupMemberObject

	// Assert needed parameters
	if params.Name == "" && params.SID == "" {
		return errors.New("windows.local.accounts.GroupMemberDelete: group member parameter 'Name' or 'SID' must be set")
	}

	if params.Member == "" {
		return errors.New("windows.local.accounts.GroupMemberDelete: group member parameter 'Member' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return winerror.Errorf(cmd, "windows.local.accounts.GroupMemberDelete: %w", err)
	}

	return nil
}
