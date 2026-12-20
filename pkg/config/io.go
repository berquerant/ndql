package config

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"os"
	"strings"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/iox"
	"github.com/berquerant/ndql/pkg/logx"
	"github.com/berquerant/ndql/pkg/node"
	"github.com/berquerant/ndql/pkg/tree"
)

const (
	stdinNameLong  = "@stdin"
	stdinNameShort = "@-"
)

func DescribeSourceUsage() string {
	return fmt.Sprintf(`- %s or %s: from stdin
- @FILENAME: from file
- otherwise: as it is`, stdinNameLong, stdinNameShort)
}

func isStdinName(v string) bool {
	return v == stdinNameLong || v == stdinNameShort
}

var (
	ErrInvalidSource = errors.New("InvalidSource")
	ErrInvalidQuery  = errors.New("InvalidQuery")
	ErrStdinConflict = errors.New("StdinConflict")
	ErrInvalidInput  = errors.New("InvalidInput")
	ErrNoSources     = errors.New("NoSources")
)

type Sources struct {
	Query     iox.Source
	Path      iox.Walker
	path      iox.Source // source underlying Path
	Index     iox.Source
	root      *os.Root
	rootCache iox.ContentCache
}

func NewSource(v string) (iox.Source, error) {
	return NewSourceWithPolicy(v, capabilities.Policy{})
}

func NewSourceWithPolicy(v string, policy capabilities.Policy) (iox.Source, error) {
	switch {
	case isStdinName(v):
		if policy.Source.DenyStdinSource {
			return nil, fmt.Errorf("%w: @stdin source is disabled by policy", capabilities.ErrCapabilityDenied)
		}
		return iox.NewStdinSource(), nil
	case strings.HasPrefix(v, "@") && len(v) > 1:
		if policy.Source.DenyAtFileSource {
			return nil, fmt.Errorf("%w: @file source is disabled by policy", capabilities.ErrCapabilityDenied)
		}
		filename := v[1:]
		return iox.NewFileSource(filename)
	default:
		return nil, ErrInvalidSource
	}
}

func NewSourceOrRaw(v string) (iox.Source, error) {
	return NewSourceOrRawWithPolicy(v, capabilities.Policy{})
}

func NewSourceOrRawWithPolicy(v string, policy capabilities.Policy) (iox.Source, error) {
	s, err := NewSourceWithPolicy(v, policy)
	if errors.Is(err, ErrInvalidSource) {
		return iox.NewStringSource(v), nil
	}
	return s, err
}

func NewQuerySource(v string) (iox.Source, error) {
	return NewQuerySourceWithPolicy(v, capabilities.Policy{})
}

func NewQuerySourceWithPolicy(v string, policy capabilities.Policy) (iox.Source, error) {
	slog.Debug("Use query", slog.String("source", v))
	r, err := NewSourceOrRawWithPolicy(v, policy)
	if err != nil {
		return nil, errors.Join(ErrInvalidQuery, err)
	}
	return r, nil
}

func NewPathSource(v string, unsafe bool) (iox.Walker, iox.Source, error) {
	var p capabilities.Policy
	if unsafe {
		p.Caps = capabilities.CapAll
	}
	return NewPathSourceWithPolicy(v, p)
}

func NewPathSourceWithPolicy(v string, policy capabilities.Policy) (iox.Walker, iox.Source, error) {
	logger := slog.With(slog.String("source", v))
	logger.Debug("Use path")
	r, err := NewSourceWithPolicy(v, policy)
	switch {
	case errors.Is(err, ErrInvalidSource):
		logger.Debug("Use path as raw")
		if policy.AllowFS() {
			return iox.NewPathWalker(v, iox.WithPolicy(policy)), nil, nil
		}
		w, err := iox.NewRootPathWalker(v, iox.WithPolicy(policy))
		if err != nil {
			return nil, nil, fmt.Errorf("%w: invalid path source", err)
		}
		return w, nil, nil
	case err != nil:
		return nil, nil, fmt.Errorf("%w: invalid path source", err)
	default:
		if policy.AllowFS() {
			return iox.NewReaderWalker(r.AsReadCloser(), iox.WithPolicy(policy)), r, nil
		}
		return iox.NewSafeReaderWalker(r.AsReadCloser(), iox.WithPolicy(policy)), r, nil
	}
}

// NewRootedPathSource opens rootDir as an os.Root and confines either a literal PATH
// or a path-list source (@stdin/@-/@FILE) within that root.
func NewRootedPathSource(v, rootDir string) (iox.Walker, iox.Source, *os.Root, iox.ContentCache, error) {
	return NewRootedPathSourceWithPolicy(v, rootDir, capabilities.Policy{})
}

