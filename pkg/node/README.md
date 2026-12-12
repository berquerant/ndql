# pkg/node

Row (`Node`), typed value (`Data`), and value-operation (`Op`) model for `ndql`. Every filesystem entry or generated record flows through the query engine as a `*Node`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `node.go` | `Node` (embedding `*mapx.Map[string, Data]`), `New`, `FromMap`, `FromWalkerEntry`, `Validate`, `ErrInvalidNode`, builtin getters, and JSON marshaling/unmarshaling. |
| `key.go` | Built-in column constants (`KeyPath`, `KeySize`, `KeyIsDir`, `KeyModTime`, `KeyMode`), `BuiltinKeys`, and `IsBuiltinKey`. |
| `data.go` | `Data` interface, 7 concrete types (`Null`, `Float`, `Int`, `Bool`, `String`, `Time`, `Duration`), and `DefaultData` (`Default`). |
| `op.go` | `Op` wrapper over `Data`, type accessors (`Null`, `Float`, `Int`, `Bool`, `String`, `Time`, `Duration`), and sentinel errors (`ErrUnknownData`, `ErrUnavailable`). |
| `json.go` | JSON marshaling/unmarshaling for `Op` (preserving typed values including RFC 3339 timestamps). |
| `cast.go` | Explicit type conversions (`AsNull`, `AsInt`, `AsFloat`, `AsBool`, `AsString`, `AsTime`, `AsDuration`). |
| `add.go`, `subtract.go`, `multiply.go`, `divide.go`, `mod.go`, `inverse.go` | Arithmetic operations across numeric, string, time, and duration values. |
| `bit.go`, `not.go`, `logical.go`, `compare.go`, `flow.go` | Bitwise operations (`BitAnd`, `BitOr`, `BitXor`, shifts, inversion), logical `AND`/`OR`/`XOR`/`NOT`, ordering/equality (`CompareResult`), and conditional helpers (`If`, `IfNull`, `NullIf`, `Coalesce`, `Greatest`, `Least`). |
| `math.go` | Math functions (`Abs`, `Sqrt`, `Pow`, trig/log/rounding) and constants (`E`, `Pi`, `Rand`). |
| `string.go` | String and regexp operations (`Len`, `Lower`, `Upper`, `Substr`, `Replace`, `Trim`, `Format`, `Sha2`, `ConcatWs`, `Regexp*`). |
| `time.go` | Time and duration operations (`Now`, `StrToTime`, `TimeFormat`, date/time components, `NewTime`, `Sleep`). |
| `path.go` | Path helpers (`Dir`, `Basename`, `Extension`, `AbsPath`, `RelPath`). |
| `env.go` | Environment variable lookups (`Env`, `EnvOr`). |

## Built-in Columns & Data Types

- **Built-in keys**: `path` (`String`), `size` (`Int`), `is_dir` (`Bool`), `mod_time` (`Time`), `mode` (`String`).
- **Two-face value model**:
  - `Data` is the immutable value stored inside a `Node`.
  - `Op` (`data.AsOp()`) exposes all casts, arithmetic, comparison, math, string, time, path, and control-flow operations, returning `*Op` or `ErrUnavailable` for unsupported type combinations.

## Usage

```go
n := node.FromWalkerEntry(entry)
if err := n.Validate(); err != nil {
	return err
}
doubled, err := n.GetSize().AsOp().Multiply(node.Int(2).AsOp())
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/node/...
```

## Extending `pkg/node`

1. Implement new `Op` methods in the appropriate domain file (e.g., `math.go`, `string.go`, `time.go`, `path.go`) and return `unavailable(...)` / `unavailableErr(...)` for unsupported types.
2. Add unit tests in the corresponding `*_test.go` file (using helpers in `common_test.go`).
3. Wire any new SQL function into `pkg/tree/func.go` and regenerate docs with `mise run generate-docs`.
