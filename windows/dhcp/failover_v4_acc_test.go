package dhcp_test

import (
	"context"
	"net/netip"

	"github.com/d-strobel/gowindows/v2/windows/dhcp"
	"github.com/d-strobel/gowindows/v2/winerror"
)

func (suite *DhcpAccTestSuite) TestFailoverV4Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, c := range suite.clients {
		_, err := c.FailoverV4Read(ctx, dhcp.FailoverV4ReadParams{Name: "gowindows-does-not-exist"})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}

func (suite *DhcpAccTestSuite) TestFailoverV4Create() {
	ctx := context.Background()
	const name = "gowindows-failover"
	scopeId := netip.MustParseAddr("192.168.98.0")

	_, err := suite.standalone.ScopeV4Create(ctx, dhcp.ScopeV4CreateParams{
		Name:       name,
		StartRange: netip.MustParseAddr("192.168.98.10"),
		EndRange:   netip.MustParseAddr("192.168.98.20"),
		SubnetMask: netip.MustParseAddr("255.255.255.0"),
	})
	suite.Require().NoError(err)
	defer func() {
		suite.NoError(suite.standalone.ScopeV4Delete(ctx, dhcp.ScopeV4DeleteParams{ScopeId: scopeId}))
	}()

	// There is no FailoverV4Delete yet. This also removes the scope from the partner.
	defer func() {
		result, err := suite.standalone.Connection.RunWithPowershell(ctx, "Remove-DhcpServerv4Failover -Name '"+name+"' -Force")
		suite.NoError(err)
		suite.Zero(result.ExitCode, result.StdErr)
	}()

	created, err := suite.standalone.FailoverV4Create(ctx, dhcp.FailoverV4CreateParams{
		Name:               name,
		PartnerServerName:  "win2022ad.vagrant.local",
		ScopeIds:           []netip.Addr{scopeId},
		LoadBalancePercent: 60,
		SharedSecret:       "gowindows-secret",
	})
	suite.Require().NoError(err)
	suite.Equal(name, created.Name)
	suite.Equal([]netip.Addr{scopeId}, created.ScopeId)
	suite.Equal(netip.MustParseAddr("192.168.99.2"), created.SecondaryServerIp)
	suite.Equal(uint32(60), created.LoadBalancePercent)
	suite.True(created.EnableAuth)

	read, err := suite.standalone.FailoverV4Read(ctx, dhcp.FailoverV4ReadParams{Name: name})
	suite.Require().NoError(err)
	suite.Equal(created.Name, read.Name)
	suite.Equal(created.ScopeId, read.ScopeId)
}
