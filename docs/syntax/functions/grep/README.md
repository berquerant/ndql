# grep(pattern: String, template: String) -> []Node

This is one of the available generators.
It greps the file pointed to by the path attribute using a specified pattern, then applies the captured strings to a template.
In safe mode (default), file reads are confined to the target `PATH` root or `--root DIR` via `os.Root`, and `grep` is disabled when no root is present (e.g., `--index` or `@stdin` without `--root`; use `--root DIR`, `--allow fs`, or `--unsafe`).
Safe mode also enforces `pkg/capabilities` path and content guards on every read: dot-prefixed hidden files (`--allow hidden`), nested `.gitignore` rules (`--allow ignored`), embedded sensitive-file patterns (`--allow sensitive`), `--path-include`/`--path-exclude` regexes, symlinks (`--allow symlinks`), non-regular files (e.g., FIFOs), and a 10 MiB per-file limit (`--max-file-size`) are rejected even if the `path` column is forged in a subquery.

For example, the following expression roughly extracts Go function definitions and stores the function names in the func attribute:

```
grep("func (?P<name>[^(]+)", "func=$name")
```
