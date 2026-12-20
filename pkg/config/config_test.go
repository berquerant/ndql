package config_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/config"
	"github.com/berquerant/ndql/pkg/iox"
	"github.com/berquerant/ndql/pkg/node"
	"github.com/berquerant/ndql/pkg/tree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigCloseNil(t *testing.T) {
	var c *config.Config
	assert.NoError(t, c.Close())

	c2 := &config.Config{}
	assert.NoError(t, c2.Close())
}

func TestConfigPolicy(t *testing.T) {
	t.Run("default safe mode", func(t *testing.T) {
		p, err := (config.Config{}).Policy()
		require.NoError(t, err)
		assert.Equal(t, capabilities.CapNone, p.Caps)
	})

	t.Run("unsafe sets CapAll", func(t *testing.T) {
		p, err := (config.Config{Unsafe: true}).Policy()
		require.NoError(t, err)
		assert.True(t, p.AllowFS())
		assert.True(t, p.AllowExec())
	})

	t.Run("invalid allow spec fails", func(t *testing.T) {
		_, err := (config.Config{Allow: []string{"nonexistent_cap"}}).Policy()
		assert.Error(t, err)
	})

	t.Run("invalid include regex fails", func(t *testing.T) {
		_, err := (config.Config{PathInclude: []string{"[invalid"}}).Policy()
		assert.Error(t, err)
	})

	t.Run("BasePolicy ceiling narrows monotonically", func(t *testing.T) {
		ceiling := capabilities.ProfileMCPMetadata()
		c := config.Config{
			Unsafe:     true,
			MaxRows:    999999,
			Timeout:    time.Hour,
			BasePolicy: &ceiling,
		}
		p, err := c.Policy()
		require.NoError(t, err)
		assert.False(t, p.AllowFS())
		assert.False(t, p.AllowExec())
		assert.Equal(t, ceiling.Limits.MaxOutputRows, p.Limits.MaxOutputRows)
		assert.Equal(t, ceiling.Limits.Timeout, p.Limits.Timeout)
	})
}

func TestConfigSetupSources(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0644))
	idxFile := filepath.Join(dir, "idx.ndjson")
	require.NoError(t, os.WriteFile(idxFile, []byte(`{"path":"a.txt","size":5}`+"\n"), 0644))

	t.Run("version mode has no sources", func(t *testing.T) {
		c := &config.Config{Mode: config.ModeVersion}
		require.NoError(t, c.SetupSources())
		assert.Nil(t, c.Sources)
	})

	t.Run("unknown mode fails", func(t *testing.T) {
		c := &config.Config{Mode: config.ModeUnknown}
		assert.ErrorIs(t, c.SetupSources(), config.ErrUnknownMode)
	})

	t.Run("dryrun mode", func(t *testing.T) {
		c := &config.Config{Mode: config.ModeDryrun, Args: []string{"SELECT 1"}}
		require.NoError(t, c.SetupSources())
		defer func() { _ = c.Close() }()
		require.NoError(t, c.SetupQuery())
		assert.Equal(t, "SELECT 1", c.Query)

		cEmpty := &config.Config{Mode: config.ModeDryrun}
		assert.ErrorIs(t, cEmpty.SetupSources(), config.ErrInvalidSource)
	})

	t.Run("list mode", func(t *testing.T) {
		c := &config.Config{Mode: config.ModeList, Args: []string{dir}, Root: dir}
		require.NoError(t, c.SetupSources())
		defer func() { _ = c.Close() }()
		assert.NotNil(t, c.Sources.Path)
		assert.NotNil(t, c.Sources.ContentCache())

		cEmpty := &config.Config{Mode: config.ModeList}
		assert.ErrorIs(t, cEmpty.SetupSources(), config.ErrInvalidSource)
	})

	t.Run("query mode validation and conflicts", func(t *testing.T) {
		cNoPathNoIdx := &config.Config{Mode: config.ModeQuery, Args: []string{"SELECT 1"}}
		assert.ErrorIs(t, cNoPathNoIdx.SetupSources(), config.ErrInvalidSource)

		cBoth := &config.Config{Mode: config.ModeQuery, Args: []string{"SELECT 1", dir}, Index: "@" + idxFile}
		assert.ErrorIs(t, cBoth.SetupSources(), config.ErrInvalidSource)

		cTooMany := &config.Config{Mode: config.ModeQuery, Args: []string{"SELECT 1", dir, "extra"}}
		assert.ErrorIs(t, cTooMany.SetupSources(), config.ErrInvalidSource)

		ceiling := capabilities.ProfileMCPMetadata()
		cDenyIdx := &config.Config{
			Mode:       config.ModeQuery,
			Args:       []string{"SELECT 1"},
			Index:      "@" + idxFile,
			BasePolicy: &ceiling,
		}
		assert.ErrorIs(t, cDenyIdx.SetupSources(), capabilities.ErrCapabilityDenied)

		cStdinConflict := &config.Config{
			Mode:  config.ModeQuery,
			Args:  []string{"@stdin", "@-"},
			Allow: []string{"fs"},
		}
		assert.ErrorIs(t, cStdinConflict.SetupSources(), config.ErrStdinConflict)
	})

	t.Run("query mode with index", func(t *testing.T) {
		c := &config.Config{
			Mode:  config.ModeQuery,
			Args:  []string{"SELECT path"},
			Index: "@" + idxFile,
			Root:  dir,
			Allow: []string{"fs"},
		}
		require.NoError(t, c.SetupSources())
		defer func() { _ = c.Close() }()
		require.NoError(t, c.SetupQuery())
		assert.Equal(t, "SELECT path", c.Query)

		seq, err := c.Sources.ReadInput()
		require.NoError(t, err)
		var rows []*node.Node
		for n := range seq {
			rows = append(rows, n)
		}
		require.Len(t, rows, 1)
	})
}

func TestReadInputFromSourceAndMarshalNode(t *testing.T) {
	input := strings.Join([]string{
		`{"path":"a.txt","size":10,"mode":"-rw-r--r--","mod_time":"2026-01-01 00:00:00","is_dir":false}`,
		`not-valid-json`,
		`{"size":10}`, // missing required path when validating
	}, "\n") + "\n"

	src := iox.NewStringSource(input)
	var got []*node.Node
	for n := range config.ReadInputFromSource(src, false) {
		got = append(got, n)
	}
	require.Len(t, got, 1)

	n := node.FromMap(map[string]node.Data{
		tree.KeyFromName("t.col").String(): node.String("val"),
		"plain":                            node.Int(42),
	})

	var buf bytes.Buffer
	cClean := &config.Config{RawOutput: false, Stdout: &buf}
	b, err := cClean.MarshalNode(n)
	require.NoError(t, err)
	var m map[string]any
	require.NoError(t, json.Unmarshal(b, &m))
	assert.Equal(t, "val", m["t.col"])
	assert.Equal(t, float64(42), m["plain"])

	cRaw := &config.Config{RawOutput: true}
	bRaw, err := cRaw.MarshalNode(n)
	require.NoError(t, err)
	var mRaw map[string]any
	require.NoError(t, json.Unmarshal(bRaw, &mRaw))
	assert.Contains(t, mRaw, tree.KeyFromName("t.col").String())
}
