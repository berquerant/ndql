package iox

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"iter"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/berquerant/ndql/pkg/logx"
)

type Walker interface {
	Walk() iter.Seq[*WalkerEntry]
}

type WalkerEntry struct {
	Path    string // rel path
	Size    int64
	Mode    fs.FileMode
	ModTime time.Time
	IsDir   bool
}

type ReaderWalker struct {
	r      io.Reader
	noStat bool
}

// NewReaderWalker returns a Walker that walks the paths from the io.Reader.
func NewReaderWalker(r io.Reader) *ReaderWalker {
	return &ReaderWalker{
		r: r,
	}
}

// NewSafeReaderWalker returns a Walker that walks the paths from the io.Reader
// without probing host files via os.Stat.
func NewSafeReaderWalker(r io.Reader) *ReaderWalker {
	return &ReaderWalker{
		r:      r,
		noStat: true,
	}
}

var _ Walker = &ReaderWalker{}

func (w *ReaderWalker) Walk() iter.Seq[*WalkerEntry] {
	scanner := bufio.NewScanner(w.r)
	return func(yield func(*WalkerEntry) bool) {
		for scanner.Scan() {
			path := scanner.Text()
			e := &WalkerEntry{
				Path: path,
			}
			if !w.noStat {
				if stat, err := os.Stat(path); err == nil {
					e.IsDir = stat.IsDir()
					e.ModTime = stat.ModTime()
					e.Mode = stat.Mode()
					e.Size = stat.Size()
				}
			}
			logx.Trace("ReaderWalker", slog.String("path", e.Path))
			if !yield(e) {
				return
			}
		}
	}
}

type PathWalker struct {
	root string
}

// NewPathWalker returns a Walker that walks the file tree.
func NewPathWalker(root string) *PathWalker {
	return &PathWalker{
		root: root,
	}
}

var _ Walker = &PathWalker{}

func (w PathWalker) Walk() iter.Seq[*WalkerEntry] {
	return func(yield func(*WalkerEntry) bool) {
		_ = filepath.Walk(w.root, func(path string, info fs.FileInfo, err error) error {
			if err != nil {
				return err
			}
			e := &WalkerEntry{
				Path:    path,
				Size:    info.Size(),
				Mode:    info.Mode(),
				ModTime: info.ModTime(),
				IsDir:   info.IsDir(),
			}
			logx.Trace("PathWalker", slog.String("path", path))
			if !yield(e) {
				return filepath.SkipAll
			}
			return nil
		})
	}
}

// RootReaderWalker walks paths from an io.Reader confined within an os.Root.
// Paths outside the root or symlinks escaping the root are skipped.
type RootReaderWalker struct {
	r          io.Reader
	root       *os.Root
	baseDir    string
	absBaseDir string
}

// NewRootReaderWalker returns a Walker that resolves and stats paths from r within root.
func NewRootReaderWalker(r io.Reader, root *os.Root, baseDir string) *RootReaderWalker {
	cleanBase := filepath.Clean(baseDir)
	absBase, _ := filepath.Abs(cleanBase)
	return &RootReaderWalker{
		r:          r,
		root:       root,
		baseDir:    cleanBase,
		absBaseDir: absBase,
	}
}

var _ Walker = &RootReaderWalker{}

func (w *RootReaderWalker) Walk() iter.Seq[*WalkerEntry] {
	scanner := bufio.NewScanner(w.r)
	return func(yield func(*WalkerEntry) bool) {
		for scanner.Scan() {
			e, ok := w.resolveEntry(scanner.Text())
			if !ok {
				continue
			}
			logx.Trace("RootReaderWalker", slog.String("path", e.Path))
			if !yield(e) {
				return
			}
		}
		if err := scanner.Err(); err != nil {
			slog.Warn("RootReaderWalker scanner error", logx.Err(err))
		}
	}
}

func (w *RootReaderWalker) resolveEntry(rawPath string) (*WalkerEntry, bool) {
	rel, ok := resolveRootRel(w.baseDir, w.absBaseDir, rawPath)
	if !ok {
		slog.Warn("RootReaderWalker skipped path outside root", slog.String("path", rawPath))
		return nil, false
	}
	info, err := w.root.Lstat(rel)
	if err != nil {
		slog.Warn("RootReaderWalker failed to lstat", slog.String("path", rawPath), logx.Err(err))
		return nil, false
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		info, err = w.root.Stat(rel)
		if err != nil {
			slog.Warn("RootReaderWalker skipped escaping symlink", slog.String("path", rawPath), logx.Err(err))
			return nil, false
		}
	}
	return &WalkerEntry{
		Path:    filepath.Join(w.baseDir, rel),
		Size:    info.Size(),
		Mode:    info.Mode(),
		ModTime: info.ModTime(),
		IsDir:   info.IsDir(),
	}, true
}

