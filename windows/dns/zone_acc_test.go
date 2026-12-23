package dns_test

import (
	"context"

	"github.com/d-strobel/gowindows/windows/dns"
	"github.com/d-strobel/gowindows/winerror"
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
