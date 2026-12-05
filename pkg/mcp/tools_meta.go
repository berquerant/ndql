package mcp

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/parse"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const defaultDryrunMaxBytes int64 = 4 << 20

type limitedWriter struct {
	buf      bytes.Buffer
	limit    int64
	exceeded bool
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.exceeded || (w.limit > 0 && int64(w.buf.Len())+int64(len(p)) > w.limit) {
		w.exceeded = true
		return 0, fmt.Errorf("%w: dryrun AST output exceeded %d bytes", capabilities.ErrLimitExceeded, w.limit)
	}
	return w.buf.Write(p)
}

// DryrunInput defines the arguments for the ndql_dryrun tool.
type DryrunInput struct {
	Query   string `json:"query" jsonschema:"ndql SQL query to parse into an AST"`
	Verbose bool   `json:"verbose,omitempty" jsonschema:"emit verbose AST nodes when true"`
}

// DryrunOutput is the structured output of ndql_dryrun.
type DryrunOutput struct {
	AST string `json:"ast" jsonschema:"dumped SQL abstract syntax tree"`
}

// ExplainInput defines the arguments for the ndql_explain tool.
type ExplainInput struct {
	Key string `json:"key,omitempty" jsonschema:"documentation key (omit to list available keys)"`
}

// ExplainOutput is the structured output of ndql_explain.
type ExplainOutput struct {
	Key     string   `json:"key,omitempty" jsonschema:"requested documentation key"`
	Content string   `json:"content,omitempty" jsonschema:"documentation content for key"`
	Keys    []string `json:"keys,omitempty" jsonschema:"available documentation keys when key is omitted"`
}

// PolicyInput is an empty input struct for ndql_policy.
type PolicyInput struct{}

// PolicyLimitsOutput exposes the active startup resource limits.
type PolicyLimitsOutput struct {
	MaxDepth        int    `json:"max_depth"`
	MaxWalkEntries  int    `json:"max_walk_entries"`
	MaxOutputRows   int    `json:"max_output_rows"`
	MaxOutputBytes  int64  `json:"max_output_bytes"`
	MaxFileSize     int64  `json:"max_file_size"`
	MaxFanoutPerRow int    `json:"max_fanout_per_row"`
	Timeout         string `json:"timeout"`
	MaxConcurrency  int    `json:"max_concurrency"`
}

// PolicyOutput exposes the sanitized startup security policy ceiling without host paths.
type PolicyOutput struct {
	Profile            string             `json:"profile"`
	Version            string             `json:"version"`
	Capabilities       string             `json:"capabilities"`
	AllowedFuncs       []string           `json:"allowed_funcs,omitempty"`
	ContentReadEnabled bool               `json:"content_read_enabled"`
	EmitRelativePaths  bool               `json:"emit_relative_paths"`
	SkipBinary         bool               `json:"skip_binary"`
	PathInclude        []string           `json:"path_include,omitempty"`
	PathExclude        []string           `json:"path_exclude,omitempty"`
	EnabledTools       []string           `json:"enabled_tools"`
	Limits             PolicyLimitsOutput `json:"limits"`
}

func (s *Server) handleDryrun(_ context.Context, _ *mcp.CallToolRequest, in DryrunInput) (*mcp.CallToolResult, DryrunOutput, error) {
	query, err := validateQueryText(in.Query)
	if err != nil {
		return nil, DryrunOutput{}, err
	}
	parsed, err := parse.NewSQLParser().Parse(query)
	if err != nil {
		return nil, DryrunOutput{}, err
	}
	mode := parse.DumpModeText
	if in.Verbose {
		mode = parse.DumpModeVerbose
	}
	maxBytes := s.ceiling.Limits.MaxOutputBytes
	if maxBytes <= 0 {
		maxBytes = defaultDryrunMaxBytes
	}
	w := &limitedWriter{limit: maxBytes}
	for _, n := range parsed.Nodes {
		parse.Dump(w, n, "|", mode)
		if w.exceeded {
			return nil, DryrunOutput{}, fmt.Errorf("%w: dryrun AST output exceeded %d bytes", capabilities.ErrLimitExceeded, maxBytes)
		}
	}
	return nil, DryrunOutput{AST: w.buf.String()}, nil
}

func (s *Server) handleExplain(_ context.Context, _ *mcp.CallToolRequest, in ExplainInput) (*mcp.CallToolResult, ExplainOutput, error) {
	if s.docs == nil {
		return nil, ExplainOutput{}, fmt.Errorf("embedded documentation is not configured")
	}
	key := strings.TrimSpace(in.Key)
	if key == "" {
		return nil, ExplainOutput{Keys: s.docs.Keys()}, nil
	}
	doc, ok := s.docs.Get(key)
	if !ok {
		return nil, ExplainOutput{}, fmt.Errorf("documentation key %q not found", key)
	}
	return nil, ExplainOutput{Key: key, Content: fmt.Sprint(doc)}, nil
}

func (s *Server) handlePolicy(_ context.Context, _ *mcp.CallToolRequest, _ PolicyInput) (*mcp.CallToolResult, PolicyOutput, error) {
	var allowedFuncs []string
	for fn := range s.ceiling.AllowedFuncs {
		allowedFuncs = append(allowedFuncs, fn)
	}
	slices.Sort(allowedFuncs)

	var maxFileSize int64
	if !s.ceiling.Content.DenyRead {
		maxFileSize = s.ceiling.EffectiveMaxFileSize()
	}
	return nil, PolicyOutput{
		Profile:            s.profile,
		Version:            s.version,
		Capabilities:       s.ceiling.Caps.String(),
		AllowedFuncs:       allowedFuncs,
		ContentReadEnabled: !s.ceiling.Content.DenyRead,
		EmitRelativePaths:  s.ceiling.Path.EmitRelativePaths,
		SkipBinary:         s.ceiling.Content.SkipBinary,
		PathInclude:        slices.Clone(s.ceiling.Path.IncludePatterns),
		PathExclude:        slices.Clone(s.ceiling.Path.ExcludePatterns),
		EnabledTools:       s.EnabledTools(),
		Limits: PolicyLimitsOutput{
			MaxDepth:        s.ceiling.Limits.MaxDepth,
			MaxWalkEntries:  s.ceiling.Limits.MaxWalkEntries,
			MaxOutputRows:   s.ceiling.Limits.MaxOutputRows,
			MaxOutputBytes:  s.ceiling.Limits.MaxOutputBytes,
			MaxFileSize:     maxFileSize,
			MaxFanoutPerRow: s.ceiling.Limits.MaxFanoutPerRow,
			Timeout:         s.ceiling.Limits.Timeout.String(),
			MaxConcurrency:  s.ceiling.Limits.MaxConcurrency,
		},
	}, nil
}
