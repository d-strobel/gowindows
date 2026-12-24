package dns_test

import (
	"context"
	"net/netip"

	"github.com/d-strobel/gowindows/v2/windows/dns"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// We insert numbers into the function names to ensure that
// the test functions for each zone_* file run in a specific order.
func (suite *DnsAccTestSuite) TestZone1Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, c := range suite.clients {
		z, err := c.ZoneRead(ctx, dns.ZoneReadParams{Name: testZone})
		suite.Require().NoError(err)
		suite.Equal(testZone, z.ZoneName)
		suite.Equal("Primary", z.ZoneType)
		suite.True(z.IsDsIntegrated)

		_, err = c.ZoneRead(ctx, dns.ZoneReadParams{Name: "gowindows-does-not-exist.test"})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}

func (suite *DnsAccTestSuite) TestZone2List() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, c := range suite.clients {
		zones, err := c.ZoneList(ctx)
		suite.Require().NoError(err)

		var names []string
		for _, z := range zones {
			names = append(names, z.ZoneName)
		}
		suite.Contains(names, testZone)
	}
}

func (suite *DnsAccTestSuite) TestZone3Servers() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const name = "gowindows-servers.test"
	conn := suite.clients[0].Connection
	run := func(cmd string) {
		r, err := conn.RunWithPowershell(ctx, "$ProgressPreference = 'SilentlyContinue'; "+cmd)
		suite.Require().NoError(err)
		suite.Require().Zero(r.ExitCode, r.StdErr)
	}

	run("Add-DnsServerPrimaryZone -Name " + name + " -ReplicationScope Domain")
	defer run("Remove-DnsServerZone -Name " + name + " -Force")
	run("Set-DnsServerPrimaryZone -Name " + name + " -SecureSecondaries TransferToSecureServers" +
		" -SecondaryServers 192.0.2.1,2001:db8::1 -Notify NotifyServers -NotifyServers 192.0.2.2" +
		" -AllowedDcForNsRecordsAutoCreation 192.0.2.3,192.0.2.4")

	addrs := func(values ...string) (a []netip.Addr) {
		for _, v := range values {
			a = append(a, netip.MustParseAddr(v))
		}
		return a
	}

	for _, c := range suite.clients {
		z, err := c.ZoneRead(ctx, dns.ZoneReadParams{Name: name})
		suite.Require().NoError(err)
		suite.ElementsMatch(addrs("192.0.2.1", "2001:db8::1"), z.SecondaryServers)
		suite.Equal(addrs("192.0.2.2"), z.NotifyServers)
		suite.ElementsMatch(addrs("192.0.2.3", "192.0.2.4"), z.AllowedDcForNsRecordsAutoCreation)

		zones, err := c.ZoneList(ctx)
		suite.Require().NoError(err)
		suite.Contains(zones, z)
	}
}
