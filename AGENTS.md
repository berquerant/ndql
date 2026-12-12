# AGENTS.md — ndql

## Overview

**ndql** (`github.com/berquerant/ndql`) is a Go CLI tool that queries filesystem metadata (or pre-serialized node streams) with SQL `SELECT` / `WHERE` syntax and emits JSON or raw output. For Go and tool versions, see [go.mod](go.mod) and [mise.toml](mise.toml).

---

## Architecture

To keep diagrams focused and readable, the architecture is split into three views: **package layers**, **query execution pipeline**, and **documentation generation**.

### 1. Package Layers & Dependencies

`cmd/ndql` delegates `query`, `dryrun`, `list`, and `version` to `pkg/run`, delegates `mcp` to `pkg/mcp`, and reads embedded `docs.json` directly via `pkg/gopkg` for `explain` (and passes it to `pkg/mcp`).

```mermaid
flowchart TB
    subgraph Entrypoints
        CLI["cmd/ndql"]
        GENDOC["cmd/gendoc"]
    end

    subgraph Orchestration
        MCP["pkg/mcp"]
        RUN["pkg/run"]
        CONFIG["pkg/config"]
    end

    subgraph QueryEngine["Query Engine"]
        PARSE["pkg/parse"]
        TREE["pkg/tree"]
        ITERX["pkg/iterx"]
    end

    subgraph DataAndIO["Data & I/O"]
        NODE["pkg/node"]
        IOX["pkg/iox"]
    end

    CAP["pkg/capabilities"]
    GOPKG["pkg/gopkg"]
    UTILS["Shared Utilities (cachex, errorx, jsonmap, logx, mapx, regexpx, util)"]

    CLI -->|"mcp (stdio)"| MCP
    CLI -->|"query / dryrun / list / version"| RUN
    CLI --> CONFIG
    CLI --> CAP
    CLI -->|"explain (embedded docs.json)"| GOPKG
    GENDOC --> GOPKG

    MCP --> RUN
    MCP --> CONFIG
    MCP --> PARSE
    MCP --> TREE
    MCP --> IOX
    MCP --> CAP
    MCP --> GOPKG

    RUN --> CONFIG
    RUN --> PARSE
    RUN --> TREE
    RUN --> ITERX
    RUN --> NODE
    RUN --> CAP

    CONFIG --> IOX
    CONFIG --> NODE
    CONFIG --> TREE
    CONFIG --> CAP

    TREE --> PARSE
    TREE --> ITERX
    TREE --> NODE
    TREE --> IOX
    TREE --> CAP

    IOX --> CAP
    NODE --> IOX

    Entrypoints -.-> UTILS
    Orchestration -.-> UTILS
    QueryEngine -.-> UTILS
    DataAndIO -.-> UTILS
    CAP -.-> UTILS
    GOPKG -.-> UTILS
```

### 2. Query Execution Pipeline (`ndql query`)

Input rows and SQL statements are compiled independently and joined inside `pkg/tree`:

```mermaid
flowchart LR
    INPUT["PATH / @stdin / --index"] --> SRC["pkg/config + pkg/iox (Sources & Walkers)"]
    SRC -->|"iter.Seq[*node.Node]"| CLONE["pkg/iterx.ClonableIter (shared across statements)"]

    SQL["SQL Query"] --> PARSER["pkg/parse (Lexer, Pratt Parser, AST)"]
    PARSER -->|"[]parse.Node"| VISITOR["pkg/tree.TreeVisitor (FROM -> WHERE -> SELECT / GenTemplate fanout)"]

    CLONE --> EXEC["pkg/tree.AsChan (worker pool: --concurrency)"]
    VISITOR -->|"iterx.Function[*node.Node]"| EXEC
    EXEC --> OUT["Config.MarshalNode / WriteBytes (outputBudget, JSON / --raw)"]
```

- `dryrun` stops after `pkg/parse` and dumps the AST (`parse.Dump`).
- `list` streams `Sources.ReadInput()` directly through `outputBudget` (`Config.MarshalNode` / `WriteBytes`) without `pkg/parse` or `pkg/tree`.

