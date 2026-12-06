# pkg/iox

Filesystem walkers, input `Source` abstractions (stdin, file, string, `io.Reader`), and an LRU file-content cache for `ndql`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `root.go` | `ErrInvalidRoot`, `OpenRootDir`, shared `resolveRootRel` root-relative path confinement helper, and root-scoped `.gitignore` loading/matcher attachment (1 MiB regular-file cap). |
| `walk.go` | `Walker`, `WalkerEntry`, `WalkOption`, `WithPolicy`, `PathWalker` (`filepath.WalkDir`), and `ReaderWalker` (`NewReaderWalker` / `NewSafeReaderWalker`). |
| `walk_root.go` | `RootPathWalker` (`NewRootPathWalker` / `NewRootPathWalkerWithRoot`) and `RootReaderWalker` (`NewRootReaderWalker`) enforcing `os.Root` confinement and `capabilities.Policy`. |
| `read.go` | `Source` interface and implementations: `ReaderSource`, `StdinSource`, `FileSource`, `StringSource`, and `NewFileOrStringSource`. |
| `cache.go` | `ContentCache` interface, `FileContentCache` (host-path LRU cache enforcing `capabilities.Policy`), `RootFileContentCache` (`os.Root`-confined LRU cache enforcing `capabilities.Policy` path and content guards), and `DenyContentCache`. |

## Key Concepts

- **`Walker` & `WalkerEntry`**: Streams filesystem entries as `iter.Seq[*WalkerEntry]` containing `Path`, `Size`, `Mode`, `ModTime`, and `IsDir`, accepting `...WalkOption` (`WithPolicy`).
  - `NewRootPathWalker(base, opts...)` / `NewRootPathWalkerWithRoot(root, baseDir, target, opts...)` confine directory/file walking within an `os.Root`, enforcing hidden-file exclusion (`fs.SkipDir` pruning), nested `.gitignore` exclusion (unless `CapIgnored` is enabled), sensitive-file denylist, include/exclude regexes, symlink policy (with target re-validation), `MaxDepth`, `MaxWalkEntries`, and `EmitRelativePaths`, and expose `ContentCache()` and `Close()`.
  - `NewRootReaderWalker(r, root, baseDir, opts...)` reads one path per line from `r`, resolves and stats only entries permitted by `root` and `capabilities.Policy`.
  - `NewPathWalker(root, opts...)` walks a directory tree via `filepath.WalkDir` while honoring `capabilities.Policy` (`PathMatcher`, `MaxDepth`, `MaxWalkEntries`, `FollowSymlinks`, and `EmitRelativePaths`; used under `--allow fs` / `--unsafe`).
  - `NewSafeReaderWalker(r, opts...)` reads one path per line from `r` without calling `os.Stat`, enforcing `PathMatcher` and `MaxWalkEntries`; `NewReaderWalker(r, opts...)` also populates metadata via `os.Stat` (used under `--allow fs` / `--unsafe`).
- **`Source`**: Unified readable input (`ReadAll() ([]byte, error)` and `AsReadCloser() io.ReadCloser`) supporting stdin (`NewStdinSource`), files (`NewFileSource`), literal strings (`NewStringSource`), and `@FILENAME` dispatch (`NewFileOrStringSource`).
- **`ContentCache`**: `RootFileContentCache` confines reads to an `os.Root` and enforces `capabilities.Policy` (`DenyRead`, component-level symlink/path and nested `.gitignore` validation via `PathMatcher` unless `CapIgnored` is enabled, regular-file-only pre-open and post-open guards, `MaxFileSize` via `io.LimitReader`, and `SkipBinary`); `DenyContentCache` rejects all reads; `FileContentCache` provides LRU-cached host reads that still enforce `capabilities.Policy` (rootless `PathWalker`/`ReaderWalker`/`FileContentCache` do not load `.gitignore` files).

## Usage

```go
walker := iox.NewPathWalker(".")
for entry := range walker.Walk() {
	fmt.Println(entry.Path, entry.Size)
}
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/iox/...
```
