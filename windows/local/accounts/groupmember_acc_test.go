package accounts_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/d-strobel/gowindows/v2/windows/local/accounts"
)

func (suite *LocalAccTestSuite) TestGroupMemberRead() {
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
		suite.Regexp(`^S-1-5-21-[\d-]+-500$`, m.SID)
		suite.Equal("User", m.ObjectClass)
	}
}

func (suite *LocalAccTestSuite) TestGroupMemberList() {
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

// TestGroupMemberCreateDelete covers groups with zero, one and two members, because
// PowerShell returns a single object instead of an array for one result.
func (suite *LocalAccTestSuite) TestGroupMemberCreateDelete() {
	ctx := context.Background()

	for i, c := range suite.clients {
		group := fmt.Sprintf("gowindows-member-test-%d", i)
		suite.createTestGroup(c, group)

		members, err := c.GroupMemberList(ctx, accounts.GroupMemberListParams{Name: group})
		suite.Require().NoError(err)
		suite.Empty(members)

		testMembers := []string{"Guest", "DefaultAccount"}
		for count, member := range testMembers {
			err = c.GroupMemberCreate(ctx, accounts.GroupMemberCreateParams{Name: group, Member: member})
			suite.Require().NoError(err)

			members, err = c.GroupMemberList(ctx, accounts.GroupMemberListParams{Name: group})
			suite.Require().NoError(err)
			suite.Len(members, count+1)
		}

		for _, member := range testMembers {
			err = c.GroupMemberDelete(ctx, accounts.GroupMemberDeleteParams{Name: group, Member: member})
			suite.Require().NoError(err)
		}

		members, err = c.GroupMemberList(ctx, accounts.GroupMemberListParams{Name: group})
		suite.Require().NoError(err)
		suite.Empty(members)
	}
}
