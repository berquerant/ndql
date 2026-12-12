# ndql

Select metadata from files by SQL.

## Quick Start

```sh
# List all files and directories under dir
ndql query 'select *' dir

# List file paths (excluding directories)
ndql query 'select path where not is_dir' dir

# Search Go function definitions (excluding tests)
ndql query 'select path, func from (select grep("func (?P<name>[^(]+)", "func=$name") where not is_dir and path not like "%_test.go")' dir

# Search only git-tracked files (confined to "." via --root)
git ls-files | ndql query --root . 'select grep("export (?P<name>[^=]+)=(?P<value>.+)", "name=$name,value=$value") where not is_dir' @-

# Browse built-in reference docs offline
ndql explain
ndql explain syntax.functions
```

## Subcommands

| Command | Usage | Description |
|---|---|---|
| `query` | `ndql query QUERY [PATH]` | Run SQL query against `PATH` or `--index` stream |
| `ls` | `ndql ls PATH` | List paths as NDJSON (equivalent to `ndql query 'select *' PATH`) |
| `dry` | `ndql dry QUERY` | Parse SQL query and dump its AST (`-v` for JSON) |
| `explain` | `ndql explain [KEY]` | Show built-in reference docs (omit `KEY` to list all keys) |
| `mcp` | `ndql mcp --root DIR` | Run a least-privilege MCP server over stdio |
| `version` | `ndql version` | Show version and exit |

<details>
<summary>Full <code>ndql help query</code> output (examples &amp; flags)</summary>

```
❯ ndql help query
Run query.

## QUERY, PATH, --index
- @stdin or @-: from stdin
- @FILENAME: from file
- otherwise: as it is
(--index requires @stdin, @-, or @FILENAME; literal paths are not accepted)

## Examples

List all files and directories under the dir:

    ndql query 'select *' dir

List all file paths under the dir:

    ndql query 'select path where not is_dir' dir

Add a "count" column for the number of times 'keyword' appears in the file (requires --allow exec or --unsafe):

    ndql query --unsafe 'select sh("echo count=$(grep -c keyword $(get path))") where not is_dir' dir

Roughly list the Go func in the file except tests:

    ndql query 'select path, func from (select grep("func (?P<name>[^(]+)", "func=$name") where not is_dir and path not like "%_test.go")' dir

Add the line number where each func is defined as 'line' (requires --allow exec or --unsafe):

    ndql query 'select path, func from (select grep("func (?P<name>[^(]+)", "func=$name") where not is_dir and path not like "%_test.go")' dir | ndql query --unsafe 'select sh("echo line=$(grep -n \"func $(get func)\" $(get path) | cut -d: -f1)")' -i@-

Roughly lists the names and values of variables exported in bash format. The search is restricted only to files tracked by git (confined to "." via --root):

    git ls-files | ndql query --root . 'select grep("export (?P<name>[^=]+)=(?P<value>.+)", "name=$name,value=$value") where not is_dir' @-

Extracts metadata from mp3 and m4a files using ffprobe (requires --allow exec or --unsafe):

    ndql query --unsafe 'select sh("ffprobe -v error -hide_banner -show_entries format -of json=c=1 \"$(get path)\" | jq .format.tags -c") where not is_dir and extension(path) in (".mp3", ".m4a")' dir

Usage:
  ndql query QUERY [PATH] [flags]

Flags:
      --allow stringArray          allow capabilities in safe mode (fs, env, exec, delay, hidden, symlinks, sensitive, ignored, all, or func:<name>)
  -c, --concurrency uint           maximum number of goroutines to process query, 0 means 1
      --debug                      enable debug logs
  -h, --help                       help for query
  -i, --index string               NDJSON index source (@stdin, @-, or @FILENAME); exclusive with PATH
      --max-depth int              maximum directory traversal depth (0 means unlimited)
      --max-file-size int          maximum readable file size in bytes for grep (0 means safe-mode default, <0 means unlimited)
      --max-rows int               maximum number of output rows (0 means unlimited)
      --path-exclude stringArray   denylist regex for root-relative paths; overrides path-include (repeatable)
      --path-include stringArray   allowlist regex for root-relative paths (repeatable)
  -q, --quiet                      quiet logs except errors
      --raw                        enable raw output
      --root string                confine filesystem walking, stat, and grep to the specified directory
      --timeout duration           maximum execution duration (0 means unlimited)
      --trace                      enable trace logs
      --unsafe                     disable safe mode restrictions (equivalent to --allow all)
  -v, --verbose                    enable verbose output
```

