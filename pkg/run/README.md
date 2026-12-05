# pkg/run

High-level execution entry point (`Main`) wiring `pkg/capabilities`, `pkg/config`, `pkg/parse`, `pkg/iterx`, `pkg/tree`, and `version` for every `ndql` CLI mode.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `run.go` | Public `Main(ctx, c)` dispatcher and internal `runner` wrapper around `*config.Config` with deferred `c.Close()`. |
| `query.go` | `ModeQuery` pipeline: parses SQL statements, applies `capabilities.Policy` timeout, concurrency ceiling, and `outputBudget`, wraps input in `iterx.ClonableIter`, runs each statement concurrently via `tree.AsChan` and `errgroup`, and writes resulting nodes. |
| `dryrun.go` | `ModeDryrun` pipeline: parses SQL and dumps each AST via `parse.Dump` (`DumpModeText` or `DumpModeVerbose` when `--verbose` is set). |
| `list.go` | `ModeList` pipeline: reads input nodes from `Sources.ReadInput()` under `capabilities.Policy` timeout and `outputBudget` (`MaxOutputRows`, `MaxOutputBytes`) and emits them via `MarshalNode` / `WriteBytes`. |
| `version.go` | `ModeVersion` handler writing build version info via `version.Write`. |

## Execution Flow (`query` Mode)

1. `SetupSources()` resolves `QUERY` and `PATH`/`--index` sources and checks for stdin conflicts.
2. `SetupQuery()` reads the SQL query text into `Config.Query`.
3. `parse.NewSQLParser().Parse(r.Query)` produces one or more SQL AST statements.
4. `Sources.ReadInput()` produces `iter.Seq[*node.Node]`, wrapped in `iterx.NewClonableIter` so multiple statements can share one walk.
5. For each statement, `tree.AsChan` evaluates rows with concurrency capped by `policy.Limits.MaxConcurrency` under `policy.Limits.Timeout`, and streams output nodes through `outputBudget` (`MarshalNode` / `WriteBytes`).

## Usage

```go
if err := run.Main(ctx, cfg); err != nil {
	return err
}
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/run/...
```
