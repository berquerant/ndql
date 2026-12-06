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

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/logx"
)

// RootReaderWalker walks paths from an io.Reader confined within an os.Root.
// Paths outside the root, denied by capabilities.Policy, or escaping symlinks are skipped.
type RootReaderWalker struct {
	r          io.Reader
	root       *os.Root
	baseDir    string
	absBaseDir string
	policy     capabilities.Policy
	matcher    *capabilities.PathMatcher
}

// NewRootReaderWalker returns a Walker that resolves and stats paths from r within root.
func NewRootReaderWalker(r io.Reader, root *os.Root, baseDir string, opts ...WalkOption) *RootReaderWalker {
	o := newWalkOptions(opts...)
	cleanBase := filepath.Clean(baseDir)
	absBase, _ := filepath.Abs(cleanBase)
	matcher, _ := compileRootPathMatcher(root, o.policy)
	return &RootReaderWalker{
		r:          r,
		root:       root,
		baseDir:    cleanBase,
		absBaseDir: absBase,
		policy:     o.policy,
		matcher:    matcher,
	}
}

var _ Walker = &RootReaderWalker{}

func (w *RootReaderWalker) Walk() iter.Seq[*WalkerEntry] {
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
			e, ok := w.resolveEntry(scanner.Text())
			if !ok {
				continue
			}
			logx.Trace("RootReaderWalker", slog.String("path", e.Path))
			count++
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
	info, _, ok := validateRootPathComponents(w.root, w.absBaseDir, rel, w.matcher)
	if !ok {
		return nil, false
	}
	outPath := formatRootPath(w.baseDir, rel, w.matcher.EmitRelativePaths())
	return &WalkerEntry{
		Path:    outPath,
		Size:    info.Size(),
		Mode:    info.Mode(),
		ModTime: info.ModTime(),
		IsDir:   info.IsDir(),
	}, true
}

// RootPathWalker walks a directory tree or single file confined within an os.Root.
// Symlinks, hidden files, sensitive files, and regex filters are governed by capabilities.Policy.
type RootPathWalker struct {
	root       *os.Root
	baseDir    string
	absBaseDir string
	walkRoot   string
	singleFile string
	ownsRoot   bool
	policy     capabilities.Policy
	matcher    *capabilities.PathMatcher
}

// NewRootPathWalker returns a Walker confined within an os.Root rooted at base
// (or its parent directory when base is a single file).
func NewRootPathWalker(base string, opts ...WalkOption) (*RootPathWalker, error) {
	o := newWalkOptions(opts...)
	matcher, err := capabilities.CompilePathMatcher(o.policy)
	if err != nil {
		return nil, err
	}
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
		absBase, err := filepath.Abs(cleanBase)
		if err != nil {
			_ = root.Close()
			return nil, err
		}
		attachRootGitignore(matcher, root, o.policy)
		return &RootPathWalker{
			root:       root,
			baseDir:    cleanBase,
			absBaseDir: absBase,
			walkRoot:   ".",
			ownsRoot:   true,
			policy:     o.policy,
			matcher:    matcher,
		}, nil
	}
	return newSingleFileRootPathWalker(cleanBase, o.policy, matcher)
}

func newSingleFileRootPathWalker(cleanBase string, policy capabilities.Policy, matcher *capabilities.PathMatcher) (*RootPathWalker, error) {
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
	absBase, err := filepath.Abs(parentDir)
	if err != nil {
		_ = root.Close()
		return nil, err
	}
	attachRootGitignore(matcher, root, policy)
	return &RootPathWalker{
		root:       root,
		baseDir:    parentDir,
		absBaseDir: absBase,
		singleFile: fileName,
		ownsRoot:   true,
		policy:     policy,
		matcher:    matcher,
	}, nil
}

