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

// createTestRecordsA creates all recordATestCases for the client with the given index.
// The records are removed after the test.
func (suite *DnsAccTestSuite) createTestRecordsA(c dns.Client, i int) map[string]dns.RecordA {
	ctx := context.Background()
	records := make(map[string]dns.RecordA, len(recordATestCases))

	for name, addresses := range recordATestCases {
		name = fmt.Sprintf("%s-%d", name, i)
		del := dns.RecordADeleteParams{Name: name, Zone: testZone}

		// Remove leftovers of an aborted test run.
		_ = c.RecordADelete(ctx, del)
		suite.T().Cleanup(func() { _ = c.RecordADelete(ctx, del) })

		r, err := c.RecordACreate(ctx, dns.RecordACreateParams{Name: name, Zone: testZone, Addresses: addresses})
		suite.Require().NoError(err)
		suite.ElementsMatch(addresses, r.Addresses)
		records[name] = r
	}

	return records
}

func (suite *DnsAccTestSuite) TestRecordACreate() {
	for i, c := range suite.clients {
		for _, r := range suite.createTestRecordsA(c, i) {
			suite.Equal(24*time.Hour, r.TimeToLive)

			_, err := c.RecordACreate(context.Background(), dns.RecordACreateParams{Name: r.Name, Zone: testZone, Addresses: r.Addresses})
			suite.ErrorIs(err, winerror.ErrAlreadyExists)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordARead() {
	ctx := context.Background()

	for i, c := range suite.clients {
		for name, created := range suite.createTestRecordsA(c, i) {
			r, err := c.RecordARead(ctx, dns.RecordAReadParams{Name: name, Zone: testZone})
			suite.Require().NoError(err)
			suite.ElementsMatch(created.Addresses, r.Addresses)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordAUpdate() {
	ctx := context.Background()

	for i, c := range suite.clients {
		for name, created := range suite.createTestRecordsA(c, i) {
			r, err := c.RecordAUpdate(ctx, dns.RecordAUpdateParams{Name: name, Zone: testZone, TimeToLive: new(time.Hour)})
			suite.Require().NoError(err)
			suite.ElementsMatch(created.Addresses, r.Addresses)
			suite.Equal(time.Hour, r.TimeToLive)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordADelete() {
	ctx := context.Background()

	for i, c := range suite.clients {
		for name := range suite.createTestRecordsA(c, i) {
			err := c.RecordADelete(ctx, dns.RecordADeleteParams{Name: name, Zone: testZone})
			suite.NoError(err)

			_, err = c.RecordARead(ctx, dns.RecordAReadParams{Name: name, Zone: testZone})
			suite.ErrorIs(err, winerror.ErrNotFound)
		}
	}
}
