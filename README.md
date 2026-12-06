# ndql

Select metadata from files by SQL.

## Usage

```
❯ ndql help query
Run query.

## QUERY, PATH
- @stdin or @-: from stdin
- @FILENAME: from file
- otherwise: as it is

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
  -i, --index string               index source; exclusive with paths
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

## Safe Mode (Default)

By default, `ndql` runs in **safe mode** (centralized in `pkg/capabilities`) to prevent side effects and unintended information access:

- Disabled functions: `sh`, `lua`, `env`, `envor`, `abspath`, `sleep`.
- Disabled query `@file` loading in generators (`tmpl`, `expr`, `sh`, `lua`).
- `tmpl` omits `env`/`envor` and `expr` receives an empty environment map `e`.
- Filesystem walking and `grep` are confined to the target `PATH` root (or `--root DIR`) via `os.Root`, blocking `..` traversal, forged `path` values, and symlinks (both escaping and in-root symlinks are skipped by default). Without `--root`, `grep` is disabled for rootless sources (`--index`, `@stdin`, `@FILE`), and `@stdin`/`@FILE` path lists skip host `os.Stat`.
- Dot-prefixed hidden files and directories (e.g., `.git`, `.env`, `.ssh`), nested `.gitignore` rules within the root, and the minimal built-in sensitive-file denylist (`pkg/capabilities/sensitive_patterns.json`, e.g., `*.pem`, `*.key`, `id_rsa`, `credentials.json`) are excluded by default in **both** filesystem walkers and `grep` content reads.
- `grep` reads regular files only and enforces a 10 MiB per-file limit in safe mode (configurable via `--max-file-size`).

Use `--root DIR` to safely enable confined `stat` and `grep` for `@stdin`/`@FILE` path lists (and confined `grep` for `--index` pipelines) without lifting safe mode.
Use `--path-include <regex>` and `--path-exclude <regex>` (evaluated against canonical root-relative POSIX paths, with exclude taking precedence) to explicitly constrain search targets, and `--max-depth`, `--max-file-size`, `--max-rows`, and `--timeout` to bound resource usage.

To selectively permit restricted operations, pass `--allow` (comma-separated or repeatable) with coarse-grained capabilities or per-function overrides:

- `fs`: unrestricted filesystem walking, host `os.Stat`, rootless `grep`, query `@file` loading, and `abspath` (explicit `--root DIR` still confines walking/`grep` to `DIR`).
- `env`: `env`, `envor`, `tmpl` `env`/`envor`, and `expr` environment map `e`.
- `exec`: `sh` and `lua` (note: executing shell/Lua grants arbitrary host access and side effects).
- `delay`: `sleep`.
- `hidden`: include dot-prefixed hidden files and directories (sensitive-file denylist still applies unless `sensitive` is also allowed).
- `symlinks`: follow in-root symlinks (resolved targets are still validated against root confinement and path policies).
- `sensitive`: lift the minimal built-in JSON sensitive-file denylist (`pkg/capabilities/sensitive_patterns.json`).
- `ignored`: include files and directories excluded by nested `.gitignore` files inside the root.
- `func:<name>`: lift only the function-level block for a specific SQL function (e.g., `--allow func:sleep`, `--allow func:abspath`, `--allow func:env`) without bypassing `os.Root` confinement, `@file` restrictions, or `tmpl`/`expr` environment injection.
- `all` (or `--unsafe`): lift all safe mode restrictions.

## MCP Server

`ndql mcp` runs a least-privilege Model Context Protocol (MCP) server over stdio. Startup flags establish an immutable maximum permission ceiling (`pkg/capabilities.Policy`) that no MCP tool call can exceed:

- `--root DIR` is required and confines all traversal and reads via `os.Root`.
- Default profile is `--profile metadata` (metadata-only; `grep` disabled). Pass `--profile search` to enable confined `grep` (2 MiB per-file default, binary skipping enabled).
- `--unsafe`, `--index`, and dangerous capabilities (`fs`, `env`, `exec`, `delay`) are permanently unavailable in MCP mode. Only safe opt-ins (`--allow hidden,symlinks,sensitive,ignored`), path filters (`--path-include`, `--path-exclude`), and resource ceilings (`--max-depth`, `--max-walk-entries`, `--max-rows`, `--max-output-bytes`, `--max-file-size`, `--max-fanout`, `--timeout`, `--max-concurrency`) can be configured at startup.
- Use `--tools` to expose only the minimal subset of tools needed (`ndql_query`, `ndql_list`, `ndql_dryrun`, `ndql_explain`, `ndql_policy`).
- `@file` and `@stdin`/`@-` source expansion are disabled, output paths are always root-relative, and error messages redact host `--root` paths.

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

See [docs](./docs/README.md)

## Install

``` shell
mise run build
bin/ndql help
```
