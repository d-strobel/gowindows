package winrm_test

import (
	"log"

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