</details>

## Input Sources

CLI arguments support `@stdin` / `@-` (read from stdin), `@FILENAME` (read from file), or a literal value. Availability differs between CLI arguments, SQL generator arguments, and MCP mode:

| Source | Accepted Forms | CLI Safe Mode (Default) | MCP Mode (`ndql mcp`) |
|---|---|---|---|
| `QUERY` argument | Literal SQL, `@FILENAME`, `@stdin`/`@-` | Allowed | Literal SQL only (`@FILE`/`@stdin` blocked) |
| `PATH` argument | Literal path, `@FILENAME` / `@stdin`/`@-` (path list) | Allowed (`@FILE`/`@stdin` path lists skip `os.Stat` and disable `grep` unless `--root` is set) | Literal path under `--root` only (`@FILE`/`@stdin` blocked) |
| `-i` / `--index` flag | `@FILENAME`, `@stdin`/`@-` (NDJSON stream; literal paths rejected) | Allowed (`grep` disabled unless `--root` is set) | Disabled |
| Generator `@file` (`tmpl`, `expr`, `sh`, `lua`) | `@FILENAME` inside SQL expression | Blocked (requires `--allow fs` or `--unsafe`) | Disabled |

## Safe Mode (Default)

By default, `ndql` runs in **safe mode** (centralized in `pkg/capabilities`) to prevent side effects and unintended information access.

### Blocked by Default

- Restricted SQL functions: `sh`, `lua`, `env`, `envor`, `abspath`, `sleep`.
- Generator-internal `@file` loading in `tmpl`, `expr`, `sh`, and `lua`.
- Environment access inside generators: `tmpl` omits `env`/`envor`, and `expr` receives an empty environment map `e`.

### Filesystem Confinement & Exclusions

- **`os.Root` confinement**: Filesystem walking and `grep` are confined to the target `PATH` root (or `--root DIR`), blocking `..` traversal, forged `path` values, and symlinks (both escaping and in-root symlinks are skipped by default).
- **Rootless sources**: Without `--root`, `grep` is disabled for rootless sources (`--index`, `@stdin`, `@FILENAME` path lists), and `@stdin`/`@FILENAME` path lists skip host `os.Stat`. Pass `--root DIR` to safely enable confined `stat` and `grep` without lifting safe mode.
- **Dual-layer path exclusions**: Dot-prefixed hidden files/directories (e.g., `.git`, `.env`, `.ssh`), nested `.gitignore` rules within the root, and the minimal built-in sensitive-file denylist (`pkg/capabilities/sensitive_patterns.json`, e.g., `*.pem`, `*.key`, `id_rsa`, `credentials.json`) are excluded in **both** filesystem walkers and `grep` content reads.
- **Content read guards**: `grep` reads regular files only and enforces a 10 MiB per-file limit (configurable via `--max-file-size`).

### Scoping & Resource Limits

- `--root DIR`: Confine walking, `stat`, and `grep` to `DIR` (also enables confined `stat`/`grep` for `@stdin`/`@FILENAME` path lists and confined `grep` for `--index` pipelines).
- `--path-include <regex>` / `--path-exclude <regex>`: Filter canonical root-relative POSIX paths (repeatable; exclude overrides include).
- `--max-depth`, `--max-file-size`, `--max-rows`, `--timeout`: Bound traversal depth, per-file read size, output rows, and execution duration.

### Opting In with `--allow`

