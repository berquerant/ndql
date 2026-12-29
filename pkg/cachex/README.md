# pkg/cachex

Concurrency-safe generic LRU in-memory cache implemented using only the Go standard library.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `lru.go` | Generic `LRU[K comparable, V any]` backed by `sync.Mutex`, `map[K]*list.Element`, and `container/list`, plus `Source[K, V]`, `NewLRU`, `ErrInvalidSize`, and `ErrNoSource`. |
| `lru_test.go` | Unit tests covering validation, hit/miss/eviction order, size 1, non-cached errors, and concurrent access. |

## Key API

- `ErrInvalidSize`: Returned by `NewLRU` when `size < 1`.
- `ErrNoSource`: Returned by `NewLRU` when `source == nil`.
- `NewLRU[K comparable, V any](size int, source Source[K, V]) (*LRU[K, V], error)`: Creates a fixed-capacity LRU cache populated on miss by `source`. Errors returned by `source` are not cached.
- `(*LRU[K, V]).Get(key K) (V, error)`: Returns the cached value for `key` (moving it to the front) or calls `source(key)` and stores the result, evicting the least recently used entry when capacity is exceeded.
- `(*LRU[K, V]).Len() int`: Returns the number of entries currently stored in the cache.

## Usage

```go
reCache, err := cachex.NewLRU(50, regexp.Compile)
if err != nil {
	return err
}
re, err := reCache.Get(`^foo.*bar$`)
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/cachex/...
```
