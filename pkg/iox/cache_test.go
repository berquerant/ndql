package iox_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/ndql/pkg/iox"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootFileContentCacheConfinement(t *testing.T) {
	outside := t.TempDir()
	secretFile := filepath.Join(outside, "secret.txt")
	require.NoError(t, os.WriteFile(secretFile, []byte("topsecret"), 0644))

	rootDir := t.TempDir()
	insideFile := filepath.Join(rootDir, "inside.txt")
	require.NoError(t, os.WriteFile(insideFile, []byte("safe-content"), 0644))
	escapeLink := filepath.Join(rootDir, "escape.txt")
	require.NoError(t, os.Symlink(secretFile, escapeLink))

	root, err := os.OpenRoot(rootDir)
	require.NoError(t, err)
	defer func() {
		_ = root.Close()
	}()

	cc := iox.NewRootFileContentCache(root, rootDir, "")

	t.Run("allows file inside root", func(t *testing.T) {
		b, err := cc.Get(insideFile)
		require.NoError(t, err)
		assert.Equal(t, "safe-content", string(b))
	})

	t.Run("blocks parent traversal", func(t *testing.T) {
		_, err := cc.Get(filepath.Join(rootDir, "..", filepath.Base(outside), "secret.txt"))
		assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)
	})

	t.Run("blocks arbitrary absolute path", func(t *testing.T) {
		_, err := cc.Get(secretFile)
		assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)
	})

	t.Run("blocks symlink escaping root", func(t *testing.T) {
		_, err := cc.Get(escapeLink)
		assert.Error(t, err)
	})

	t.Run("blocks empty filename and dot root", func(t *testing.T) {
		_, err := cc.Get("")
		assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)

		_, err = cc.Get(rootDir)
		assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)
	})
}

func TestRootFileContentCacheDotBase(t *testing.T) {
	rootDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "a.txt"), []byte("hello"), 0644))

	root, err := os.OpenRoot(rootDir)
	require.NoError(t, err)
	defer func() {
		_ = root.Close()
	}()

	cc := iox.NewRootFileContentCache(root, ".", "")

	b, err := cc.Get("a.txt")
	require.NoError(t, err)
	assert.Equal(t, "hello", string(b))

	_, err = cc.Get("")
	assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)

	_, err = cc.Get(".")
	assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)

	_, err = cc.Get("/etc/passwd")
	assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)
}

func TestDenyContentCache(t *testing.T) {
	customErr := errors.New("custom denied")
	cc := iox.NewDenyContentCache(customErr)
	_, err := cc.Get("/etc/passwd")
	assert.ErrorIs(t, err, customErr)

	ccDefault := iox.NewDenyContentCache(nil)
	_, err = ccDefault.Get("/etc/passwd")
	assert.ErrorIs(t, err, iox.ErrContentReadDenied)
}
