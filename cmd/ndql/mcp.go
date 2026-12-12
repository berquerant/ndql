package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/logx"
	ndqlmcp "github.com/berquerant/ndql/pkg/mcp"
	"github.com/berquerant/ndql/pkg/util"
	"github.com/berquerant/ndql/version"
	"github.com/berquerant/structconfig"
	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

type mcpFlags struct {
	Debug          bool          `name:"debug" usage:"enable debug logs (written to stderr)"`
	Trace          bool          `name:"trace" usage:"enable trace logs (written to stderr)"`
	Quiet          bool          `name:"quiet" short:"q" usage:"quiet logs except errors"`
	Root           string        `name:"root" usage:"root directory to confine all MCP operations (required)"`
	Profile        string        `name:"profile" default:"metadata" usage:"security profile ceiling: metadata (metadata-only) or search (metadata + confined grep)"`
	Allow          []string      `name:"allow" usage:"allow additional safe MCP capabilities (hidden, symlinks, sensitive, ignored; fs/env/exec/delay and restricted func:<name> are forbidden)"`
	PathInclude    []string      `name:"path-include" usage:"ceiling allowlist regex for root-relative paths (repeatable)"`
	PathExclude    []string      `name:"path-exclude" usage:"ceiling denylist regex for root-relative paths; overrides path-include (repeatable)"`
	MaxDepth       int           `name:"max-depth" usage:"ceiling maximum directory traversal depth (0 uses profile default)"`
	MaxWalkEntries int           `name:"max-walk-entries" usage:"ceiling maximum walked entries (0 uses profile default)"`
	MaxRows        int           `name:"max-rows" usage:"ceiling maximum output rows (0 uses profile default)"`
	MaxOutputBytes int64         `name:"max-output-bytes" usage:"ceiling maximum output bytes (0 uses profile default)"`
	MaxFileSize    int64         `name:"max-file-size" usage:"ceiling maximum readable file size in bytes for grep (0 uses profile default)"`
	MaxFanout      int           `name:"max-fanout" usage:"ceiling maximum generated rows per input row (0 uses profile default)"`
	Timeout        time.Duration `name:"timeout" usage:"ceiling maximum query execution duration (0 uses profile default)"`
	MaxConcurrency int           `name:"max-concurrency" usage:"ceiling maximum worker concurrency (0 uses profile default)"`
	Tools          []string      `name:"tools" usage:"comma-separated or repeatable allowlist of MCP tools to expose (empty exposes all built-in tools)"`
}

var mcpCmd = &cobra.Command{
	Use:          "mcp",
	Short:        "Run a least-privilege MCP server over stdio",
	SilenceUsage: true,
	Long: fmt.Sprintf(`Run a least-privilege Model Context Protocol (MCP) server over stdio.

Startup flags establish an immutable maximum permission ceiling that no MCP tool
invocation can exceed. Tool parameters can only monotonically narrow paths and
resource budgets.

## Profiles
- %s (default): metadata-only queries; file content reading (grep) is disabled.
- %s: metadata queries plus confined file-content search (grep).

## Available Tools
- %s

## Examples

Start a metadata-only MCP server confined to the current repository:

    ndql mcp --root .

Start an MCP server with confined grep search and custom row/timeout ceilings:

    ndql mcp --root /path/to/repo --profile search --max-rows 500 --timeout 15s

Expose only the list and explain tools:

    ndql mcp --root . --tools ndql_list,ndql_explain
`, capabilities.ProfileNameMetadata, capabilities.ProfileNameSearch, strings.Join(ndqlmcp.AllToolNames(), "\n- ")),
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		var f mcpFlags
		if err := structconfig.New[mcpFlags]().FromFlags(&f, cmd.Flags()); err != nil {
			return err
		}
		logx.Setup(os.Stderr, f.Debug, f.Trace, f.Quiet)

		srv, err := ndqlmcp.NewServer(ndqlmcp.ServerConfig{
			Root:            f.Root,
			Profile:         f.Profile,
			Allow:           f.Allow,
			PathInclude:     f.PathInclude,
			PathExclude:     f.PathExclude,
			MaxDepth:        f.MaxDepth,
			MaxWalkEntries:  f.MaxWalkEntries,
			MaxOutputRows:   f.MaxRows,
			MaxOutputBytes:  f.MaxOutputBytes,
			MaxFileSize:     f.MaxFileSize,
			MaxFanoutPerRow: f.MaxFanout,
			Timeout:         f.Timeout,
			MaxConcurrency:  f.MaxConcurrency,
			Tools:           f.Tools,
			Docs:            &documentSet,
			Version:         version.Version,
		})
		if err != nil {
			return err
		}
		ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		return srv.Run(ctx, &gomcp.StdioTransport{})
	},
}

func init() {
	rootCmd.AddCommand(mcpCmd)
	util.FailOnError(structconfig.New[mcpFlags]().SetFlags(mcpCmd.Flags()))
}
