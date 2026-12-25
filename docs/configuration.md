# Configuration

## Logging and metrics

Set `OnCommand` in `ssh.Config` or `winrm.Config` to get notified after every
command execution. The hook receives the duration, exit code and error, but
never the command or its output, as they may contain secrets.

```go
sshConfig.OnCommand = func(ctx context.Context, info connection.CommandInfo) {
	slog.DebugContext(ctx, "command executed", "duration", info.Duration, "exitCode", info.ExitCode, "error", info.Err)
}
```

## Cost per call and concurrency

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
