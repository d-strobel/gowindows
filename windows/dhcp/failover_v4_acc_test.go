package dhcp_test

import (
	"context"

	"github.com/d-strobel/gowindows/v2/windows/dhcp"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// FailoverV4Create is not tested, because it needs a second, authorized DHCP server.
func (suite *DhcpAccTestSuite) TestFailoverV4Read() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, c := range suite.clients {
		_, err := c.FailoverV4Read(ctx, dhcp.FailoverV4ReadParams{Name: "gowindows-does-not-exist"})
		suite.ErrorIs(err, winerror.ErrNotFound)
	}
}
