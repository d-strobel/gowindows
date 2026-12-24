package dhcp_test

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"github.com/d-strobel/gowindows/v2/windows/dhcp"
	"github.com/d-strobel/gowindows/v2/winerror"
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
		suite.Equal(scopeTestNet(i, 0), s.ScopeId)
		suite.Equal(scopeTestNet(i, 10), s.StartRange)
		suite.Equal(scopeTestNet(i, 100), s.EndRange)
		suite.Equal("Inactive", s.State)
		suite.Equal(26*time.Hour+30*time.Minute, s.LeaseDuration)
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
		suite.Equal("255.255.255.0", s.SubnetMask.String())
	}
}

func (suite *DhcpAccTestSuite) TestScopeV43Update() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		s, err := c.ScopeV4Update(ctx, dhcp.ScopeV4UpdateParams{
			ScopeId:     scopeTestNet(i, 0),
			Name:        fmt.Sprintf("gowindows-scope-updated-%d", i),
			Description: new("updated"),
		})
		suite.Require().NoError(err)
		suite.Equal(fmt.Sprintf("gowindows-scope-updated-%d", i), s.Name)
		suite.Equal("updated", s.Description)
	}
}

// TestScopeV43UpdatePartial verifies that ScopeV4Update only changes the fields that are set.
func (suite *DhcpAccTestSuite) TestScopeV43UpdatePartial() {
	ctx := context.Background()

	for i, c := range suite.clients {
		scopeID := scopeTestNet(i, 0)

		// Each case builds on the state left by the previous one.
		tcs := []struct {
			description string
			params      dhcp.ScopeV4UpdateParams
			// change applies the expected changes to the scope read before the update.
			change func(s *dhcp.ScopeV4)
		}{
			{"only ScopeId changes nothing", dhcp.ScopeV4UpdateParams{}, func(s *dhcp.ScopeV4) {}},
			{"enable", dhcp.ScopeV4UpdateParams{Enabled: new(true)}, func(s *dhcp.ScopeV4) { s.State = "Active" }},
			{"only Name keeps it enabled", dhcp.ScopeV4UpdateParams{Name: fmt.Sprintf("gowindows-partial-%d", i)}, func(s *dhcp.ScopeV4) { s.Name = fmt.Sprintf("gowindows-partial-%d", i) }},
			{"disable", dhcp.ScopeV4UpdateParams{Enabled: new(false)}, func(s *dhcp.ScopeV4) { s.State = "Inactive" }},
			{"clear Description", dhcp.ScopeV4UpdateParams{Description: new("")}, func(s *dhcp.ScopeV4) { s.Description = "" }},
			{"set Delay", dhcp.ScopeV4UpdateParams{Delay: new(uint16(100))}, func(s *dhcp.ScopeV4) { s.Delay = 100 }},
			{"reset Delay", dhcp.ScopeV4UpdateParams{Delay: new(uint16(0))}, func(s *dhcp.ScopeV4) { s.Delay = 0 }},
			{"only LeaseDuration", dhcp.ScopeV4UpdateParams{LeaseDuration: 48 * time.Hour}, func(s *dhcp.ScopeV4) { s.LeaseDuration = 48 * time.Hour }},
			{"ActivatePolicies off", dhcp.ScopeV4UpdateParams{ActivatePolicies: new(false)}, func(s *dhcp.ScopeV4) { s.ActivatePolicies = false }},
			{"ActivatePolicies on", dhcp.ScopeV4UpdateParams{ActivatePolicies: new(true)}, func(s *dhcp.ScopeV4) { s.ActivatePolicies = true }},
			{"NapEnable off", dhcp.ScopeV4UpdateParams{NapEnable: new(false)}, func(s *dhcp.ScopeV4) { s.NapEnable = false }},
			{"Type Both with MaxBootpClients", dhcp.ScopeV4UpdateParams{Type: "Both", MaxBootpClients: new(uint32(10))}, func(s *dhcp.ScopeV4) { s.MaxBootpClients = 10 }},
			{"MaxBootpClients zero", dhcp.ScopeV4UpdateParams{MaxBootpClients: new(uint32(0))}, func(s *dhcp.ScopeV4) { s.MaxBootpClients = 0 }},
		}

		for _, tc := range tcs {
			suite.Run(fmt.Sprintf("%T: %s", c.Connection, tc.description), func() {
				before, err := c.ScopeV4Read(ctx, dhcp.ScopeV4ReadParams{ScopeId: scopeID})
				suite.Require().NoError(err)

				tc.params.ScopeId = scopeID
				_, err = c.ScopeV4Update(ctx, tc.params)
				suite.Require().NoError(err)

				after, err := c.ScopeV4Read(ctx, dhcp.ScopeV4ReadParams{ScopeId: scopeID})
				suite.Require().NoError(err)

				expected := before
				tc.change(&expected)
				suite.Equal(expected, after)
			})
		}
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
