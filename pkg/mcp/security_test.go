package mcp_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/ndql/pkg/capabilities"
	ndqlmcp "github.com/berquerant/ndql/pkg/mcp"
	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPAdversarialCeilingEnforcement(t *testing.T) {
	root := setupTestWorkspace(t)
	ctx := context.Background()

	t.Run("caller cannot exceed startup max_rows ceiling", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{
			Root:          root,
			MaxOutputRows: 1,
		})
		defer cleanup()

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name: ndqlmcp.ToolQuery,
			Arguments: map[string]any{
				"query":    "select path where not is_dir",
				"max_rows": 100, // attempts to exceed ceiling=1
			},
		})
		require.NoError(t, err)
		assert.True(t, res.IsError, "exceeding startup max_rows=1 must fail")
	})

	t.Run("caller cannot exceed startup max_depth ceiling", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{
			Root:     root,
			MaxDepth: 2,
		})
		defer cleanup()

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name: ndqlmcp.ToolList,
			Arguments: map[string]any{
				"max_depth": 50, // attempts to exceed ceiling=2
			},
		})
		require.NoError(t, err)
		out := decodeStructured[ndqlmcp.RowsOutput](t, res)
		paths := collectPaths(out.Rows)
		assert.Contains(t, paths, "src/main.go")
		assert.NotContains(t, paths, "src/deep/leaf.txt", "depth 3 file must stay hidden under ceiling max_depth=2")

		// Stepping into subdir src/deep (depth 2) must not reset depth counter and expose depth 3 leaf.txt.
		res, err = session.CallTool(ctx, &gomcp.CallToolParams{
			Name: ndqlmcp.ToolList,
			Arguments: map[string]any{
				"path":      "src/deep",
				"max_depth": 50,
			},
		})
		require.NoError(t, err)
		subOut := decodeStructured[ndqlmcp.RowsOutput](t, res)
		assert.NotContains(t, collectPaths(subOut.Rows), "src/deep/leaf.txt")

		// Directly targeting a depth-3 file must be rejected under max_depth=2.
		res, err = session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolList,
			Arguments: map[string]any{"path": "src/deep/leaf.txt"},
		})
		require.NoError(t, err)
		assert.True(t, res.IsError, "targeting depth-3 file under max_depth=2 must fail")
	})
}

func TestMCPAdversarialQueryAndFilterLimits(t *testing.T) {
	root := setupTestWorkspace(t)
	ctx := context.Background()

	t.Run("rejects multi-statement and oversized SQL queries", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{Root: root})
		defer cleanup()

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolQuery,
			Arguments: map[string]any{"query": "select path; select path"},
		})
		require.NoError(t, err)
		assert.True(t, res.IsError, "multi-statement query must be rejected")

		huge := "select path where path = '" + strings.Repeat("a", 70<<10) + "'"
		res, err = session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolQuery,
			Arguments: map[string]any{"query": huge},
		})
		require.NoError(t, err)
		assert.True(t, res.IsError, "oversized query must be rejected")
	})

	t.Run("caller cannot exceed startup max_file_size ceiling", func(t *testing.T) {
		bigFile := filepath.Join(root, "big.txt")
		require.NoError(t, os.WriteFile(bigFile, []byte(strings.Repeat("a", 64)), 0o600))

		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{
			Root:        root,
			Profile:     capabilities.ProfileNameSearch,
			MaxFileSize: 16,
		})
		defer cleanup()

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name: ndqlmcp.ToolQuery,
			Arguments: map[string]any{
				"query":         `select grep("a", "m=$0") where path = "big.txt"`,
				"max_file_size": 1048576, // attempts to exceed ceiling=16
			},
		})
		require.NoError(t, err)
		assert.True(t, res.IsError, "reading 64-byte file under max_file_size=16 ceiling must fail")
	})

	t.Run("caller cannot widen startup path_include or remove path_exclude", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{
			Root:        root,
			PathInclude: []string{`^src/`},
			PathExclude: []string{`secret`},
		})
		defer cleanup()

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name: ndqlmcp.ToolQuery,
			Arguments: map[string]any{
				"query":        "select path where not is_dir",
				"path_include": []string{`.*`}, // attempts to widen beyond ^src/
			},
		})
		require.NoError(t, err)
		out := decodeStructured[ndqlmcp.RowsOutput](t, res)
		paths := collectPaths(out.Rows)
		assert.Contains(t, paths, "src/main.go")
		assert.NotContains(t, paths, "README.md", "cannot escape startup path_include ^src/")
		assert.NotContains(t, paths, "src/secret.txt", "cannot lift startup path_exclude secret")
	})

	t.Run("rejects negative request limits and invalid timeout", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{Root: root})
		defer cleanup()

		for _, args := range []map[string]any{
			{"query": "select path", "max_rows": -1},
			{"query": "select path", "max_depth": -2},
			{"query": "select path", "max_file_size": -10},
			{"query": "select path", "timeout": "-5s"},
			{"query": "select path", "timeout": "not-a-duration"},
		} {
			res, err := session.CallTool(ctx, &gomcp.CallToolParams{
				Name:      ndqlmcp.ToolQuery,
				Arguments: args,
			})
			require.NoError(t, err)
			assert.True(t, res.IsError, "args=%v should fail", args)
		}
	})
}

