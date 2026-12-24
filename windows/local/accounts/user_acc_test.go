package accounts_test

import (
	"context"
	"fmt"
	"time"

	"github.com/d-strobel/gowindows/v2/windows/local/accounts"
)

// We insert numbers into the function names to ensure that
// the test functions for each local_* file run in a specific order.
func (suite *LocalAccTestSuite) TestUser1Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, c := range suite.clients {
		u, err := c.UserRead(ctx, accounts.UserReadParams{Name: "Administrator"})
		suite.Require().NoError(err)
		suite.Equal("Administrator", u.Name)
		suite.Equal("Built-in account for administering the computer/domain", u.Description)
		suite.True(u.PasswordRequired)
		suite.False(u.PasswordLastSet.IsZero())
		// The built-in Administrator always has the well-known RID 500.
		suite.Regexp(`^S-1-5-21-[\d-]+-500$`, u.SID)
	}
}

func (suite *LocalAccTestSuite) TestUser2List() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, c := range suite.clients {
		users, err := c.UserList(ctx)
		suite.Require().NoError(err)

		byName := make(map[string]accounts.User, len(users))
		for _, u := range users {
			byName[u.Name] = u
		}

		admin, ok := byName["Administrator"]
		suite.Require().True(ok, "Administrator not in list")
		suite.Regexp(`^S-1-5-21-[\d-]+-500$`, admin.SID)

		guest, ok := byName["Guest"]
		suite.Require().True(ok, "Guest not in list")
		suite.False(guest.Enabled)
		suite.Regexp(`^S-1-5-21-[\d-]+-501$`, guest.SID)

		_, ok = byName[suite.username]
		suite.True(ok, "test user %q not in list", suite.username)

		// The list must return the same data as a single read.
		read, err := c.UserRead(ctx, accounts.UserReadParams{Name: "Administrator"})
		suite.Require().NoError(err)
		suite.Equal(read, admin)
	}
}

func (suite *LocalAccTestSuite) TestUser3Create() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Must lie in the future, otherwise the account is created without an expiry date.
	accountExpires := time.Now().UTC().AddDate(1, 0, 0).Truncate(time.Hour)

	for i, c := range suite.clients {
		params := accounts.UserCreateParams{
			Name:                 fmt.Sprintf("Test-User-%d", i),
			Description:          "This is a test user",
			FullName:             fmt.Sprintf("Full-Test-User-%d", i),
			Password:             "Start123!!!",
			PasswordNeverExpires: true,
			AccountExpires:       accountExpires,
			Enabled:              true,
		}
		u, err := c.UserCreate(ctx, params)
		suite.Require().NoError(err)
		suite.Equal(params.Name, u.Name)
		suite.Equal(params.Description, u.Description)
		suite.Equal(params.FullName, u.FullName)
		suite.True(u.PasswordExpires.IsZero())
		suite.Equal(accountExpires, u.AccountExpires)
		suite.False(u.UserMayChangePassword)
		suite.True(u.Enabled)
	}
}

func (suite *LocalAccTestSuite) TestUser4Update() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	accountExpires := time.Now().UTC().AddDate(2, 0, 0).Truncate(time.Hour)

	for i, c := range suite.clients {
		params := accounts.UserUpdateParams{
			Name:           fmt.Sprintf("Test-User-%d", i),
			Description:    new("Updated - This is a test user"),
			FullName:       new(fmt.Sprintf("Updated-Full-Test-User-%d", i)),
			Password:       "Start123!!!3",
			AccountExpires: &accountExpires,
			Enabled:        new(false),
		}
		err := c.UserUpdate(ctx, params)
		suite.Require().NoError(err)

		u, err := c.UserRead(ctx, accounts.UserReadParams{Name: params.Name})
		suite.Require().NoError(err)
		suite.Equal(*params.Description, u.Description)
		suite.Equal(*params.FullName, u.FullName)
		suite.Equal(accountExpires, u.AccountExpires)
		suite.False(u.Enabled)
	}
}

