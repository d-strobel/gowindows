package accounts_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/d-strobel/gowindows/v2/windows/local/accounts"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// createTestGroup creates a group that is removed after the test.
func (suite *LocalAccTestSuite) createTestGroup(c accounts.Client, name string) accounts.Group {
	ctx := context.Background()
	params := accounts.GroupDeleteParams{Name: name}

	// Remove leftovers of an aborted test run.
	_ = c.GroupDelete(ctx, params)
	suite.T().Cleanup(func() { _ = c.GroupDelete(ctx, params) })

	g, err := c.GroupCreate(ctx, accounts.GroupCreateParams{Name: name, Description: "This is a test group"})
	suite.Require().NoError(err)
	return g
}

func (suite *LocalAccTestSuite) TestGroupRead() {
	ctx := context.Background()

	for _, c := range suite.clients {
		params := accounts.GroupReadParams{
			Name: "Users",
		}
		g, err := c.GroupRead(ctx, params)
		suite.Require().NoError(err)
		suite.Equal(accounts.Group{
			Name:        "Users",
			Description: "Users are prevented from making accidental or intentional system-wide changes and can run most applications",
			SID:         "S-1-5-32-545",
		}, g)
	}
}

func (suite *LocalAccTestSuite) TestGroupList() {
	ctx := context.Background()

	for _, c := range suite.clients {
		g, err := c.GroupList(ctx)
		suite.Require().NoError(err)
		suite.Contains(g, accounts.Group{
			Name:        "Users",
			Description: "Users are prevented from making accidental or intentional system-wide changes and can run most applications",
			SID:         "S-1-5-32-545",
		})
		suite.Contains(g, accounts.Group{
			Name:        "Administrators",
			Description: "Administrators have complete and unrestricted access to the computer/domain",
			SID:         "S-1-5-32-544",
		})
	}
}

func (suite *LocalAccTestSuite) TestGroupCreate() {
	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-group-create-%d", i)
		g := suite.createTestGroup(c, name)
		suite.Equal(name, g.Name)
		suite.Equal("This is a test group", g.Description)
	}
}

// TestGroupUpdate verifies updating and clearing the description by name and SID.
func (suite *LocalAccTestSuite) TestGroupUpdate() {
	ctx := context.Background()

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-group-update-%d", i)
		before := suite.createTestGroup(c, name)

		g, err := c.GroupUpdate(ctx, accounts.GroupUpdateParams{Name: name, Description: new("This is a test group updated")})
		suite.Require().NoError(err)
		suite.Equal("This is a test group updated", g.Description)

		_, err = c.GroupUpdate(ctx, accounts.GroupUpdateParams{Name: name, Description: new("")})
		suite.Require().NoError(err)

		g, err = c.GroupRead(ctx, accounts.GroupReadParams{Name: name})
		suite.Require().NoError(err)
		suite.Empty(strings.TrimSpace(g.Description))
		suite.Equal(before.SID, g.SID)

		updated, err := c.GroupUpdate(ctx, accounts.GroupUpdateParams{SID: before.SID, Description: new("Updated by SID")})
		suite.Require().NoError(err)
		suite.Equal("Updated by SID", updated.Description)
		suite.Equal(before.SID, updated.SID)
	}
}

func (suite *LocalAccTestSuite) TestGroupDelete() {
	ctx := context.Background()

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-group-delete-%d", i)
		suite.createTestGroup(c, name)

		suite.Require().NoError(c.GroupDelete(ctx, accounts.GroupDeleteParams{Name: name}))

		_, err := c.GroupRead(ctx, accounts.GroupReadParams{Name: name})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}
