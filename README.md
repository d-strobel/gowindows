# gowindows

<!-- Badges -->

[![CI][ci badge]][ci page] [![GoDoc][godoc badge]][godoc page]
[![GoReport][goreport badge]][goreport page]
[![Conventional Commits][convention badge]][convention page]

![logo](images/logo/gowindows-icon_250.png)

## Overview

**gowindows** is a Go library designed for remotely configuring and managing
Windows-based systems.

Leveraging WinRM and SSH connections, gowindows provides a comprehensive set of
functions to execute PowerShell commands, making it easy to automate tasks,
manage users, groups, and more on remote Windows servers.

This library is especially useful when combined with tools like Terraform,
enabling seamless integration into infrastructure as code workflows for Windows
environments.

## Installation

```sh
go get github.com/d-strobel/gowindows/v2
```

## Usage

### Single Client with an SSH Connection

```go
package main

import (
	"context"
	"fmt"

	"github.com/d-strobel/gowindows/v2/connection/ssh"
	"github.com/d-strobel/gowindows/v2/windows/local/accounts"
)

func main() {
	sshConfig := &ssh.Config{
		Host:     "winsrv",
		Username: "vagrant",
		Password: "vagrant",
	}

	// Create a new connection.
	conn, err := ssh.NewConnection(sshConfig)
	if err != nil {
		panic(err)
	}

	// Create a client for the local accounts package.
	c := accounts.NewClient(conn)
	defer c.Connection.Close()

	// Run the GroupRead function to retrieve a local Windows group.
	group, err := c.GroupRead(context.Background(), accounts.GroupReadParams{Name: "Users"})
	if err != nil {
		panic(err)
	}

	// Print the user group.
	fmt.Printf("User group: %+v", group)
}
```

### Multi Client with a WinRM Connection

