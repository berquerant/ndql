package run_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/config"
	"github.com/berquerant/ndql/pkg/tree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCapabilitiesPathFiltersAndLimitsE2E(t *testing.T) {
	rootDir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(rootDir, ".git"), 0755))
	require.NoError(t, os.MkdirAll(filepath.Join(rootDir, "src", "sub"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, ".git", "config"), []byte("git=1"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, ".env"), []byte("tok=secret"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "cert.pem"), []byte("key=secret"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "src", "main.go"), []byte("ok=main"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "src", "main_test.go"), []byte("ok=test"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "src", "sub", "deep.go"), []byte("ok=deep"), 0644))

	t.Run("default safe mode hides dotfiles and sensitive files", func(t *testing.T) {
		out, err := runConfig(t, &config.Config{
			Mode: config.ModeQuery,
			Args: []string{`select path where not is_dir`, rootDir},
		})
		require.NoError(t, err)
		assert.Contains(t, out, "main.go")
		assert.NotContains(t, out, ".git")
		assert.NotContains(t, out, ".env")
		assert.NotContains(t, out, "cert.pem")
	})

	t.Run("--allow hidden and --allow sensitive opt in explicitly", func(t *testing.T) {
		out, err := runConfig(t, &config.Config{
			Mode:  config.ModeQuery,
			Allow: []string{"hidden", "sensitive"},
			Args:  []string{`select path where not is_dir`, rootDir},
		})
		require.NoError(t, err)
		assert.Contains(t, out, ".env")
		assert.Contains(t, out, "cert.pem")
		assert.Contains(t, out, ".git")
	})

	t.Run("--path-include and --path-exclude filter files with deny precedence", func(t *testing.T) {
		out, err := runConfig(t, &config.Config{
			Mode:        config.ModeQuery,
			PathInclude: []string{`^src/.*\.go$`},
			PathExclude: []string{`_test\.go$`},
			Args:        []string{`select path where not is_dir`, rootDir},
		})
		require.NoError(t, err)
		assert.Contains(t, out, "main.go")
		assert.Contains(t, out, "deep.go")
		assert.NotContains(t, out, "main_test.go")
	})

	t.Run("--max-depth bounds directory traversal", func(t *testing.T) {
		out, err := runConfig(t, &config.Config{
			Mode:     config.ModeQuery,
			MaxDepth: 2,
			Args:     []string{`select path where not is_dir`, rootDir},
		})
		require.NoError(t, err)
		assert.Contains(t, out, "main.go")
		assert.NotContains(t, out, "deep.go")
	})

	t.Run("--max-rows enforces output row budget", func(t *testing.T) {
		_, err := runConfig(t, &config.Config{
			Mode:    config.ModeQuery,
			MaxRows: 1,
			Args:    []string{`select path where not is_dir`, rootDir},
		})
		assert.ErrorIs(t, err, capabilities.ErrLimitExceeded)
	})

	t.Run("--max-file-size blocks oversized files in grep", func(t *testing.T) {
		_, err := runConfig(t, &config.Config{
			Mode:        config.ModeQuery,
			MaxFileSize: 3,
			Args:        []string{`select grep("ok=(?P<v>.+)", "v=$v") where not is_dir`, rootDir},
		})
		assert.ErrorIs(t, err, capabilities.ErrLimitExceeded)
	})
}

func TestMCPBasePolicyMonotonicNarrowingE2E(t *testing.T) {
	rootDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "visible.txt"), []byte("hello=world"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, ".env"), []byte("secret=1"), 0644))
	queryFile := filepath.Join(t.TempDir(), "q.sql")
	require.NoError(t, os.WriteFile(queryFile, []byte("select path"), 0644))

	t.Run("ProfileMCPReadOnly blocks @file query, blocks grep, emits relative paths, and ignores --unsafe", func(t *testing.T) {
		base := capabilities.ProfileMCPReadOnly()

		// @file query source is blocked
		_, err := runConfig(t, &config.Config{
			Mode:       config.ModeQuery,
			Root:       rootDir,
			BasePolicy: &base,
			Args:       []string{"@" + queryFile, rootDir},
		})
		assert.ErrorIs(t, err, capabilities.ErrCapabilityDenied)

		// grep is blocked even if caller passes --unsafe
		_, err = runConfig(t, &config.Config{
			Mode:       config.ModeQuery,
			Root:       rootDir,
			Unsafe:     true,
			BasePolicy: &base,
			Args:       []string{`select grep("hello=(?P<v>.+)", "v=$v") where not is_dir`, rootDir},
		})
		assert.ErrorIs(t, err, tree.ErrUnsafeOperation)

		// Metadata listing succeeds, redacts host root path, and still excludes .env despite --unsafe
		out, err := runConfig(t, &config.Config{
			Mode:       config.ModeQuery,
			Root:       rootDir,
			Unsafe:     true,
			BasePolicy: &base,
			Args:       []string{`select path where not is_dir`, rootDir},
		})
		require.NoError(t, err)
		assert.Contains(t, out, `"path":"visible.txt"`)
		assert.NotContains(t, out, rootDir)
		assert.NotContains(t, out, ".env")
	})

	t.Run("ProfileMCPSearch allows confined grep on visible files while blocking .env", func(t *testing.T) {
		base := capabilities.ProfileMCPSearch()
		out, err := runConfig(t, &config.Config{
			Mode:       config.ModeQuery,
			Root:       rootDir,
			BasePolicy: &base,
			Args:       []string{`select path, v from (select grep("hello=(?P<v>.+)", "v=$v") where not is_dir)`, rootDir},
		})
		require.NoError(t, err)
		assert.Contains(t, out, `"path":"visible.txt"`)
		assert.Contains(t, out, `"v":"world"`)
		assert.NotContains(t, out, ".env")
	})

	t.Run("invalid negative limit is rejected even when BasePolicy is set", func(t *testing.T) {
		base := capabilities.ProfileMCPReadOnly()
		_, err := runConfig(t, &config.Config{
			Mode:       config.ModeQuery,
			Root:       rootDir,
			MaxDepth:   -1,
			BasePolicy: &base,
			Args:       []string{`select path where not is_dir`, rootDir},
		})
		assert.ErrorIs(t, err, capabilities.ErrInvalidCapability)
	})

	t.Run("MaxOutputBytes rejects oversized row before writing to stdout", func(t *testing.T) {
		base := capabilities.ProfileMCPReadOnly()
		base.Limits.MaxOutputBytes = 5
		out, err := runConfig(t, &config.Config{
			Mode:       config.ModeQuery,
			Root:       rootDir,
			BasePolicy: &base,
			Args:       []string{`select path where not is_dir`, rootDir},
		})
		assert.ErrorIs(t, err, capabilities.ErrLimitExceeded)
		assert.Empty(t, out)
	})
}
