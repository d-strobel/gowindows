# Contributing

## Commits

Commits follow [Conventional Commits](https://www.conventionalcommits.org/),
pull requests are checked in CI. Releases are created from them, mark breaking
changes with `!`.

## Before opening a pull request

```bash
make test
go test -short -race ./...
golangci-lint run ./...
go generate   # after changing an interface, commit the updated mocks
```

Changes to PowerShell commands should also run against a real host, see the
[acceptance tests](docs/testing.md#acceptance-test).

## Guidelines

- Quote every user input with `parsing.QuotePwshString` and add new `Params`
  types to the `quoting_test.go` of the package.
- Redact secrets from commands and errors.
- Every acceptance test creates and removes its own objects, tests must not
  depend on each other.
