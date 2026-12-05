package capabilities_test

import (
	"testing"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultSensitiveDenylist(t *testing.T) {
	d, err := capabilities.DefaultSensitiveDenylist()
	require.NoError(t, err)

	denied := []string{
		"id_rsa",
		"keys/id_ed25519",
		"certs/server.pem",
		"tls/private.KEY",
		"config/credentials.json",
		"deploy/service-account-prod.json",
		"infra/terraform.tfstate",
		".env",
		"sub/.env.local",
	}
	for _, p := range denied {
		assert.True(t, d.Match(p), "expected sensitive path to match: %s", p)
	}

	allowed := []string{
		"main.go",
		"pkg/capabilities/sensitive_patterns.json",
		"README.md",
		"src/environment.go",
		"docs/key_concepts.md",
	}
	for _, p := range allowed {
		assert.False(t, d.Match(p), "expected normal path not to match: %s", p)
	}
}

func TestLoadSensitiveDenylistCustomJSON(t *testing.T) {
	raw := []byte(`{
		"exact_names": ["custom_secret.txt"],
		"extensions": ["secret"],
		"path_regexes": ["^private/.*"]
	}`)
	d, err := capabilities.LoadSensitiveDenylist(raw)
	require.NoError(t, err)
	assert.True(t, d.Match("a/custom_secret.txt"))
	assert.True(t, d.Match("foo.secret"))
	assert.True(t, d.Match("private/token.txt"))
	assert.False(t, d.Match("public/token.txt"))

	_, err = capabilities.LoadSensitiveDenylist([]byte(`{invalid`))
	assert.ErrorIs(t, err, capabilities.ErrInvalidCapability)

	_, err = capabilities.LoadSensitiveDenylist([]byte(`{"path_regexes":["[bad"]}`))
	assert.ErrorIs(t, err, capabilities.ErrInvalidCapability)
}

func TestPathMatcherHiddenAndSensitiveDefaults(t *testing.T) {
	m, err := capabilities.CompilePathMatcher(capabilities.Policy{})
	require.NoError(t, err)

	assert.True(t, m.AllowDir("."))
	assert.True(t, m.AllowDir("src"))
	assert.False(t, m.AllowDir(".git"))
	assert.False(t, m.AllowDir("a/.hidden"))

	assert.True(t, m.AllowFile("src/main.go"))
	assert.True(t, m.AllowRead("src/main.go"))
	assert.False(t, m.AllowFile(".env"))
	assert.False(t, m.AllowFile(".git/config"))
	assert.False(t, m.AllowFile("sub/.npmrc"))
	assert.False(t, m.AllowFile("certs/server.pem"))
	assert.False(t, m.AllowRead("certs/server.pem"))
	assert.False(t, m.FollowSymlinks())

	// Allowing hidden still enforces sensitive denylist (e.g. .env, *.pem)
	mHidden, err := capabilities.CompilePathMatcher(capabilities.Policy{Caps: capabilities.CapHidden})
	require.NoError(t, err)
	assert.True(t, mHidden.AllowDir(".git"))
	assert.True(t, mHidden.AllowFile(".git/config"))
	assert.False(t, mHidden.AllowFile(".env"), ".env remains blocked by sensitive denylist")
	assert.False(t, mHidden.AllowFile("certs/server.pem"))

	// Allowing both hidden and sensitive permits .env and *.pem
	mBoth, err := capabilities.CompilePathMatcher(capabilities.Policy{
		Caps: capabilities.CapHidden | capabilities.CapSensitive,
	})
	require.NoError(t, err)
	assert.True(t, mBoth.AllowFile(".env"))
	assert.True(t, mBoth.AllowFile("certs/server.pem"))
}

func TestPathMatcherIncludeExcludePrecedence(t *testing.T) {
	p := capabilities.Policy{
		Path: capabilities.PathPolicy{
			IncludePatterns: []string{`^src/.*\.go$`, `^pkg/.*\.go$`},
			ExcludePatterns: []string{`_test\.go$`, `^pkg/internal/`},
		},
	}
	m, err := capabilities.CompilePathMatcher(p)
	require.NoError(t, err)

	// Directories not matching exclude are still traversed so nested included files are found
	assert.True(t, m.AllowDir("src"))
	assert.True(t, m.AllowDir("pkg"))
	assert.False(t, m.AllowDir("pkg/internal/secret"))

	assert.True(t, m.AllowFile("src/main.go"))
	assert.True(t, m.AllowFile("./src//main.go"), "canonicalized before regex match")
	assert.True(t, m.AllowFile("pkg/app.go"))
	assert.False(t, m.AllowFile("src/main_test.go"), "exclude overrides include")
	assert.False(t, m.AllowFile("pkg/internal/a.go"), "exclude overrides include")
	assert.False(t, m.AllowFile("README.md"), "not in include list")

	// Defense-in-depth: non-local paths and ancestor-excluded paths are denied
	assert.False(t, m.AllowFile("../src/main.go"), "parent traversal denied")
	assert.False(t, m.AllowFile("/etc/passwd"), "absolute path denied")

	mAnc, err := capabilities.CompilePathMatcher(capabilities.Policy{
		Path: capabilities.PathPolicy{
			ExcludePatterns: []string{`^private$`},
		},
	})
	require.NoError(t, err)
	assert.False(t, mAnc.AllowDir("private"))
	assert.False(t, mAnc.AllowFile("private/a.txt"), "ancestor dir exclude applies to descendants")
	assert.False(t, mAnc.AllowRead("private/a.txt"))
}
