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
	Path    string // emitted path (root-relative when EmitRelativePaths is set; otherwise joined with baseDir/root or verbatim from reader)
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
	r       io.Reader
	noStat  bool
	policy  capabilities.Policy
	matcher *capabilities.PathMatcher
}

// NewReaderWalker returns a Walker that walks the paths from the io.Reader.
func NewReaderWalker(r io.Reader, opts ...WalkOption) *ReaderWalker {
	o := newWalkOptions(opts...)
	matcher, _ := capabilities.CompilePathMatcher(o.policy)
	return &ReaderWalker{
		r:       r,
		policy:  o.policy,
		matcher: matcher,
	}
}

// NewSafeReaderWalker returns a Walker that walks the paths from the io.Reader
// without probing host files via os.Stat.
func NewSafeReaderWalker(r io.Reader, opts ...WalkOption) *ReaderWalker {
	o := newWalkOptions(opts...)
	matcher, _ := capabilities.CompilePathMatcher(o.policy)
	return &ReaderWalker{
		r:       r,
		noStat:  true,
		policy:  o.policy,
		matcher: matcher,
	}
}

var _ Walker = &ReaderWalker{}

func (w *ReaderWalker) Walk() iter.Seq[*WalkerEntry] {
	if w.matcher == nil {
		return func(func(*WalkerEntry) bool) {}
	}
	scanner := bufio.NewScanner(w.r)
	maxEntries := w.policy.Limits.MaxWalkEntries
	return func(yield func(*WalkerEntry) bool) {
		count := 0
		for scanner.Scan() {
			if maxEntries > 0 && count >= maxEntries {
				return
			}
			path := scanner.Text()
			if !w.matcher.AllowFile(rootlessRelPath(path)) {
				continue
			}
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
		if err := scanner.Err(); err != nil {
			slog.Warn("ReaderWalker", logx.Err(err))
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
	maxDepth := w.policy.Limits.MaxDepth
	maxEntries := w.policy.Limits.MaxWalkEntries
	return func(yield func(*WalkerEntry) bool) {
		count := 0
		_ = filepath.WalkDir(w.root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				slog.Warn("PathWalker", slog.String("path", path), logx.Err(walkErr))
				return nil
			}
			rel, relErr := filepath.Rel(w.root, path)
			if relErr != nil {
				return nil
			}
			allowed, skipErr := allowPathWalkEntry(rel, path, d, maxDepth, matcher)
			if skipErr != nil || !allowed {
				return skipErr
			}
			info, infoErr := d.Info()
			if infoErr != nil {
				return nil
			}
			if maxEntries > 0 && count >= maxEntries {
				return filepath.SkipAll
			}
			outPath := path
			if matcher.EmitRelativePaths() {
				outPath = capabilities.CanonicalRelPath(rel)
			}
			e := &WalkerEntry{
				Path:    outPath,
				Size:    info.Size(),
				Mode:    info.Mode(),
				ModTime: info.ModTime(),
				IsDir:   info.IsDir(),
			}
			logx.Trace("PathWalker", slog.String("path", outPath))
			count++
			if !yield(e) {
				return filepath.SkipAll
			}
			return nil
		})
	}
}

func allowPathWalkEntry(rel, path string, d fs.DirEntry, maxDepth int, matcher *capabilities.PathMatcher) (bool, error) {
	depth := relDepth(".", filepath.ToSlash(rel))
	if d.IsDir() {
		if !matcher.AllowDir(rel) || (maxDepth > 0 && depth > maxDepth) {
			return false, filepath.SkipDir
		}
		return true, nil
	}
	if maxDepth > 0 && depth > maxDepth {
		return false, nil
	}
	if d.Type()&fs.ModeSymlink != 0 && !matcher.FollowSymlinks() {
		return false, nil
	}
	target := rel
	if target == "." {
		target = filepath.Base(path)
	}
	return matcher.AllowFile(target), nil
}
