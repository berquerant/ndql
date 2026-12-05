# pkg/logx

Structured logging setup and `slog` attribute helpers for `ndql`, adding a custom `TRACE` level (`LevelTrace`).

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `setup.go` | `LevelTrace` (`slog.Level(-8)`), `Setup`, `Trace`, and `TraceWith` configuring the default `slog` text handler. |
| `attr.go` | Attribute formatting helpers (`Err`, `JSON`, `Format`, `String`, `Value`, `Verbose`), `OnTrace`, and `Error`. |

## Key API

- `Setup(w io.Writer, debug, trace, quiet bool)`: Configures the default `slog.TextHandler` writing to `w` without timestamps and renders `LevelTrace` as `TRACE`. Precedence: `quiet` (`ERROR`) > `trace` (`TRACE`) > `debug` (`DEBUG`) > default (`INFO`).
- `Trace(msg string, args ...any)` / `TraceWith(logger *slog.Logger, msg string, args ...any)`: Emits logs at `LevelTrace`.
- `OnTrace(f func())`: Executes `f` only when the active log level is `LevelTrace`.
- `Err`, `JSON`, `Format`, `String`, `Value`, `Verbose`: Convenience `slog.Attr` constructors.
- `Error(err error, msg string, args ...any)`: Logs an error message with `Err(err)` appended.

## Usage

```go
logx.Setup(os.Stderr, debug, trace, quiet)
logx.Trace("walking entry", slog.String("path", p))
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/logx/...
```
