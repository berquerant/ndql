package iox

import (
	"bufio"
	"io"
	"io/fs"
	"iter"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/berquerant/ndql/pkg/capabilities"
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

type walkOptions struct {
	policy capabilities.Policy
}

// WalkOption configures Walker and ContentCache policy behavior.
type WalkOption func(*walkOptions)

// WithPolicy attaches a capabilities.Policy to a Walker or ContentCache.
func WithPolicy(p capabilities.Policy) WalkOption {
	return func(o *walkOptions) {
		o.policy = p
	}
}

func newWalkOptions(opts ...WalkOption) walkOptions {
	var o walkOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return o
}

type ReaderWalker struct {
	r      io.Reader
	noStat bool
	policy capabilities.Policy
}

// NewReaderWalker returns a Walker that walks the paths from the io.Reader.
func NewReaderWalker(r io.Reader, opts ...WalkOption) *ReaderWalker {
	o := newWalkOptions(opts...)
	return &ReaderWalker{
		r:      r,
		policy: o.policy,
	}
}

// NewSafeReaderWalker returns a Walker that walks the paths from the io.Reader
// without probing host files via os.Stat.
func NewSafeReaderWalker(r io.Reader, opts ...WalkOption) *ReaderWalker {
	o := newWalkOptions(opts...)
	return &ReaderWalker{
		r:      r,
		noStat: true,
		policy: o.policy,
	}
}

var _ Walker = &ReaderWalker{}

func (w *ReaderWalker) Walk() iter.Seq[*WalkerEntry] {
	scanner := bufio.NewScanner(w.r)
	maxEntries := w.policy.Limits.MaxWalkEntries
	return func(yield func(*WalkerEntry) bool) {
		count := 0
		for scanner.Scan() {
			if maxEntries > 0 && count >= maxEntries {
				return
			}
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
			count++
			if !yield(e) {
				return
			}
		}
	}
}

type PathWalker struct {
	root   string
	policy capabilities.Policy
}

// NewPathWalker returns a Walker that walks the file tree.
func NewPathWalker(root string, opts ...WalkOption) *PathWalker {
	o := newWalkOptions(opts...)
	return &PathWalker{
		root:   root,
		policy: o.policy,
	}
}

var _ Walker = &PathWalker{}

func (w PathWalker) Walk() iter.Seq[*WalkerEntry] {
	matcher, err := capabilities.CompilePathMatcher(w.policy)
	if err != nil {
		return func(func(*WalkerEntry) bool) {}
	}
	maxEntries := w.policy.Limits.MaxWalkEntries
	return func(yield func(*WalkerEntry) bool) {
		count := 0
		_ = filepath.Walk(w.root, func(path string, info fs.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			rel, relErr := filepath.Rel(w.root, path)
			if relErr != nil {
				return nil
			}
			if info.IsDir() {
				if !matcher.AllowDir(rel) {
					return filepath.SkipDir
				}
			} else {
				target := rel
				if target == "." {
					target = filepath.Base(path)
				}
				if !matcher.AllowFile(target) {
					return nil
				}
			}
			if maxEntries > 0 && count >= maxEntries {
				return filepath.SkipAll
			}
			e := &WalkerEntry{
				Path:    path,
				Size:    info.Size(),
				Mode:    info.Mode(),
				ModTime: info.ModTime(),
				IsDir:   info.IsDir(),
			}
			logx.Trace("PathWalker", slog.String("path", path))
			count++
			if !yield(e) {
				return filepath.SkipAll
			}
			return nil
		})
	}
}
