package dhcp_test

import (
	"context"
	"errors"
	"net/netip"
	"time"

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

	// This also removes the scope from the partner.
	// The failover is already gone if the test reaches its end.
	defer func() {
		err := suite.standalone.FailoverV4Delete(ctx, dhcp.FailoverV4DeleteParams{Name: name, Force: true})
		if !errors.Is(err, winerror.ErrNotFound) {
			suite.NoError(err)
		}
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
	// The state changes from Startup to Normal shortly after the creation.
	created.State = read.State
	suite.Equal(created, read)
	suite.Equal(netip.MustParseAddr("192.168.99.1"), read.PrimaryServerIp)
	suite.Equal("LoadBalance", read.Mode)
	suite.Equal("PrimaryServer", read.ServerType)
	suite.Equal(time.Hour, read.MaxClientLeadTime)

	// The partner holds the same relationship, read it over WinRM and SSH.
	for _, c := range suite.clients {
		partner, err := c.FailoverV4Read(ctx, dhcp.FailoverV4ReadParams{Name: name})
		suite.Require().NoError(err)
		suite.Equal(created.Name, partner.Name)
		suite.Equal(created.ScopeId, partner.ScopeId)
		suite.Equal("SecondaryServer", partner.ServerType)
		suite.Equal(uint32(40), partner.LoadBalancePercent)
		suite.Equal(created.MaxClientLeadTime, partner.MaxClientLeadTime)
		suite.True(partner.EnableAuth)
	}

	autoStateTransition := true
	loadBalancePercent := uint32(70)
	updated, err := suite.standalone.FailoverV4Update(ctx, dhcp.FailoverV4UpdateParams{
		Name:                name,
		AutoStateTransition: &autoStateTransition,
		LoadBalancePercent:  &loadBalancePercent,
		MaxClientLeadTime:   new(2 * time.Hour),
		StateSwitchInterval: new(3 * time.Hour),
		SharedSecret:        new("gowindows-secret-updated"),
	})
	suite.Require().NoError(err)
	suite.True(updated.AutoStateTransition)
	suite.Equal(loadBalancePercent, updated.LoadBalancePercent)
	suite.Equal(2*time.Hour, updated.MaxClientLeadTime)
	suite.Require().NotNil(updated.StateSwitchInterval)
	suite.Equal(3*time.Hour, *updated.StateSwitchInterval)

	reservePercent := uint32(10)
	updated, err = suite.standalone.FailoverV4Update(ctx, dhcp.FailoverV4UpdateParams{
		Name:           name,
		Mode:           new("HotStandby"),
		ReservePercent: &reservePercent,
	})
	suite.Require().NoError(err)
	suite.Equal("HotStandby", updated.Mode)
	suite.Require().NotNil(updated.ReservePercent)
	suite.Equal(reservePercent, *updated.ReservePercent)

	read, err = suite.standalone.FailoverV4Read(ctx, dhcp.FailoverV4ReadParams{Name: name})
	suite.Require().NoError(err)
	updated.State = read.State
	suite.Equal(updated, read)

	suite.Require().NoError(suite.standalone.FailoverV4Delete(ctx, dhcp.FailoverV4DeleteParams{Name: name}))
	_, err = suite.standalone.FailoverV4Read(ctx, dhcp.FailoverV4ReadParams{Name: name})
	suite.ErrorIs(err, winerror.ErrNotFound)
}
