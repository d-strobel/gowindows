package accounts

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/d-strobel/gowindows/v2/internal/pwsh"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// User represents a Windows local user with its properties.
type User struct {
	// AccountExpires is nil if no expiration date is set.
	AccountExpires *time.Time `json:"AccountExpires"`
	Description    string     `json:"Description"`
	Enabled        bool       `json:"Enabled"`
	FullName       string     `json:"FullName"`
	// PasswordChangeableDate is nil if no change date is set.
	PasswordChangeableDate *time.Time `json:"PasswordChangeableDate"`
	// PasswordExpires is nil if no password expiration is set.
	PasswordExpires       *time.Time `json:"PasswordExpires"`
	UserMayChangePassword bool       `json:"UserMayChangePassword"`
	PasswordRequired      bool       `json:"PasswordRequired"`
	// PasswordLastSet is nil if no password is set.
	PasswordLastSet *time.Time `json:"PasswordLastSet"`
	// LastLogon is nil if the user has never logged on.
	LastLogon *time.Time `json:"LastLogon"`
	Name      string     `json:"Name"`
	SID       string     `json:"SID"`
}

// userObject contains the unmarshaled json of the powershell user object.
type userObject struct {
	User
	AccountExpires         parsing.DotnetTime `json:"AccountExpires"`
	PasswordChangeableDate parsing.DotnetTime `json:"PasswordChangeableDate"`
	PasswordExpires        parsing.DotnetTime `json:"PasswordExpires"`
	PasswordLastSet        parsing.DotnetTime `json:"PasswordLastSet"`
	LastLogon              parsing.DotnetTime `json:"LastLogon"`
	SID                    sidObject          `json:"SID"`
}

// convert returns the User object.
func (o userObject) convert() User {
	u := o.User
	u.AccountExpires = o.AccountExpires.TimePtr()
	u.PasswordChangeableDate = o.PasswordChangeableDate.TimePtr()
	u.PasswordExpires = o.PasswordExpires.TimePtr()
	u.PasswordLastSet = o.PasswordLastSet.TimePtr()
	u.LastLogon = o.LastLogon.TimePtr()
	u.SID = o.SID.Value
	return u
}

// UserReadParams represents parameters for the UserRead function.
type UserReadParams struct {
	// Specifies the user name of the user account.
	Name string

	// Specifies a security ID (SID) of user account.
	SID string
}

// pwshCommand returns a PowerShell command for retrieving a local user.
func (params UserReadParams) pwshCommand() string {
	// Base command
	cmd := []string{"Get-LocalUser"}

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

// UserRead gets a local user by SID or Name and returns a User object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) UserRead(ctx context.Context, params UserReadParams) (User, error) {
	var u User
	var o userObject

	// Assert needed parameters
	if params.Name == "" && params.SID == "" {
		return u, errors.New("windows.local.accounts.UserRead: user parameter 'Name' or 'SID' must be set")
	}

	// We want to retrieve exactly one user.
	if hasWildcard(params.Name) {
		return u, errors.New("windows.local.accounts.UserRead: user parameter 'Name' does not allow wildcards")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return u, winerror.Errorf(cmd, "windows.local.accounts.UserRead: %w", err)
	}

	u = o.convert()

	return u, nil
}

// UserList returns a list of all local user.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) UserList(ctx context.Context) ([]User, error) {
	var u []User
	var o []userObject

	// Command
	cmd := "ConvertTo-Json -InputObject @(Get-LocalUser) -Compress"

	// Run command
	if err := run(ctx, c, cmd, &o); err != nil {
		return u, winerror.Errorf(cmd, "windows.local.accounts.UserList: %w", err)
	}

	u = make([]User, len(o))
	for i := range o {
		u[i] = o[i].convert()
	}

	return u, nil
}

// UserCreateParams represents parameters for the UserCreate function.
type UserCreateParams struct {
	// Specifies the user name for the user account.
	Name string

	// Specifies a comment for the user account.
	// The maximum length is 48 characters. Defaults to an empty string.
	Description string

	// Specifies when the user account expires.
	// Must be in the future. If it is zero, the account never expires.
	AccountExpires time.Time

	// Indicates whether the account is enabled.
	// Nil uses the library default, which creates an enabled account.
	Enabled *bool

	// Specifies the full name for the user account.
	// The full name differs from the user name of the user account.
	// Defaults to an empty string.
	FullName string

	// Specifies a password for the user account.
	// If empty, the account is created without a password.
	Password string

	// Indicates whether the new user's password expires.
	// Defaults to false. It is only used when Password is set.
	PasswordNeverExpires bool

	// Indicates that the user can change the password on the user account.
	// Nil uses the library default, which allows the user to change the password.
	UserMayChangePassword *bool
}