> **Warning:** WinRM defaults to Basic authentication over HTTP, which sends the
> credentials in clear text. Set `UseTLS` or `Kerberos` in production, see
> [authentication](#authentication).

```go
package main

import (
	"context"
	"fmt"

	"github.com/d-strobel/gowindows/v2"
	"github.com/d-strobel/gowindows/v2/connection/winrm"
	"github.com/d-strobel/gowindows/v2/windows/local/accounts"
)

func main() {
	winrmConfig := &winrm.Config{
		Host:     "winsrv",
		Username: "vagrant",
		Password: "vagrant",
	}

	// Create a new connection.
	conn, err := winrm.NewConnection(winrmConfig)
	if err != nil {
		panic(err)
	}

	// Create client for all subpackages.
	c := gowindows.NewClient(conn)
	defer c.Close()

	// Run the GroupRead function to retrieve a local Windows group.
	group, err := c.LocalAccounts.GroupRead(context.Background(), accounts.GroupReadParams{Name: "Users"})
	if err != nil {
		panic(err)
	}

	// Print the user group.
	fmt.Printf("User group: %+v", group)
}
```

## Documentation

- [Authentication](docs/authentication.md): Kerberos and WinRM options
- [Configuration](docs/configuration.md): logging, metrics, cost per call and
  concurrency limits
- [Testing](docs/testing.md): unit and acceptance tests
- [API reference][godoc page]

## Requirements and behaviour

### Supported systems

Commands run with Windows PowerShell 5.1 (`powershell.exe`) on the remote host,
PowerShell 7 is not used. The acceptance tests run against Windows Server 2022.
Other versions are not tested.

The remote host needs an OpenSSH server or a WinRM listener, and the PowerShell
module of what you manage (`Microsoft.PowerShell.LocalAccounts`, `DnsServer`,
`DhcpServer`).

### Authentication

| SSH method  | `ssh.Config`                                                       | Server requirement                                               |
| ----------- | ------------------------------------------------------------------ | ---------------------------------------------------------------- |
| Password    | `Password`                                                         | `PasswordAuthentication yes` (default)                           |
| Private key | `PrivateKey` or `PrivateKeyPath`, optional `PrivateKeyPassphrase`  | Public key in `authorized_keys` (`administrators_authorized_keys` for administrators) |
| Kerberos    | `Kerberos`                                                         | Domain member, Windows Server 2022 or later, `GSSAPIAuthentication yes` |

| WinRM method       | `winrm.Config`                         | Server requirement                                                     |
| ------------------ | -------------------------------------- | ---------------------------------------------------------------------- |
| Basic (default)    | `Username`, `Password`                 | Local account, `Auth\Basic` enabled, over HTTP `AllowUnencrypted`      |
| NTLM               | `UseNTLM`                              | Over HTTP `AllowUnencrypted`                                           |
| Client certificate | `ClientCert`, `ClientKey`, `UseTLS`    | Local account, `Auth\Certificate` enabled with a certificate mapping   |
| Kerberos           | `Kerberos`                             | Domain member, over HTTPS `CbtHardeningLevel` not `Strict`             |

`UseTLS` needs an HTTPS listener. See [authentication](docs/authentication.md)
for examples.

### Permissions

The user needs the permissions of the underlying cmdlets. In general this means
a member of the local `Administrators` group, on a domain controller an account
with the matching domain rights. The library is only tested with administrator
accounts, lesser privileged roles are not tested.

### Concurrency

Connections and clients can be shared between goroutines, see
[concurrency limits](docs/configuration.md#cost-per-call-and-concurrency).

A connection does not reconnect. Create a new one if it breaks.

### Error handling

Errors returned by the remote host are of type `*winerror.WinError`.

```go
_, err := c.LocalAccounts.UserRead(ctx, accounts.UserReadParams{Name: "jdoe"})
switch {
case errors.Is(err, winerror.ErrNotFound):
	// The user doesn't exist.
case winerror.IsTransient(err):
	// Connection reset or server limit, a retry may succeed.
	// The command may already have run on the server.
}
```

`winerror.ErrAlreadyExists` is matched if an object to create already exists.

### Security

- All string parameters of the library functions are quoted before they are put
  into a PowerShell command.
- `Run` and `RunWithPowershell` of a connection execute the given string as it
  is. Never build it from untrusted input.
- Passwords are redacted in `WinError.Command` and in error messages. The
  command still contains names and other parameters, treat it as debug output.
  Passwords are part of the command on the remote host, check what your
  PowerShell script block logging records.
- SSH verifies the host key, don't set `Insecure` in production.
- Report vulnerabilities as described in [SECURITY.md](SECURITY.md).

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) and [testing](docs/testing.md).

## Third-Party libraries

- For the WinRM connection part, I rely on the library
  [masterzen/winrm](https://github.com/masterzen/winrm).

## Inspirations

- [hashicorp - terraform-provider-ad](https://github.com/hashicorp/terraform-provider-ad):<br>
  Hashicorp made a great start with the terraform-provider-ad. Currently, it
  seems that the provider is not actively maintained.<br> Beyond that, my goal
  is to split the terraform-provider into a library and a provider and extend
  its functionality with non Active-Directory systems.

## License

This project is licensed under the
[Mozilla Public License Version 2.0](LICENSE).

<!-- Badges -->

[godoc badge]: https://pkg.go.dev/badge/github.com/d-strobel/gowindows/v2
[godoc page]: https://pkg.go.dev/github.com/d-strobel/gowindows/v2
[goreport badge]: https://goreportcard.com/badge/github.com/d-strobel/gowindows/v2
[goreport page]: https://goreportcard.com/report/github.com/d-strobel/gowindows/v2
[ci badge]: https://github.com/d-strobel/gowindows/actions/workflows/ci.yml/badge.svg
[ci page]: https://github.com/d-strobel/gowindows/actions/workflows/ci.yml
[convention badge]: https://img.shields.io/badge/Conventional%20Commits-1.0.0-%23FE5196?logo=conventionalcommits&logoColor=white
[convention page]: https://conventionalcommits.org
