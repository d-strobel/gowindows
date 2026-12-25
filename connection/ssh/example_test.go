package ssh_test

import (
	"context"
	"fmt"
	"log"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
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

func ExampleNewConnection_kerberos() {
	// The server needs "GSSAPIAuthentication yes" in sshd_config.
	conn, err := ssh.NewConnection(&ssh.Config{
		Host:     "winhost.example.com", // FQDN, or set Kerberos.SPN
		Username: `EXAMPLE\admin`,       // login name of the server
		Kerberos: &kerberos.Config{
			Krb5ConfPath: "/etc/krb5.conf",
			Username:     "admin", // principal without realm
			KeytabPath:   "/etc/admin.keytab",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
}
