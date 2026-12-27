package accounts

import (
	"context"
	"errors"
	"fmt"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"strings"

	"github.com/d-strobel/gowindows/v2/winerror"
)

// Group represents a Windows local group with its properties.
type Group struct {
	Name string `json:"Name"`
	// Description is empty if the group has none. A description of a single space reads as empty too.
	Description string `json:"Description"`
	SID         string `json:"SID"`
}

// groupObject contains the unmarshaled json of the powershell Group object.
type groupObject struct {
	Group
	SID sidObject `json:"SID"`
}

// convert returns the Group object.
func (o groupObject) convert() Group {
	v := o.Group
	v.SID = o.SID.Value
	// GroupUpdate clears a description with a single space.
	if v.Description == " " {
		v.Description = ""
	}
	return v
}

// GroupReadParams represents parameters for the GroupRead function.
type GroupReadParams struct {
	// Specifies the name of the group.
	Name string

	// Specifies the security ID (SID) of the security group.
	SID string
}

// pwshCommand returns the PowerShell command to read a local group by SID or Name.
func (params GroupReadParams) pwshCommand() string {
	// Base command
	cmd := []string{"Get-LocalGroup"}

	// Add parameters
	// Prefer SID over Name
	if params.SID != "" {
		cmd = append(cmd, fmt.Sprintf("-SID %s", parsing.QuotePwshString(params.SID)))
	} else if params.Name != "" {
		cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	}

	cmd = append(cmd, "| ConvertTo-Json -Compress")
	return strings.Join(cmd, " ")
}

// GroupRead gets a local group by SID or Name and returns a Group object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) GroupRead(ctx context.Context, params GroupReadParams) (Group, error) {
	var g Group
	var o groupObject

	// Assert needed parameters
	if params.Name == "" && params.SID == "" {
		return g, errors.New("windows.local.accounts.GroupRead: group parameter 'Name' or 'SID' must be set")
	}

	// We want to retrieve exactly one group.
	if hasWildcard(params.Name) {
		return g, errors.New("windows.local.accounts.GroupRead: group parameter 'Name' does not allow wildcards")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return g, winerror.Errorf(cmd, "windows.local.accounts.GroupRead: %w", err)
	}
	g = o.convert()

	return g, nil
}

// GroupList returns a list of all local groups.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) GroupList(ctx context.Context) ([]Group, error) {
	var g []Group
	var o []groupObject

	// Command
	cmd := "ConvertTo-Json -InputObject @(Get-LocalGroup) -Compress"

	// Run command
	if err := run(ctx, c, cmd, &o); err != nil {
		return g, winerror.Errorf(cmd, "windows.local.accounts.GroupList: %w", err)
	}
	g = make([]Group, len(o))
	for i := range o {
		g[i] = o[i].convert()
	}

	return g, nil
}

// GroupCreateParams represents parameters for the GroupCreate function.
type GroupCreateParams struct {
	// Specifies a name for the group.
	// The maximum length is 256 characters.
	Name string

	// Specifies a comment for the group.
	// The maximum length is 48 characters.
	Description string
}

// pwshCommand returns the PowerShell command to create a local group.
func (params GroupCreateParams) pwshCommand() string {
	// Base command
	cmd := []string{"New-LocalGroup"}

	// Add parameters
	cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))

	if params.Description != "" {
		cmd = append(cmd, fmt.Sprintf("-Description %s", parsing.QuotePwshString(params.Description)))
	}

	cmd = append(cmd, "| ConvertTo-Json -Compress")
	return strings.Join(cmd, " ")
}

// GroupCreate creates a new local group and returns the Group object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) GroupCreate(ctx context.Context, params GroupCreateParams) (Group, error) {
	var g Group
	var o groupObject

	// Assert needed parameters
	if params.Name == "" {
		return g, errors.New("windows.local.accounts.GroupCreate: group parameter 'Name' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return g, winerror.Errorf(cmd, "windows.local.accounts.GroupCreate: %w", err)
	}

	g = o.convert()

	return g, nil
}

// GroupUpdateParams represents parameters for the GroupUpdate function.
type GroupUpdateParams struct {
	// Specifies the name of the group.
	Name string

	// Specifies a comment for the group.
	// It is the only property that can be updated, so it must be set.
	// An empty string clears it.
	Description *string

	// Specifies the security ID (SID) of the security group.
	SID string
}

// pwshCommand returns the PowerShell command to update a local group.
func (params GroupUpdateParams) pwshCommand() string {
	// Prefer SID over Name to identify the group
	identity := fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name))
	if params.SID != "" {
		identity = fmt.Sprintf("-SID %s", parsing.QuotePwshString(params.SID))
	}

	// Base command
	cmd := []string{"Set-LocalGroup", identity}

	// Set-LocalGroup doesn't accept an empty description.
	description := *params.Description
	if description == "" {
		description = " "
	}
	cmd = append(cmd, fmt.Sprintf("-Description %s", parsing.QuotePwshString(description)))

	// Set-LocalGroup has no output, so read the updated group in the same call.
	cmd = append(cmd, fmt.Sprintf(";Get-LocalGroup %s | ConvertTo-Json -Compress", identity))

	return strings.Join(cmd, " ")
}

// GroupUpdate updates a local group and returns the updated Group object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) GroupUpdate(ctx context.Context, params GroupUpdateParams) (Group, error) {
	var g Group
	var o groupObject

	// Assert needed parameters
	if params.Name == "" && params.SID == "" {
		return g, errors.New("windows.local.accounts.GroupUpdate: group parameter 'Name' or 'SID' must be set")
	}
	if params.Description == nil {
		return g, errors.New("windows.local.accounts.GroupUpdate: group parameter 'Description' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return g, winerror.Errorf(cmd, "windows.local.accounts.GroupUpdate: %w", err)
	}

	return o.convert(), nil
}

// GroupDeleteParams represents parameters for the GroupDelete function.
type GroupDeleteParams struct {
	// Specifies the name of the group.
	Name string

	// Specifies the security ID (SID) of the security group.
	SID string
}

// pwshCommand returns the PowerShell command to delete a local group by SID or Name.
func (params GroupDeleteParams) pwshCommand() string {
	// Base command
	cmd := []string{"Remove-LocalGroup"}

	// Add parameters
	// Prefer SID over Name to identify the group
	if params.SID != "" {
		cmd = append(cmd, fmt.Sprintf("-SID %s", parsing.QuotePwshString(params.SID)))
	} else if params.Name != "" {
		cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	}

	return strings.Join(cmd, " ")
}

// GroupDelete removes a local group by SID or Name.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) GroupDelete(ctx context.Context, params GroupDeleteParams) error {
	var o groupObject

	// Assert needed parameters
	if params.Name == "" && params.SID == "" {
		return errors.New("windows.local.accounts.GroupDelete: group parameter 'Name' or 'SID' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return winerror.Errorf(cmd, "windows.local.accounts.GroupDelete: %w", err)
	}

	return nil
}
