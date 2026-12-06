package config_test

import (
	"testing"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSourceWithPolicyDenyStdinAndAtFile(t *testing.T) {
	mcpPolicy := capabilities.ProfileMCPMetadata()

	t.Run("rejects @stdin and @- when DenyStdinSource is true", func(t *testing.T) {
		for _, src := range []string{"@stdin", "@-"} {
			_, err := config.NewSourceWithPolicy(src, mcpPolicy)
			assert.ErrorIs(t, err, capabilities.ErrCapabilityDenied, "source=%s", src)

			_, err = config.NewQuerySourceWithPolicy(src, mcpPolicy)
			assert.ErrorIs(t, err, capabilities.ErrCapabilityDenied, "query=%s", src)
		}
	})

	t.Run("rejects @file when DenyAtFileSource is true", func(t *testing.T) {
		_, err := config.NewSourceWithPolicy("@/etc/passwd", mcpPolicy)
		assert.ErrorIs(t, err, capabilities.ErrCapabilityDenied)

		_, err = config.NewQuerySourceWithPolicy("@/etc/passwd", mcpPolicy)
		assert.ErrorIs(t, err, capabilities.ErrCapabilityDenied)
	})

	t.Run("allows @stdin in default CLI safe mode", func(t *testing.T) {
		s, err := config.NewSourceWithPolicy("@stdin", capabilities.ProfileCLISafe())
		require.NoError(t, err)
		assert.True(t, config.IsStdinSource(s))
	})

	t.Run("rejects @stdin as rooted path source under MCP policy", func(t *testing.T) {
		dir := t.TempDir()
		_, _, _, _, err := config.NewRootedPathSourceWithPolicy("@-", dir, mcpPolicy)
		assert.ErrorIs(t, err, capabilities.ErrCapabilityDenied)
	})
}
