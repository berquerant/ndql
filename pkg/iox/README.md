# pkg/iox

Filesystem walkers, input `Source` abstractions (stdin, file, string, `io.Reader`), and an LRU file-content cache for `ndql`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `root.go` | `ErrInvalidRoot`, `OpenRootDir`, and shared `resolveRootRel` root-relative path confinement helper. |
| `walk.go` | `Walker`, `WalkerEntry`, `PathWalker` (`filepath.Walk`), `RootPathWalker` (`NewRootPathWalker` / `NewRootPathWalkerWithRoot`), `RootReaderWalker`, and `ReaderWalker` (`NewReaderWalker` / `NewSafeReaderWalker`). |
| `read.go` | `Source` interface and implementations: `ReaderSource`, `StdinSource`, `FileSource`, `StringSource`, and `NewFileOrStringSource`. |
| `cache.go` | `ContentCache` interface, `FileContentCache` (unrestricted LRU cache), `RootFileContentCache` (`os.Root`-confined LRU cache), and `DenyContentCache`. |

## Key Concepts

- **`Walker` & `WalkerEntry`**: Streams filesystem entries as `iter.Seq[*WalkerEntry]` containing `Path`, `Size`, `Mode`, `ModTime`, and `IsDir`.
  - `NewRootPathWalker(base)` / `NewRootPathWalkerWithRoot(root, baseDir, target)` confine directory/file walking within an `os.Root`, skipping symlinks pointing outside the root, and expose `ContentCache()` and `Close()`.
  - `NewRootReaderWalker(r, root, baseDir)` reads one path per line from `r`, resolves and stats only entries inside `root`, and skips out-of-root paths and escaping symlinks.
  - `NewPathWalker(root)` walks a directory tree via `filepath.Walk` (used under `--allow fs` / `--unsafe`).
  - `NewSafeReaderWalker(r)` reads one path per line from `r` without calling `os.Stat`; `NewReaderWalker(r)` populates metadata via `os.Stat` (used under `--allow fs` / `--unsafe`).
- **`Source`**: Unified readable input (`ReadAll() ([]byte, error)` and `AsReadCloser() io.ReadCloser`) supporting stdin (`NewStdinSource`), files (`NewFileSource`), literal strings (`NewStringSource`), and `@FILENAME` dispatch (`NewFileOrStringSource`).
- **`ContentCache`**: `RootFileContentCache` confines reads to an `os.Root` (rejecting traversal, sibling escapes, and single-file escapes with `ErrPathOutsideRoot`, and blocking external symlinks via `os.Root.ReadFile`); `DenyContentCache` rejects all reads; `FileContentCache` provides unrestricted LRU-cached `os.ReadFile` reads.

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
