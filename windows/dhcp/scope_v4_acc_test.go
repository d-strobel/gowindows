package dhcp_test

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"github.com/d-strobel/gowindows/windows/dhcp"
	"github.com/d-strobel/gowindows/winerror"
)

// scopeTestNet returns an address in the scope network of the client with the given index.
func scopeTestNet(i int, host byte) netip.Addr {
	return netip.AddrFrom4([4]byte{192, 168, byte(100 + i), host})
}

// We insert numbers into the function names to ensure that
// the test functions for each scope_* file run in a specific order.
func (suite *DhcpAccTestSuite) TestScopeV41Create() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		s, err := c.ScopeV4Create(ctx, dhcp.ScopeV4CreateParams{
			Name:          fmt.Sprintf("gowindows-scope-%d", i),
			Description:   "gowindows acceptance test",
			StartRange:    scopeTestNet(i, 10),
			EndRange:      scopeTestNet(i, 100),
			SubnetMask:    netip.MustParseAddr("255.255.255.0"),
			LeaseDuration: 26*time.Hour + 30*time.Minute,
		})
		suite.Require().NoError(err)
		suite.Equal(scopeTestNet(i, 0), s.ScopeId.Address)
		suite.Equal(scopeTestNet(i, 10), s.StartRange.Address)
		suite.Equal(scopeTestNet(i, 100), s.EndRange.Address)
		suite.Equal("Inactive", s.State)
		suite.Equal(26*time.Hour+30*time.Minute, s.LeaseDuration.Duration)
	}
}

func (suite *DhcpAccTestSuite) TestScopeV42Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		s, err := c.ScopeV4Read(ctx, dhcp.ScopeV4ReadParams{ScopeId: scopeTestNet(i, 0)})
		suite.Require().NoError(err)
		suite.Equal(fmt.Sprintf("gowindows-scope-%d", i), s.Name)
		suite.Equal("gowindows acceptance test", s.Description)
		suite.Equal("255.255.255.0", s.SubnetMask.Address.String())
	}
}

func (suite *DhcpAccTestSuite) TestScopeV43Update() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		s, err := c.ScopeV4Update(ctx, dhcp.ScopeV4UpdateParams{
			ScopeId:     scopeTestNet(i, 0),
			Name:        fmt.Sprintf("gowindows-scope-updated-%d", i),
			Description: "updated",
		})
		suite.Require().NoError(err)
		suite.Equal(fmt.Sprintf("gowindows-scope-updated-%d", i), s.Name)
		suite.Equal("updated", s.Description)
	}
}

func (suite *DhcpAccTestSuite) TestScopeV44Delete() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		err := c.ScopeV4Delete(ctx, dhcp.ScopeV4DeleteParams{ScopeId: scopeTestNet(i, 0)})
		suite.NoError(err)

		_, err = c.ScopeV4Read(ctx, dhcp.ScopeV4ReadParams{ScopeId: scopeTestNet(i, 0)})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}
