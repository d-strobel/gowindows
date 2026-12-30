package dhcp_test

import (
	"context"
	"fmt"
	"log"
	"net/netip"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/windows/dhcp"
)

// conn is an SSH or WinRM connection, see the connection packages.
var conn connection.Connection

func ExampleClient_ScopeV4Create() {
	c := dhcp.NewClient(conn)

	scope, err := c.ScopeV4Create(context.Background(), dhcp.ScopeV4CreateParams{
		Name:       "clients",
		StartRange: netip.MustParseAddr("192.0.2.10"),
		EndRange:   netip.MustParseAddr("192.0.2.100"),
		SubnetMask: netip.MustParseAddr("255.255.255.0"),
		Enabled:    new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(scope.ScopeId)
}
