# pkg/cachex

Generic LRU in-memory cache wrapper and pre-configured caches for templates, temporary files, `expr` programs, and Lua bytecode used by `ndql`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `hash.go` | Generic `Cache[T]` backed by a 100-entry `cache.LRU[string, T]` and factory constructors (`NewCache`, `NewTextTemplateCache`, `NewTmpFileCache`, `NewExprCache`, `NewLuaCache`). |

## Key API

- `NewCache[T](f func(string) (T, error)) (*Cache[T], error)`: Creates a 100-entry LRU cache populated on miss by `f`.
- `(*Cache[T]).Get(key string) (T, error)`: Returns the cached value for `key` or computes and caches it.
- `NewTextTemplateCache(fm template.FuncMap)`: Caches parsed `text/template.Template` instances keyed by template source.
- `NewTmpFileCache(root string)`: Writes content-addressed temporary files under `root` (named by `util.Hash(text)`) and caches their paths.
- `NewExprCache()`: Caches compiled `expr-lang/expr` `*vm.Program` instances expecting string output.
- `NewLuaCache()`: Caches compiled `gopher-lua` `*lua.FunctionProto` bytecode chunks.

## Usage

```go
exprCache, err := cachex.NewExprCache()
if err != nil {
	return err
}
prog, err := exprCache.Get(`path + ":" + string(size)`)
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/cachex/...
```
