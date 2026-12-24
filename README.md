# gowindows
<!-- Badges -->
[![Build][build badge]][build page]
[![GoDoc][godoc badge]][godoc page]
[![GoReport][goreport badge]][goreport page]
[![Conventional Commits][convention badge]][convention page]

![logo](images/logo/gowindows-icon_250.png)

## Overview
**gowindows** is a Go library designed for remotely configuring and managing Windows-based systems.

Leveraging WinRM and SSH connections, gowindows provides a comprehensive set of functions to execute PowerShell commands, making it easy to automate tasks, manage users, groups, and more on remote Windows servers.

This library is especially useful when combined with tools like Terraform, enabling seamless integration into infrastructure as code workflows for Windows environments.

## Installation
```sh
go get github.com/d-strobel/gowindows/v2
```

### Migrating from v1
- Add `/v2` to all import paths.
- Results only use standard types: `netip.Addr`, `time.Time`, `time.Duration` and `string`. The `accounts.SID` type is gone, use the `SID` string directly.
- `dns.Zone.NotifyServers`, `SecondaryServers` and `AllowedDcForNsRecordsAutoCreation` are `[]netip.Addr`.
- The `parsing` package is internal now.
- `accounts.UserUpdate` only changes the fields that are set. Optional fields are pointers (e.g. `Enabled: new(false)`). Use `AccountNeverExpires` to remove the expiration date.
- `accounts.UserCreate` returns an error for an `AccountExpires` in the past instead of creating a user that never expires.
- `NewClientWithParser` is removed from `accounts`, `dns` and `dhcp`, use `NewClient`.
- `accounts.UserUpdate` and `GroupUpdate` return the updated object in addition to the error.
- `accounts.GroupUpdate` takes `Description` as a pointer and returns an error if it is not set, instead of clearing it.
- `dhcp.ScopeV4Update` only changes the fields that are set. `ActivatePolicies`, `Delay`, `Description`, `Enabled`, `MaxBootpClients`, `NapEnable`, `NapProfile` and `Superscope` are pointers.
- `dns.RecordCNAMEUpdate` and `RecordPTRUpdate` keep the TTL if `TimeToLive` is not set, instead of resetting it to 24h.
- Go initialisms: `Client.Dns` and `Client.Dhcp` are `Client.DNS` and `Client.DHCP`, `dns.RecordCName*` is `dns.RecordCNAME*` and its `CName` field is `CNAME`.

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
> **Warning:** WinRM defaults to Basic authentication over HTTP, which sends the credentials in clear text.
> Set `UseTLS` in production. NTLM (`UseNTLM`) and client certificates (`ClientCert`, `ClientKey`) are also supported,
> see the documentation of `winrm.Config`.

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
Set `OnCommand` in `ssh.Config` or `winrm.Config` to get notified after every command execution.
The hook receives the duration, exit code and error, but never the command or its output, as they may contain secrets.

```go
sshConfig.OnCommand = func(ctx context.Context, info connection.CommandInfo) {
	slog.DebugContext(ctx, "command executed", "duration", info.Duration, "exitCode", info.ExitCode, "error", info.Err)
}
```

### Cost per call and concurrency
Every function call starts at least one new `powershell.exe` on the remote host (over WinRM also a new shell),
which typically costs several hundred milliseconds or more. This adds up when you work with many objects.

If you call functions concurrently, set `MaxConcurrentCommands` in `ssh.Config` or `winrm.Config` to stay below
the server limits (OpenSSH `MaxSessions` per connection, WinRM `MaxShellsPerUser` per user).
The default is no limit.

```go
winrmConfig.MaxConcurrentCommands = 5
```

## Development
### Conventional Commits
**gowindows** follows the conventional commit guidelines. For more information, see [conventionalcommits.org](https://www.conventionalcommits.org/).
Commit messages of pull requests are checked in CI with [cocogitto](https://docs.cocogitto.io/).

### Testing
### Unit tests
Run unit tests:
```bash
make test
```

### Acceptance test
The test machines run with [dockur/windows](https://github.com/dockur/windows), see `docker/compose.yml`:
* `win2022sc`: Windows Server 2022 Core
* `win2022ad`: Windows Server 2022 Core as domain controller of `vagrant.local`

Prerequisites:
* Docker or Podman on a Linux host with KVM (`/dev/kvm`)

Start the machines. The first start downloads and installs Windows,
follow the progress at http://127.0.0.1:8006 and http://127.0.0.1:8007:
```bash
make docker-up                          # Docker
make docker-up COMPOSE="podman compose" # Podman
```

Run acceptance tests (connection settings are read from `docker/test.env`):
```bash
make testacc
```

When running inside a dev container, the machines are not reachable on `127.0.0.1`.
Create a `.env` file, which is used instead of `docker/test.env`:
```bash
sed 's/=127.0.0.1/=host.containers.internal/' docker/test.env > .env
```

Remove the machines including their disks:
```bash
make docker-down
```

## Third-Party libraries
* For the WinRM connection part, I rely on the library [masterzen/winrm](https://github.com/masterzen/winrm).

## Inspirations
* [hashicorp - terraform-provider-ad](https://github.com/hashicorp/terraform-provider-ad):<br>
Hashicorp made a great start with the terraform-provider-ad. Currently, it seems that the provider is not actively maintained.<br>
Beyond that, my goal is to split the terraform-provider into a library and a provider and extend its functionality with non Active-Directory systems.

## License
This project is licensed under the [Mozilla Public License Version 2.0](LICENSE).

<!-- Badges -->
[godoc badge]: https://pkg.go.dev/badge/github.com/d-strobel/gowindows/v2
[godoc page]: https://pkg.go.dev/github.com/d-strobel/gowindows/v2

[goreport badge]: https://goreportcard.com/badge/github.com/d-strobel/gowindows/v2
[goreport page]: https://goreportcard.com/report/github.com/d-strobel/gowindows/v2

[build badge]: https://github.com/d-strobel/gowindows/actions/workflows/build.yml/badge.svg
[build page]: https://github.com/d-strobel/gowindows/actions/workflows/build.yml

[convention badge]: https://img.shields.io/badge/Conventional%20Commits-1.0.0-%23FE5196?logo=conventionalcommits&logoColor=white
[convention page]: https://conventionalcommits.org
