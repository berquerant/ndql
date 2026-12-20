package config

import (
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/logx"
	"github.com/berquerant/ndql/pkg/tree"
)

type Config struct {
	Debug       bool `name:"debug" usage:"enable debug logs"`
	Trace       bool `name:"trace" usage:"enable trace logs"`
	Verbose     bool `name:"verbose" short:"v" usage:"enable verbose output"`
	Quiet       bool `name:"quiet" short:"q" usage:"quiet logs except errors"`
	Concurrency uint `name:"concurrency" short:"c" usage:"maximum number of goroutines to process query, 0 means 1"`

	Index       string        `name:"index" short:"i" usage:"NDJSON index source (@stdin, @-, or @FILENAME); exclusive with PATH"`
	Root        string        `name:"root" usage:"confine filesystem walking, stat, and grep to the specified directory"`
	RawOutput   bool          `name:"raw" usage:"enable raw output"`
	Allow       []string      `name:"allow" usage:"allow capabilities in safe mode (fs, env, exec, delay, hidden, symlinks, sensitive, ignored, all, or func:<name>)"`
	Unsafe      bool          `name:"unsafe" usage:"disable safe mode restrictions (equivalent to --allow all)"`
	PathInclude []string      `name:"path-include" usage:"allowlist regex for root-relative paths (repeatable)"`
	PathExclude []string      `name:"path-exclude" usage:"denylist regex for root-relative paths; overrides path-include (repeatable)"`
	MaxDepth    int           `name:"max-depth" usage:"maximum directory traversal depth (0 means unlimited)"`
	MaxFileSize int64         `name:"max-file-size" usage:"maximum readable file size in bytes for grep (0 means safe-mode default, <0 means unlimited)"`
	MaxRows     int           `name:"max-rows" usage:"maximum number of output rows (0 means unlimited)"`
	Timeout     time.Duration `name:"timeout" usage:"maximum execution duration (0 means unlimited)"`

	// BasePolicy, when non-nil, acts as an immutable ceiling (e.g. for an MCP server)
	// that CLI/request fields can only monotonically narrow via Policy.Narrow.
	BasePolicy *capabilities.Policy `name:"-"`

	Mode  Mode     `name:"-"`
	Query string   `name:"-"`
	Path  string   `name:"-"`
	Args  []string `name:"-"`

	Stdout  io.Writer `name:"-"`
	Stderr  io.Writer `name:"-"`
	Sources *Sources  `name:"-"`
}

func (c *Config) Close() error {
	if c == nil {
		return nil
	}
	if x := c.Sources; x != nil {
		return x.Close()
	}
	return nil
}

// Policy builds and validates a capabilities.Policy from CLI flags (and BasePolicy if set).
func (c Config) Policy() (capabilities.Policy, error) {
	p, err := tree.ParsePolicy(c.Allow)
	if err != nil {
		return capabilities.Policy{}, err
	}
	if c.Unsafe {
		p.Caps |= capabilities.CapAll
	}
	p.Path.IncludePatterns = c.PathInclude
	p.Path.ExcludePatterns = c.PathExclude
	p.Content.MaxFileSize = c.MaxFileSize
	p.Limits.MaxDepth = c.MaxDepth
	p.Limits.MaxOutputRows = c.MaxRows
	p.Limits.Timeout = c.Timeout

	if err := p.Validate(); err != nil {
		return capabilities.Policy{}, err
	}
	if c.BasePolicy != nil {
		p = c.BasePolicy.Narrow(p)
		if err := p.Validate(); err != nil {
			return capabilities.Policy{}, err
		}
	}
	return p, nil
}

func (c Config) SetupLogger() {
	logx.Setup(c.Stderr, c.Debug, c.Trace, c.Quiet)
}

func (c *Config) SetupQuery() error {
	slog.Debug("Setup query")
	if s := c.Sources; s != nil {
		if q := s.Query; q != nil {
			b, err := q.ReadAll()
			if err != nil {
				return fmt.Errorf("%w: failed to read query", err)
			}
			c.Query = string(b)
		}
	}
	slog.Debug("Query", slog.String("query", c.Query))
	return nil
}
