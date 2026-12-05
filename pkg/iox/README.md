# pkg/iox

Filesystem walkers, input `Source` abstractions (stdin, file, string, `io.Reader`), and an LRU file-content cache for `ndql`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `root.go` | `ErrInvalidRoot`, `OpenRootDir`, and shared `resolveRootRel` root-relative path confinement helper. |
| `walk.go` | `Walker`, `WalkerEntry`, `WalkOption`, `WithPolicy`, `PathWalker` (`filepath.Walk`), and `ReaderWalker` (`NewReaderWalker` / `NewSafeReaderWalker`). |
| `walk_root.go` | `RootPathWalker` (`NewRootPathWalker` / `NewRootPathWalkerWithRoot`) and `RootReaderWalker` (`NewRootReaderWalker`) enforcing `os.Root` confinement and `capabilities.Policy`. |
| `read.go` | `Source` interface and implementations: `ReaderSource`, `StdinSource`, `FileSource`, `StringSource`, and `NewFileOrStringSource`. |
| `cache.go` | `ContentCache` interface, `FileContentCache` (unrestricted LRU cache), `RootFileContentCache` (`os.Root`-confined LRU cache enforcing `capabilities.Policy` path and content guards), and `DenyContentCache`. |

## Key Concepts

- **`Walker` & `WalkerEntry`**: Streams filesystem entries as `iter.Seq[*WalkerEntry]` containing `Path`, `Size`, `Mode`, `ModTime`, and `IsDir`, accepting `...WalkOption` (`WithPolicy`).
  - `NewRootPathWalker(base, opts...)` / `NewRootPathWalkerWithRoot(root, baseDir, target, opts...)` confine directory/file walking within an `os.Root`, enforcing hidden-file exclusion (`fs.SkipDir` pruning), sensitive-file denylist, include/exclude regexes, symlink policy (with target re-validation), `MaxDepth`, `MaxWalkEntries`, and `EmitRelativePaths`, and expose `ContentCache()` and `Close()`.
  - `NewRootReaderWalker(r, root, baseDir, opts...)` reads one path per line from `r`, resolves and stats only entries permitted by `root` and `capabilities.Policy`.
  - `NewPathWalker(root, opts...)` walks a directory tree via `filepath.Walk` while still honoring `capabilities.Policy` path filters (used under `--allow fs` / `--unsafe`).
  - `NewSafeReaderWalker(r, opts...)` reads one path per line from `r` without calling `os.Stat`; `NewReaderWalker(r, opts...)` populates metadata via `os.Stat` (used under `--allow fs` / `--unsafe`).
- **`Source`**: Unified readable input (`ReadAll() ([]byte, error)` and `AsReadCloser() io.ReadCloser`) supporting stdin (`NewStdinSource`), files (`NewFileSource`), literal strings (`NewStringSource`), and `@FILENAME` dispatch (`NewFileOrStringSource`).
- **`ContentCache`**: `RootFileContentCache` confines reads to an `os.Root` and enforces `capabilities.Policy` (`DenyRead`, `PathMatcher.AllowRead`, symlink target re-check, regular-file-only guard, `MaxFileSize` via `io.LimitReader`, and `SkipBinary`); `DenyContentCache` rejects all reads; `FileContentCache` provides unrestricted LRU-cached `os.ReadFile` reads.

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
