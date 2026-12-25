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

### SSH with Kerberos

Set `Kerberos` to authenticate with gssapi-with-mic. The server needs
`GSSAPIAuthentication yes` in `sshd_config` (Windows Server 2022 or later).

```go
sshConfig := &ssh.Config{
	Host:     "winsrv.example.com", // FQDN, or set Kerberos.SPN
	Username: "admin@example.com",  // login name of the server
	Password: "secret",             // only sent to the KDC
	Kerberos: &kerberos.Config{
		KDCs:     []string{"dc01.example.com"},
		Realm:    "EXAMPLE.COM",
		Username: "admin", // principal without realm
	},
}
```

Instead of the password a keytab (`Keytab`, `KeytabPath`) or a credential cache
of `kinit` (`CCachePath`, FILE caches only) can be used, instead of `KDCs` a
krb5.conf (`Krb5Conf`, `Krb5ConfPath`). See the documentation of `kerberos.Config`.

### Multi Client with a WinRM Connection

> **Warning:** WinRM defaults to Basic authentication over HTTP, which sends the
> credentials in clear text. Set `UseTLS` in production. NTLM (`UseNTLM`) and
> client certificates (`ClientCert`, `ClientKey`) are also supported, see the
> documentation of `winrm.Config`.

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

### Logging and metrics

Set `OnCommand` in `ssh.Config` or `winrm.Config` to get notified after every
command execution. The hook receives the duration, exit code and error, but
never the command or its output, as they may contain secrets.

```go
sshConfig.OnCommand = func(ctx context.Context, info connection.CommandInfo) {
	slog.DebugContext(ctx, "command executed", "duration", info.Duration, "exitCode", info.ExitCode, "error", info.Err)
}
```

### Cost per call and concurrency

Every function call starts at least one new `powershell.exe` on the remote host
(over WinRM also a new shell), which typically costs several hundred
milliseconds or more. This adds up when you work with many objects.

A connection runs at most 10 commands at the same time, further calls wait for a
free slot. Change this with `MaxConcurrentCommands` in `ssh.Config` or
`winrm.Config`. Mind the server limits: OpenSSH `MaxSessions` per connection
(default 10, a rejected session is retried for a few seconds, then the command
fails with `open failed`) and WinRM `MaxShellsPerUser` per user.

```go
winrmConfig.MaxConcurrentCommands = 5
```

## Requirements and behaviour

### Supported systems

Commands run with Windows PowerShell 5.1 (`powershell.exe`) on the remote host,
PowerShell 7 is not used. The acceptance tests run against Windows Server 2022.
Other versions are not tested.

The remote host needs an OpenSSH server or a WinRM listener, and the PowerShell
module of what you manage (`Microsoft.PowerShell.LocalAccounts`, `DnsServer`,
`DhcpServer`).

### Permissions

The user needs the permissions of the underlying cmdlets. In general this means
a member of the local `Administrators` group, on a domain controller an account
with the matching domain rights. The library is only tested with administrator
accounts, lesser privileged roles are not tested.

### Concurrency

Connections and clients can be shared between goroutines, see
`MaxConcurrentCommands` above.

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

See [CONTRIBUTING.md](CONTRIBUTING.md).

### Conventional Commits

**gowindows** follows the conventional commit guidelines. For more information,
see [conventionalcommits.org](https://www.conventionalcommits.org/). Commit
messages of pull requests are checked in CI with
[cocogitto](https://docs.cocogitto.io/).

### Testing

### Unit tests

Run unit tests:

```bash
make test
```

### Acceptance test

The test machines run with [dockur/windows](https://github.com/dockur/windows),
see `docker/compose.yml`:

- `win2022sc`: Windows Server 2022 Core
- `win2022ad`: Windows Server 2022 Core as domain controller of `vagrant.local`

Prerequisites:

- Docker or Podman on a Linux host with KVM (`/dev/kvm`)

Start the machines. The first start downloads and installs Windows, follow the
progress at http://127.0.0.1:8006 and http://127.0.0.1:8007:

```bash
make docker-up                          # Docker
make docker-up COMPOSE="podman compose" # Podman
```

The keys and certificates in `connection/*/fixtures` are throwaway test
credentials for these machines. Never use them anywhere else.

Run acceptance tests (connection settings are read from `docker/test.env`):

```bash
make testacc
```

When running inside a dev container, the machines are not reachable on
`127.0.0.1`. Create a `.env` file, which is used instead of `docker/test.env`:

```bash
sed 's/=127.0.0.1/=host.containers.internal/' docker/test.env > .env
```

Remove the machines including their disks:

```bash
make docker-down
```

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
