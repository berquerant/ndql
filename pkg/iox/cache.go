package iox

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/berquerant/cache"
	"github.com/berquerant/ndql/pkg/logx"
	"github.com/berquerant/ndql/pkg/util"
)

const contentCacheSize = 100

var (
	ErrPathOutsideRoot   = errors.New("PathOutsideRoot")
	ErrContentReadDenied = errors.New("ContentReadDenied")
)

// Cache of contents of files.
type ContentCache interface {
	Get(filename string) ([]byte, error)
}

func NewFileContentCache() *FileContentCache {
	return &FileContentCache{
		c: util.Must(cache.NewLRU(contentCacheSize, func(filename string) ([]byte, error) {
			x, err := os.ReadFile(filename)
			if err != nil {
				logx.Trace("FileContentCache", slog.String("filename", filename), logx.Err(err))
			} else {
				logx.Trace("FileContentCache", slog.String("filename", filename), slog.Int("size", len(x)))
			}
			return x, err
		})),
	}
}

type FileContentCache struct {
	c *cache.LRU[string, []byte]
}

var _ ContentCache = &FileContentCache{}

func (c *FileContentCache) Get(filename string) ([]byte, error) {
	return c.c.Get(filename)
}

// RootFileContentCache reads and caches file contents confined within an os.Root.
// If singleFile is non-empty, only that single file relative to baseDir may be read.
type RootFileContentCache struct {
	root       *os.Root
	baseDir    string
	singleFile string
	c          *cache.LRU[string, []byte]
}

var _ ContentCache = &RootFileContentCache{}

func NewRootFileContentCache(root *os.Root, baseDir, singleFile string) *RootFileContentCache {
	cleanBase := filepath.Clean(baseDir)
	rc := &RootFileContentCache{
		root:       root,
		baseDir:    cleanBase,
		singleFile: singleFile,
	}
	rc.c = util.Must(cache.NewLRU(contentCacheSize, func(rel string) ([]byte, error) {
		x, err := rc.root.ReadFile(rel)
		if err != nil {
			logx.Trace("RootFileContentCache", slog.String("rel", rel), logx.Err(err))
		} else {
			logx.Trace("RootFileContentCache", slog.String("rel", rel), slog.Int("size", len(x)))
		}
		return x, err
	}))
	return rc
}

func (c *RootFileContentCache) Get(filename string) ([]byte, error) {
	if filename == "" {
		return nil, fmt.Errorf("%w: %s", ErrPathOutsideRoot, filename)
	}
	rel, err := filepath.Rel(c.baseDir, filepath.Clean(filename))
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return nil, fmt.Errorf("%w: %s", ErrPathOutsideRoot, filename)
	}
	if c.singleFile != "" && rel != c.singleFile {
		return nil, fmt.Errorf("%w: %s", ErrPathOutsideRoot, filename)
	}
	return c.c.Get(rel)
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