// pwshCommand returns a PowerShell command for creating a local user.
func (params UserCreateParams) pwshCommand() string {
	// Base command
	cmd := []string{"New-LocalUser"}

	// Add parameters
	cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	cmd = append(cmd, fmt.Sprintf("-Description %s", parsing.QuotePwshString(params.Description)))

	if !params.AccountExpires.IsZero() {
		accountExpires := params.AccountExpires.UTC().Format(time.RFC3339)
		cmd = append(cmd, fmt.Sprintf("-AccountExpires $(Get-Date %s)", parsing.QuotePwshString(accountExpires)))
	} else {
		cmd = append(cmd, "-AccountNeverExpires")
	}

	enabled := true
	if params.Enabled != nil {
		enabled = *params.Enabled
	}
	if enabled {
		cmd = append(cmd, "-Disabled:$false")
	} else {
		cmd = append(cmd, "-Disabled")
	}

	cmd = append(cmd, fmt.Sprintf("-FullName %s", parsing.QuotePwshString(params.FullName)))

	if params.Password != "" {
		cmd = append(cmd, fmt.Sprintf("-Password $(ConvertTo-SecureString -String %s -AsPlainText -Force)", parsing.QuotePwshString(params.Password)))
		cmd = append(cmd, fmt.Sprintf("-PasswordNeverExpires:$%t", params.PasswordNeverExpires))
	} else {
		cmd = append(cmd, "-NoPassword")
	}

	mayChangePassword := true
	if params.UserMayChangePassword != nil {
		mayChangePassword = *params.UserMayChangePassword
	}
	if mayChangePassword {
		cmd = append(cmd, "-UserMayNotChangePassword:$false")
	} else {
		cmd = append(cmd, "-UserMayNotChangePassword")
	}

	cmd = append(cmd, "| ConvertTo-Json -Compress")
	return strings.Join(cmd, " ")
}

// UserCreate creates a local user and returns a User object.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) UserCreate(ctx context.Context, params UserCreateParams) (User, error) {
	var u User
	var o userObject

	// Assert needed parameters
	if params.Name == "" {
		return u, errors.New("windows.local.accounts.UserCreate: user parameter 'Name' must be set")
	}

	if !params.AccountExpires.IsZero() && !params.AccountExpires.After(time.Now()) {
		return u, errors.New("windows.local.accounts.UserCreate: user parameter 'AccountExpires' must be in the future")
	}

	// Run command
	if err := run(ctx, c, params.pwshCommand(), &o); err != nil {
		redacted := params
		if redacted.Password != "" {
			redacted.Password = pwsh.RedactedSecret
		}
		return u, winerror.Errorf(redacted.pwshCommand(), "windows.local.accounts.UserCreate: %w", pwsh.RedactSecret(err, params.Password))
	}

	u = o.convert()

	return u, nil
}

// UserUpdateParams represents parameters for the UserUpdate function.
type UserUpdateParams struct {
	// Specifies the user name for the user account.
	Name string

	// Specifies a comment for the user account.
	// The maximum length is 48 characters.
	// Nil leaves it unchanged, an empty string clears it.
	Description *string

	// Specifies a security ID (SID) of user account.
	SID string

	// Specifies when the user account expires. Must be in the future.
	// Nil leaves it unchanged.
	AccountExpires *time.Time

	// Removes the expiration date of the user account.
	// Can't be combined with AccountExpires.
	AccountNeverExpires bool

	// Indicates whether the account is enabled.
	// Nil leaves it unchanged.
	Enabled *bool

	// Specifies the full name for the user account.
	// The full name differs from the user name of the user account.
	// Nil leaves it unchanged, an empty string clears it.
	FullName *string

	// Specifies a password for the user account.
	// Nil leaves it unchanged.
	Password *string

	// Indicates whether the new user's password expires.
	// Nil leaves it unchanged.
	PasswordNeverExpires *bool

	// Indicates that the user can change the password on the user account.
	// Nil leaves it unchanged.
	UserMayChangePassword *bool
}

