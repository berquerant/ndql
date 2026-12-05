package run_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/ndql/pkg/config"
	"github.com/berquerant/ndql/pkg/iox"
	"github.com/berquerant/ndql/pkg/run"
	"github.com/berquerant/ndql/pkg/tree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runConfig(t *testing.T, c *config.Config) (string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	c.Quiet = true
	c.SetupLogger()
	err := run.Main(context.Background(), c)
	return stdout.String(), err
}

func TestQuerySafeModeBlocksUnsafe(t *testing.T) {
	t.Setenv("NDQL_E2E_SECRET", "hidden_value")

	outside := t.TempDir()
	secretFile := filepath.Join(outside, "secret.txt")
	require.NoError(t, os.WriteFile(secretFile, []byte("secret=leaked"), 0644))
	markerFile := filepath.Join(outside, "created_by_sh")

	rootDir := t.TempDir()
	insideFile := filepath.Join(rootDir, "inside.txt")
	require.NoError(t, os.WriteFile(insideFile, []byte("greeting=hello"), 0644))

	t.Run("safe mode blocks sh and creates no side effect", func(t *testing.T) {
		_, err := runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Args: []string{fmt.Sprintf(`select sh("touch %s; echo x=1")`, markerFile), rootDir},
		})
		assert.ErrorIs(t, err, tree.ErrUnsafeOperation)
		_, statErr := os.Stat(markerFile)
		assert.True(t, os.IsNotExist(statErr))
	})

	t.Run("safe mode blocks lua, env, and @file in tmpl/expr", func(t *testing.T) {
		_, err := runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Args: []string{`select lua("function f(n) return 'x=1' end", "f")`, rootDir},
		})
		assert.ErrorIs(t, err, tree.ErrUnsafeOperation)

		_, err = runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Args: []string{`select env("NDQL_E2E_SECRET")`, rootDir},
		})
		assert.ErrorIs(t, err, tree.ErrUnsafeOperation)

		_, err = runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Args: []string{fmt.Sprintf(`select tmpl("@%s")`, secretFile), rootDir},
		})
		assert.ErrorIs(t, err, tree.ErrUnsafeOperation)

		_, err = runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Args: []string{fmt.Sprintf(`select expr("@%s")`, secretFile), rootDir},
		})
		assert.ErrorIs(t, err, tree.ErrUnsafeOperation)
	})
}

func TestQuerySafeModeConfinementAndUnsafeFlag(t *testing.T) {
	t.Setenv("NDQL_E2E_SECRET", "hidden_value")

	outside := t.TempDir()
	secretFile := filepath.Join(outside, "secret.txt")
	require.NoError(t, os.WriteFile(secretFile, []byte("secret=leaked"), 0644))

	rootDir := t.TempDir()
	insideFile := filepath.Join(rootDir, "inside.txt")
	require.NoError(t, os.WriteFile(insideFile, []byte("greeting=hello"), 0644))
	require.NoError(t, os.Symlink(secretFile, filepath.Join(rootDir, "escape.txt")))

	t.Run("safe mode skips escaping symlink and allows root-confined grep", func(t *testing.T) {
		out, err := runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Args: []string{`select grep("greeting=(?P<g>.+)", "g=$g") where not is_dir`, rootDir},
		})
		require.NoError(t, err)
		assert.Contains(t, out, `"g":"hello"`)
		assert.NotContains(t, out, "leaked")
		assert.NotContains(t, out, "escape.txt")
	})

	t.Run("safe mode blocks AS path grep forgery", func(t *testing.T) {
		out, err := runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Args: []string{
				fmt.Sprintf(`select grep("(?P<k>.+)=(?P<v>.+)", "$k=$v") from (select "%s" as path)`, secretFile),
				rootDir,
			},
		})
		require.NoError(t, err)
		assert.Empty(t, strings.TrimSpace(out))
	})

	t.Run("safe mode blocks grep with --index", func(t *testing.T) {
		indexFile := filepath.Join(outside, "index.jsonl")
		row, err := json.Marshal(map[string]any{"path": secretFile})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(indexFile, append(row, '\n'), 0644))

		_, err = runConfig(t, &config.Config{
			Mode:  config.ModeQuery,
			Index: "@" + indexFile,
			Args:  []string{`select grep("(?P<k>.+)=(?P<v>.+)", "$k=$v")`},
		})
		assert.ErrorIs(t, err, tree.ErrUnsafeOperation)
	})

	t.Run("safe mode list with @file skips host os.Stat", func(t *testing.T) {
		listFile := filepath.Join(outside, "paths.txt")
		require.NoError(t, os.WriteFile(listFile, []byte(secretFile+"\n"), 0644))

		out, err := runConfig(t, &config.Config{
			Mode: config.ModeList,
			Args: []string{"@" + listFile},
		})
		require.NoError(t, err)
		var got map[string]any
		require.NoError(t, json.Unmarshal([]byte(strings.TrimSpace(out)), &got))
		assert.Equal(t, secretFile, got["path"])
		assert.Equal(t, float64(0), got["size"])
	})

	t.Run("--unsafe allows sh and env", func(t *testing.T) {
		out, err := runConfig(t, &config.Config{
			Mode:   config.ModeQuery,
			Unsafe: true,
			Args:   []string{`select env("NDQL_E2E_SECRET") as s where not is_dir`, insideFile},
		})
		require.NoError(t, err)
		assert.Contains(t, out, `"s":"hidden_value"`)
	})
}

