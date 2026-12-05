# pkg/mapx

Concurrency-safe generic map (`Map[K, V]`) and shell environment variable expansion helper (`Env`).

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `map.go` | `Map[K, V]` protected by `sync.RWMutex` with `Get`, `Set`, `Delete`, `Clone`, `Merge`, `Unwrap`, `Keys`, `Len`, and JSON marshaling/unmarshaling. |
| `env.go` | `EnvMap` (`Map[string, string]`) and `Env` (`NewEnv`, `GetOrEnv`, `Expand`, `AsEnviron`) backed by `mvdan.cc/sh/v3/shell`. |

## Key API

- `Map[K comparable, V any]`: Thread-safe map wrapper used as the backing store for `pkg/node.Node`.
  - `NewMap(m)`: Wraps `m` (allocates an empty map if `nil`).
  - `Get`, `Set`, `Delete`, `Keys`, `Len`, `Clone`, `Merge`, `Unwrap` (returns a cloned underlying map).
  - `MarshalJSON` / `UnmarshalJSON`: Marshals/unmarshals the underlying map safely under lock.
- `Env`: Wraps `*EnvMap` for environment lookup and shell-style expansion.
  - `GetOrEnv(key)`: Looks up `key` in the map first, falling back to `os.Getenv`.
  - `Expand(s)`: Expands shell variables in `s` via `mvdan.cc/sh/v3/shell.Expand`.
  - `AsEnviron()`: Appends `key=value` entries to `os.Environ()`.

## Usage

```go
m := mapx.NewMap(map[string]string{"NAME": "ndql"})
env := mapx.NewEnv(m)
out, err := env.Expand("hello $NAME")
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/mapx/...
```
