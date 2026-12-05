# pkg/util

Small, general-purpose utilities for comparisons, numeric math, duration construction, hashing, temp paths, and fatal error helpers.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `util.go` | Process-exit helpers (`Fail`, `FailOnError`, `Must`, `MustOK`), boolean checks (`NoError`, `OK`), SHA-256 `Hash`, and `TempDir`. |
| `compare.go` | `Comparable`, `CompareResult` (`CompareLess`, `CompareEqual`, `CompareGreater`, `CompareUnknown`), and generic `Compare`. |
| `math.go` | `Number` constraint, generic arithmetic (`Add`, `Subtract`, `Multiply`, `Divide`), `Perm2`, float classification (`IsFinite`, `IsNaN`, `IsInfinite`), and angle conversion (`ToDegrees`, `ToRadians`). |
| `time.go` | `NewDuration[T Number]` scaling a `time.Duration` by an integer or floating-point factor. |

## Key API

- **Comparison**: `Compare[T Comparable](a, b T) CompareResult` wrapping `cmp.Compare` with `CompareUnknown` for incomparable values.
- **Math**: `Add`, `Subtract`, `Multiply`, `Divide`, `Perm2`, `IsFinite`, `IsNaN`, `IsInfinite`, `ToDegrees`, `ToRadians`.
- **Time**: `NewDuration[T Number](n T, d time.Duration) time.Duration`.
- **Misc**: `Hash(v string) string` (hex SHA-256), `TempDir(p ...string) string` (under `<os.TempDir>/ndql`), `Must`, `MustOK`, `NoError`, `OK`, `Fail`, `FailOnError`.

## Usage

```go
sum := util.Add(10, 20)
cmpRes := util.Compare("a", "b") // util.CompareLess
digest := util.Hash("select *")
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/util/...
```
