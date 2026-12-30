package accounts_test

import (
	"context"
	"fmt"
	"time"

	"github.com/d-strobel/gowindows/v2/windows/local/accounts"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// createTestUser creates a user that is removed after the test.
func (suite *LocalAccTestSuite) createTestUser(c accounts.Client, params accounts.UserCreateParams) accounts.User {
	ctx := context.Background()
	del := accounts.UserDeleteParams{Name: params.Name}

	// Remove leftovers of an aborted test run.
	_ = c.UserDelete(ctx, del)
	suite.T().Cleanup(func() { _ = c.UserDelete(ctx, del) })

	u, err := c.UserCreate(ctx, params)
	suite.Require().NoError(err)
	return u
}

func (suite *LocalAccTestSuite) TestUserRead() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, c := range suite.clients {
		u, err := c.UserRead(ctx, accounts.UserReadParams{Name: "Administrator"})
		suite.Require().NoError(err)
		suite.Equal("Administrator", u.Name)
		suite.Equal("Built-in account for administering the computer/domain", u.Description)
		suite.True(u.PasswordRequired)
		suite.Require().NotNil(u.PasswordLastSet)
		suite.False(u.PasswordLastSet.IsZero())
		// The built-in Administrator always has the well-known RID 500.
		suite.Regexp(`^S-1-5-21-[\d-]+-500$`, u.SID)
	}
}

func (suite *LocalAccTestSuite) TestUserList() {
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

func (suite *LocalAccTestSuite) TestUserCreate() {
	// Must lie in the future, otherwise UserCreate fails.
	accountExpires := time.Now().UTC().AddDate(1, 0, 0).Truncate(time.Hour)

	for i, c := range suite.clients {
		params := accounts.UserCreateParams{
			Name:                 fmt.Sprintf("gowindows-create-%d", i),
			Description:          "This is a test user",
			FullName:             fmt.Sprintf("Full-Test-User-%d", i),
			Password:             "Start123!!!",
			PasswordNeverExpires: true,
			AccountExpires:       accountExpires,
			Enabled:              new(true),
		}
		u := suite.createTestUser(c, params)
		suite.Equal(params.Name, u.Name)
		suite.Equal(params.Description, u.Description)
		suite.Equal(params.FullName, u.FullName)
		suite.Nil(u.PasswordExpires)
		suite.Require().NotNil(u.AccountExpires)
		suite.Equal(accountExpires, *u.AccountExpires)
		suite.True(u.UserMayChangePassword)
		suite.True(u.Enabled)
	}
}

func (suite *LocalAccTestSuite) TestUserUpdate() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	accountExpires := time.Now().UTC().AddDate(2, 0, 0).Truncate(time.Hour)

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-update-%d", i)
		suite.createTestUser(c, accounts.UserCreateParams{Name: name, Password: "Start123!!!", Enabled: new(true)})

		params := accounts.UserUpdateParams{
			Name:           name,
			Description:    new("Updated - This is a test user"),
			FullName:       new(fmt.Sprintf("Updated-Full-Test-User-%d", i)),
			Password:       new("Start123!!!3"),
			AccountExpires: &accountExpires,
			Enabled:        new(false),
		}
		u, err := c.UserUpdate(ctx, params)
		suite.Require().NoError(err)
		suite.Equal(*params.Description, u.Description)
		suite.Equal(*params.FullName, u.FullName)
		suite.Require().NotNil(u.AccountExpires)
		suite.Equal(accountExpires, *u.AccountExpires)
		suite.False(u.Enabled)
	}
}

// TestUserUpdatePartial verifies that UserUpdate only changes the fields that are set.
func (suite *LocalAccTestSuite) TestUserUpdatePartial() {
	ctx := context.Background()

	accountExpires := time.Now().UTC().AddDate(3, 0, 0).Truncate(time.Hour)

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-partial-%d", i)
		suite.createTestUser(c, accounts.UserCreateParams{
			Name:                 name,
			Description:          "This is a test user",
			FullName:             "Full-Test-User",
			Password:             "Start123!!!",
			PasswordNeverExpires: true,
		})

		_, err := c.UserUpdate(ctx, accounts.UserUpdateParams{Name: name})
		suite.ErrorContains(err, "at least one optional user parameter must be set")

		// Each case builds on the state left by the previous one.
		tcs := []struct {
			description string
			params      accounts.UserUpdateParams
			// change applies the expected changes to the user read before the update.
			change func(u *accounts.User)
		}{
			{
				"only Password",
				accounts.UserUpdateParams{Name: name, Password: new("Start123!!!4")},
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
				func(u *accounts.User) { u.AccountExpires = &accountExpires },
			},
			{
				"AccountNeverExpires",
				accounts.UserUpdateParams{Name: name, AccountNeverExpires: true},
				func(u *accounts.User) { u.AccountExpires = nil },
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

				// PasswordLastSet has a one second resolution in the returned JSON.
				if tc.params.Password != nil {
					time.Sleep(time.Second)
				}

				updated, err := c.UserUpdate(ctx, tc.params)
				suite.Require().NoError(err)

				after, err := c.UserRead(ctx, accounts.UserReadParams{Name: name})
				suite.Require().NoError(err)

				expected := before
				tc.change(&expected)

				// PasswordNeverExpires is only visible through PasswordExpires.
				if tc.params.PasswordNeverExpires != nil {
					suite.Equal(*tc.params.PasswordNeverExpires, after.PasswordExpires == nil)
					expected.PasswordExpires = after.PasswordExpires
				}

				// Setting a password moves the password related timestamps.
				if tc.params.Password != nil {
					suite.Require().NotNil(before.PasswordLastSet)
					suite.Require().NotNil(after.PasswordLastSet)
					suite.True(after.PasswordLastSet.After(*before.PasswordLastSet))
					expected.PasswordLastSet = after.PasswordLastSet
					expected.PasswordChangeableDate = after.PasswordChangeableDate
					expected.PasswordExpires = after.PasswordExpires
				}

				suite.Equal(expected, after)
				suite.Equal(after, updated)
			})
		}

		// Update by SID instead of Name.
		u, err := c.UserRead(ctx, accounts.UserReadParams{Name: name})
		suite.Require().NoError(err)

		_, err = c.UserUpdate(ctx, accounts.UserUpdateParams{SID: u.SID, Description: new("Updated by SID"), Enabled: new(true)})
		suite.Require().NoError(err)

		u, err = c.UserRead(ctx, accounts.UserReadParams{Name: name})
		suite.Require().NoError(err)
		suite.Equal("Updated by SID", u.Description)
		suite.True(u.Enabled)
	}
}

func (suite *LocalAccTestSuite) TestUserDelete() {
	ctx := context.Background()

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-delete-%d", i)
		suite.createTestUser(c, accounts.UserCreateParams{Name: name, Password: "Start123!!!"})

		suite.Require().NoError(c.UserDelete(ctx, accounts.UserDeleteParams{Name: name}))

		_, err := c.UserRead(ctx, accounts.UserReadParams{Name: name})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}
