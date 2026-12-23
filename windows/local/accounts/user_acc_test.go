package accounts_test

import (
	"context"
	"fmt"
	"time"

	"github.com/d-strobel/gowindows/windows/local/accounts"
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
		suite.Regexp(`^S-1-5-21-[\d-]+-500$`, u.SID.Value)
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
		suite.Regexp(`^S-1-5-21-[\d-]+-500$`, admin.SID.Value)

		guest, ok := byName["Guest"]
		suite.Require().True(ok, "Guest not in list")
		suite.False(guest.Enabled)
		suite.Regexp(`^S-1-5-21-[\d-]+-501$`, guest.SID.Value)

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
		suite.Equal(accountExpires, u.AccountExpires.Time)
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
			Description:    "Updated - This is a test user",
			FullName:       fmt.Sprintf("Updated-Full-Test-User-%d", i),
			Password:       "Start123!!!3",
			AccountExpires: accountExpires,
			Enabled:        false,
		}
		err := c.UserUpdate(ctx, params)
		suite.Require().NoError(err)

		u, err := c.UserRead(ctx, accounts.UserReadParams{Name: params.Name})
		suite.Require().NoError(err)
		suite.Equal(params.Description, u.Description)
		suite.Equal(params.FullName, u.FullName)
		suite.Equal(accountExpires, u.AccountExpires.Time)
		suite.False(u.Enabled)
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
