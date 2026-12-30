package accounts_test

import (
	"context"
	"errors"
	"log"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/windows/local/accounts"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// conn is an SSH or WinRM connection, see the connection packages.
var conn connection.Connection

func ExampleClient_UserCreate() {
	c := accounts.NewClient(conn)

	_, err := c.UserCreate(context.Background(), accounts.UserCreateParams{
		Name:     "jdoe",
		Password: "S3cret!Passw0rd",
		Enabled:  new(true),
	})
	if errors.Is(err, winerror.ErrAlreadyExists) {
		log.Print("user already exists")
	} else if err != nil {
		log.Fatal(err)
	}
}

func ExampleClient_UserUpdate() {
	c := accounts.NewClient(conn)

	// Only the fields that are set are changed.
	description := ""
	enabled := false
	_, err := c.UserUpdate(context.Background(), accounts.UserUpdateParams{
		Name:        "jdoe",
		Description: &description, // clear the description
		Enabled:     &enabled,     // disable the account
	})
	if err != nil {
		log.Fatal(err)
	}
}
