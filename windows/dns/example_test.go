package dns_test

import (
	"context"
	"fmt"
	"log"
	"net/netip"
	"time"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/windows/dns"
)

// conn is an SSH or WinRM connection, see the connection packages.
var conn connection.Connection

func ExampleClient_RecordACreate() {
	c := dns.NewClient(conn)

	record, err := c.RecordACreate(context.Background(), dns.RecordACreateParams{
		Name:       "web",
		Zone:       "example.local",
		Addresses:  []netip.Addr{netip.MustParseAddr("192.0.2.10")},
		TimeToLive: time.Hour,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(record.DistinguishedName)
}