func TestMCPAdversarialPathAndSourceInjection(t *testing.T) {
	root := setupTestWorkspace(t)
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "outside.txt")
	require.NoError(t, os.WriteFile(outsideFile, []byte("outside-secret\n"), 0o600))
	require.NoError(t, os.Symlink(outsideFile, filepath.Join(root, "escape_link.txt")))
	require.NoError(t, os.Symlink(filepath.Join(root, ".env"), filepath.Join(root, "public_to_env.txt")))

	ctx := context.Background()

	t.Run("blocks path traversal, absolute paths, and @stdin/@file injection", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{Root: root})
		defer cleanup()

		for _, badPath := range []string{"..", "../", "src/../../etc", "/etc", "@stdin", "@-", "@/etc/passwd"} {
			res, err := session.CallTool(ctx, &gomcp.CallToolParams{
				Name:      ndqlmcp.ToolList,
				Arguments: map[string]any{"path": badPath},
			})
			require.NoError(t, err)
			assert.True(t, res.IsError, "path=%q must be rejected", badPath)
			assertErrorRedactsRoot(t, res, root)
		}

		for _, badQuery := range []string{"", "@stdin", "@-", "@/etc/passwd"} {
			res, err := session.CallTool(ctx, &gomcp.CallToolParams{
				Name:      ndqlmcp.ToolQuery,
				Arguments: map[string]any{"query": badQuery},
			})
			require.NoError(t, err)
			assert.True(t, res.IsError, "query=%q must be rejected", badQuery)

			res, err = session.CallTool(ctx, &gomcp.CallToolParams{
				Name:      ndqlmcp.ToolDryrun,
				Arguments: map[string]any{"query": badQuery},
			})
			require.NoError(t, err)
			assert.True(t, res.IsError, "dryrun query=%q must be rejected", badQuery)
		}
	})

	t.Run("blocks symlink escapes and symlink to .env even when --allow symlinks is set", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{
			Root:    root,
			Profile: capabilities.ProfileNameSearch,
			Allow:   []string{"symlinks"},
		})
		defer cleanup()

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolList,
			Arguments: map[string]any{},
		})
		require.NoError(t, err)
		out := decodeStructured[ndqlmcp.RowsOutput](t, res)
		paths := collectPaths(out.Rows)
		assert.NotContains(t, paths, "escape_link.txt")
		assert.NotContains(t, paths, "public_to_env.txt")
	})

	t.Run("symlinked subdir cannot bypass path_include ceiling", func(t *testing.T) {
		otherDir := filepath.Join(root, "other")
		require.NoError(t, os.MkdirAll(otherDir, 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(otherDir, "outside_scope.txt"), []byte("nope\n"), 0o600))
		require.NoError(t, os.Symlink(otherDir, filepath.Join(root, "src", "link_to_other")))

		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{
			Root:        root,
			Allow:       []string{"symlinks"},
			PathInclude: []string{`^src/`},
		})
		defer cleanup()

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolList,
			Arguments: map[string]any{"path": "src/link_to_other"},
		})
		require.NoError(t, err)
		if !res.IsError {
			out := decodeStructured[ndqlmcp.RowsOutput](t, res)
			for _, p := range collectPaths(out.Rows) {
				assert.NotContains(t, p, "outside_scope.txt")
			}
		}
	})

	t.Run("error responses never leak host root path", func(t *testing.T) {
		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{Root: root})
		defer cleanup()

		res, err := session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolList,
			Arguments: map[string]any{"path": "nonexistent_subdir"},
		})
		require.NoError(t, err)
		assert.True(t, res.IsError)
		assertErrorRedactsRoot(t, res, root)
	})
}

func TestMCPGitignoreEnforcement(t *testing.T) {
	ctx := context.Background()

	t.Run("respects .gitignore by default and allows opt-in via --allow ignored", func(t *testing.T) {
		giRoot := setupTestWorkspace(t)
		require.NoError(t, os.WriteFile(filepath.Join(giRoot, ".gitignore"), []byte("*.log\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(giRoot, "ignored.log"), []byte("secret-log\n"), 0o600))

		session, cleanup := startInMemoryClient(t, ndqlmcp.ServerConfig{
			Root:    giRoot,
			Profile: capabilities.ProfileNameSearch,
		})
		res, err := session.CallTool(ctx, &gomcp.CallToolParams{Name: ndqlmcp.ToolList})
		require.NoError(t, err)
		out := decodeStructured[ndqlmcp.RowsOutput](t, res)
		assert.NotContains(t, collectPaths(out.Rows), "ignored.log")

		// Subquery path forgery targeting gitignored file must not read content.
		res, err = session.CallTool(ctx, &gomcp.CallToolParams{
			Name:      ndqlmcp.ToolQuery,
			Arguments: map[string]any{"query": `select grep("secret-log", "m=$0") from (select "ignored.log" as path where path = "README.md")`},
		})
		require.NoError(t, err)
		if !res.IsError {
			forged := decodeStructured[ndqlmcp.RowsOutput](t, res)
			assert.Equal(t, 0, forged.Count)
		}
		cleanup()

		sessionAllow, cleanupAllow := startInMemoryClient(t, ndqlmcp.ServerConfig{
			Root:  giRoot,
			Allow: []string{"ignored"},
		})
		defer cleanupAllow()
		res, err = sessionAllow.CallTool(ctx, &gomcp.CallToolParams{Name: ndqlmcp.ToolList})
		require.NoError(t, err)
		outAllow := decodeStructured[ndqlmcp.RowsOutput](t, res)
		assert.Contains(t, collectPaths(outAllow.Rows), "ignored.log")
	})
}

func assertErrorRedactsRoot(t *testing.T, res *gomcp.CallToolResult, root string) {
	t.Helper()
	for _, c := range res.Content {
		if tc, ok := c.(*gomcp.TextContent); ok {
			assert.NotContains(t, tc.Text, root, "error text must not leak host root path")
		}
	}
}
