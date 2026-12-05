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
      --allow stringArray   allow capabilities in safe mode (fs, env, exec, delay, all, or func:<name>)
  -c, --concurrency uint    maximum number of goroutines to process query, 0 means 1
      --debug               enable debug logs
  -h, --help                help for query
  -i, --index string        index source; exclusive with paths
  -q, --quiet               quiet logs except errors
      --raw                 enable raw output
      --root string         confine filesystem walking, stat, and grep to the specified directory
      --trace               enable trace logs
      --unsafe              disable safe mode restrictions (equivalent to --allow all)
  -v, --verbose             enable verbose output
```

## Safe Mode (Default)

By default, `ndql` runs in **safe mode** to prevent side effects and unintended information access:

- Disabled functions: `sh`, `lua`, `env`, `envor`, `abspath`, `sleep`.
- Disabled query `@file` loading in generators (`tmpl`, `expr`, `sh`, `lua`).
- `tmpl` omits `env`/`envor` and `expr` receives an empty environment map `e`.
- Filesystem walking and `grep` are confined to the target `PATH` root (or `--root DIR`) via `os.Root`, blocking `..` traversal, forged `path` values, and symlinks escaping the root. Without `--root`, `grep` is disabled for rootless sources (`--index`, `@stdin`, `@FILE`), and `@stdin`/`@FILE` path lists skip host `os.Stat`.

Use `--root DIR` to safely enable confined `stat` and `grep` for `@stdin`/`@FILE` path lists (and confined `grep` for `--index` pipelines) without lifting safe mode.

To selectively permit restricted operations, pass `--allow` (comma-separated or repeatable) with coarse-grained capabilities or per-function overrides:

- `fs`: unrestricted filesystem walking, host `os.Stat`, rootless `grep`, query `@file` loading, and `abspath` (explicit `--root DIR` still confines walking/`grep` to `DIR`).
- `env`: `env`, `envor`, `tmpl` `env`/`envor`, and `expr` environment map `e`.
- `exec`: `sh` and `lua` (note: executing shell/Lua grants arbitrary host access and side effects).
- `delay`: `sleep`.
- `func:<name>`: lift only the function-level block for a specific SQL function (e.g., `--allow func:sleep`, `--allow func:abspath`, `--allow func:env`) without bypassing `os.Root` confinement, `@file` restrictions, or `tmpl`/`expr` environment injection.
- `all` (or `--unsafe`): lift all safe mode restrictions.

## Documents

See [docs](./docs/README.md)

## Install

``` shell
mise run build
bin/ndql help
```
