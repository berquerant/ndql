package mcp

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/gopkg"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const serverName = "ndql"

// Server wraps an MCP server bound to an immutable startup capabilities.Policy ceiling.
type Server struct {
	mcpServer    *mcp.Server
	ceiling      capabilities.Policy
	profile      string
	rootDir      string
	evalRootDir  string
	enabledTools map[string]struct{}
	docs         *gopkg.DocumentSet
	version      string
}

// NewServer constructs a least-privilege ndql MCP server from cfg.
// It fails closed if --root is missing/invalid, the profile or --allow tokens are
// disallowed, or any policy constraint fails validation.
func NewServer(cfg ServerConfig) (*Server, error) {
	ceiling, cleanRoot, enabledTools, err := cfg.BuildCeiling()
	if err != nil {
		return nil, err
	}
	profile := strings.TrimSpace(cfg.Profile)
	if profile == "" {
		profile = capabilities.ProfileNameMetadata
	}
	version := strings.TrimSpace(cfg.Version)
	if version == "" {
		version = "dev"
	}
	evalRoot, _ := filepath.EvalSymlinks(cleanRoot)

	s := &Server{
		ceiling:      ceiling,
		profile:      strings.ToLower(profile),
		rootDir:      cleanRoot,
		evalRootDir:  evalRoot,
		enabledTools: enabledTools,
		docs:         cfg.Docs,
		version:      version,
	}
	s.mcpServer = mcp.NewServer(
		&mcp.Implementation{
			Name:    serverName,
			Version: version,
		},
		&mcp.ServerOptions{
			Instructions: s.buildInstructions(),
		},
	)
	s.registerTools()
	return s, nil
}

// Ceiling returns a deep copy of the immutable startup policy ceiling.
func (s *Server) Ceiling() capabilities.Policy {
	return s.ceiling.Clone()
}

// EnabledTools returns the sorted list of enabled MCP tool names.
func (s *Server) EnabledTools() []string {
	out := make([]string, 0, len(s.enabledTools))
	for name := range s.enabledTools {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

// MCPServer returns the underlying SDK server instance (for testing or custom transports).
func (s *Server) MCPServer() *mcp.Server {
	return s.mcpServer
}

// Run serves MCP requests over transport until ctx is canceled or the client disconnects.
func (s *Server) Run(ctx context.Context, transport mcp.Transport) error {
	return s.mcpServer.Run(ctx, transport)
}

func (s *Server) isToolEnabled(name string) bool {
	_, ok := s.enabledTools[name]
	return ok
}

func (s *Server) buildInstructions() string {
	mode := "metadata-only (file content reading disabled)"
	if !s.ceiling.Content.DenyRead {
		mode = "metadata and confined file-content search (grep enabled)"
	}
	return "ndql MCP server confined to a single root directory in " + mode +
		". Use ndql_explain to inspect SQL syntax, columns, and functions, and ndql_policy to inspect active security limits."
}

func readOnlyAnnotations(title string) *mcp.ToolAnnotations {
	f := false
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    true,
		DestructiveHint: &f,
		IdempotentHint:  true,
		OpenWorldHint:   &f,
	}
}

func (s *Server) registerTools() {
	if s.isToolEnabled(ToolQuery) {
		mcp.AddTool(s.mcpServer, &mcp.Tool{
			Name:        ToolQuery,
			Description: "Run a read-only ndql SQL query confined to the server root directory. Parameters can only narrow the server's startup security policy.",
			Annotations: readOnlyAnnotations("Run ndql SQL query"),
		}, s.handleQuery)
	}
	if s.isToolEnabled(ToolList) {
		mcp.AddTool(s.mcpServer, &mcp.Tool{
			Name:        ToolList,
			Description: "List file metadata entries under the server root directory (metadata-only; never reads file contents).",
			Annotations: readOnlyAnnotations("List file metadata"),
		}, s.handleList)
	}
	if s.isToolEnabled(ToolDryrun) {
		mcp.AddTool(s.mcpServer, &mcp.Tool{
			Name:        ToolDryrun,
			Description: "Parse an ndql SQL query and return its AST without accessing the filesystem.",
			Annotations: readOnlyAnnotations("Parse ndql SQL AST"),
		}, s.handleDryrun)
	}
	if s.isToolEnabled(ToolExplain) {
		mcp.AddTool(s.mcpServer, &mcp.Tool{
			Name:        ToolExplain,
			Description: "Read embedded ndql reference documentation (columns, syntax, functions). Omit key to list available documentation keys.",
			Annotations: readOnlyAnnotations("Explain ndql documentation"),
		}, s.handleExplain)
	}
	if s.isToolEnabled(ToolPolicy) {
		mcp.AddTool(s.mcpServer, &mcp.Tool{
			Name:        ToolPolicy,
			Description: "Inspect the active startup security policy ceiling, enabled tools, and resource budgets (host root path is redacted).",
			Annotations: readOnlyAnnotations("Inspect MCP security policy"),
		}, s.handlePolicy)
	}
}