func TestQueryRootFlagConfinement(t *testing.T) {
	outside := t.TempDir()
	secretFile := filepath.Join(outside, "secret.txt")
	require.NoError(t, os.WriteFile(secretFile, []byte("secret=leaked"), 0644))

	rootDir := t.TempDir()
	subDir := filepath.Join(rootDir, "sub")
	require.NoError(t, os.MkdirAll(subDir, 0755))
	insideFile := filepath.Join(subDir, "inside.txt")
	require.NoError(t, os.WriteFile(insideFile, []byte("greeting=hello"), 0644))
	require.NoError(t, os.Symlink(secretFile, filepath.Join(rootDir, "escape.txt")))

	t.Run("query with @file path list and --root enables stat and confined grep", func(t *testing.T) {
		listFile := filepath.Join(outside, "paths.txt")
		lines := strings.Join([]string{"sub/inside.txt", "escape.txt", secretFile}, "\n") + "\n"
		require.NoError(t, os.WriteFile(listFile, []byte(lines), 0644))

		out, err := runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Root: rootDir,
			Args: []string{`select path, size, g from (select grep("greeting=(?P<g>.+)", "g=$g") where not is_dir and size > 0)`, "@" + listFile},
		})
		require.NoError(t, err)
		assert.Contains(t, out, `"g":"hello"`)
		assert.NotContains(t, out, "leaked")
		assert.NotContains(t, out, "escape.txt")
	})

	t.Run("query with --index and --root enables confined grep and blocks forged path", func(t *testing.T) {
		indexFile := filepath.Join(outside, "index.jsonl")
		row1, err := json.Marshal(map[string]any{"path": insideFile})
		require.NoError(t, err)
		row2, err := json.Marshal(map[string]any{"path": secretFile})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(indexFile, append(append(row1, '\n'), append(row2, '\n')...), 0644))

		out, err := runConfig(t, &config.Config{
			Mode:  config.ModeQuery,
			Index: "@" + indexFile,
			Root:  rootDir,
			Args:  []string{`select grep("(?P<k>[a-z]+)=(?P<v>.+)", "$k=$v")`},
		})
		require.NoError(t, err)
		assert.Contains(t, out, `"greeting":"hello"`)
		assert.NotContains(t, out, "leaked")
	})

	t.Run("list with @file and --root populates real stat metadata", func(t *testing.T) {
		listFile := filepath.Join(outside, "list_paths.txt")
		require.NoError(t, os.WriteFile(listFile, []byte("sub/inside.txt\n"+secretFile+"\n"), 0644))

		out, err := runConfig(t, &config.Config{
			Mode: config.ModeList,
			Root: rootDir,
			Args: []string{"@" + listFile},
		})
		require.NoError(t, err)
		lines := strings.Split(strings.TrimSpace(out), "\n")
		require.Len(t, lines, 1)
		var got map[string]any
		require.NoError(t, json.Unmarshal([]byte(lines[0]), &got))
		assert.Equal(t, insideFile, got["path"])
		assert.Equal(t, float64(len("greeting=hello")), got["size"])
	})

	t.Run("literal path outside --root fails with ErrPathOutsideRoot", func(t *testing.T) {
		_, err := runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Root: rootDir,
			Args: []string{`select path`, outside},
		})
		assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)
	})

	t.Run("--root pointing to a file fails with ErrInvalidRoot", func(t *testing.T) {
		_, err := runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Root: insideFile,
			Args: []string{`select path`, subDir},
		})
		assert.ErrorIs(t, err, iox.ErrInvalidRoot)
	})
}