// RootPathWalker walks a directory tree or single file confined within an os.Root.
// Symlinks pointing outside the root are skipped.
type RootPathWalker struct {
	root       *os.Root
	baseDir    string
	walkRoot   string
	singleFile string
	ownsRoot   bool
}

// NewRootPathWalker returns a Walker confined within an os.Root rooted at base
// (or its parent directory when base is a single file).
func NewRootPathWalker(base string) (*RootPathWalker, error) {
	info, err := os.Stat(base)
	if err != nil {
		return nil, err
	}
	cleanBase := filepath.Clean(base)
	if info.IsDir() {
		root, err := os.OpenRoot(cleanBase)
		if err != nil {
			return nil, err
		}
		return &RootPathWalker{
			root:     root,
			baseDir:  cleanBase,
			walkRoot: ".",
			ownsRoot: true,
		}, nil
	}
	parentDir := filepath.Dir(cleanBase)
	fileName := filepath.Base(cleanBase)
	root, err := os.OpenRoot(parentDir)
	if err != nil {
		return nil, err
	}
	if _, err := root.Stat(fileName); err != nil {
		_ = root.Close()
		return nil, err
	}
	return &RootPathWalker{
		root:       root,
		baseDir:    parentDir,
		singleFile: fileName,
		ownsRoot:   true,
	}, nil
}

// NewRootPathWalkerWithRoot returns a Walker that walks target inside an existing os.Root.
// Target is resolved against the working directory and must lie within baseDir.
// The caller retains ownership of root and is responsible for closing it.
func NewRootPathWalkerWithRoot(root *os.Root, baseDir, target string) (*RootPathWalker, error) {
	if target == "" {
		return nil, fmt.Errorf("%w: %s", ErrPathOutsideRoot, target)
	}
	cleanBase := filepath.Clean(baseDir)
	absBase, err := filepath.Abs(cleanBase)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrPathOutsideRoot, target)
	}
	absTarget, err := filepath.Abs(filepath.Clean(target))
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrPathOutsideRoot, target)
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, fmt.Errorf("%w: %s", ErrPathOutsideRoot, target)
	}
	info, err := root.Stat(rel)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return &RootPathWalker{
			root:     root,
			baseDir:  cleanBase,
			walkRoot: rel,
			ownsRoot: false,
		}, nil
	}
	return &RootPathWalker{
		root:       root,
		baseDir:    cleanBase,
		singleFile: rel,
		ownsRoot:   false,
	}, nil
}

var _ Walker = &RootPathWalker{}

func (w *RootPathWalker) Root() *os.Root     { return w.root }
func (w *RootPathWalker) BaseDir() string    { return w.baseDir }
func (w *RootPathWalker) SingleFile() string { return w.singleFile }
func (w *RootPathWalker) Close() error {
	if w.ownsRoot && w.root != nil {
		return w.root.Close()
	}
	return nil
}

func (w *RootPathWalker) ContentCache() ContentCache {
	return NewRootFileContentCache(w.root, w.baseDir, w.singleFile)
}

func (w *RootPathWalker) Walk() iter.Seq[*WalkerEntry] {
	if w.singleFile != "" {
		return w.walkSingleFile()
	}
	return w.walkDir()
}

func (w *RootPathWalker) walkSingleFile() iter.Seq[*WalkerEntry] {
	return func(yield func(*WalkerEntry) bool) {
		info, err := w.root.Stat(w.singleFile)
		if err != nil {
			return
		}
		e := &WalkerEntry{
			Path:    filepath.Join(w.baseDir, w.singleFile),
			Size:    info.Size(),
			Mode:    info.Mode(),
			ModTime: info.ModTime(),
			IsDir:   info.IsDir(),
		}
		logx.Trace("RootPathWalker", slog.String("path", e.Path))
		yield(e)
	}
}

func (w *RootPathWalker) walkDir() iter.Seq[*WalkerEntry] {
	start := filepath.ToSlash(w.walkRoot)
	if start == "" {
		start = "."
	}
	return func(yield func(*WalkerEntry) bool) {
		_ = fs.WalkDir(w.root.FS(), start, func(rel string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			nativeRel := filepath.FromSlash(rel)
			if d.Type()&fs.ModeSymlink != 0 {
				if _, statErr := w.root.Stat(nativeRel); statErr != nil {
					return nil
				}
			}
			info, infoErr := d.Info()
			if infoErr != nil {
				return nil
			}
			p := filepath.Join(w.baseDir, nativeRel)
			e := &WalkerEntry{
				Path:    p,
				Size:    info.Size(),
				Mode:    info.Mode(),
				ModTime: info.ModTime(),
				IsDir:   info.IsDir(),
			}
			logx.Trace("RootPathWalker", slog.String("path", p))
			if !yield(e) {
				return filepath.SkipAll
			}
			return nil
		})
	}
}