### 3. Documentation Generation & `explain` Pipeline

Reference docs live in Go doc comments (`@title`, `@path`, `@document`) and are extracted into both embedded CLI help and Markdown files:

```mermaid
flowchart LR
    COMMENTS["Go comments (@title, @path, @document)"] --> GOPKG["pkg/gopkg (Loader & DocumentSet)"]
    GOPKG --> GENDOC["cmd/gendoc"]
    GENDOC -->|"gen json"| DOCSJSON["cmd/ndql/docs.json"]
    GENDOC -->|"gen files"| DOCSMD["docs/ (Markdown)"]
    DOCSJSON -->|"go:embed"| EXPLAIN["ndql explain"]
```

`mise run docs-files` deletes and recreates `docs/`, and `mise run check-docs` diffs both outputs against a fresh generation. **Do not place hand-written files under `docs/` or hand-edit generated docs.**

---

## Where to Look (Single Source of Truth)

Avoid duplicating details documented elsewhere; consult the canonical file directly:

| Topic | Canonical Source |
|---|---|
| CLI usage, examples, flags, install | [README.md](README.md), `cmd/ndql/*.go`, `ndql help` |
| Execution modes, source notation (`@stdin`, `@-`, `@FILE`), Node I/O | [pkg/config/README.md](pkg/config/README.md) |
| Mode dispatch & `query`/`dryrun`/`list`/`version` pipelines | [pkg/run/README.md](pkg/run/README.md) |
| Least-privilege MCP server, startup ceiling, tool narrowing | [pkg/mcp/README.md](pkg/mcp/README.md) |
| SQL grammar, operator precedence, AST, parser extension | [pkg/parse/README.md](pkg/parse/README.md) |
| Query engine, generator backends (`grep`/`tmpl`/`sh`/`lua`/`expr`), adding SQL functions | [pkg/tree/README.md](pkg/tree/README.md) |
| `Node`, built-in columns, `Data`/`Op` value model, adding operations | [pkg/node/README.md](pkg/node/README.md) |
| `iter.Seq` combinators, `ClonableIter`, function arity matrix | [pkg/iterx/README.md](pkg/iterx/README.md) |
| Security policies, capability bitmasks, `.gitignore` matcher, JSON sensitive denylist, MCP profiles | [pkg/capabilities/README.md](pkg/capabilities/README.md) |
| Filesystem walkers, `Source`, file-content LRU cache | [pkg/iox/README.md](pkg/iox/README.md) |
| Comment annotation format (`@title`/`@path`/`@document`) | [pkg/gopkg/README.md](pkg/gopkg/README.md) |
| Shared utility packages | [cachex](pkg/cachex/README.md), [errorx](pkg/errorx/README.md), [jsonmap](pkg/jsonmap/README.md), [logx](pkg/logx/README.md), [mapx](pkg/mapx/README.md), [regexpx](pkg/regexpx/README.md), [util](pkg/util/README.md) |
| Build, test, lint, codegen, and license tasks | [mise.toml](mise.toml) (`mise tasks`) |
| Linter rules | [.golangci.yml](.golangci.yml) |
| CI & release workflows | [.github/workflows/test.yml](.github/workflows/test.yml), [.github/workflows/release.yml](.github/workflows/release.yml), [.goreleaser.yaml](.goreleaser.yaml) |
| Generated user reference (columns, syntax, functions) | [docs/README.md](docs/README.md) |

---

## Development Rules & Invariants

### Generated Files (Do Not Edit by Hand)

- `cmd/ndql/docs.json` and `docs/` — regenerate with `mise run generate-docs`.
- `*_generated.go` — regenerate with `mise run generate`.
- `NOTICE` — regenerate with `mise run NOTICE` after dependency changes.

### Quality Gates

Run before finishing any change:

```sh
mise run test && mise run lint
```

Key constraints enforced by `mise run lint` (see [mise.toml](mise.toml) for exact flags):
- License headers and `NOTICE` sync (`check-licenses`)
- `go vet` and `golangci-lint` (note: `.golangci.yml` excludes `*_test.go`)
- Cyclomatic complexity (`lizard`) and **400-line max per non-generated Go file** (`check-max-lines`)
- Generated docs up to date (`check-docs`)

