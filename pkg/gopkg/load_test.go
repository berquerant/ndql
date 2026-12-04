package gopkg_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/ndql/pkg/gopkg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoaderCommentsRelativePath(t *testing.T) {
	loader := gopkg.NewLoader()
	require.NoError(t, loader.Load(context.Background(), "."))

	count := 0
	for c := range loader.Comments() {
		count++
		assert.False(t, filepath.IsAbs(c.Path), "comment path should be relative, got %q", c.Path)
		assert.True(t, strings.HasPrefix(c.Path, "pkg/gopkg/"), "comment path should be relative to module root, got %q", c.Path)
		assert.NotContains(t, c.Path, "\\", "comment path should use slash separators, got %q", c.Path)
	}
	assert.Positive(t, count)
}
