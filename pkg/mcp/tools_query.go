package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/config"
	"github.com/berquerant/ndql/pkg/run"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// QueryInput defines the arguments for the ndql_query tool.
// Callers cannot supply capabilities, unsafe flags, or host root paths; optional
// filters and budgets can only monotonically narrow the startup ceiling.
type QueryInput struct {
	Query       string   `json:"query" jsonschema:"ndql SQL SELECT query to execute"`
	Path        string   `json:"path,omitempty" jsonschema:"optional relative subdirectory under the server root (default '.')"`
	PathInclude []string `json:"path_include,omitempty" jsonschema:"optional allowlist regexes further narrowing root-relative paths"`
	PathExclude []string `json:"path_exclude,omitempty" jsonschema:"optional denylist regexes further excluding root-relative paths"`
	MaxDepth    int      `json:"max_depth,omitempty" jsonschema:"optional maximum directory depth (clamped to server ceiling)"`
	MaxRows     int      `json:"max_rows,omitempty" jsonschema:"optional maximum output rows (clamped to server ceiling)"`
	MaxFileSize int64    `json:"max_file_size,omitempty" jsonschema:"optional maximum readable file size in bytes for grep (clamped to server ceiling)"`
	Timeout     string   `json:"timeout,omitempty" jsonschema:"optional Go duration timeout such as '5s' (clamped to server ceiling)"`
	Raw         bool     `json:"raw,omitempty" jsonschema:"emit raw internal column keys when true"`
}

// ListInput defines the arguments for the ndql_list tool.
type ListInput struct {
	Path        string   `json:"path,omitempty" jsonschema:"optional relative subdirectory under the server root (default '.')"`
	PathInclude []string `json:"path_include,omitempty" jsonschema:"optional allowlist regexes further narrowing root-relative paths"`
	PathExclude []string `json:"path_exclude,omitempty" jsonschema:"optional denylist regexes further excluding root-relative paths"`
	MaxDepth    int      `json:"max_depth,omitempty" jsonschema:"optional maximum directory depth (clamped to server ceiling)"`
	MaxRows     int      `json:"max_rows,omitempty" jsonschema:"optional maximum output rows (clamped to server ceiling)"`
	Timeout     string   `json:"timeout,omitempty" jsonschema:"optional Go duration timeout such as '5s' (clamped to server ceiling)"`
}

// RowsOutput is the structured JSON output returned by ndql_query and ndql_list.
type RowsOutput struct {
	Rows  []map[string]any `json:"rows" jsonschema:"resulting node rows"`
	Count int              `json:"count" jsonschema:"number of returned rows"`
}

func (s *Server) handleQuery(ctx context.Context, _ *mcp.CallToolRequest, in QueryInput) (_ *mcp.CallToolResult, _ RowsOutput, retErr error) {
	defer func() {
		if r := recover(); r != nil {
			retErr = fmt.Errorf("internal query error")
		}
	}()
	query, err := validateSingleStatementQuery(in.Query)
	if err != nil {
		return nil, RowsOutput{}, err
	}
	effective, subdir, err := narrowPolicy(s.ceiling, capabilities.CapMCPAllowed, false, narrowParams{
		Path:        in.Path,
		PathInclude: in.PathInclude,
		PathExclude: in.PathExclude,
		MaxDepth:    in.MaxDepth,
		MaxRows:     in.MaxRows,
		MaxFileSize: in.MaxFileSize,
		Timeout:     in.Timeout,
	})
	if err != nil {
		return nil, RowsOutput{}, err
	}

	var buf bytes.Buffer
	cfg := &config.Config{
		Mode:        config.ModeQuery,
		Args:        []string{query, filepath.Join(s.rootDir, subdir)},
		Root:        s.rootDir,
		RawOutput:   in.Raw,
		Allow:       allowSpecsFromPolicy(effective),
		Concurrency: concurrencyFromPolicy(effective),
		BasePolicy:  &effective,
		Stdout:      &buf,
		Stderr:      io.Discard,
	}
	if err := run.Main(ctx, cfg); err != nil {
		return nil, RowsOutput{}, sanitizeError(err, s.rootDir, s.evalRootDir)
	}
	rows, err := decodeNDJSONRows(&buf)
	if err != nil {
		return nil, RowsOutput{}, err
	}
	return nil, RowsOutput{Rows: rows, Count: len(rows)}, nil
}

func (s *Server) handleList(ctx context.Context, _ *mcp.CallToolRequest, in ListInput) (_ *mcp.CallToolResult, _ RowsOutput, retErr error) {
	defer func() {
		if r := recover(); r != nil {
			retErr = fmt.Errorf("internal list error")
		}
	}()
	effective, subdir, err := narrowPolicy(s.ceiling, capabilities.CapMCPAllowed, true, narrowParams{
		Path:        in.Path,
		PathInclude: in.PathInclude,
		PathExclude: in.PathExclude,
		MaxDepth:    in.MaxDepth,
		MaxRows:     in.MaxRows,
		Timeout:     in.Timeout,
	})
	if err != nil {
		return nil, RowsOutput{}, err
	}

	var buf bytes.Buffer
	cfg := &config.Config{
		Mode:       config.ModeList,
		Args:       []string{filepath.Join(s.rootDir, subdir)},
		Root:       s.rootDir,
		Allow:      allowSpecsFromPolicy(effective),
		BasePolicy: &effective,
		Stdout:     &buf,
		Stderr:     io.Discard,
	}
	if err := run.Main(ctx, cfg); err != nil {
		return nil, RowsOutput{}, sanitizeError(err, s.rootDir, s.evalRootDir)
	}
	rows, err := decodeNDJSONRows(&buf)
	if err != nil {
		return nil, RowsOutput{}, err
	}
	return nil, RowsOutput{Rows: rows, Count: len(rows)}, nil
}

func concurrencyFromPolicy(p capabilities.Policy) uint {
	if p.Limits.MaxConcurrency > 0 {
		return uint(p.Limits.MaxConcurrency)
	}
	return 1
}

func allowSpecsFromPolicy(p capabilities.Policy) []string {
	var specs []string
	if p.Caps != capabilities.CapNone {
		specs = append(specs, p.Caps.String())
	}
	for fn := range p.AllowedFuncs {
		specs = append(specs, "func:"+fn)
	}
	return specs
}

func decodeNDJSONRows(r io.Reader) ([]map[string]any, error) {
	rows := make([]map[string]any, 0)
	dec := json.NewDecoder(r)
	for {
		var row map[string]any
		if err := dec.Decode(&row); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("failed to decode ndql output row: %w", err)
		}
		rows = append(rows, row)
	}
	return rows, nil
}
