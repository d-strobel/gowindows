package dns_test

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"github.com/d-strobel/gowindows/v2/windows/dns"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// Records with one and with multiple addresses, because PowerShell
// returns a single object instead of an array for one result.
var recordAAAATestCases = map[string][]netip.Addr{
	"gowindows-aaaa-single": {
		netip.MustParseAddr("2001:db8::1"),
	},
	"gowindows-aaaa-multiple": {
		netip.MustParseAddr("2001:db8::1"),
		netip.MustParseAddr("2001:db8::2"),
		netip.MustParseAddr("2001:db8::3"),
	},
}

// We insert numbers into the function names to ensure that
// the test functions for each record_* file run in a specific order.
func (suite *DnsAccTestSuite) TestRecordAAAA1Create() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		for name, addresses := range recordAAAATestCases {
			r, err := c.RecordAAAACreate(ctx, dns.RecordAAAACreateParams{
				Name:      fmt.Sprintf("%s-%d", name, i),
				Zone:      testZone,
				Addresses: addresses,
			})
			suite.Require().NoError(err)
			suite.ElementsMatch(addresses, r.Addresses)
			suite.Equal(24*time.Hour, r.TimeToLive)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordAAAA2Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		for name, addresses := range recordAAAATestCases {
			r, err := c.RecordAAAARead(ctx, dns.RecordAAAAReadParams{
				Name: fmt.Sprintf("%s-%d", name, i),
				Zone: testZone,
			})
			suite.Require().NoError(err)
			suite.ElementsMatch(addresses, r.Addresses)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordAAAA3Update() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		for name, addresses := range recordAAAATestCases {
			r, err := c.RecordAAAAUpdate(ctx, dns.RecordAAAAUpdateParams{
				Name:       fmt.Sprintf("%s-%d", name, i),
				Zone:       testZone,
				TimeToLive: time.Hour,
			})
			suite.Require().NoError(err)
			suite.ElementsMatch(addresses, r.Addresses)
			suite.Equal(time.Hour, r.TimeToLive)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordAAAA4Delete() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		for name := range recordAAAATestCases {
			recordName := fmt.Sprintf("%s-%d", name, i)
			err := c.RecordAAAADelete(ctx, dns.RecordAAAADeleteParams{Name: recordName, Zone: testZone})
			suite.NoError(err)

			_, err = c.RecordAAAARead(ctx, dns.RecordAAAAReadParams{Name: recordName, Zone: testZone})
			suite.ErrorIs(err, winerror.ErrNotFound)
		}
	}
}
