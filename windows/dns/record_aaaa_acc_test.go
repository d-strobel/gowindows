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

// createTestRecordsAAAA creates all recordAAAATestCases for the client with the given index.
// The records are removed after the test.
func (suite *DnsAccTestSuite) createTestRecordsAAAA(c dns.Client, i int) map[string]dns.RecordAAAA {
	ctx := context.Background()
	records := make(map[string]dns.RecordAAAA, len(recordAAAATestCases))

	for name, addresses := range recordAAAATestCases {
		name = fmt.Sprintf("%s-%d", name, i)
		del := dns.RecordAAAADeleteParams{Name: name, Zone: testZone}

		// Remove leftovers of an aborted test run.
		_ = c.RecordAAAADelete(ctx, del)
		suite.T().Cleanup(func() { _ = c.RecordAAAADelete(ctx, del) })

		r, err := c.RecordAAAACreate(ctx, dns.RecordAAAACreateParams{Name: name, Zone: testZone, Addresses: addresses})
		suite.Require().NoError(err)
		suite.ElementsMatch(addresses, r.Addresses)
		records[name] = r
	}

	return records
}

func (suite *DnsAccTestSuite) TestRecordAAAACreate() {
	for i, c := range suite.clients {
		for _, r := range suite.createTestRecordsAAAA(c, i) {
			suite.Equal(24*time.Hour, r.TimeToLive)

			_, err := c.RecordAAAACreate(context.Background(), dns.RecordAAAACreateParams{Name: r.Name, Zone: testZone, Addresses: r.Addresses})
			suite.ErrorIs(err, winerror.ErrAlreadyExists)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordAAAARead() {
	ctx := context.Background()

	for i, c := range suite.clients {
		for name, created := range suite.createTestRecordsAAAA(c, i) {
			r, err := c.RecordAAAARead(ctx, dns.RecordAAAAReadParams{Name: name, Zone: testZone})
			suite.Require().NoError(err)
			suite.ElementsMatch(created.Addresses, r.Addresses)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordAAAAUpdate() {
	ctx := context.Background()

	for i, c := range suite.clients {
		for name, created := range suite.createTestRecordsAAAA(c, i) {
			r, err := c.RecordAAAAUpdate(ctx, dns.RecordAAAAUpdateParams{Name: name, Zone: testZone, TimeToLive: new(time.Hour)})
			suite.Require().NoError(err)
			suite.ElementsMatch(created.Addresses, r.Addresses)
			suite.Equal(time.Hour, r.TimeToLive)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordAAAADelete() {
	ctx := context.Background()

	for i, c := range suite.clients {
		for name := range suite.createTestRecordsAAAA(c, i) {
			err := c.RecordAAAADelete(ctx, dns.RecordAAAADeleteParams{Name: name, Zone: testZone})
			suite.NoError(err)

			_, err = c.RecordAAAARead(ctx, dns.RecordAAAAReadParams{Name: name, Zone: testZone})
			suite.ErrorIs(err, winerror.ErrNotFound)
		}
	}
}