### Documentation Guidelines

- **Package `doc.go` & `README.md`**: Every package under `pkg/` must have a dedicated `doc.go` containing **only** the Go package comment (`// Package <name> ...` and `package <name>` — no implementation code) and a `README.md` documenting its file layout, key types/APIs, usage examples, and test commands (following [pkg/parse/README.md](pkg/parse/README.md)).
- **Update docs alongside code changes**: Whenever CLI flags/help, subcommands, SQL functions/operators, casts, capabilities, or package layouts/imports change, update the matching documentation (`README.md`, `cmd/ndql/*.go` / `pkg/config/config.go` usage tags, `@document` Go comments, `pkg/*/README.md`, and `AGENTS.md`) and run `mise run generate-docs`.
- **Verify against implementation**: Cross-check embedded CLI help blocks (e.g., `ndql help query`), flag defaults, function signatures/return types, and capability requirements directly against the code.
- **Structure for readability without dropping detail**: Use focused subsections and Markdown tables for multi-attribute matrices (subcommands, input sources, `--allow` capabilities, MCP profile ceilings), keep short bullet lists for flat invariants, and explicitly distinguish easily confused behaviors (such as CLI `@FILE`/`@stdin` arguments vs. generator-internal `@file` vs. MCP restrictions).

### Security & Capabilities Centralization

All security restrictions, access controls, path filters, content-reading guards, and execution resource budgets **must be centralized in `pkg/capabilities`** as the single source of truth:

- **Fail-Closed Zero Value**: The zero value of `capabilities.Policy` must enforce the strictest safe mode (deny-by-default).
- **No Ad-Hoc Bypasses**: Do not scatter standalone security booleans or filter logic across `pkg/iox`, `pkg/tree`, `pkg/config`, `pkg/run`, or `pkg/mcp`; every layer must consume `capabilities.Policy`.
- **Dual-Layer Path Enforcement**: Path access policies (hidden-file exclusion, nested `.gitignore` exclusion, include/exclude regexes, symlink rules, sensitive-file denylist) must be enforced in **both** filesystem walkers (`pkg/iox`) and file-content readers (`ContentCache` / `grep`) so forged `path` columns in subqueries cannot bypass restrictions.
- **Editable JSON Sensitive Denylist**: The minimal built-in sensitive-file denylist must live in a human-readable JSON file inside `pkg/capabilities` (embedded via `//go:embed`) so it can be audited and updated cleanly.
- **Monotonic Narrowing for Untrusted Callers (MCP)**: Untrusted request parameters (such as MCP tool arguments in `pkg/mcp`) may only narrow an operator-configured server policy via `Policy.Narrow(...)`; they must never widen capabilities, lift exclusions, enable `@file`/`@stdin` source expansion, or exceed configured resource budgets.

### Testing Guidelines

- Keep tests alongside their packages (`*_test.go`) and use `github.com/stretchr/testify`.
- Always run tests with `-race` (`mise run test` or `mise run test-tree`).

---

## Cross-Package Extension Checklists

For single-package extensions (SQL functions, `Op` methods, SQL syntax), follow the **Extending** section in the respective package README listed above.

### Adding a New CLI Subcommand

1. Add `cmd/ndql/<subcommand>.go` with a `cobra.Command` registered on `rootCmd` in `init()`.
2. Choose the wiring pattern:
   - **Standard `pkg/run` subcommand** (`query`, `ls`, `dry`, `version`): register shared flags with `initFlags(cmd)`, invoke `runMain(cmd, args, config.Mode...)`, add the `Mode` constant and source validation in `pkg/config/mode.go`, and wire execution under `pkg/run/`.
   - **Self-contained or dedicated-service subcommand** (`explain`, `mcp`): define command-specific flags (if any, via `structconfig`) and invoke the target package directly without adding a `config.Mode`.
3. Update [README.md](README.md) / package READMEs if user-facing behavior changes, and run `mise run generate-docs` if doc comments were added.
4. Verify with `mise run test && mise run lint`.
