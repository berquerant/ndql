package iox

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/berquerant/cache"
	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/logx"
	"github.com/berquerant/ndql/pkg/util"
)

const (
	contentCacheSize     = 100
	binarySniffPrefixLen = 8192
)

var (
	ErrPathOutsideRoot   = errors.New("PathOutsideRoot")
	ErrContentReadDenied = errors.New("ContentReadDenied")
)

// Cache of contents of files.
type ContentCache interface {
	Get(filename string) ([]byte, error)
}

// FileContentCache reads and caches host files while enforcing capabilities.Policy.
type FileContentCache struct {
	policy  capabilities.Policy
	matcher *capabilities.PathMatcher
	c       *cache.LRU[string, []byte]
}

func NewFileContentCache(opts ...WalkOption) *FileContentCache {
	o := newWalkOptions(opts...)
	matcher, _ := capabilities.CompilePathMatcher(o.policy)
	fc := &FileContentCache{
		policy:  o.policy,
		matcher: matcher,
	}
	fc.c = util.Must(cache.NewLRU(contentCacheSize, fc.readHostFile))
	return fc
}

var _ ContentCache = &FileContentCache{}

func (c *FileContentCache) readHostFile(filename string) ([]byte, error) {
	lstat, err := os.Lstat(filename)
	if err != nil {
		return nil, err
	}
	if lstat.Mode()&fs.ModeSymlink != 0 && !c.matcher.FollowSymlinks() {
		return nil, fmt.Errorf("%w: %s", capabilities.ErrPathDenied, filename)
	}
	statInfo := lstat
	if lstat.Mode()&fs.ModeSymlink != 0 {
		statInfo, err = os.Stat(filename)
		if err != nil {
			return nil, err
		}
	}
	if !c.policy.Content.AllowNonRegular && !statInfo.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: non-regular file %s", ErrContentReadDenied, filename)
	}
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()
	return readBoundedFile(f, filename, c.policy, lstat, !c.matcher.FollowSymlinks())
}

func (c *FileContentCache) Get(filename string) ([]byte, error) {
	if c.policy.Content.DenyRead {
		return nil, fmt.Errorf("%w: %s", ErrContentReadDenied, filename)
	}
	if c.matcher == nil || !c.matcher.AllowRead(rootlessRelPath(filename)) {
		return nil, fmt.Errorf("%w: %s", capabilities.ErrPathDenied, filename)
	}
	return c.c.Get(filename)
}

// RootFileContentCache reads and caches file contents confined within an os.Root
// while enforcing capabilities.Policy (PathPolicy + ContentPolicy).
// If singleFile is non-empty, only that single file relative to baseDir may be read.
type RootFileContentCache struct {
	root       *os.Root
	baseDir    string
	absBaseDir string
	singleFile string
	policy     capabilities.Policy
	matcher    *capabilities.PathMatcher
	c          *cache.LRU[string, []byte]
}

var _ ContentCache = &RootFileContentCache{}

func NewRootFileContentCache(root *os.Root, baseDir, singleFile string, opts ...WalkOption) *RootFileContentCache {
	o := newWalkOptions(opts...)
	cleanBase := filepath.Clean(baseDir)
	absBase, _ := filepath.Abs(cleanBase)
	matcher, _ := capabilities.CompilePathMatcher(o.policy)
	rc := &RootFileContentCache{
		root:       root,
		baseDir:    cleanBase,
		absBaseDir: absBase,
		singleFile: singleFile,
		policy:     o.policy,
		matcher:    matcher,
	}
	rc.c = util.Must(cache.NewLRU(contentCacheSize, rc.readConfinedFile))
	return rc
}

func (c *RootFileContentCache) readConfinedFile(rel string) ([]byte, error) {
	resolvedInfo, leafLstat, ok := validateRootPathComponents(c.root, c.absBaseDir, rel, c.matcher)
	if !ok {
		return nil, fmt.Errorf("%w: %s", capabilities.ErrPathDenied, rel)
	}
	if !c.policy.Content.AllowNonRegular && !resolvedInfo.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: non-regular file %s", ErrContentReadDenied, rel)
	}
	f, err := c.root.Open(rel)
	if err != nil {
		logx.Trace("RootFileContentCache", slog.String("rel", rel), logx.Err(err))
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()
	return readBoundedFile(f, rel, c.policy, leafLstat, !c.matcher.FollowSymlinks())
}

func (c *RootFileContentCache) Get(filename string) ([]byte, error) {
	if c.policy.Content.DenyRead {
		return nil, fmt.Errorf("%w: %s", ErrContentReadDenied, filename)
	}
	if c.matcher == nil {
		return nil, fmt.Errorf("%w: %s", capabilities.ErrPathDenied, filename)
	}
	rel, ok := resolveRootRel(c.baseDir, c.absBaseDir, filename)
	if !ok || rel == "." {
		return nil, fmt.Errorf("%w: %s", ErrPathOutsideRoot, filename)
	}
	if c.singleFile != "" && rel != c.singleFile {
		return nil, fmt.Errorf("%w: %s", ErrPathOutsideRoot, filename)
	}
	resolvedInfo, _, ok := validateRootPathComponents(c.root, c.absBaseDir, rel, c.matcher)
	if !ok {
		return nil, fmt.Errorf("%w: %s", capabilities.ErrPathDenied, filename)
	}
	if !c.policy.Content.AllowNonRegular && !resolvedInfo.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: non-regular file %s", ErrContentReadDenied, filename)
	}
	return c.c.Get(rel)
}

func readBoundedFile(f *os.File, label string, policy capabilities.Policy, expectedLstat fs.FileInfo, checkSameFile bool) ([]byte, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !policy.Content.AllowNonRegular && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: non-regular file %s", ErrContentReadDenied, label)
	}
	if checkSameFile && expectedLstat != nil && !os.SameFile(expectedLstat, info) {
		return nil, fmt.Errorf("%w: file changed concurrently %s", capabilities.ErrPathDenied, label)
	}

	maxSize := policy.EffectiveMaxFileSize()
	if maxSize > 0 && info.Size() > maxSize {
		return nil, fmt.Errorf("%w: file %s exceeds max size %d", capabilities.ErrLimitExceeded, label, maxSize)
	}

	var x []byte
	if maxSize > 0 {
		x, err = io.ReadAll(io.LimitReader(f, maxSize+1))
		if err == nil && int64(len(x)) > maxSize {
			return nil, fmt.Errorf("%w: file %s exceeds max size %d", capabilities.ErrLimitExceeded, label, maxSize)
		}
	} else {
		x, err = io.ReadAll(f)
	}
	if err != nil {
		logx.Trace("ContentCache", slog.String("file", label), logx.Err(err))
		return nil, err
	}
	if policy.Content.SkipBinary && isBinaryContent(x) {
		return nil, fmt.Errorf("%w: binary file %s", ErrContentReadDenied, label)
	}
	logx.Trace("ContentCache", slog.String("file", label), slog.Int("size", len(x)))
	return x, nil
}

func isBinaryContent(data []byte) bool {
	n := min(len(data), binarySniffPrefixLen)
	return bytes.IndexByte(data[:n], 0) >= 0
}

// DenyContentCache denies all file content reads with a fixed error.
type DenyContentCache struct {
	err error
}

var _ ContentCache = &DenyContentCache{}

func NewDenyContentCache(err error) *DenyContentCache {
	if err == nil {
		err = ErrContentReadDenied
	}
	return &DenyContentCache{err: err}
}

func (c *DenyContentCache) Get(filename string) ([]byte, error) {
	return nil, fmt.Errorf("%w: %s", c.err, filename)
}
