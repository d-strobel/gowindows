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
var recordATestCases = map[string][]netip.Addr{
	"gowindows-a-single": {
		netip.MustParseAddr("10.0.0.1"),
	},
	"gowindows-a-multiple": {
		netip.MustParseAddr("10.0.0.1"),
		netip.MustParseAddr("10.0.0.2"),
		netip.MustParseAddr("10.0.0.3"),
	},
}

// We insert numbers into the function names to ensure that
// the test functions for each record_* file run in a specific order.
func (suite *DnsAccTestSuite) TestRecordA1Create() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		for name, addresses := range recordATestCases {
			r, err := c.RecordACreate(ctx, dns.RecordACreateParams{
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

func (suite *DnsAccTestSuite) TestRecordA2Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		for name, addresses := range recordATestCases {
			r, err := c.RecordARead(ctx, dns.RecordAReadParams{
				Name: fmt.Sprintf("%s-%d", name, i),
				Zone: testZone,
			})
			suite.Require().NoError(err)
			suite.ElementsMatch(addresses, r.Addresses)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordA3Update() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		for name, addresses := range recordATestCases {
			r, err := c.RecordAUpdate(ctx, dns.RecordAUpdateParams{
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

func (suite *DnsAccTestSuite) TestRecordA4Delete() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		for name := range recordATestCases {
			recordName := fmt.Sprintf("%s-%d", name, i)
			err := c.RecordADelete(ctx, dns.RecordADeleteParams{Name: recordName, Zone: testZone})
			suite.NoError(err)

			_, err = c.RecordARead(ctx, dns.RecordAReadParams{Name: recordName, Zone: testZone})
			suite.ErrorIs(err, winerror.ErrNotFound)
		}
	}
}
