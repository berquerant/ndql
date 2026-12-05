# pkg/errorx

Error wrapping helpers and exit-code-bearing error type (`ExitError`) for `ndql` CLI and internal packages.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `error.go` | `ExitError` (`WithExitCode`, `Error`, `Unwrap`, `Code`) and formatting helpers (`WithValue`, `WithVerbose`, `WithJSON`, `AsString`). |

## Key API

- `ExitError` / `WithExitCode(err error, code int) *ExitError`: Wraps an error with a process exit code retrieved via `Code()` in `cmd/ndql` and `cmd/gendoc`. Implements `Unwrap() error`.
- `WithValue(err error, v any) error`: Wraps `err` with `%v`-formatted context.
- `WithVerbose(err error, v any) error`: Wraps `err` with `%#v`-formatted context.
- `WithJSON(err error, v any) error`: Wraps `err` with JSON-marshaled context.
- `AsString(err error) string`: Nil-safe conversion returning `""` for `nil` or `err.Error()`.

## Usage

```go
if err := run.Main(ctx, cfg); err != nil {
	return errorx.WithExitCode(err, 2)
}
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/errorx/...
```
