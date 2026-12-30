package dns_test

import (
	"context"
	"strconv"
	"time"

	"github.com/d-strobel/gowindows/v2/windows/dns"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// The reverse lookup zone for the PTR-Records. The library can't create zones,
// therefore plain PowerShell commands are used.
const testReverseZone = "20.168.192.in-addr.arpa"

// createTestReverseZone creates the reverse lookup zone and removes it after the test.
func (suite *DnsAccTestSuite) createTestReverseZone() {
	ctx := context.Background()
	conn := suite.clients[0].Connection

	suite.T().Cleanup(func() {
		result, err := conn.RunWithPowershell(ctx, "Remove-DnsServerZone -Name '"+testReverseZone+"' -Force")
		suite.Require().NoError(err)
		suite.Zero(result.ExitCode, result.StdErr)
	})

	result, err := conn.RunWithPowershell(ctx,
		"if(-not (Get-DnsServerZone | Where-Object ZoneName -eq '"+testReverseZone+"')){Add-DnsServerPrimaryZone -NetworkId '192.168.20.0/24' -ReplicationScope Domain}")
	suite.Require().NoError(err)
	suite.Require().Zero(result.ExitCode, result.StdErr)
}

// createTestRecordPTR creates a record that is removed after the test.
func (suite *DnsAccTestSuite) createTestRecordPTR(c dns.Client, name string) dns.RecordPTR {
	ctx := context.Background()
	del := dns.RecordPTRDeleteParams{Name: name, Zone: testReverseZone}

	// Remove leftovers of an aborted test run.
	_ = c.RecordPTRDelete(ctx, del)
	suite.T().Cleanup(func() { _ = c.RecordPTRDelete(ctx, del) })

	r, err := c.RecordPTRCreate(ctx, dns.RecordPTRCreateParams{Name: name, Zone: testReverseZone, PTR: "target1.vagrant.local."})
	suite.Require().NoError(err)
	return r
}

func (suite *DnsAccTestSuite) TestRecordPTRCreate() {
	suite.createTestReverseZone()
	for i, c := range suite.clients {
		r := suite.createTestRecordPTR(c, strconv.Itoa(10+i))
		suite.Equal("target1.vagrant.local.", r.PTR)
		suite.Equal(24*time.Hour, r.TimeToLive)

		for _, ptr := range []string{r.PTR, "target2.vagrant.local."} {
			_, err := c.RecordPTRCreate(context.Background(), dns.RecordPTRCreateParams{Name: r.Name, Zone: testReverseZone, PTR: ptr})
			suite.ErrorIs(err, winerror.ErrAlreadyExists)
		}
	}
}

func (suite *DnsAccTestSuite) TestRecordPTRRead() {
	ctx := context.Background()
	suite.createTestReverseZone()

	for i, c := range suite.clients {
		name := strconv.Itoa(20 + i)
		suite.createTestRecordPTR(c, name)

		r, err := c.RecordPTRRead(ctx, dns.RecordPTRReadParams{Name: name, Zone: testReverseZone})
		suite.Require().NoError(err)
		suite.Equal("target1.vagrant.local.", r.PTR)
	}
}

// TestRecordPTRUpdate also verifies that the TTL is kept if it is not set.
func (suite *DnsAccTestSuite) TestRecordPTRUpdate() {
	ctx := context.Background()
	suite.createTestReverseZone()

	for i, c := range suite.clients {
		name := strconv.Itoa(30 + i)
		suite.createTestRecordPTR(c, name)

		r, err := c.RecordPTRUpdate(ctx, dns.RecordPTRUpdateParams{Name: name, Zone: testReverseZone, PTR: "target2.vagrant.local.", TimeToLive: new(time.Hour)})
		suite.Require().NoError(err)
		suite.Equal("target2.vagrant.local.", r.PTR)
		suite.Equal(time.Hour, r.TimeToLive)

		_, err = c.RecordPTRUpdate(ctx, dns.RecordPTRUpdateParams{Name: name, Zone: testReverseZone, PTR: "target3.vagrant.local."})
		suite.Require().NoError(err)

		r, err = c.RecordPTRRead(ctx, dns.RecordPTRReadParams{Name: name, Zone: testReverseZone})
		suite.Require().NoError(err)
		suite.Equal("target3.vagrant.local.", r.PTR)
		suite.Equal(time.Hour, r.TimeToLive)

		_, err = c.RecordPTRUpdate(ctx, dns.RecordPTRUpdateParams{Name: name, Zone: testReverseZone, PTR: "target3.vagrant.local.", TimeToLive: new(2 * time.Hour)})
		suite.Require().NoError(err)

		r, err = c.RecordPTRRead(ctx, dns.RecordPTRReadParams{Name: name, Zone: testReverseZone})
		suite.Require().NoError(err)
		suite.Equal("target3.vagrant.local.", r.PTR)
		suite.Equal(2*time.Hour, r.TimeToLive)
	}
}

// TestRecordPTRMultiple adds the second record with PowerShell, the library refuses to.
func (suite *DnsAccTestSuite) TestRecordPTRMultiple() {
	ctx := context.Background()
	suite.createTestReverseZone()

	for i, c := range suite.clients {
		name := strconv.Itoa(50 + i)
		suite.createTestRecordPTR(c, name)

		result, err := c.Connection.RunWithPowershell(ctx,
			"Add-DnsServerResourceRecordPTR -ZoneName '"+testReverseZone+"' -Name '"+name+"' -PtrDomainName 'target2.vagrant.local.'")
		suite.Require().NoError(err)
		suite.Require().Zero(result.ExitCode, result.StdErr)

		var winErr *winerror.WinError
		_, err = c.RecordPTRRead(ctx, dns.RecordPTRReadParams{Name: name, Zone: testReverseZone})
		suite.Require().ErrorAs(err, &winErr)
		suite.Equal("MultiplePTRRecords", winErr.ErrorID)

		_, err = c.RecordPTRUpdate(ctx, dns.RecordPTRUpdateParams{Name: name, Zone: testReverseZone, PTR: "target3.vagrant.local."})
		suite.Require().ErrorAs(err, &winErr)
		suite.Equal("MultiplePTRRecords", winErr.ErrorID)

		// Delete removes all of them.
		suite.NoError(c.RecordPTRDelete(ctx, dns.RecordPTRDeleteParams{Name: name, Zone: testReverseZone}))
		_, err = c.RecordPTRRead(ctx, dns.RecordPTRReadParams{Name: name, Zone: testReverseZone})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}

func (suite *DnsAccTestSuite) TestRecordPTRDelete() {
	ctx := context.Background()
	suite.createTestReverseZone()

	for i, c := range suite.clients {
		name := strconv.Itoa(40 + i)
		suite.createTestRecordPTR(c, name)

		err := c.RecordPTRDelete(ctx, dns.RecordPTRDeleteParams{Name: name, Zone: testReverseZone})
		suite.NoError(err)

		_, err = c.RecordPTRRead(ctx, dns.RecordPTRReadParams{Name: name, Zone: testReverseZone})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}
