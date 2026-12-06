package capabilities_test

import (
	"sync"
	"testing"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func memGitignore(files map[string]string) capabilities.GitignoreReader {
	return func(dir string) ([]byte, bool) {
		v, ok := files[dir]
		if !ok {
			return nil, false
		}
		return []byte(v), true
	}
}

func TestGitignoreMatcherPatterns(t *testing.T) {
	m := capabilities.NewGitignoreMatcher(memGitignore(map[string]string{
		".": `
# Comment line
*.log
!important.log
build/
!build/cannot_reinclude.txt
/root-only.txt
docs/*.tmp
**/gen.go
a/**/z.txt
\#literal-hash
\!literal-bang
trailing-space   
escaped-space\ 
item[0-9].txt
char?.txt
`,
		"src": `
!debug.log
local.tmp
`,
	}))

	// Basic glob and negation
	assert.True(t, m.IsIgnored("app.log", false))
	assert.True(t, m.IsIgnored("pkg/app.log", false))
	assert.False(t, m.IsIgnored("important.log", false))
	assert.False(t, m.IsIgnored("pkg/important.log", false))

	// Nested .gitignore overrides parent for files inside src/
	assert.False(t, m.IsIgnored("src/debug.log", false))
	assert.True(t, m.IsIgnored("pkg/debug.log", false))
	assert.True(t, m.IsIgnored("src/local.tmp", false))
	assert.True(t, m.IsIgnored("src/sub/local.tmp", false))
	assert.False(t, m.IsIgnored("local.tmp", false))

	// Directory-only rule ignores dir and descendants (cannot be re-included per gitignore(5))
	assert.True(t, m.IsIgnored("build", true))
	assert.True(t, m.IsIgnored("build/out.o", false))
	assert.True(t, m.IsIgnored("build/cannot_reinclude.txt", false))
	assert.True(t, m.IsIgnored("sub/build", true))
	assert.True(t, m.IsIgnored("sub/build/out.o", false))
	assert.False(t, m.IsIgnored("build", false), "dir-only rule must not match regular file")

	// Anchored rules
	assert.True(t, m.IsIgnored("root-only.txt", false))
	assert.False(t, m.IsIgnored("sub/root-only.txt", false))
	assert.True(t, m.IsIgnored("docs/a.tmp", false))
	assert.False(t, m.IsIgnored("docs/nested/a.tmp", false))

	// Double-star globs
	assert.True(t, m.IsIgnored("gen.go", false))
	assert.True(t, m.IsIgnored("pkg/sub/gen.go", false))
	assert.True(t, m.IsIgnored("a/z.txt", false))
	assert.True(t, m.IsIgnored("a/b/c/z.txt", false))
	assert.False(t, m.IsIgnored("x/a/z.txt", false))

	// Escapes, trailing spaces, character classes, and ?
	assert.True(t, m.IsIgnored("#literal-hash", false))
	assert.True(t, m.IsIgnored("!literal-bang", false))
	assert.True(t, m.IsIgnored("trailing-space", false))
	assert.True(t, m.IsIgnored("escaped-space ", false))
	assert.False(t, m.IsIgnored("escaped-space", false))
	assert.True(t, m.IsIgnored("item7.txt", false))
	assert.False(t, m.IsIgnored("itema.txt", false))
	assert.True(t, m.IsIgnored("char1.txt", false))
	assert.False(t, m.IsIgnored("char12.txt", false))
}

func TestPathMatcherWithGitignoreAndCapIgnored(t *testing.T) {
	ig := capabilities.NewGitignoreMatcher(memGitignore(map[string]string{
		".": "dist/\n*.bak\n",
	}))

	t.Run("enforces gitignore by default", func(t *testing.T) {
		m, err := capabilities.CompilePathMatcher(capabilities.Policy{})
		require.NoError(t, err)
		m.SetIgnoreMatcher(ig)

		assert.False(t, m.AllowDir("dist"))
		assert.False(t, m.AllowFile("dist/app.js"))
		assert.False(t, m.AllowFile("main.bak"))
		assert.False(t, m.AllowRead("main.bak"))
		assert.True(t, m.AllowFile("main.go"))
	})

	t.Run("CapIgnored lifts gitignore exclusion", func(t *testing.T) {
		m, err := capabilities.CompilePathMatcher(capabilities.Policy{Caps: capabilities.CapIgnored})
		require.NoError(t, err)
		m.SetIgnoreMatcher(ig)

		assert.True(t, m.AllowDir("dist"))
		assert.True(t, m.AllowFile("dist/app.js"))
		assert.True(t, m.AllowFile("main.bak"))
		assert.True(t, m.AllowRead("main.bak"))
	})

	t.Run("concurrent IsIgnored lookups are race-free", func(t *testing.T) {
		var wg sync.WaitGroup
		for range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				assert.True(t, ig.IsIgnored("dist/app.js", false))
				assert.False(t, ig.IsIgnored("src/main.go", false))
			}()
		}
		wg.Wait()
	})
}
