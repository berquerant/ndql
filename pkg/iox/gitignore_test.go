package iox_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/iox"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupGitignoreDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		".gitignore":       "*.log\nbuild/\n",
		"README.md":        "readme\n",
		"debug.log":        "ignored-log\n",
		"build/out.txt":    "ignored-build\n",
		"src/.gitignore":   "!keep.log\n*.tmp\n",
		"src/main.go":      "package main\n",
		"src/keep.log":     "kept-log\n",
		"src/scratch.tmp":  "ignored-tmp\n",
		"src/other.log":    "ignored-nested-log\n",
	}
	for rel, content := range files {
		full := filepath.Join(dir, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o750))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o600))
	}
	return dir
}

func TestRootPathWalkerAndCacheGitignore(t *testing.T) {
	dir := setupGitignoreDir(t)

	t.Run("default safe policy enforces nested gitignore in both walker and ContentCache", func(t *testing.T) {
		policy := capabilities.Policy{Path: capabilities.PathPolicy{EmitRelativePaths: true}}
		w, err := iox.NewRootPathWalker(dir, iox.WithPolicy(policy))
		require.NoError(t, err)
		defer func() { _ = w.Close() }()

		var walked []string
		for e := range w.Walk() {
			walked = append(walked, e.Path)
		}
		assert.Contains(t, walked, "README.md")
		assert.Contains(t, walked, "src/main.go")
		assert.Contains(t, walked, "src/keep.log")
		assert.NotContains(t, walked, "debug.log")
		assert.NotContains(t, walked, "build")
		assert.NotContains(t, walked, "build/out.txt")
		assert.NotContains(t, walked, "src/scratch.tmp")
		assert.NotContains(t, walked, "src/other.log")

		cache := w.ContentCache()
		_, err = cache.Get("README.md")
		require.NoError(t, err)
		_, err = cache.Get("src/keep.log")
		require.NoError(t, err)
		_, err = cache.Get("debug.log")
		assert.ErrorIs(t, err, capabilities.ErrPathDenied)
		_, err = cache.Get("build/out.txt")
		assert.ErrorIs(t, err, capabilities.ErrPathDenied)
		_, err = cache.Get("src/scratch.tmp")
		assert.ErrorIs(t, err, capabilities.ErrPathDenied)
	})

	t.Run("CapIgnored lifts gitignore exclusions in walker and ContentCache", func(t *testing.T) {
		policy := capabilities.Policy{
			Caps: capabilities.CapIgnored,
			Path: capabilities.PathPolicy{EmitRelativePaths: true},
		}
		w, err := iox.NewRootPathWalker(dir, iox.WithPolicy(policy))
		require.NoError(t, err)
		defer func() { _ = w.Close() }()

		var walked []string
		for e := range w.Walk() {
			walked = append(walked, e.Path)
		}
		assert.Contains(t, walked, "debug.log")
		assert.Contains(t, walked, "build/out.txt")
		assert.Contains(t, walked, "src/scratch.tmp")

		cache := w.ContentCache()
		data, err := cache.Get("debug.log")
		require.NoError(t, err)
		assert.Equal(t, "ignored-log\n", string(data))
	})

	t.Run("symlinked .gitignore is not loaded", func(t *testing.T) {
		symDir := t.TempDir()
		outside := t.TempDir()
		extIgnore := filepath.Join(outside, "ext_ignore")
		require.NoError(t, os.WriteFile(extIgnore, []byte("*.txt\n"), 0o600))
		require.NoError(t, os.Symlink(extIgnore, filepath.Join(symDir, ".gitignore")))
		require.NoError(t, os.WriteFile(filepath.Join(symDir, "note.txt"), []byte("ok\n"), 0o600))

		policy := capabilities.Policy{Path: capabilities.PathPolicy{EmitRelativePaths: true}}
		w, err := iox.NewRootPathWalker(symDir, iox.WithPolicy(policy))
		require.NoError(t, err)
		defer func() { _ = w.Close() }()

		var walked []string
		for e := range w.Walk() {
			walked = append(walked, e.Path)
		}
		assert.Contains(t, walked, "note.txt")
	})
}
