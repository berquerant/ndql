package mcp_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/berquerant/ndql/pkg/capabilities"
	ndqlmcp "github.com/berquerant/ndql/pkg/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServerFailClosedStartup(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "regular.txt")
	require.NoError(t, os.WriteFile(filePath, []byte("hello"), 0o600))

	t.Run("requires valid --root directory", func(t *testing.T) {
		for _, root := range []string{"", "   ", filepath.Join(dir, "does-not-exist"), filePath} {
			_, err := ndqlmcp.NewServer(ndqlmcp.ServerConfig{Root: root})
			assert.ErrorIs(t, err, ndqlmcp.ErrInvalidConfig, "root=%q", root)
		}
	})

	t.Run("rejects unknown profile", func(t *testing.T) {
		_, err := ndqlmcp.NewServer(ndqlmcp.ServerConfig{
			Root:    dir,
			Profile: "unsafe",
		})
		assert.ErrorIs(t, err, capabilities.ErrInvalidCapability)
	})

	t.Run("forbids dangerous capabilities and functions in --allow", func(t *testing.T) {
		for _, allow := range [][]string{
			{"fs"},
			{"env"},
			{"exec"},
			{"delay"},
			{"all"},
			{"hidden,exec"},
			{"func:sh"},
			{"func:lua"},
			{"func:env"},
			{"func:envor"},
			{"func:sleep"},
			{"func:abspath"},
		} {
			_, err := ndqlmcp.NewServer(ndqlmcp.ServerConfig{
				Root:  dir,
				Allow: allow,
			})
			assert.ErrorIs(t, err, capabilities.ErrCapabilityDenied, "allow=%v", allow)
		}
	})

	t.Run("rejects negative resource limits and invalid regexes", func(t *testing.T) {
		_, err := ndqlmcp.NewServer(ndqlmcp.ServerConfig{Root: dir, MaxOutputRows: -1})
		assert.ErrorIs(t, err, capabilities.ErrInvalidCapability)

		_, err = ndqlmcp.NewServer(ndqlmcp.ServerConfig{Root: dir, Timeout: -time.Second})
		assert.ErrorIs(t, err, capabilities.ErrInvalidCapability)

		_, err = ndqlmcp.NewServer(ndqlmcp.ServerConfig{Root: dir, PathInclude: []string{"[bad"}})
		assert.ErrorIs(t, err, capabilities.ErrInvalidCapability)
	})

	t.Run("rejects unknown or empty tool names", func(t *testing.T) {
		_, err := ndqlmcp.NewServer(ndqlmcp.ServerConfig{Root: dir, Tools: []string{"ndql_unknown"}})
		assert.ErrorIs(t, err, ndqlmcp.ErrUnknownTool)

		_, err = ndqlmcp.NewServer(ndqlmcp.ServerConfig{Root: dir, Tools: []string{"ndql_list,"}})
		assert.ErrorIs(t, err, ndqlmcp.ErrUnknownTool)
	})
}

func TestNewServerDefaultsAndToolSelection(t *testing.T) {
	dir := t.TempDir()

	t.Run("defaults to metadata profile with all tools enabled", func(t *testing.T) {
		srv, err := ndqlmcp.NewServer(ndqlmcp.ServerConfig{Root: dir})
		require.NoError(t, err)

		ceiling := srv.Ceiling()
		assert.Equal(t, capabilities.CapNone, ceiling.Caps)
		assert.True(t, ceiling.Content.DenyRead)
		assert.True(t, ceiling.Content.SkipBinary)
		assert.True(t, ceiling.Source.DenyAtFileSource)
		assert.True(t, ceiling.Source.DenyStdinSource)
		assert.True(t, ceiling.Source.DenyIndexSource)
		assert.True(t, ceiling.Path.EmitRelativePaths)
		assert.Len(t, srv.EnabledTools(), len(ndqlmcp.AllToolNames()))
	})

	t.Run("allows safe MCP capabilities and tool allowlist", func(t *testing.T) {
		srv, err := ndqlmcp.NewServer(ndqlmcp.ServerConfig{
			Root:    dir,
			Profile: capabilities.ProfileNameSearch,
			Allow:   []string{"hidden,symlinks", "sensitive"},
			Tools:   []string{"ndql_list,ndql_explain"},
		})
		require.NoError(t, err)

		ceiling := srv.Ceiling()
		assert.True(t, ceiling.AllowHidden())
		assert.True(t, ceiling.AllowSymlinks())
		assert.True(t, ceiling.AllowSensitive())
		assert.False(t, ceiling.Content.DenyRead)
		assert.Equal(t, []string{ndqlmcp.ToolExplain, ndqlmcp.ToolList}, srv.EnabledTools())
	})
}
