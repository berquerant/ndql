# pkg/parse

Zero-dependency, hand-written SQL lexer, recursive-descent / Pratt parser, and AST for `ndql`.

## Why a Custom Parser?

`ndql` evaluates a focused, MySQL-flavored `SELECT` subset (optional `FROM` subquery, optional `WHERE`, 13 expression forms, and double-quoted string literals). Implementing the parser directly in `pkg/parse` avoids pulling in monolithic database parser modules, code-generation toolchains (`goyacc`), or CGO bindings, while giving full control over syntax compatibility, error reporting, and future language extensions.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `token.go` | `Span` and internal `token`, `tokenType` (46 types), and case-insensitive `lookupKeyword`. |
| `lexer.go` | Internal `lexer` (`newLexer`, `nextToken`) scanning identifiers, numbers, strings, operators, delimiters, and comments with byte spans. |
| `ast.go`, `ast_pred.go` | `Visitor`, `ASTNode`, `StmtNode`, `ExprNode`, and 17 concrete AST node types with nil-safe `Accept` traversal and readable enum JSON marshaling. |
| `parser.go`, `parser_expr.go` | Internal `parseSQL` implementing recursive-descent statement parsing, Pratt expression parsing, and recursion depth limiting (`maxParseDepth = 256`). |
| `parse.go` | Public `Parser` interface, `Node` (`= StmtNode`), `Result`, `SQLParser` (`NewSQLParser`), and sentinel `ErrParse`. |
| `dump.go` | Public `Dump` and `DumpMode` (`DumpModeText`, `DumpModeVerbose`) backed by internal `treeDumper`, used by `ndql dryrun`. |

## Supported Grammar

```ebnf
program      = { ";" } [ select_stmt { ";" { ";" } select_stmt } { ";" } ] ;
select_stmt  = "SELECT" select_field { "," select_field } [ from_clause ] [ where_clause ] ;
select_field = "*" | expr [ [ "AS" ] ident ] ;
from_clause  = "FROM" "(" select_stmt ")" [ [ "AS" ] ident ] ;
where_clause = "WHERE" expr ;
```

### Supported Expressions (13 AST Forms)

- **Literals** (`ValueExpr`): `NULL`, `TRUE`, `FALSE`, integers (`int64` / `uint64` / `float64` overflow fallback), floats, and strings (`'...'` or `"..."`).
- **Identifiers & Calls**: `column`, `table.column` (`ColumnNameExpr`), `func(arg1, ...)` (`FuncCallExpr`, case-insensitive dispatch via `LowerName()`).
- **Grouping**: `(expr)` (`ParenthesesExpr`).
- **Unary** (`UnaryExpr`): `-`, `NOT`, `~`.
- **Binary** (`BinaryExpr`): `OR`, `XOR`, `AND`, `=`, `<>` / `!=`, `<`, `<=`, `>`, `>=`, `<<`, `>>`, `+`, `-`, `*`, `/`, `%`.
- **Predicates**:
  - `expr IS [NOT] NULL` (`IsNullExpr`)
  - `expr IS [NOT] TRUE | FALSE` (`IsTruthExpr`)
  - `expr [NOT] BETWEEN low AND high` (`BetweenExpr`)
  - `expr [NOT] IN (e1, e2, ...)` (`InExpr`)
  - `expr [NOT] LIKE pattern` (`LikeExpr`)
  - `expr [NOT] REGEXP | RLIKE pattern` (`RegexpExpr`)
- **Conditional**: `CASE [value] WHEN cond THEN result { WHEN cond THEN result } [ELSE expr] END` (`CaseExpr`, `WhenClause`).

## Operator Precedence (Lowest to Highest)

Binary operators are left-associative. `BETWEEN` bounds are parsed at `precComparison` so the `AND` delimiter is never consumed as a logical `AND`.

| Precedence | Operators |
|---|---|
| 10 (`precOr`) | `OR` |
| 20 (`precXor`) | `XOR` |
| 30 (`precAnd`) | `AND` |
| 40 (`precNot`) | `NOT` (prefix) |
| 50 (`precComparison`) | `=`, `<>`, `!=`, `<`, `<=`, `>`, `>=`, `IS [NOT] NULL/TRUE/FALSE`, `[NOT] IN`, `[NOT] BETWEEN`, `[NOT] LIKE`, `[NOT] REGEXP/RLIKE` |
| 60 (`precShift`) | `<<`, `>>` |
| 70 (`precAdd`) | `+`, `-` |
| 80 (`precMul`) | `*`, `/`, `%` |
| 90 (`precUnary`) | `-`, `~` (prefix) |

## Lexical Rules & Dialect Notes

- **Strings**: Both single quotes (`'...'`) and double quotes (`"..."`) denote string literals (MySQL non-ANSI mode). Multiline strings, doubled-quote escapes (`''`, `""`), and backslash escapes (`\\`, `\'`, `\"`, `\n`, `\r`, `\t`, `\b`, `\0`, `\Z`) are supported; `\%` and `\_` are preserved for `LIKE` patterns.
- **Identifiers**: Unquoted ASCII/UTF-8 identifiers (`_`, letters, digits, `$`) and backtick-quoted identifiers (`` `...` `` with `` `` `` escape; empty `` `` `` is rejected).
- **Keywords**: Case-insensitive (`SELECT`, `FROM`, `WHERE`, `AS`, `AND`, `OR`, `XOR`, `NOT`, `IS`, `IN`, `BETWEEN`, `LIKE`, `REGEXP`/`RLIKE`, `CASE`, `WHEN`, `THEN`, `ELSE`, `END`, `NULL`, `TRUE`, `FALSE`). Built-in function names such as `if`, `replace`, `trim`, and `format` remain ordinary identifiers.
- **Comments**: `-- ` (MySQL-style; requires whitespace or EOF after `--` so `--1` lexes as two unary minus tokens), `#` to end of line, and `/* ... */` block comments.
- **Safety**: All lexical and syntax errors wrap `ErrParse` with byte offsets. Nesting across statements and expressions is bounded by `maxParseDepth = 256`.

## Usage

```go
p := parse.NewSQLParser()
res, err := p.Parse(`select path, size where path regexp "\\.go$"`)
if err != nil {
	// errors.Is(err, parse.ErrParse) is true
	return err
}
for _, stmt := range res.Nodes {
	parse.Dump(os.Stdout, stmt, "|", parse.DumpModeText)
}
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/parse/...
```

## Extending the Parser

1. Add any new `tokenType` and keyword mapping in `token.go` (verify no conflict with built-in function names in `pkg/tree/func.go`).
2. Add the AST struct, `NodeSpan()`, and nil-safe `Accept(v Visitor)` in `ast.go` (or `ast_pred.go` for predicate nodes).
3. Update `lexer.go` and `parser.go` / `parser_expr.go` (register infix precedence in `infixPrecedence()` in `parser_expr.go` if adding an operator).
4. Add unit tests in `*_test.go` and wire the new AST node into `pkg/tree/`.
