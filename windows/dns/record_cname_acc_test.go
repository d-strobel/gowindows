package dns_test

import (
	"context"
	"fmt"
	"time"

	"github.com/d-strobel/gowindows/v2/windows/dns"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// We insert numbers into the function names to ensure that
// the test functions for each record_* file run in a specific order.
func (suite *DnsAccTestSuite) TestRecordCName1Create() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		r, err := c.RecordCNameCreate(ctx, dns.RecordCNameCreateParams{
			Name:  fmt.Sprintf("gowindows-cname-%d", i),
			Zone:  testZone,
			CName: "target1.vagrant.local.",
		})
		suite.Require().NoError(err)
		suite.Equal("target1.vagrant.local.", r.CName)
		suite.Equal(24*time.Hour, r.TimeToLive)
	}
}

func (suite *DnsAccTestSuite) TestRecordCName2Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		r, err := c.RecordCNameRead(ctx, dns.RecordCNameReadParams{
			Name: fmt.Sprintf("gowindows-cname-%d", i),
			Zone: testZone,
		})
		suite.Require().NoError(err)
		suite.Equal("target1.vagrant.local.", r.CName)
	}
}

func (suite *DnsAccTestSuite) TestRecordCName3Update() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		r, err := c.RecordCNameUpdate(ctx, dns.RecordCNameUpdateParams{
			Name:       fmt.Sprintf("gowindows-cname-%d", i),
			Zone:       testZone,
			CName:      "target2.vagrant.local.",
			TimeToLive: time.Hour,
		})
		suite.Require().NoError(err)
		suite.Equal("target2.vagrant.local.", r.CName)
		suite.Equal(time.Hour, r.TimeToLive)
	}
}

// TestRecordCName3UpdatePartial verifies that the TTL is kept if it is not set.
func (suite *DnsAccTestSuite) TestRecordCName3UpdatePartial() {
	ctx := context.Background()

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-cname-%d", i)

		_, err := c.RecordCNameUpdate(ctx, dns.RecordCNameUpdateParams{Name: name, Zone: testZone, CName: "target3.vagrant.local."})
		suite.Require().NoError(err)

		r, err := c.RecordCNameRead(ctx, dns.RecordCNameReadParams{Name: name, Zone: testZone})
		suite.Require().NoError(err)
		suite.Equal("target3.vagrant.local.", r.CName)
		suite.Equal(time.Hour, r.TimeToLive)

		_, err = c.RecordCNameUpdate(ctx, dns.RecordCNameUpdateParams{Name: name, Zone: testZone, CName: "target3.vagrant.local.", TimeToLive: 2 * time.Hour})
		suite.Require().NoError(err)

		r, err = c.RecordCNameRead(ctx, dns.RecordCNameReadParams{Name: name, Zone: testZone})
		suite.Require().NoError(err)
		suite.Equal("target3.vagrant.local.", r.CName)
		suite.Equal(2*time.Hour, r.TimeToLive)
	}
}

func (suite *DnsAccTestSuite) TestRecordCName4Delete() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-cname-%d", i)
		err := c.RecordCNameDelete(ctx, dns.RecordCNameDeleteParams{Name: name, Zone: testZone})
		suite.NoError(err)

		_, err = c.RecordCNameRead(ctx, dns.RecordCNameReadParams{Name: name, Zone: testZone})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}
