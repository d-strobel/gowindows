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
func (suite *DnsAccTestSuite) TestRecordCNAME1Create() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		r, err := c.RecordCNAMECreate(ctx, dns.RecordCNAMECreateParams{
			Name:  fmt.Sprintf("gowindows-cname-%d", i),
			Zone:  testZone,
			CNAME: "target1.vagrant.local.",
		})
		suite.Require().NoError(err)
		suite.Equal("target1.vagrant.local.", r.CNAME)
		suite.Equal(24*time.Hour, r.TimeToLive)
	}
}

func (suite *DnsAccTestSuite) TestRecordCNAME2Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		r, err := c.RecordCNAMERead(ctx, dns.RecordCNAMEReadParams{
			Name: fmt.Sprintf("gowindows-cname-%d", i),
			Zone: testZone,
		})
		suite.Require().NoError(err)
		suite.Equal("target1.vagrant.local.", r.CNAME)
	}
}

func (suite *DnsAccTestSuite) TestRecordCNAME3Update() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		r, err := c.RecordCNAMEUpdate(ctx, dns.RecordCNAMEUpdateParams{
			Name:       fmt.Sprintf("gowindows-cname-%d", i),
			Zone:       testZone,
			CNAME:      "target2.vagrant.local.",
			TimeToLive: time.Hour,
		})
		suite.Require().NoError(err)
		suite.Equal("target2.vagrant.local.", r.CNAME)
		suite.Equal(time.Hour, r.TimeToLive)
	}
}

// TestRecordCNAME3UpdatePartial verifies that the TTL is kept if it is not set.
func (suite *DnsAccTestSuite) TestRecordCNAME3UpdatePartial() {
	ctx := context.Background()

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-cname-%d", i)

		_, err := c.RecordCNAMEUpdate(ctx, dns.RecordCNAMEUpdateParams{Name: name, Zone: testZone, CNAME: "target3.vagrant.local."})
		suite.Require().NoError(err)

		r, err := c.RecordCNAMERead(ctx, dns.RecordCNAMEReadParams{Name: name, Zone: testZone})
		suite.Require().NoError(err)
		suite.Equal("target3.vagrant.local.", r.CNAME)
		suite.Equal(time.Hour, r.TimeToLive)

		_, err = c.RecordCNAMEUpdate(ctx, dns.RecordCNAMEUpdateParams{Name: name, Zone: testZone, CNAME: "target3.vagrant.local.", TimeToLive: 2 * time.Hour})
		suite.Require().NoError(err)

		r, err = c.RecordCNAMERead(ctx, dns.RecordCNAMEReadParams{Name: name, Zone: testZone})
		suite.Require().NoError(err)
		suite.Equal("target3.vagrant.local.", r.CNAME)
		suite.Equal(2*time.Hour, r.TimeToLive)
	}
}

func (suite *DnsAccTestSuite) TestRecordCNAME4Delete() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-cname-%d", i)
		err := c.RecordCNAMEDelete(ctx, dns.RecordCNAMEDeleteParams{Name: name, Zone: testZone})
		suite.NoError(err)

		_, err = c.RecordCNAMERead(ctx, dns.RecordCNAMEReadParams{Name: name, Zone: testZone})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}