// TestUser4UpdatePartial verifies that UserUpdate only changes the fields that are set.
func (suite *LocalAccTestSuite) TestUser4UpdatePartial() {
	ctx := context.Background()

	accountExpires := time.Now().UTC().AddDate(3, 0, 0).Truncate(time.Hour)

	for i, c := range suite.clients {
		name := fmt.Sprintf("Test-User-%d", i)

		// Each case builds on the state left by the previous one.
		tcs := []struct {
			description string
			params      accounts.UserUpdateParams
			// change applies the expected changes to the user read before the update.
			change func(u *accounts.User)
		}{
			{
				"only Name changes nothing",
				accounts.UserUpdateParams{Name: name},
				func(u *accounts.User) {},
			},
			{
				"only Password",
				accounts.UserUpdateParams{Name: name, Password: "Start123!!!4"},
				func(u *accounts.User) {},
			},
			{
				"only Description",
				accounts.UserUpdateParams{Name: name, Description: new("Partial update")},
				func(u *accounts.User) { u.Description = "Partial update" },
			},
			{
				"only FullName",
				accounts.UserUpdateParams{Name: name, FullName: new("Partial-Full-Name")},
				func(u *accounts.User) { u.FullName = "Partial-Full-Name" },
			},
			{
				"clear Description",
				accounts.UserUpdateParams{Name: name, Description: new("")},
				func(u *accounts.User) { u.Description = "" },
			},
			{
				"clear FullName",
				accounts.UserUpdateParams{Name: name, FullName: new("")},
				func(u *accounts.User) { u.FullName = "" },
			},
			{
				"enable",
				accounts.UserUpdateParams{Name: name, Enabled: new(true)},
				func(u *accounts.User) { u.Enabled = true },
			},
			{
				"disable",
				accounts.UserUpdateParams{Name: name, Enabled: new(false)},
				func(u *accounts.User) { u.Enabled = false },
			},
			{
				"only AccountExpires",
				accounts.UserUpdateParams{Name: name, AccountExpires: &accountExpires},
				func(u *accounts.User) { u.AccountExpires = accountExpires },
			},
			{
				"AccountNeverExpires",
				accounts.UserUpdateParams{Name: name, AccountNeverExpires: true},
				func(u *accounts.User) { u.AccountExpires = time.Time{} },
			},
			{
				"UserMayChangePassword on",
				accounts.UserUpdateParams{Name: name, UserMayChangePassword: new(true)},
				func(u *accounts.User) { u.UserMayChangePassword = true },
			},
			{
				"UserMayChangePassword off",
				accounts.UserUpdateParams{Name: name, UserMayChangePassword: new(false)},
				func(u *accounts.User) { u.UserMayChangePassword = false },
			},
			{
				"PasswordNeverExpires off",
				accounts.UserUpdateParams{Name: name, PasswordNeverExpires: new(false)},
				func(u *accounts.User) {},
			},
			{
				"PasswordNeverExpires on",
				accounts.UserUpdateParams{Name: name, PasswordNeverExpires: new(true)},
				func(u *accounts.User) {},
			},
		}

		for _, tc := range tcs {
			suite.Run(fmt.Sprintf("%T: %s", c.Connection, tc.description), func() {
				before, err := c.UserRead(ctx, accounts.UserReadParams{Name: name})
				suite.Require().NoError(err)

				suite.Require().NoError(c.UserUpdate(ctx, tc.params))

				after, err := c.UserRead(ctx, accounts.UserReadParams{Name: name})
				suite.Require().NoError(err)

				expected := before
				tc.change(&expected)

				// PasswordNeverExpires is only visible through PasswordExpires.
				if tc.params.PasswordNeverExpires != nil {
					suite.Equal(*tc.params.PasswordNeverExpires, after.PasswordExpires.IsZero())
					expected.PasswordExpires = after.PasswordExpires
				}

				// Setting a password moves the password related timestamps.
				if tc.params.Password != "" {
					suite.True(after.PasswordLastSet.After(before.PasswordLastSet))
					expected.PasswordLastSet = after.PasswordLastSet
					expected.PasswordChangeableDate = after.PasswordChangeableDate
					expected.PasswordExpires = after.PasswordExpires
				}

				suite.Equal(expected, after)
			})
		}

		// Update by SID instead of Name.
		u, err := c.UserRead(ctx, accounts.UserReadParams{Name: name})
		suite.Require().NoError(err)

		err = c.UserUpdate(ctx, accounts.UserUpdateParams{SID: u.SID, Description: new("Updated by SID"), Enabled: new(true)})
		suite.Require().NoError(err)

		u, err = c.UserRead(ctx, accounts.UserReadParams{Name: name})
		suite.Require().NoError(err)
		suite.Equal("Updated by SID", u.Description)
		suite.True(u.Enabled)
	}
}

func (suite *LocalAccTestSuite) TestUser5Delete() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		params := accounts.UserDeleteParams{
			Name: fmt.Sprintf("Test-User-%d", i),
		}
		err := c.UserDelete(ctx, params)
		suite.NoError(err)
	}
}
