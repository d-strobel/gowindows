package dhcp_test

import (
	"context"
	"fmt"
	"net/netip"

	"github.com/d-strobel/gowindows/windows/dhcp"
	"github.com/d-strobel/gowindows/winerror"
)

// exclusionTestNet returns an address in the scope network of the client with the given index.
func exclusionTestNet(i int, host byte) netip.Addr {
	return netip.AddrFrom4([4]byte{192, 168, byte(110 + i), host})
}

// We insert numbers into the function names to ensure that
// the test functions for each exclusion_range_* file run in a specific order.
func (suite *DhcpAccTestSuite) TestExclusionRangeV41Create() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		// The scope for the exclusion range, it is removed in TestExclusionRangeV43Delete.
		_, err := c.ScopeV4Create(ctx, dhcp.ScopeV4CreateParams{
			Name:       fmt.Sprintf("gowindows-exclusion-%d", i),
			StartRange: exclusionTestNet(i, 10),
			EndRange:   exclusionTestNet(i, 100),
			SubnetMask: netip.MustParseAddr("255.255.255.0"),
		})
		suite.Require().NoError(err)

		e, err := c.ExclusionRangeV4Create(ctx, dhcp.ExclusionRangeV4CreateParams{
			ScopeId:    exclusionTestNet(i, 0),
			StartRange: exclusionTestNet(i, 20),
			EndRange:   exclusionTestNet(i, 30),
		})
		suite.Require().NoError(err)
		suite.Equal(exclusionTestNet(i, 0), e.ScopeId.Address)
		suite.Equal(exclusionTestNet(i, 20), e.StartRange.Address)
		suite.Equal(exclusionTestNet(i, 30), e.EndRange.Address)
	}
}

func (suite *DhcpAccTestSuite) TestExclusionRangeV42Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		e, err := c.ExclusionRangeV4Read(ctx, dhcp.ExclusionRangeV4ReadParams{
			ScopeId:    exclusionTestNet(i, 0),
			StartRange: exclusionTestNet(i, 20),
			EndRange:   exclusionTestNet(i, 30),
		})
		suite.Require().NoError(err)
		suite.Equal(exclusionTestNet(i, 20), e.StartRange.Address)
		suite.Equal(exclusionTestNet(i, 30), e.EndRange.Address)
	}
}

func (suite *DhcpAccTestSuite) TestExclusionRangeV43Delete() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i, c := range suite.clients {
		err := c.ExclusionRangeV4Delete(ctx, dhcp.ExclusionRangeV4DeleteParams{
			ScopeId:    exclusionTestNet(i, 0),
			StartRange: exclusionTestNet(i, 20),
			EndRange:   exclusionTestNet(i, 30),
		})
		suite.NoError(err)

		_, err = c.ExclusionRangeV4Read(ctx, dhcp.ExclusionRangeV4ReadParams{
			ScopeId:    exclusionTestNet(i, 0),
			StartRange: exclusionTestNet(i, 20),
			EndRange:   exclusionTestNet(i, 30),
		})
		suite.ErrorIs(err, winerror.ErrNotFound)

		suite.NoError(c.ScopeV4Delete(ctx, dhcp.ScopeV4DeleteParams{ScopeId: exclusionTestNet(i, 0)}))
	}
}
