# pkg/regexpx

Regular expression LRU compilation cache and SQL `LIKE` pattern-to-regexp converter used by `pkg/tree`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `cache.go` | `Compile` backed by a 50-entry `cachex.LRU[string, *regexp.Regexp]`. |
| `like.go` | `LikeToRegexpString` and `LikeToRegexpStringDefault` converting SQL `LIKE` wildcards (`%`, `_`) with escape handling into Go regexp strings. |

## Key API

- `Compile(expr string) (*regexp.Regexp, error)`: Compiles and caches regular expressions in a process-wide 50-entry LRU cache.
- `LikeToRegexpString(s string, escape rune) string`: Translates `%` to `.*` and `_` to `.`, honoring `escape` for literal characters.
- `LikeToRegexpStringDefault(s string) string`: Calls `LikeToRegexpString(s, '|')`.

## Usage

```go
pattern := regexpx.LikeToRegexpStringDefault("%.go")
re, err := regexpx.Compile("^" + pattern + "$")
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/regexpx/...
```