// NewRootedPathSourceWithPolicy opens rootDir as an os.Root and confines either a literal PATH
// or a path-list source (@stdin/@-/@FILE) within that root under policy.
func NewRootedPathSourceWithPolicy(v, rootDir string, policy capabilities.Policy) (iox.Walker, iox.Source, *os.Root, iox.ContentCache, error) {
	slog.Debug("Use rooted path", slog.String("source", v), slog.String("root", rootDir))
	root, cleanDir, err := iox.OpenRootDir(rootDir)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("%w: invalid root", err)
	}
	cache := iox.NewRootFileContentCache(root, cleanDir, "", iox.WithPolicy(policy))
	r, err := NewSourceWithPolicy(v, policy)
	switch {
	case errors.Is(err, ErrInvalidSource):
		w, err := iox.NewRootPathWalkerWithRoot(root, cleanDir, v, iox.WithPolicy(policy))
		if err != nil {
			_ = root.Close()
			return nil, nil, nil, nil, fmt.Errorf("%w: invalid path source", err)
		}
		return w, nil, root, cache, nil
	case err != nil:
		_ = root.Close()
		return nil, nil, nil, nil, fmt.Errorf("%w: invalid path source", err)
	default:
		return iox.NewRootReaderWalker(r.AsReadCloser(), root, cleanDir, iox.WithPolicy(policy)), r, root, cache, nil
	}
}

func NewIndexSource(v string) (iox.Source, error) {
	slog.Debug("Use index", slog.String("source", v))
	r, err := NewSource(v)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid index source", err)
	}
	return r, nil
}

func IsStdinSource(s iox.Source) bool {
	_, ok := s.(*iox.StdinSource)
	return ok
}

func (s *Sources) HasStdinConflict() bool {
	var isStdin bool
	for _, x := range []iox.Source{s.Query, s.Index, s.path} {
		if IsStdinSource(x) {
			if isStdin {
				return true
			}
			isStdin = true
		}
	}
	return false
}

func ReadInputFromWalker(w iox.Walker) iter.Seq[*node.Node] {
	return func(yield func(*node.Node) bool) {
		for x := range w.Walk() {
			if !yield(node.FromWalkerEntry(x)) {
				return
			}
		}
	}
}

func ReadInputFromSource(s iox.Source, noValidate bool) iter.Seq[*node.Node] {
	return func(yield func(*node.Node) bool) {
		scanner := bufio.NewScanner(s.AsReadCloser())
		scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
		for scanner.Scan() {
			var n node.Node
			b := scanner.Bytes()
			if err := json.Unmarshal(b, &n); err != nil {
				slog.Warn("Failed to unmarshal input", logx.Err(err), logx.String("line", b))
				continue
			}
			if !noValidate {
				if err := n.Validate(); err != nil {
					slog.Warn("Invalid input", logx.Err(err), logx.String("line", b))
					continue
				}
			}
			if !yield(&n) {
				return
			}
		}
		if err := scanner.Err(); err != nil {
			slog.Warn("Failed to scan input", logx.Err(err))
		}
	}
}

func (c *Config) fixNodeKeys(n *node.Node) *node.Node {
	if c.RawOutput {
		return n
	}
	r := node.New()
	for k, v := range n.Unwrap() {
		r.Set(tree.KeyFromString(k).Name(), v)
	}
	return r
}

func (c *Config) MarshalNode(n *node.Node) ([]byte, error) {
	b, err := json.Marshal(c.fixNodeKeys(n))
	if err != nil {
		logx.Error(err, "Failed to marshal output")
		return nil, err
	}
	return append(b, '\n'), nil
}

func (c *Config) WriteBytes(b []byte) (int, error) {
	return c.Stdout.Write(b)
}

func (c *Config) WriteNode(n *node.Node) {
	_, _ = c.WriteNodeBytes(n)
}

func (c *Config) WriteNodeBytes(n *node.Node) (int, error) {
	b, err := c.MarshalNode(n)
	if err != nil {
		return 0, err
	}
	return c.WriteBytes(b)
}

func (s *Sources) ReadInput() (iter.Seq[*node.Node], error) {
	switch {
	case s.Path != nil:
		return ReadInputFromWalker(s.Path), nil
	case s.Index != nil:
		return ReadInputFromSource(s.Index, true), nil
	default:
		return nil, ErrInvalidInput
	}
}

func (s *Sources) ContentCache() iox.ContentCache {
	if s.rootCache != nil {
		return s.rootCache
	}
	if rw, ok := s.Path.(*iox.RootPathWalker); ok {
		s.rootCache = rw.ContentCache()
		return s.rootCache
	}
	return nil
}

func (s *Sources) Close() error {
	var errs []error
	if x := s.Query; x != nil {
		errs = append(errs, x.AsReadCloser().Close())
	}
	if x := s.path; x != nil {
		errs = append(errs, x.AsReadCloser().Close())
	}
	if x := s.Index; x != nil {
		errs = append(errs, x.AsReadCloser().Close())
	}
	if c, ok := s.Path.(io.Closer); ok {
		errs = append(errs, c.Close())
	}
	if s.root != nil {
		errs = append(errs, s.root.Close())
	}
	return errors.Join(errs...)
}
