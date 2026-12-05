package capabilities_test

import (
	"testing"
	"time"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestZeroPolicyIsFailClosed(t *testing.T) {
	var p capabilities.Policy
	assert.False(t, p.AllowFS())
	assert.False(t, p.AllowEnv())
	assert.False(t, p.AllowExec())
	assert.False(t, p.AllowDelay())
	assert.False(t, p.AllowHidden())
	assert.False(t, p.AllowSymlinks())
	assert.False(t, p.AllowSensitive())
	assert.False(t, p.IsUnsafe())
	assert.Equal(t, capabilities.DefaultSafeMaxFileSize, p.EffectiveMaxFileSize())
	assert.Equal(t, "none", p.Caps.String())
	require.NoError(t, p.Validate())
}

func TestParseSpecs(t *testing.T) {
	isKnown := func(fn string) bool {
		return fn == "sleep" || fn == "abspath" || fn == "dir"
	}

	t.Run("parses coarse capabilities including hidden symlinks sensitive", func(t *testing.T) {
		p, err := capabilities.ParseSpecs([]string{"FS, hidden", "symlinks,sensitive"}, isKnown)
		require.NoError(t, err)
		assert.True(t, p.AllowFS())
		assert.True(t, p.AllowHidden())
		assert.True(t, p.AllowSymlinks())
		assert.True(t, p.AllowSensitive())
		assert.False(t, p.AllowEnv())
		assert.False(t, p.AllowExec())
		assert.False(t, p.IsUnsafe())
		assert.Equal(t, "fs,hidden,symlinks,sensitive", p.Caps.String())
	})

	t.Run("all sets CapAll", func(t *testing.T) {
		p, err := capabilities.ParseSpecs([]string{"all"}, isKnown)
		require.NoError(t, err)
		assert.True(t, p.IsUnsafe())
		assert.Equal(t, "all", p.Caps.String())
		assert.Equal(t, int64(0), p.EffectiveMaxFileSize())
	})

	t.Run("parses per-function allowlist", func(t *testing.T) {
		p, err := capabilities.ParseSpecs([]string{"func:Sleep", "func:abspath"}, isKnown)
		require.NoError(t, err)
		reqCap := func(fn string) (capabilities.Capability, bool) {
			switch fn {
			case "sleep":
				return capabilities.CapDelay, true
			case "abspath":
				return capabilities.CapFS, true
			case "env":
				return capabilities.CapEnv, true
			default:
				return capabilities.CapNone, false
			}
		}
		assert.True(t, p.AllowFunc("sleep", reqCap))
		assert.True(t, p.AllowFunc("abspath", reqCap))
		assert.True(t, p.AllowFunc("dir", reqCap))
		assert.False(t, p.AllowFunc("env", reqCap))
		assert.False(t, p.AllowFS())
	})

	t.Run("rejects invalid tokens", func(t *testing.T) {
		for _, bad := range [][]string{
			{""},
			{"fs,"},
			{"none"},
			{"unknown"},
			{"func:"},
			{"func:not_a_real_func"},
		} {
			_, err := capabilities.ParseSpecs(bad, isKnown)
			assert.ErrorIs(t, err, capabilities.ErrInvalidCapability, "input=%v", bad)
		}
	})
}

func TestPolicyNarrowMonotonic(t *testing.T) {
	server := capabilities.ProfileMCPSearch()
	server.Path.IncludePatterns = []string{`^src/`}
	server.Path.ExcludePatterns = []string{`secret`}

	t.Run("untrusted request cannot widen capabilities or raise limits", func(t *testing.T) {
		req := capabilities.Policy{
			Caps: capabilities.CapAll,
			AllowedFuncs: map[string]struct{}{
				"sh": {},
			},
			Path: capabilities.PathPolicy{
				IncludePatterns:   []string{`\.go$`},
				ExcludePatterns:   []string{`_test\.go$`},
				EmitRelativePaths: false,
			},
			Content: capabilities.ContentPolicy{
				DenyRead:        false,
				MaxFileSize:     100 << 20, // tries to raise above server 2 MiB
				AllowNonRegular: true,
				SkipBinary:      false,
			},
			Source: capabilities.SourcePolicy{
				DenyAtFileSource: false,
				DenyIndexSource:  false,
			},
			Limits: capabilities.LimitPolicy{
				MaxDepth:        999,
				MaxWalkEntries:  999999,
				MaxOutputRows:   999999,
				MaxOutputBytes:  999 << 20,
				MaxFanoutPerRow: 9999,
				Timeout:         time.Hour,
				MaxConcurrency:  64,
			},
		}

		got := server.Narrow(req)
		assert.Equal(t, capabilities.CapNone, got.Caps)
		assert.Empty(t, got.AllowedFuncs)
		assert.True(t, got.Path.EmitRelativePaths)
		assert.False(t, got.Content.AllowNonRegular)
		assert.True(t, got.Content.SkipBinary)
		assert.Equal(t, capabilities.DefaultMCPSearchMaxFileSize, got.EffectiveMaxFileSize())
		assert.True(t, got.Source.DenyAtFileSource)
		assert.True(t, got.Source.DenyStdinSource)
		assert.True(t, got.Source.DenyIndexSource)
		assert.Equal(t, server.Limits.MaxDepth, got.Limits.MaxDepth)
		assert.Equal(t, server.Limits.MaxWalkEntries, got.Limits.MaxWalkEntries)
		assert.Equal(t, server.Limits.MaxOutputRows, got.Limits.MaxOutputRows)
		assert.Equal(t, server.Limits.MaxOutputBytes, got.Limits.MaxOutputBytes)
		assert.Equal(t, server.Limits.MaxFanoutPerRow, got.Limits.MaxFanoutPerRow)
		assert.Equal(t, server.Limits.Timeout, got.Limits.Timeout)
		assert.Equal(t, server.Limits.MaxConcurrency, got.Limits.MaxConcurrency)

		// Include groups must be intersected (AND): ^src/ AND \.go$
		m, err := capabilities.CompilePathMatcher(got)
		require.NoError(t, err)
		assert.True(t, m.AllowFile("src/main.go"))
		assert.False(t, m.AllowFile("pkg/main.go"), "cannot escape server ^src/ include")
		assert.False(t, m.AllowFile("src/readme.md"), "request \\.go$ narrows server ^src/")
		assert.False(t, m.AllowFile("src/main_test.go"), "request exclude applies")
		assert.False(t, m.AllowFile("src/secret.go"), "server exclude preserved")
	})

	t.Run("untrusted request can narrow limits further", func(t *testing.T) {
		req := capabilities.Policy{
			Content: capabilities.ContentPolicy{
				DenyRead:    true,
				MaxFileSize: 64 << 10,
			},
			Limits: capabilities.LimitPolicy{
				MaxDepth:      5,
				MaxOutputRows: 50,
				Timeout:       5 * time.Second,
			},
		}
		got := server.Narrow(req)
		assert.True(t, got.Content.DenyRead)
		assert.Equal(t, int64(64<<10), got.EffectiveMaxFileSize())
		assert.Equal(t, 5, got.Limits.MaxDepth)
		assert.Equal(t, 50, got.Limits.MaxOutputRows)
		assert.Equal(t, 5*time.Second, got.Limits.Timeout)
	})
}

func TestProfiles(t *testing.T) {
	cli := capabilities.ProfileCLISafe()
	assert.Equal(t, capabilities.Policy{}, cli)
	assert.False(t, cli.Source.DenyAtFileSource)
	assert.False(t, cli.Content.DenyRead)

	mcpMeta := capabilities.ProfileMCPMetadata()
	assert.True(t, mcpMeta.Path.EmitRelativePaths)
	assert.True(t, mcpMeta.Content.DenyRead)
	assert.True(t, mcpMeta.Source.DenyAtFileSource)
	assert.True(t, mcpMeta.Source.DenyStdinSource)
	assert.True(t, mcpMeta.Source.DenyIndexSource)
	assert.Greater(t, mcpMeta.Limits.MaxOutputRows, 0)
	require.NoError(t, mcpMeta.Validate())

	mcpSearch := capabilities.ProfileMCPSearch()
	assert.False(t, mcpSearch.Content.DenyRead)
	assert.True(t, mcpSearch.Source.DenyStdinSource)
	assert.Equal(t, capabilities.DefaultMCPSearchMaxFileSize, mcpSearch.EffectiveMaxFileSize())
	require.NoError(t, mcpSearch.Validate())
}

func TestParseProfile(t *testing.T) {
	meta, err := capabilities.ParseProfile("Metadata")
	require.NoError(t, err)
	assert.Equal(t, capabilities.ProfileMCPMetadata(), meta)

	search, err := capabilities.ParseProfile(" search ")
	require.NoError(t, err)
	assert.Equal(t, capabilities.ProfileMCPSearch(), search)

	_, err = capabilities.ParseProfile("unsafe")
	assert.ErrorIs(t, err, capabilities.ErrInvalidCapability)
}

func TestParseMCPSpecs(t *testing.T) {
	isKnown := func(fn string) bool {
		return fn == "sh" || fn == "env" || fn == "sleep" || fn == "abspath" || fn == "dir"
	}
	reqCap := func(fn string) (capabilities.Capability, bool) {
		switch fn {
		case "sh":
			return capabilities.CapExec, true
		case "env":
			return capabilities.CapEnv, true
		case "sleep":
			return capabilities.CapDelay, true
		case "abspath":
			return capabilities.CapFS, true
		default:
			return capabilities.CapNone, false
		}
	}

	t.Run("allows hidden symlinks sensitive and safe func", func(t *testing.T) {
		p, err := capabilities.ParseMCPSpecs([]string{"hidden,symlinks", "sensitive", "func:dir"}, reqCap, isKnown)
		require.NoError(t, err)
		assert.True(t, p.AllowHidden())
		assert.True(t, p.AllowSymlinks())
		assert.True(t, p.AllowSensitive())
		assert.False(t, p.AllowExec())
		assert.Contains(t, p.AllowedFuncs, "dir")
	})

	t.Run("rejects forbidden coarse capabilities and functions", func(t *testing.T) {
		for _, bad := range [][]string{
			{"fs"},
			{"env"},
			{"exec"},
			{"delay"},
			{"all"},
			{"hidden,exec"},
			{"func:sh"},
			{"func:env"},
			{"func:sleep"},
			{"func:abspath"},
		} {
			_, err := capabilities.ParseMCPSpecs(bad, reqCap, isKnown)
			assert.ErrorIs(t, err, capabilities.ErrCapabilityDenied, "input=%v", bad)
		}

		// Fail closed when requiredCap is nil and func:<name> is provided.
		_, err := capabilities.ParseMCPSpecs([]string{"func:dir"}, nil, isKnown)
		assert.ErrorIs(t, err, capabilities.ErrCapabilityDenied)
	})
}

func TestValidateRejectsInvalidSettings(t *testing.T) {
	p := capabilities.Policy{
		Path: capabilities.PathPolicy{
			IncludePatterns: []string{"[invalid"},
		},
	}
	assert.ErrorIs(t, p.Validate(), capabilities.ErrInvalidCapability)

	p2 := capabilities.Policy{
		Limits: capabilities.LimitPolicy{MaxDepth: -1},
	}
	assert.ErrorIs(t, p2.Validate(), capabilities.ErrInvalidCapability)
}
