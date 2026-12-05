package iox_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/ndql/pkg/iox"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSafeReaderWalkerSkipsStat(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "real.txt")
	require.NoError(t, os.WriteFile(f, []byte("hello"), 0644))

	w := iox.NewSafeReaderWalker(strings.NewReader(f + "\n"))
	var entries []*iox.WalkerEntry
	for e := range w.Walk() {
		entries = append(entries, e)
	}
	require.Len(t, entries, 1)
	assert.Equal(t, f, entries[0].Path)
	assert.Equal(t, int64(0), entries[0].Size)
	assert.True(t, entries[0].ModTime.IsZero())
}

func TestRootPathWalkerDirAndSymlinks(t *testing.T) {
	outside := t.TempDir()
	secretFile := filepath.Join(outside, "secret.txt")
	require.NoError(t, os.WriteFile(secretFile, []byte("topsecret"), 0644))

	rootDir := t.TempDir()
	subDir := filepath.Join(rootDir, "sub")
	require.NoError(t, os.MkdirAll(subDir, 0755))
	insideFile := filepath.Join(subDir, "inside.txt")
	require.NoError(t, os.WriteFile(insideFile, []byte("inside"), 0644))
	// Symlink inside root pointing to another file inside root (relative).
	require.NoError(t, os.Symlink("sub/inside.txt", filepath.Join(rootDir, "good_link.txt")))
	// Symlink inside root pointing outside root.
	require.NoError(t, os.Symlink(secretFile, filepath.Join(rootDir, "escape_link.txt")))

	w, err := iox.NewRootPathWalker(rootDir)
	require.NoError(t, err)
	defer func() {
		_ = w.Close()
	}()

	var paths []string
	for e := range w.Walk() {
		paths = append(paths, e.Path)
	}
	assert.Contains(t, paths, rootDir)
	assert.Contains(t, paths, insideFile)
	assert.Contains(t, paths, filepath.Join(rootDir, "good_link.txt"))
	assert.NotContains(t, paths, filepath.Join(rootDir, "escape_link.txt"))
}

func TestRootPathWalkerSingleFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.txt")
	sibling := filepath.Join(dir, "sibling.txt")
	require.NoError(t, os.WriteFile(target, []byte("ok"), 0644))
	require.NoError(t, os.WriteFile(sibling, []byte("no"), 0644))

	w, err := iox.NewRootPathWalker(target)
	require.NoError(t, err)
	defer func() {
		_ = w.Close()
	}()

	var paths []string
	for e := range w.Walk() {
		paths = append(paths, e.Path)
	}
	assert.Equal(t, []string{target}, paths)

	cc := w.ContentCache()
	b, err := cc.Get(target)
	require.NoError(t, err)
	assert.Equal(t, "ok", string(b))

	_, err = cc.Get(sibling)
	assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)
}

func TestRootPathWalkerRejectsEscapingSingleFileSymlink(t *testing.T) {
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	require.NoError(t, os.WriteFile(secret, []byte("secret"), 0644))

	dir := t.TempDir()
	link := filepath.Join(dir, "escape_link.txt")
	require.NoError(t, os.Symlink(secret, link))

	_, err := iox.NewRootPathWalker(link)
	assert.Error(t, err)
}
