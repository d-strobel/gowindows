package dns_test

import (
	"context"
	"fmt"
	"time"

	"github.com/d-strobel/gowindows/v2/windows/dns"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// The reverse lookup zone for the PTR-Records. The library can't create zones,
// therefore plain PowerShell commands are used.
const testReverseZone = "20.168.192.in-addr.arpa"

// We insert numbers into the function names to ensure that
// the test functions for each record_* file run in a specific order.
func (suite *DnsAccTestSuite) TestRecordPTR1Create() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create the reverse lookup zone, it is removed in TestRecordPTR4Delete.
	result, err := suite.clients[0].Connection.RunWithPowershell(ctx,
		"if(-not (Get-DnsServerZone | Where-Object ZoneName -eq '"+testReverseZone+"')){Add-DnsServerPrimaryZone -NetworkId '192.168.20.0/24' -ReplicationScope Domain}")
	suite.Require().NoError(err)
	suite.Require().Zero(result.ExitCode, result.StdErr)

	for i, c := range suite.clients {
		r, err := c.RecordPTRCreate(ctx, dns.RecordPTRCreateParams{
			Name: fmt.Sprintf("%d", i),
			Zone: testReverseZone,
			PTR:  "target1.vagrant.local.",
		})
		suite.Require().NoError(err)
		suite.Equal("target1.vagrant.local.", r.PTR)
		suite.Equal(24*time.Hour, r.TimeToLive)
	}
}

func (suite *DnsAccTestSuite) TestRecordPTR2Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		r, err := c.RecordPTRRead(ctx, dns.RecordPTRReadParams{
			Name: fmt.Sprintf("%d", i),
			Zone: testReverseZone,
		})
		suite.Require().NoError(err)
		suite.Equal("target1.vagrant.local.", r.PTR)
	}
}

func (suite *DnsAccTestSuite) TestRecordPTR3Update() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		r, err := c.RecordPTRUpdate(ctx, dns.RecordPTRUpdateParams{
			Name:       fmt.Sprintf("%d", i),
			Zone:       testReverseZone,
			PTR:        "target2.vagrant.local.",
			TimeToLive: time.Hour,
		})
		suite.Require().NoError(err)
		suite.Equal("target2.vagrant.local.", r.PTR)
		suite.Equal(time.Hour, r.TimeToLive)
	}
}

// TestRecordPTR3UpdatePartial verifies that the TTL is kept if it is not set.
func (suite *DnsAccTestSuite) TestRecordPTR3UpdatePartial() {
	ctx := context.Background()

	for i, c := range suite.clients {
		name := fmt.Sprintf("%d", i)

		_, err := c.RecordPTRUpdate(ctx, dns.RecordPTRUpdateParams{Name: name, Zone: testReverseZone, PTR: "target3.vagrant.local."})
		suite.Require().NoError(err)

		r, err := c.RecordPTRRead(ctx, dns.RecordPTRReadParams{Name: name, Zone: testReverseZone})
		suite.Require().NoError(err)
		suite.Equal("target3.vagrant.local.", r.PTR)
		suite.Equal(time.Hour, r.TimeToLive)

		_, err = c.RecordPTRUpdate(ctx, dns.RecordPTRUpdateParams{Name: name, Zone: testReverseZone, PTR: "target3.vagrant.local.", TimeToLive: 2 * time.Hour})
		suite.Require().NoError(err)

		r, err = c.RecordPTRRead(ctx, dns.RecordPTRReadParams{Name: name, Zone: testReverseZone})
		suite.Require().NoError(err)
		suite.Equal("target3.vagrant.local.", r.PTR)
		suite.Equal(2*time.Hour, r.TimeToLive)
	}
}

func (suite *DnsAccTestSuite) TestRecordPTR4Delete() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		name := fmt.Sprintf("%d", i)
		err := c.RecordPTRDelete(ctx, dns.RecordPTRDeleteParams{Name: name, Zone: testReverseZone})
		suite.NoError(err)

		_, err = c.RecordPTRRead(ctx, dns.RecordPTRReadParams{Name: name, Zone: testReverseZone})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}

	result, err := suite.clients[0].Connection.RunWithPowershell(ctx,
		"Remove-DnsServerZone -Name '"+testReverseZone+"' -Force")
	suite.Require().NoError(err)
	suite.Zero(result.ExitCode, result.StdErr)
}
