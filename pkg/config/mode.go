package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/iox"
)

var ErrUnknownMode = errors.New("UnknownMode")

// Mode specifies the execution mode for ndql.
type Mode string

const (
	StringModeUnknown = "unknown"
	StringModeVersion = "version"
	StringModeQuery   = "query"
	StringModeDryrun  = "dryrun"
	StringModeList    = "list"
)

const (
	ModeUnknown = Mode(StringModeUnknown)
	ModeVersion = Mode(StringModeVersion)
	ModeQuery   = Mode(StringModeQuery)
	ModeDryrun  = Mode(StringModeDryrun)
	ModeList    = Mode(StringModeList)
)

func NewMode(v string) Mode {
	switch v {
	case StringModeVersion:
		return ModeVersion
	case StringModeQuery:
		return ModeQuery
	case StringModeDryrun:
		return ModeDryrun
	case StringModeList:
		return ModeList
	default:
		return ModeUnknown
	}
}

func (m Mode) String() string { return string(m) }

func (c *Config) SetupSources() error {
	slog.Debug("Setup sources")
	policy, err := c.Policy()
	if err != nil {
		return err
	}
	s, err := c.newSources(c.Args, policy)
	if errors.Is(err, ErrNoSources) {
		return nil
	}
	if err != nil {
		return err
	}
	if s.HasStdinConflict() {
		_ = s.Close()
		return ErrStdinConflict
	}
	c.Sources = s
	return nil
}

func (c Config) newSources(args []string, policy capabilities.Policy) (*Sources, error) {
	switch c.Mode {
	case ModeVersion:
		return nil, ErrNoSources
	case ModeDryrun:
		return c.newDryrunSources(args, policy)
	case ModeList:
		return c.newListSources(args, policy)
	case ModeQuery:
		return c.newQuerySources(args, policy)
	default:
		return nil, ErrUnknownMode
	}
}

func (c Config) newDryrunSources(args []string, policy capabilities.Policy) (*Sources, error) {
	switch len(args) {
	case 1:
		querySource := args[0]
		query, err := NewQuerySourceWithPolicy(querySource, policy)
		if err != nil {
			return nil, err
		}
		return &Sources{
			Query: query,
		}, nil
	default:
		return nil, fmt.Errorf("%w: no query", ErrInvalidSource)
	}
}

func (c Config) openPathSource(pathSource string, policy capabilities.Policy) (iox.Walker, iox.Source, *os.Root, iox.ContentCache, error) {
	if c.Root != "" {
		return NewRootedPathSourceWithPolicy(pathSource, c.Root, policy)
	}
	walker, path, err := NewPathSourceWithPolicy(pathSource, policy)
	return walker, path, nil, nil, err
}

func (c Config) newListSources(args []string, policy capabilities.Policy) (*Sources, error) {
	switch len(args) {
	case 1:
		walker, path, root, cache, err := c.openPathSource(args[0], policy)
		if err != nil {
			return nil, err
		}
		return &Sources{
			Path:      walker,
			path:      path,
			root:      root,
			rootCache: cache,
		}, nil
	default:
		return nil, fmt.Errorf("%w: no path", ErrInvalidSource)
	}
}

func (c Config) newQuerySources(args []string, policy capabilities.Policy) (*Sources, error) {
	switch len(args) {
	case 1:
		if c.Index == "" {
			return nil, fmt.Errorf("%w: no path no index", ErrInvalidSource)
		}
		if policy.Source.DenyIndexSource {
			return nil, fmt.Errorf("%w: --index source is disabled by policy", capabilities.ErrCapabilityDenied)
		}
		query, err := NewQuerySourceWithPolicy(args[0], policy)
		if err != nil {
			return nil, err
		}

		slog.Debug("Use index", slog.String("source", c.Index))
		index, err := NewSourceWithPolicy(c.Index, policy)
		if err != nil {
			_ = query.AsReadCloser().Close()
			return nil, err
		}
		var (
			root  *os.Root
			cache iox.ContentCache
		)
		if c.Root != "" {
			var cleanDir string
			root, cleanDir, err = iox.OpenRootDir(c.Root)
			if err != nil {
				_ = query.AsReadCloser().Close()
				_ = index.AsReadCloser().Close()
				return nil, fmt.Errorf("%w: invalid root", err)
			}
			cache = iox.NewRootFileContentCache(root, cleanDir, "", iox.WithPolicy(policy))
		}
		return &Sources{
			Query:     query,
			Index:     index,
			root:      root,
			rootCache: cache,
		}, nil
	case 2:
		if c.Index != "" {
			return nil, fmt.Errorf("%w: index is exclusive with path", ErrInvalidSource)
		}
		query, err := NewQuerySourceWithPolicy(args[0], policy)
		if err != nil {
			return nil, err
		}

		walker, path, root, cache, err := c.openPathSource(args[1], policy)
		if err != nil {
			_ = query.AsReadCloser().Close()
			return nil, err
		}
		return &Sources{
			Query:     query,
			Path:      walker,
			path:      path,
			root:      root,
			rootCache: cache,
		}, nil
	default:
		return nil, fmt.Errorf("%w: invalid query, path, index", ErrInvalidSource)
	}
}
