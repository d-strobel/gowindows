package dhcp_test

import (
	"context"
	"net/netip"

	"github.com/d-strobel/gowindows/v2/windows/dhcp"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// exclusionTestNet returns an address in the scope network of the client with the given index.
func exclusionTestNet(i int, host byte) netip.Addr {
	return netip.AddrFrom4([4]byte{192, 168, byte(110 + i), host})
}

// createTestExclusionRange creates a scope with an exclusion range, both are removed with the scope.
func (suite *DhcpAccTestSuite) createTestExclusionRange(c dhcp.Client, i int) dhcp.ExclusionRangeV4 {
	suite.createTestScope(c, exclusionTestNet, i)

	e, err := c.ExclusionRangeV4Create(context.Background(), dhcp.ExclusionRangeV4CreateParams{
		ScopeId:    exclusionTestNet(i, 0),
		StartRange: exclusionTestNet(i, 20),
		EndRange:   exclusionTestNet(i, 30),
	})
	suite.Require().NoError(err)
	return e
}

func (suite *DhcpAccTestSuite) TestExclusionRangeV4Create() {
	for i, c := range suite.clients {
		e := suite.createTestExclusionRange(c, i)
		suite.Equal(exclusionTestNet(i, 0), e.ScopeId)
		suite.Equal(exclusionTestNet(i, 20), e.StartRange)
		suite.Equal(exclusionTestNet(i, 30), e.EndRange)
	}
}

func (suite *DhcpAccTestSuite) TestExclusionRangeV4Read() {
	ctx := context.Background()

	for i, c := range suite.clients {
		suite.createTestExclusionRange(c, i)

		e, err := c.ExclusionRangeV4Read(ctx, dhcp.ExclusionRangeV4ReadParams{
			ScopeId:    exclusionTestNet(i, 0),
			StartRange: exclusionTestNet(i, 20),
			EndRange:   exclusionTestNet(i, 30),
		})
		suite.Require().NoError(err)
		suite.Equal(exclusionTestNet(i, 20), e.StartRange)
		suite.Equal(exclusionTestNet(i, 30), e.EndRange)
	}
}

func (suite *DhcpAccTestSuite) TestExclusionRangeV4Delete() {
	ctx := context.Background()

	for i, c := range suite.clients {
		suite.createTestExclusionRange(c, i)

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
	}
}
