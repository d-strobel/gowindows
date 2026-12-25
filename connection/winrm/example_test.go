package winrm_test

import (
	"log"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"github.com/d-strobel/gowindows/v2/connection/winrm"
)

func ExampleNewConnection() {
	// Basic authentication only works with local accounts, use NTLM for domain accounts.
	conn, err := winrm.NewConnection(&winrm.Config{
		Host:     "winhost.example.com",
		Username: `DOMAIN\admin`,
		Password: "secret",
		UseTLS:   true,
		UseNTLM:  true,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
}

func ExampleNewConnection_kerberos() {
	// Over HTTP the messages are encrypted with Kerberos.
	conn, err := winrm.NewConnection(&winrm.Config{
		Host:     "winhost.example.com", // FQDN, or set Kerberos.SPN
		Username: "admin",               // principal without realm
		Password: "secret",              // only sent to the KDC
		Kerberos: &kerberos.Config{
			KDCs:  []string{"dc01.example.com"},
			Realm: "EXAMPLE.COM",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
}
