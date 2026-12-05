# pkg/iox

Filesystem walkers, input `Source` abstractions (stdin, file, string, `io.Reader`), and an LRU file-content cache for `ndql`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `walk.go` | `Walker`, `WalkerEntry`, `PathWalker` (recursive `filepath.Walk`), and `ReaderWalker` (line-delimited path stream with `os.Stat` metadata). |
| `read.go` | `Source` interface and implementations: `ReaderSource`, `StdinSource`, `FileSource`, `StringSource`, and `NewFileOrStringSource`. |
| `cache.go` | `ContentCache` interface and `FileContentCache` (100-entry LRU cache over `os.ReadFile`). |

## Key Concepts

- **`Walker` & `WalkerEntry`**: Streams filesystem entries as `iter.Seq[*WalkerEntry]` containing `Path`, `Size`, `Mode`, `ModTime`, and `IsDir`.
  - `NewPathWalker(root)` walks a directory tree via `filepath.Walk`.
  - `NewReaderWalker(r)` reads one path per line from `r` and populates metadata via `os.Stat` when available.
- **`Source`**: Unified readable input (`ReadAll() ([]byte, error)` and `AsReadCloser() io.ReadCloser`) supporting stdin (`NewStdinSource`), files (`NewFileSource`), literal strings (`NewStringSource`), and `@FILENAME` dispatch (`NewFileOrStringSource`).
- **`FileContentCache`**: Caches file bytes in a 100-entry LRU cache to avoid redundant reads during template/grep evaluation.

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
