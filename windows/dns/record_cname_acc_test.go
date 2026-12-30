package dns_test

import (
	"context"
	"fmt"
	"time"

	"github.com/d-strobel/gowindows/v2/windows/dns"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// createTestRecordCNAME creates a record that is removed after the test.
func (suite *DnsAccTestSuite) createTestRecordCNAME(c dns.Client, name string) dns.RecordCNAME {
	ctx := context.Background()
	del := dns.RecordCNAMEDeleteParams{Name: name, Zone: testZone}

	// Remove leftovers of an aborted test run.
	_ = c.RecordCNAMEDelete(ctx, del)
	suite.T().Cleanup(func() { _ = c.RecordCNAMEDelete(ctx, del) })

	r, err := c.RecordCNAMECreate(ctx, dns.RecordCNAMECreateParams{Name: name, Zone: testZone, CNAME: "target1.vagrant.local."})
	suite.Require().NoError(err)
	return r
}

func (suite *DnsAccTestSuite) TestRecordCNAMECreate() {
	for i, c := range suite.clients {
		r := suite.createTestRecordCNAME(c, fmt.Sprintf("gowindows-cname-create-%d", i))
		suite.Equal("target1.vagrant.local.", r.CNAME)
		suite.Equal(24*time.Hour, r.TimeToLive)

		_, err := c.RecordCNAMECreate(context.Background(), dns.RecordCNAMECreateParams{Name: r.Name, Zone: testZone, CNAME: r.CNAME})
		suite.ErrorIs(err, winerror.ErrAlreadyExists)
	}
}

func (suite *DnsAccTestSuite) TestRecordCNAMERead() {
	ctx := context.Background()

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-cname-read-%d", i)
		suite.createTestRecordCNAME(c, name)

		r, err := c.RecordCNAMERead(ctx, dns.RecordCNAMEReadParams{Name: name, Zone: testZone})
		suite.Require().NoError(err)
		suite.Equal("target1.vagrant.local.", r.CNAME)
	}
}

// TestRecordCNAMEUpdate also verifies that the TTL is kept if it is not set.
func (suite *DnsAccTestSuite) TestRecordCNAMEUpdate() {
	ctx := context.Background()

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-cname-update-%d", i)
		suite.createTestRecordCNAME(c, name)

		r, err := c.RecordCNAMEUpdate(ctx, dns.RecordCNAMEUpdateParams{Name: name, Zone: testZone, CNAME: "target2.vagrant.local.", TimeToLive: new(time.Hour)})
		suite.Require().NoError(err)
		suite.Equal("target2.vagrant.local.", r.CNAME)
		suite.Equal(time.Hour, r.TimeToLive)

		_, err = c.RecordCNAMEUpdate(ctx, dns.RecordCNAMEUpdateParams{Name: name, Zone: testZone, CNAME: "target3.vagrant.local."})
		suite.Require().NoError(err)

		r, err = c.RecordCNAMERead(ctx, dns.RecordCNAMEReadParams{Name: name, Zone: testZone})
		suite.Require().NoError(err)
		suite.Equal("target3.vagrant.local.", r.CNAME)
		suite.Equal(time.Hour, r.TimeToLive)

		_, err = c.RecordCNAMEUpdate(ctx, dns.RecordCNAMEUpdateParams{Name: name, Zone: testZone, CNAME: "target3.vagrant.local.", TimeToLive: new(2 * time.Hour)})
		suite.Require().NoError(err)

		r, err = c.RecordCNAMERead(ctx, dns.RecordCNAMEReadParams{Name: name, Zone: testZone})
		suite.Require().NoError(err)
		suite.Equal("target3.vagrant.local.", r.CNAME)
		suite.Equal(2*time.Hour, r.TimeToLive)
	}
}

func (suite *DnsAccTestSuite) TestRecordCNAMEDelete() {
	ctx := context.Background()

	for i, c := range suite.clients {
		name := fmt.Sprintf("gowindows-cname-delete-%d", i)
		suite.createTestRecordCNAME(c, name)

		err := c.RecordCNAMEDelete(ctx, dns.RecordCNAMEDeleteParams{Name: name, Zone: testZone})
		suite.NoError(err)

		_, err = c.RecordCNAMERead(ctx, dns.RecordCNAMEReadParams{Name: name, Zone: testZone})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}