func TestQueryAllowCapabilities(t *testing.T) {
	t.Setenv("NDQL_ALLOW_TEST_ENV", "allowed_val")

	outside := t.TempDir()
	secretFile := filepath.Join(outside, "secret.txt")
	require.NoError(t, os.WriteFile(secretFile, []byte("secret=leaked"), 0644))

	rootDir := t.TempDir()
	insideFile := filepath.Join(rootDir, "inside.txt")
	require.NoError(t, os.WriteFile(insideFile, []byte("greeting=hello"), 0644))

	t.Run("--allow env permits env but blocks sh", func(t *testing.T) {
		out, err := runConfig(t, &config.Config{
			Mode:  config.ModeQuery,
			Allow: []string{"env"},
			Args:  []string{`select env("NDQL_ALLOW_TEST_ENV") as v where not is_dir`, insideFile},
		})
		require.NoError(t, err)
		assert.Contains(t, out, `"v":"allowed_val"`)

		_, err = runConfig(t, &config.Config{
			Mode:  config.ModeQuery,
			Allow: []string{"env"},
			Args:  []string{`select sh("echo x=1")`, insideFile},
		})
		assert.ErrorIs(t, err, tree.ErrUnsafeOperation)
	})

	t.Run("--allow delay and --allow func:sleep permit sleep", func(t *testing.T) {
		for _, allow := range [][]string{{"delay"}, {"func:sleep"}} {
			out, err := runConfig(t, &config.Config{
				Mode:  config.ModeQuery,
				Allow: allow,
				Args:  []string{`select sleep(0) as s where not is_dir`, insideFile},
			})
			require.NoError(t, err)
			assert.Contains(t, out, `"s":0`)
		}
	})

	t.Run("--allow fs with --root still confines grep to --root", func(t *testing.T) {
		indexFile := filepath.Join(outside, "index.jsonl")
		row, err := json.Marshal(map[string]any{"path": secretFile})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(indexFile, append(row, '\n'), 0644))

		out, err := runConfig(t, &config.Config{
			Mode:  config.ModeQuery,
			Index: "@" + indexFile,
			Root:  rootDir,
			Allow: []string{"fs"},
			Args:  []string{`select grep("(?P<k>[a-z]+)=(?P<v>.+)", "$k=$v")`},
		})
		require.NoError(t, err)
		assert.Empty(t, strings.TrimSpace(out))
	})

	t.Run("invalid --allow token fails with ErrInvalidCapability", func(t *testing.T) {
		_, err := runConfig(t, &config.Config{
			Mode:  config.ModeQuery,
			Allow: []string{"bogus"},
			Args:  []string{`select path`, insideFile},
		})
		assert.ErrorIs(t, err, tree.ErrInvalidCapability)
	})
}
