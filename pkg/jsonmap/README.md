# pkg/jsonmap

Generic dot-separated hierarchical map (`Map[T]`) with JSON marshaling and unmarshaling, used by `pkg/gopkg` to organize documentation trees.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `map.go` | `Map[T]` tree node (`NewMap`, `Set`, `Get`, `Value`, `Children`, `MarshalJSON`, `UnmarshalJSON`). |

## Key API

- `NewMap[T]() *Map[T]`: Creates an empty root map.
- `(*Map[T]).Set(key string, value T)`: Splits `key` on `"."`, creates intermediate nodes as needed, and stores `value` at the leaf.
- `(*Map[T]).Get(key string) (*Map[T], bool)`: Traverses dot-separated segments and returns the matching subtree node.
- `(*Map[T]).Value() (T, bool)`: Returns the value stored directly at this node and whether one is present.
- `(*Map[T]).Children() map[string]*Map[T]`: Returns immediate child nodes.
- `MarshalJSON` / `UnmarshalJSON`: Serializes the node tree using `value`, `hasValue`, and `d` JSON fields.

## Usage

```go
m := jsonmap.NewMap[string]()
m.Set("syntax.functions", "Functions reference")
if node, ok := m.Get("syntax.functions"); ok {
	v, _ := node.Value()
	fmt.Println(v)
}
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/jsonmap/...
```
