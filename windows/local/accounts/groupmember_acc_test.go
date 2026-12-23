package accounts_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/d-strobel/gowindows/windows/local/accounts"
)

var groupMemberTestCases = []string{
	"Guest",
	"DefaultAccount",
}

// We insert numbers into the function names to ensure that
// the test functions for each local_* file run in a specific order.
func (suite *LocalAccTestSuite) TestGroupMember1Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, c := range suite.clients {
		params := accounts.GroupMemberReadParams{
			Name:   "Administrators",
			Member: "Administrator",
		}
		m, err := c.GroupMemberRead(ctx, params)
		suite.Require().NoError(err)
		// Name is "<COMPUTERNAME>\Administrator", the computer name depends on the test machine.
		suite.Regexp(`^[^\\]+\\Administrator$`, m.Name)
		suite.Regexp(`^S-1-5-21-[\d-]+-500$`, m.SID.Value)
		suite.Equal("User", m.ObjectClass)
	}
}

func (suite *LocalAccTestSuite) TestGroupMember2List() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, c := range suite.clients {
		members, err := c.GroupMemberList(ctx, accounts.GroupMemberListParams{
			Name: "Administrators",
		})
		suite.Require().NoError(err)

		var names []string
		for _, m := range members {
			_, name, _ := strings.Cut(m.Name, `\`)
			names = append(names, name)
		}
		suite.Contains(names, "Administrator")
		suite.Contains(names, suite.username)
	}
}

func (suite *LocalAccTestSuite) TestGroupMember3Create() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		params := accounts.GroupMemberCreateParams{
			Name:   "Administrators",
			Member: groupMemberTestCases[i],
		}
		err := c.GroupMemberCreate(ctx, params)
		suite.NoError(err)
	}
}

func (suite *LocalAccTestSuite) TestGroupMember4Delete() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		params := accounts.GroupMemberDeleteParams{
			Name:   "Administrators",
			Member: groupMemberTestCases[i],
		}
		err := c.GroupMemberDelete(ctx, params)
		suite.NoError(err)
	}
}

// TestGroupMember5ListCount covers groups with zero, one and two members, because
// PowerShell returns a single object instead of an array for one result.
func (suite *LocalAccTestSuite) TestGroupMember5ListCount() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		group := fmt.Sprintf("gowindows-count-test-%d", i)
		// Make sure the group doesn't exist before and is removed afterwards.
		_ = c.GroupDelete(ctx, accounts.GroupDeleteParams{Name: group})
		_, err := c.GroupCreate(ctx, accounts.GroupCreateParams{Name: group})
		suite.Require().NoError(err)
		defer func() { suite.NoError(c.GroupDelete(ctx, accounts.GroupDeleteParams{Name: group})) }()

		members, err := c.GroupMemberList(ctx, accounts.GroupMemberListParams{Name: group})
		suite.Require().NoError(err)
		suite.Empty(members)

		for count, member := range []string{"Guest", "DefaultAccount"} {
			err = c.GroupMemberCreate(ctx, accounts.GroupMemberCreateParams{Name: group, Member: member})
			suite.Require().NoError(err)

			members, err = c.GroupMemberList(ctx, accounts.GroupMemberListParams{Name: group})
			suite.Require().NoError(err)
			suite.Len(members, count+1)
		}
	}
}