Pass `--allow` (comma-separated or repeatable) to selectively permit restricted capabilities or path filters:

| Token | Category | Effect / Notes |
|---|---|---|
| `fs` | Execution / FS | Lift `os.Root` confinement (and root-scoped `.gitignore`), enabling host `os.Stat`, rootless `grep`, generator `@file` loading, and `abspath`. Explicit `--root DIR` still confines walking/`grep`; `hidden`/`symlinks`/`sensitive`/regex filters and `max-file-size` still apply. |
| `env` | Execution / Env | Enable `env`, `envor`, `tmpl` `env`/`envor`, and `expr` environment map `e`. |
| `exec` | Execution / Code | Enable `sh` and `lua` (grants arbitrary host access and side effects). |
| `delay` | Execution / Timing | Enable `sleep`. |
| `hidden` | Path opt-in | Include dot-prefixed hidden files and directories (sensitive-file denylist still applies unless `sensitive` is also allowed). |
| `symlinks` | Path opt-in | Follow in-root symlinks (resolved targets are still validated against root confinement and path policies). |
| `sensitive` | Path opt-in | Lift the built-in JSON sensitive-file denylist (`pkg/capabilities/sensitive_patterns.json`). |
| `ignored` | Path opt-in | Include files and directories excluded by nested `.gitignore` files inside the root. |
| `func:<name>` | Per-function | Lift only the function-level block for a specific SQL function (e.g., `func:sleep`, `func:abspath`, `func:env`) without lifting `os.Root` confinement, generator `@file` restrictions, or `tmpl`/`expr` environment restrictions. |
| `all` (or `--unsafe`) | Full bypass | Lift all safe mode restrictions. |

## MCP Server

`ndql mcp` runs a least-privilege Model Context Protocol (MCP) server over stdio. Startup flags establish an immutable maximum permission ceiling (`pkg/capabilities.Policy`) that no MCP tool call can exceed.

### Security Model

- `--root DIR` is required and confines all traversal and reads via `os.Root`.
- `--unsafe`, `--index`, and dangerous capabilities (`fs`, `env`, `exec`, `delay`, and restricted `func:<name>`) are permanently unavailable.
- Only safe path opt-ins (`--allow hidden,symlinks,sensitive,ignored`), path filters (`--path-include`, `--path-exclude`), and resource ceiling flags can be configured at startup.
- `@FILENAME` and `@stdin`/`@-` source expansion are disabled, output paths are always root-relative, and error messages redact host `--root` paths.
- Use `--tools` to expose only the minimal subset of tools needed (`ndql_query`, `ndql_list`, `ndql_dryrun`, `ndql_explain`, `ndql_policy`).

### Profiles & Default Ceilings

| Setting / Flag | `metadata` (default) | `search` |
|---|---|---|
| `grep` content search | Disabled | Enabled (confined, binary files skipped) |
| `--max-file-size` | N/A | 2 MiB |
| `--max-depth` | 32 | 32 |
| `--max-walk-entries` | 10,000 | 10,000 |
| `--max-rows` | 1,000 | 1,000 |
| `--max-output-bytes` | 4 MiB | 4 MiB |
| `--max-fanout` | 100 | 100 |
| `--timeout` | 30s | 30s |
| `--max-concurrency` | 4 | 4 |

### Examples

```sh
# Metadata-only MCP server (default)
ndql mcp --root /path/to/repo

# Confined content search with custom ceilings
ndql mcp --root /path/to/repo --profile search --max-rows 500 --timeout 15s

# Expose only list and explain tools
ndql mcp --root /path/to/repo --tools ndql_list,ndql_explain
```

Example MCP client configuration:

```json
{
  "mcpServers": {
    "ndql": {
      "command": "ndql",
      "args": ["mcp", "--root", "/path/to/repo", "--profile", "search"]
    }
  }
}
```

## Documents

See [docs](./docs/README.md) (or run `ndql explain`).

## Install

```sh
mise run build
bin/ndql help
```
