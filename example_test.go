package gowindows_test

import (
	"context"
	"fmt"
	"log"

	"github.com/d-strobel/gowindows/v2"
	"github.com/d-strobel/gowindows/v2/connection/ssh"
	"github.com/d-strobel/gowindows/v2/windows/local/accounts"
)

func ExampleNewClient() {
	conn, err := ssh.NewConnection(&ssh.Config{
		Host:     "winhost.example.com",
		Username: "admin",
		Password: "secret",
	})
	if err != nil {
		log.Fatal(err)
	}

	client := gowindows.NewClient(conn)
	defer func() { _ = client.Close() }()

	user, err := client.LocalAccounts.UserRead(context.Background(), accounts.UserReadParams{Name: "Administrator"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user.SID)
}
