# pkg/iterx

Generic Go `iter.Seq` combinators, replayable/clonable iterators, and composable arity-typed functions (`Map`, `Reduce`, `Fanout`, `MultiMap`) used by `pkg/tree` and `pkg/run`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `iter.go` | `Iter[T]` (`= iter.Seq[T]`), `Filter`, `Map`, `Always`, `Never`, `Identity`, and sentinel `ErrIgnore`. |
| `clone.go` | `ClonableIter[T]` (`NewClonableIter`, `Clone`, `Values`, `Close`) pulling from a single `iter.Seq[T]` once and caching elements for multiple concurrent consumers. |
| `function.go` | `Arity` (`Unary`, `Variadic`), `Function[T]` interface, four concrete function wrappers (`MapFunction`, `ReduceFunction`, `FanoutFunction`, `MultiMapFunction`), `Pipe`, conversions (`As*Function`), and `CombineFunction`. |

## Function Arity Matrix

`pkg/tree` compiles SQL clauses and expressions into `Function[T]` pipelines and composes them with `CombineFunction`:

| Type | Signature | Arg Arity | Ret Arity |
|---|---|---|---|
| `MapFunction[T]` | `func(T) (T, error)` | `Unary` | `Unary` |
| `ReduceFunction[T]` | `func([]T) (T, error)` | `Variadic` | `Unary` |
| `FanoutFunction[T]` | `func(T) ([]T, error)` | `Unary` | `Variadic` |
| `MultiMapFunction[T]` | `func([]T) ([]T, error)` | `Variadic` | `Variadic` |

## Usage

```go
cit := iterx.NewClonableIter(seq)
defer cit.Close()

a := cit.Clone()
b := cit.Clone()
for v := range iterx.Filter(a.Values(), func(x int) bool { return x > 0 }) {
	fmt.Println(v)
}
_ = b
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/iterx/...
```