// pwshCommand returns a PowerShell command for updating a local user.
func (params UserUpdateParams) pwshCommand() string {
	// Prefer SID over Name to identify the user
	identity := fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name))
	if params.SID != "" {
		identity = fmt.Sprintf("-SID %s", parsing.QuotePwshString(params.SID))
	}

	// Add only the parameters that are set
	cmd := []string{"Set-LocalUser", identity}

	if params.AccountExpires != nil {
		accountExpires := params.AccountExpires.UTC().Format(time.RFC3339)
		cmd = append(cmd, fmt.Sprintf("-AccountExpires $(Get-Date %s)", parsing.QuotePwshString(accountExpires)))
	}

	if params.AccountNeverExpires {
		cmd = append(cmd, "-AccountNeverExpires")
	}

	if params.Description != nil {
		cmd = append(cmd, fmt.Sprintf("-Description %s", parsing.QuotePwshString(*params.Description)))
	}

	if params.FullName != nil {
		cmd = append(cmd, fmt.Sprintf("-FullName %s", parsing.QuotePwshString(*params.FullName)))
	}

	if params.Password != nil {
		cmd = append(cmd, fmt.Sprintf("-Password $(ConvertTo-SecureString -String %s -AsPlainText -Force)", parsing.QuotePwshString(*params.Password)))
	}

	if params.PasswordNeverExpires != nil {
		cmd = append(cmd, fmt.Sprintf("-PasswordNeverExpires:$%t", *params.PasswordNeverExpires))
	}

	if params.UserMayChangePassword != nil {
		cmd = append(cmd, fmt.Sprintf("-UserMayChangePassword:$%t", *params.UserMayChangePassword))
	}

	// Enabling and disabling are separate cmdlets
	if params.Enabled != nil {
		verb := "Disable"
		if *params.Enabled {
			verb = "Enable"
		}
		cmd = append(cmd, fmt.Sprintf(";%s-LocalUser %s", verb, identity))
	}

	// Set-LocalUser has no output, so read the updated user in the same call.
	cmd = append(cmd, fmt.Sprintf(";Get-LocalUser %s | ConvertTo-Json -Compress", identity))

	return strings.Join(cmd, " ")
}

// UserUpdate updates a local user and returns the updated User object.
// Only the fields that are set are changed.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) UserUpdate(ctx context.Context, params UserUpdateParams) (User, error) {
	var u User
	var o userObject

	// Assert needed parameters
	if params.Name == "" && params.SID == "" {
		return u, errors.New("windows.local.accounts.UserUpdate: user parameter 'Name' or 'SID' must be set")
	}

	if params.Description == nil &&
		params.AccountExpires == nil &&
		!params.AccountNeverExpires &&
		params.Enabled == nil &&
		params.FullName == nil &&
		params.Password == nil &&
		params.PasswordNeverExpires == nil &&
		params.UserMayChangePassword == nil {
		return u, errors.New("windows.local.accounts.UserUpdate: at least one optional user parameter must be set")
	}

	if params.AccountExpires != nil {
		if params.AccountNeverExpires {
			return u, errors.New("windows.local.accounts.UserUpdate: user parameters 'AccountExpires' and 'AccountNeverExpires' are mutually exclusive")
		}
		if !params.AccountExpires.After(time.Now()) {
			return u, errors.New("windows.local.accounts.UserUpdate: user parameter 'AccountExpires' must be in the future")
		}
	}

	if params.Password != nil && *params.Password == "" {
		return u, errors.New("windows.local.accounts.UserUpdate: user parameter 'Password' must not be empty")
	}

	// Run command
	if err := run(ctx, c, params.pwshCommand(), &o); err != nil {
		redacted := params
		var secret string
		if redacted.Password != nil {
			secret = *redacted.Password
			redacted.Password = new(pwsh.RedactedSecret)
		}
		return u, winerror.Errorf(redacted.pwshCommand(), "windows.local.accounts.UserUpdate: %w", pwsh.RedactSecret(err, secret))
	}

	return o.convert(), nil
}

// UserDeleteParams represents parameters for the UserDelete function.
type UserDeleteParams struct {
	// Specifies the user name of the user account.
	Name string

	// Specifies a security ID (SID) of user account.
	SID string
}

// pwshCommand returns a PowerShell command for deleting a local user.
func (params UserDeleteParams) pwshCommand() string {
	// Base command
	cmd := []string{"Remove-LocalUser"}

	// Add parameters
	// Prefer SID over Name to identify the user
	if params.SID != "" {
		cmd = append(cmd, fmt.Sprintf("-SID %s", parsing.QuotePwshString(params.SID)))
	} else if params.Name != "" {
		cmd = append(cmd, fmt.Sprintf("-Name %s", parsing.QuotePwshString(params.Name)))
	}

	return strings.Join(cmd, " ")
}

// UserDelete removes a local user by SID or Name.
// It returns a *winerror.WinError if the windows client returns an error.
func (c *Client) UserDelete(ctx context.Context, params UserDeleteParams) error {
	var o userObject

	// Assert needed parameters
	if params.Name == "" && params.SID == "" {
		return errors.New("windows.local.accounts.UserDelete: user parameter 'Name' or 'SID' must be set")
	}

	// Run command
	cmd := params.pwshCommand()
	if err := run(ctx, c, cmd, &o); err != nil {
		return winerror.Errorf(cmd, "windows.local.accounts.UserDelete: %w", err)
	}

	return nil
}
