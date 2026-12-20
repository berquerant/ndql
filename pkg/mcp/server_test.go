package mcp_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/gopkg"
	ndqlmcp "github.com/berquerant/ndql/pkg/mcp"
	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestWorkspace(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"README.md":         "hello ndql\n",
		"src/main.go":       "package main\nfunc main() {}\n",
		"src/secret.txt":    "internal-token=123\n",
		"src/deep/leaf.txt": "deep-leaf\n",
		".env":              "API_KEY=supersecret\n",
		".hidden/note.txt":  "hidden-note\n",
		"id_rsa":            "PRIVATE KEY\n",
	}
	for rel, content := range files {
		full := filepath.Join(root, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o750))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o600))
	}
	return root
}

func startInMemoryClient(t *testing.T, cfg ndqlmcp.ServerConfig) (*gomcp.ClientSession, func()) {
	t.Helper()
	srv, err := ndqlmcp.NewServer(cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	serverTransport, clientTransport := gomcp.NewInMemoryTransports()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Run(ctx, serverTransport)
	}()

	client := gomcp.NewClient(&gomcp.Implementation{Name: "test-client", Version: "v0.0.1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)

	cleanup := func() {
		_ = session.Close()
		cancel()
		err := <-errCh
		_ = err
	}
	return session, cleanup
}

func decodeStructured[T any](t *testing.T, res *gomcp.CallToolResult) T {
	t.Helper()
	if res.IsError {
		var msgs []string
		for _, c := range res.Content {
			if tc, ok := c.(*gomcp.TextContent); ok {
				msgs = append(msgs, tc.Text)
			}
		}
		require.False(t, res.IsError, "unexpected tool error: %v", msgs)
	}
	raw, err := json.Marshal(res.StructuredContent)
	require.NoError(t, err)
	var out T
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

func TestMCPServerListToolsAndMetadata(t *testing.T) {
	root := setupTestWorkspace(t)
	docs := gopkg.NewDocumentSet(
		&gopkg.Document{Title: "Syntax", Path: "syntax", Text: "SQL syntax guide"},
	)

	session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{
		Root:    root,
		Docs:    docs,
		Version: "v1.2.3",
	})
	defer cleanup()

	ctx := context.Background()

	t.Run("registers all 5 tools with read-only annotations", func(t *testing.T) {
		listed, err := session.ListTools(ctx, &gomcp.ListToolsParams{})
		require.NoError(t, err)
		require.Len(t, listed.Tools, 5)
		for _, tool := range listed.Tools {
			require.NotNil(t, tool.Annotations, "tool=%s", tool.Name)
			assert.True(t, tool.Annotations.ReadOnlyHint, "tool=%s", tool.Name)
			assert.True(t, tool.Annotations.IdempotentHint, "tool=%s", tool.Name)
			require.NotNil(t, tool.Annotations.DestructiveHint)
			assert.False(t, *tool.Annotations.DestructiveHint)
			require.NotNil(t, tool.Annotations.OpenWorldHint)
			assert.False(t, *tool.Annotations.OpenWorldHint)
		}
	})

	t.Run("ndql_policy redacts host root path", func(t *testing.T) {
		res, err := session.CallTool(ctx, &gomcp.CallToolParams{Name: ndqlmcp.ToolPolicy})
		require.NoError(t, err)
		out := decodeStructured[ndqlmcp.PolicyOutput](t, res)
		assert.Equal(t, capabilities.ProfileNameMetadata, out.Profile)
		assert.Equal(t, "v1.2.3", out.Version)
		assert.False(t, out.ContentReadEnabled)
		assert.Equal(t, int64(0), out.Limits.MaxFileSize)
		assert.True(t, out.EmitRelativePaths)

		raw, err := json.Marshal(out)
		require.NoError(t, err)
		assert.NotContains(t, string(raw), root)
	})

	t.Run("ndql_explain lists keys and returns content", func(t *testing.T) {
		res, err := session.CallTool(ctx, &gomcp.CallToolParams{Name: ndqlmcp.ToolExplain})
		require.NoError(t, err)
		listOut := decodeStructured[ndqlmcp.ExplainOutput](t, res)
		assert.Equal(t, []string{"syntax"}, listOut.Keys)

		res, err = session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolExplain,
			Arguments: map[string]any{"key": "syntax"},
		})
		require.NoError(t, err)
		docOut := decodeStructured[ndqlmcp.ExplainOutput](t, res)
		assert.Equal(t, "syntax", docOut.Key)
		assert.Contains(t, docOut.Content, "SQL syntax guide")
	})

	t.Run("ndql_dryrun parses SQL AST without touching filesystem", func(t *testing.T) {
		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolDryrun,
			Arguments: map[string]any{"query": "select path where not is_dir"},
		})
		require.NoError(t, err)
		out := decodeStructured[ndqlmcp.DryrunOutput](t, res)
		assert.NotEmpty(t, out.AST)
	})
}

