# pkg/tree

Core query execution engine that compiles `pkg/parse` SQL ASTs into composable `pkg/iterx` iterator pipelines over `pkg/node.Node` streams.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `tree.go` | Public entry points `AsIter` (sequential `iter.Seq[*N]`) and `AsChan` (worker-pool concurrent execution with `errgroup`), accepting `...Option`. |
| `policy.go` | Type/constant aliases to `pkg/capabilities` (`Capability`, `Policy`, `Cap*`), `AllowFunc`, `ParsePolicy`, `ParseMCPPolicy`, `Options`, `Option`, `WithPolicy`, `WithCapabilities`, `WithUnsafe`, and `WithContentCache` controlling safe mode (enabled by default). |
| `visitor.go` | `TreeVisitor` (`NewTreeVisitor`, `Visit`, `VisitSelectStmt`, `VisitFieldList`) compiling AST nodes into `NFunction` (`iterx.Function[*node.Node]`). |
| `from.go`, `where.go` | `FROM` subquery evaluation (`VisitFromClause`) and `WHERE` predicate filtering (`VisitWhere`, returning `ErrIgnore` for non-matching rows). |
| `expr.go`, `binary_operation_expr.go`, `unary_operation_expr.go`, `pattern_expr.go`, `case.go`, `value.go` | Expression evaluators for literals, column lookups, unary/binary operators, `IS NULL`/`IS TRUE`/`IS FALSE`, `BETWEEN`, `IN`, `LIKE`, `REGEXP`, `CASE`, and `ValueContainer` transport. |
| `func.go`, `func_gen.go`, `func_math.go`, `func_str_time.go` | Built-in SQL function dispatch table (enforcing safe-mode restrictions), generator functions (`grep`, `tmpl`, `sh`, `lua`, `expr`), math functions, string/time/path/env functions, and `gendoc` doc comments. |
| `template.go`, `template_regexp.go`, `template_string.go`, `template_shell.go`, `template_lua.go`, `template_expr.go`, `parse.go` | `GenTemplate` interface, 5 generator backends (`RegexpGenTemplate`, `StringGenTemplate`, `ShellGenTemplate`, `LuaGenTemplate`, `ExprGenTemplate`), `GenerateAndParse`, and `ParseGenResult` (JSON object/array and `key=value,...` equal-pair parsing). |
| `node.go` | Type aliases (`N`, `ND`, `OP`, `NFunction`, `NIter`, etc.), `Key` (`table.column` / bare column), and `MapNodeDataFunction`. |
| `error.go` | Sentinel errors (`ErrIgnore`, `ErrNotImplemented`, `ErrInvalidTree`, `ErrUnsafeOperation`, `ErrInvalidCapability`, etc.), `ValidateOnlyVariadicOrAllUnaryRet`, and AST-annotated error formatting helpers on `TreeVisitor`. |

## Execution Model

1. `NewTreeVisitor(ctx, opts...).Visit(stmt)` walks the `parse.SelectStmt` AST and compiles `FROM`, `WHERE`, and `SELECT` field lists into `NFunction` values, combining them with `iterx.CombineFunction`.
2. Scalar expressions pass results between functions using `ValueContainer` (`AsValueContainer`).
3. Generator functions (`grep`, `tmpl`, `sh`, `lua`, `expr`) implement `GenTemplate` and fan out one input `*Node` into zero or more output `*Node` values (`NFanoutFunction`).
4. `AsIter` streams results lazily; `AsChan` dispatches rows across `concurrency` goroutines and closes `recvC` on completion.

## Usage

```go
res, err := parse.NewSQLParser().Parse(`select path, size where not is_dir`)
if err != nil {
	return err
}
out, err := tree.AsIter(ctx, inputIter, res.Nodes[0])
if err != nil {
	return err
}
for n := range out {
	fmt.Println(n.GetPath())
}
```

Run package tests with the race detector:

```sh
mise run test-tree
```

## Adding a Built-in SQL Function

1. Add the function constant, doc comment (`// - my_func(arg: Type) -> ReturnType`), and dispatch entry in `func.go` (and implementation in `func_math.go`, `func_str_time.go`, or `func_gen.go`).
2. Add unit tests in `tree_*_test.go`.
3. Regenerate embedded and Markdown docs with `mise run generate-docs` and verify with `mise run test && mise run lint`.
