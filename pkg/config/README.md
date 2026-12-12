# pkg/config

Runtime configuration, execution modes, source notation parsing (`@stdin`, `@-`, `@FILENAME`, literal), and Node input/output streaming for `ndql`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `config.go` | `Config` struct (CLI flag fields including `--root`, `--allow`, `--unsafe`, `--path-include`, `--path-exclude`, `--max-depth`, `--max-file-size`, `--max-rows`, `--timeout`, optional `BasePolicy` ceiling, I/O writers, resolved `Sources`), `Policy` (returning validated `capabilities.Policy`), `SetupLogger`, `SetupQuery`, and `Close`. |
| `mode.go` | `Mode` enum (`ModeQuery`, `ModeDryrun`, `ModeList`, `ModeVersion`, `ModeUnknown`), `NewMode`, `ErrUnknownMode`, and `(*Config).SetupSources` mode-specific argument and policy validation. |
| `io.go` | `Sources`, source constructors (`NewSource`/`NewSourceWithPolicy` enforcing `DenyAtFileSource`/`DenyStdinSource`, `NewSourceOrRaw`/`NewSourceOrRawWithPolicy`, `NewQuerySource`/`NewQuerySourceWithPolicy`, `NewPathSource`/`NewPathSourceWithPolicy`, `NewRootedPathSource`/`NewRootedPathSourceWithPolicy`, `NewIndexSource`), stdin conflict detection (`HasStdinConflict`), `ReadInputFromWalker`, `ReadInputFromSource`, `(*Sources).ReadInput`, `(*Sources).ContentCache`, `(*Sources).Close`, `(*Config).MarshalNode`, `(*Config).WriteBytes`, `(*Config).WriteNode`, and `(*Config).WriteNodeBytes`. |
| `io_test.go` | Unit tests for `SourcePolicy` (`DenyStdinSource`, `DenyAtFileSource`) enforcement in source constructors. |

## Source Notation & Modes

| Notation | Meaning | Policy Guard (`capabilities.SourcePolicy`) |
|---|---|---|
| `@stdin` or `@-` | Read from `os.Stdin` (rejected with `ErrStdinConflict` if used by more than one source). | Rejected with `capabilities.ErrCapabilityDenied` when `DenyStdinSource` is true (e.g., MCP mode). |
| `@FILENAME` | Read from the given file. | Rejected with `capabilities.ErrCapabilityDenied` when `DenyAtFileSource` is true (e.g., MCP mode). |
| Anything else | Used literally (query string for `QUERY`, directory root for `PATH`; rejected for `--index`). | Always permitted (literal `PATH` is confined under `os.Root` in safe mode). |

| Mode | Required Arguments | Sources Configured |
|---|---|---|
| `query` | `QUERY PATH` (or `QUERY` with `--index SOURCE`) | `Query` + (`Path` XOR `Index`; `--index` rejected with `capabilities.ErrCapabilityDenied` when `DenyIndexSource` is true) |
| `dryrun` | `QUERY` | `Query` |
| `list` | `PATH` | `Path` |
| `version` | none | none (`ErrNoSources`) |

## Usage

```go
cfg := &config.Config{
	Mode:   config.ModeQuery,
	Args:   []string{"select path where not is_dir", "."},
	Stdout: os.Stdout,
	Stderr: os.Stderr,
}
cfg.SetupLogger()
defer cfg.Close()
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/config/...
```