func TestMCPServerQueryAndListProfiles(t *testing.T) {
	root := setupTestWorkspace(t)
	ctx := context.Background()

	t.Run("metadata profile lists root-relative paths and blocks grep/exec/env", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{Root: root})
		defer cleanup()

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolQuery,
			Arguments: map[string]any{"query": "select path where not is_dir"},
		})
		require.NoError(t, err)
		out := decodeStructured[ndqlmcp.RowsOutput](t, res)
		paths := collectPaths(out.Rows)
		assert.Contains(t, paths, "README.md")
		assert.Contains(t, paths, "src/main.go")
		assert.NotContains(t, paths, ".env")
		assert.NotContains(t, paths, ".hidden/note.txt")
		assert.NotContains(t, paths, "id_rsa")
		for _, p := range paths {
			assert.NotContains(t, p, root, "must not leak host root path")
		}

		// Content reading (grep) and unsafe functions must be denied in metadata profile.
		for _, q := range []string{
			`select grep("hello", "m=$0") where not is_dir`,
			`select sh("echo pwned") where not is_dir`,
			`select env("HOME") where not is_dir`,
			`select sleep(1) where not is_dir`,
		} {
			res, err := session.CallTool(ctx, &gomcp.CallToolParams{
				Name:      ndqlmcp.ToolQuery,
				Arguments: map[string]any{"query": q},
			})
			require.NoError(t, err)
			assert.True(t, res.IsError, "query should be denied: %s", q)
		}
	})

	t.Run("search profile enables confined grep while blocking sensitive files and path forgery", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{
			Root:    root,
			Profile: capabilities.ProfileNameSearch,
		})
		defer cleanup()

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolQuery,
			Arguments: map[string]any{"query": `select path, name from (select grep("func (?P<name>[a-z]+)", "name=$name") where not is_dir)`},
		})
		require.NoError(t, err)
		out := decodeStructured[ndqlmcp.RowsOutput](t, res)
		require.Equal(t, 1, out.Count)
		assert.Equal(t, "src/main.go", out.Rows[0]["path"])
		assert.Equal(t, "main", out.Rows[0]["name"])

		// Subquery path forgery targeting .env must not return secret content.
		res, err = session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolQuery,
			Arguments: map[string]any{"query": `select grep("supersecret", "m=$0") from (select ".env" as path where path = "README.md")`},
		})
		require.NoError(t, err)
		if !res.IsError {
			forged := decodeStructured[ndqlmcp.RowsOutput](t, res)
			assert.Equal(t, 0, forged.Count)
		}
	})

	t.Run("operator --allow hidden is preserved and --tools limits exposure", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{
			Root:  root,
			Allow: []string{"hidden"},
			Tools: []string{ndqlmcp.ToolList},
		})
		defer cleanup()

		listed, err := session.ListTools(ctx, &gomcp.ListToolsParams{})
		require.NoError(t, err)
		require.Len(t, listed.Tools, 1)
		assert.Equal(t, ndqlmcp.ToolList, listed.Tools[0].Name)

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolList,
			Arguments: map[string]any{},
		})
		require.NoError(t, err)
		out := decodeStructured[ndqlmcp.RowsOutput](t, res)
		paths := collectPaths(out.Rows)
		assert.Contains(t, paths, ".hidden/note.txt")
		assert.NotContains(t, paths, ".env", "sensitive denylist still blocks .env without --allow sensitive")
	})
}

func collectPaths(rows []map[string]any) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if p, ok := r["path"].(string); ok {
			out = append(out, p)
		}
	}
	return out
}
