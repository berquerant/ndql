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

func TestOpenRootDir(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "file.txt")
	require.NoError(t, os.WriteFile(f, []byte("x"), 0644))

	root, clean, err := iox.OpenRootDir(dir)
	require.NoError(t, err)
	assert.Equal(t, filepath.Clean(dir), clean)
	require.NoError(t, root.Close())

	_, _, err = iox.OpenRootDir(f)
	assert.ErrorIs(t, err, iox.ErrInvalidRoot)

	_, _, err = iox.OpenRootDir("")
	assert.ErrorIs(t, err, iox.ErrInvalidRoot)
}

func TestRootReaderWalker(t *testing.T) {
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	require.NoError(t, os.WriteFile(secret, []byte("topsecret"), 0644))

	rootDir := t.TempDir()
	subDir := filepath.Join(rootDir, "sub")
	require.NoError(t, os.MkdirAll(subDir, 0755))
	insideA := filepath.Join(rootDir, "a.txt")
	insideB := filepath.Join(subDir, "b.txt")
	require.NoError(t, os.WriteFile(insideA, []byte("hello"), 0644))
	require.NoError(t, os.WriteFile(insideB, []byte("world!"), 0644))
	require.NoError(t, os.Symlink("a.txt", filepath.Join(rootDir, "good_link.txt")))
	require.NoError(t, os.Symlink(secret, filepath.Join(rootDir, "escape_link.txt")))

	root, cleanDir, err := iox.OpenRootDir(rootDir)
	require.NoError(t, err)
	defer func() { _ = root.Close() }()

	input := strings.Join([]string{
		"a.txt",
		insideB,
		"good_link.txt",
		"escape_link.txt",
		"../" + filepath.Base(outside) + "/secret.txt",
		secret,
		"",
	}, "\n") + "\n"

	w := iox.NewRootReaderWalker(strings.NewReader(input), root, cleanDir)
	var entries []*iox.WalkerEntry
	for e := range w.Walk() {
		entries = append(entries, e)
	}

	require.Len(t, entries, 3)
	assert.Equal(t, insideA, entries[0].Path)
	assert.Equal(t, int64(5), entries[0].Size)
	assert.False(t, entries[0].IsDir)

	assert.Equal(t, insideB, entries[1].Path)
	assert.Equal(t, int64(6), entries[1].Size)

	assert.Equal(t, filepath.Join(rootDir, "good_link.txt"), entries[2].Path)
	assert.Equal(t, int64(5), entries[2].Size)
}

func TestRootPathWalkerWithRoot(t *testing.T) {
	outside := t.TempDir()
	rootDir := t.TempDir()
	subDir := filepath.Join(rootDir, "sub")
	require.NoError(t, os.MkdirAll(subDir, 0755))
	inside := filepath.Join(subDir, "f.txt")
	require.NoError(t, os.WriteFile(inside, []byte("ok"), 0644))

	root, cleanDir, err := iox.OpenRootDir(rootDir)
	require.NoError(t, err)
	defer func() { _ = root.Close() }()

	w, err := iox.NewRootPathWalkerWithRoot(root, cleanDir, subDir)
	require.NoError(t, err)
	var paths []string
	for e := range w.Walk() {
		paths = append(paths, e.Path)
	}
	assert.Contains(t, paths, inside)
	assert.NotContains(t, paths, rootDir)

	// Closing walker must not close caller-owned root.
	require.NoError(t, w.Close())
	_, err = root.Stat("sub/f.txt")
	assert.NoError(t, err)

	// Outside target is rejected.
	_, err = iox.NewRootPathWalkerWithRoot(root, cleanDir, outside)
	assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)

	// Relative sibling target outside relative root is rejected even if a same-named dir exists inside root.
	t.Run("relative sibling outside relative root", func(t *testing.T) {
		parent := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(parent, "sub", "other"), 0755))
		require.NoError(t, os.MkdirAll(filepath.Join(parent, "other"), 0755))
		t.Chdir(parent)

		relRoot, relClean, err := iox.OpenRootDir("sub")
		require.NoError(t, err)
		defer func() { _ = relRoot.Close() }()

		_, err = iox.NewRootPathWalkerWithRoot(relRoot, relClean, "other")
		assert.ErrorIs(t, err, iox.ErrPathOutsideRoot)
	})
}
