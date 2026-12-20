# pkg/mapx

Concurrency-safe generic map (`Map[K, V]`).

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `map.go` | `Map[K, V]` protected by `sync.RWMutex` with `Get`, `Set`, `Delete`, `Clone`, `Merge`, `Unwrap`, `Keys`, `Len`, and JSON marshaling/unmarshaling. |

## Key API

- `Map[K comparable, V any]`: Thread-safe map wrapper used as the backing store for `pkg/node.Node`.
  - `NewMap(m)`: Wraps `m` (allocates an empty map if `nil`).
  - `Get`, `Set`, `Delete`, `Keys`, `Len`, `Clone`, `Merge`, `Unwrap` (returns a cloned underlying map).
  - `MarshalJSON` / `UnmarshalJSON`: Marshals/unmarshals the underlying map safely under lock.

## Usage

```go
m := mapx.NewMap(map[string]string{"NAME": "ndql"})
v, ok := m.Get("NAME")
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/mapx/...
```
