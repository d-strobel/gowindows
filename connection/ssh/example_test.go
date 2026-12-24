package ssh_test

import (
	"context"
	"fmt"
	"log"

	"github.com/d-strobel/gowindows/v2/connection/ssh"
)

func ExampleNewConnection() {
	// The host key is verified against ~/.ssh/known_hosts by default.
	conn, err := ssh.NewConnection(&ssh.Config{
		Host:           "winhost.example.com",
		Username:       "admin",
		PrivateKeyPath: "/home/admin/.ssh/id_ed25519",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = conn.Close() }()

	result, err := conn.RunWithPowershell(context.Background(), "$PSVersionTable.PSVersion.ToString()")
	if err != nil {
		log.Fatal(err)
	}
	// A non-zero exit code is not returned as an error.
	fmt.Println(result.ExitCode, result.StdOut)
}
