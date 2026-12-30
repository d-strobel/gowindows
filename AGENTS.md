# AGENTS.md

Go library to manage Windows hosts remotely (PowerShell over SSH/WinRM), consumed
by Terraform providers and Kubernetes operators. Read [CONTRIBUTING.md](CONTRIBUTING.md).

## Layout

- `connection/{ssh,winrm}`: transports, mocks in `connection/mocks`
- `windows/<area>`: one `Client` per area, wired up in `client.go`
- `internal/pwsh` (run + unmarshal), `internal/parsing` (quoting, PowerShell JSON types)
- `winerror`: the only public error type

## Adding a function

Copy the structure of an existing one, e.g. `windows/dns/record_cname.go`:
`<Object><Verb>Params` → `pwshCommand()` → client method (validate, `run`, convert).

- Quote every string with `parsing.QuotePwshString`, also stringified values like `netip.Addr`.
- Wrap errors: `winerror.Errorf(cmd, "windows.<area>.<Func>: %w", err)`. Never drop the `%w`
  or match error text, callers rely on `errors.Is`.
- Redact secrets from commands and errors (see `UserCreate`).
- Results use only stdlib types; parsing types stay in the internal `...Object` structs.
- Update only what is set (pointer = unchanged, no silent defaults or coercion), see [docs/params.md](docs/params.md) for pointer/zero-value rules on all params and read structs.
- Create/Update return the object.
- Lists: `ConvertTo-Json -InputObject @(...)`. Don't add `-Depth`, it breaks `CimClassKeyVal`.
- Commands run with `$ErrorActionPreference = 'Stop'`.

Tests: unit test with the mock connection, add the `Params` to `TestPwshCommandQuoting`
in `<area>_test.go` (it only fills `string`/`*string` fields), add an acceptance test that creates and
removes its own objects.

Where possible, name test files after the file under test: `x.go` → `x_test.go`, acceptance
tests `x_acc_test.go`.

Write tests as testify suites (`suite.Suite`, cases in `suite.Run`). A single standalone table
test may stay a plain `func Test...`.

## Rules

- Verify: `make test`, `go test -short -race ./...`, `golangci-lint run ./...`,
  `go vet -tags acceptance ./...`
- Acceptance tests need the Windows machines (docs/testing.md). Say so if you didn't run them.
- No `Parallel()` in testify suites.
- Interface changed: `go generate`. Don't edit mocks or `CHANGELOG.md` by hand.
- A new connection type must support `OnCommand` and `MaxConcurrentCommands`.
- Conventional Commits, breaking public API changes need `!`.
- `go 1.26` in `go.mod` is intentional (`x/crypto`).