// NewRootPathWalkerWithRoot returns a Walker that walks target inside an existing os.Root.
// Target is resolved against the working directory and must lie within baseDir.
// The caller retains ownership of root and is responsible for closing it.
func NewRootPathWalkerWithRoot(root *os.Root, baseDir, target string, opts ...WalkOption) (*RootPathWalker, error) {
	o := newWalkOptions(opts...)
	matcher, err := compileRootPathMatcher(root, o.policy)
	if err != nil {
		return nil, err
	}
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
	info, _, ok := validateRootPathComponents(root, absBase, rel, matcher)
	if !ok {
		return nil, fmt.Errorf("%w: %s", capabilities.ErrPathDenied, target)
	}
	rel = canonicalRootTarget(root, absBase, rel, matcher)
	if o.policy.Limits.MaxDepth > 0 && relDepth(".", filepath.ToSlash(rel)) > o.policy.Limits.MaxDepth {
		return nil, fmt.Errorf("%w: path depth exceeds max_depth %d", capabilities.ErrLimitExceeded, o.policy.Limits.MaxDepth)
	}
	w := &RootPathWalker{
		root:       root,
		baseDir:    cleanBase,
		absBaseDir: absBase,
		ownsRoot:   false,
		policy:     o.policy,
		matcher:    matcher,
	}
	if info.IsDir() {
		w.walkRoot = rel
	} else {
		w.singleFile = rel
	}
	return w, nil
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
	return NewRootFileContentCache(w.root, w.baseDir, w.singleFile, WithPolicy(w.policy))
}

func (w *RootPathWalker) Walk() iter.Seq[*WalkerEntry] {
	if w.singleFile != "" {
		return w.walkSingleFile()
	}
	return w.walkDir()
}

func (w *RootPathWalker) walkSingleFile() iter.Seq[*WalkerEntry] {
	return func(yield func(*WalkerEntry) bool) {
		if w.policy.Limits.MaxDepth > 0 && relDepth(".", filepath.ToSlash(w.singleFile)) > w.policy.Limits.MaxDepth {
			return
		}
		info, _, ok := validateRootPathComponents(w.root, w.absBaseDir, w.singleFile, w.matcher)
		if !ok {
			return
		}
		p := formatRootPath(w.baseDir, w.singleFile, w.matcher.EmitRelativePaths())
		e := &WalkerEntry{
			Path:    p,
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
	maxDepth := w.policy.Limits.MaxDepth
	maxEntries := w.policy.Limits.MaxWalkEntries
	return func(yield func(*WalkerEntry) bool) {
		count := 0
		_ = fs.WalkDir(w.root.FS(), start, func(rel string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			nativeRel := filepath.FromSlash(rel)
			depth := relDepth(".", rel)
			if d.IsDir() {
				if !w.matcher.AllowDir(nativeRel) {
					return fs.SkipDir
				}
				if maxDepth > 0 && depth > maxDepth {
					return fs.SkipDir
				}
			} else {
				if maxDepth > 0 && depth > maxDepth {
					return nil
				}
				if !w.matcher.AllowFile(nativeRel) {
					return nil
				}
			}
			info, ok := w.resolveDirEntry(nativeRel, d)
			if !ok {
				return nil
			}
			if maxEntries > 0 && count >= maxEntries {
				return filepath.SkipAll
			}
			p := formatRootPath(w.baseDir, nativeRel, w.matcher.EmitRelativePaths())
			e := &WalkerEntry{
				Path:    p,
				Size:    info.Size(),
				Mode:    info.Mode(),
				ModTime: info.ModTime(),
				IsDir:   info.IsDir(),
			}
			logx.Trace("RootPathWalker", slog.String("path", p))
			count++
			if !yield(e) {
				return filepath.SkipAll
			}
			return nil
		})
	}
}

func (w *RootPathWalker) resolveDirEntry(nativeRel string, d fs.DirEntry) (fs.FileInfo, bool) {
	if d.Type()&fs.ModeSymlink != 0 {
		return checkSymlinkTarget(w.root, w.absBaseDir, nativeRel, w.matcher)
	}
	info, err := d.Info()
	if err != nil {
		return nil, false
	}
	return info, true
}
