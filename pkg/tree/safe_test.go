package tree_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/berquerant/ndql/pkg/iox"
	"github.com/berquerant/ndql/pkg/node"
	"github.com/berquerant/ndql/pkg/parse"
	"github.com/berquerant/ndql/pkg/tree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSafeModeBlocksUnsafeFunctions(t *testing.T) {
	t.Setenv("NDQL_SAFE_TEST_SECRET", "topsecret")

	cases := []asIterCase{
		{
			title: "sh blocked",
			query: `select sh("echo a=1")`,
			err:   tree.ErrUnsafeOperation,
		},
		{
			title: "lua blocked",
			query: `select lua("function f(n) return 'a=1' end", "f")`,
			err:   tree.ErrUnsafeOperation,
		},
		{
			title: "env blocked",
			query: `select env("NDQL_SAFE_TEST_SECRET")`,
			err:   tree.ErrUnsafeOperation,
		},
		{
			title: "envor blocked",
			query: `select envor("NDQL_SAFE_TEST_SECRET", "fallback")`,
			err:   tree.ErrUnsafeOperation,
		},
		{
			title: "abspath blocked",
			query: `select abspath("foo")`,
			err:   tree.ErrUnsafeOperation,
		},
		{
			title: "sleep blocked",
			query: `select sleep(1)`,
			err:   tree.ErrUnsafeOperation,
		},
		{
			title: "grep without root content cache blocked",
			query: `select grep("a", "k=1")`,
			err:   tree.ErrUnsafeOperation,
		},
	}
	runAsIterCases(t, cases)
}

func TestSafeModeAllowsPureOperations(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "pure path functions",
			data: newNodes([]map[string]node.Data{
				{"k1": node.String("/root/sub/some.zst")},
			}),
			query: `select dir(k1) as k1, basename(k1) as k2, extension(k1) as k3, relpath(k1, "/root") as k4`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("/root/sub"),
					"k2": node.String("some.zst"),
					"k3": node.String(".zst"),
					"k4": node.String("sub/some.zst"),
				},
			}),
		},
		{
			title: "tmpl without env",
			data:  newNodes([]map[string]node.Data{{"k1": node.String("v1")}}),
			query: `select tmpl("k2={{ .k1 }}")`,
			want:  newNodes([]map[string]node.Data{{"k1": node.String("v1"), "k2": node.String("v1")}}),
		},
		{
			title: "expr without env",
			data:  newNodes([]map[string]node.Data{{"k1": node.String("v1")}}),
			query: `select expr("'k2=' + n.k1")`,
			want:  newNodes([]map[string]node.Data{{"k1": node.String("v1"), "k2": node.String("v1")}}),
		},
	})
}

func TestSafeModeBlocksAtFileAndEnvInTemplates(t *testing.T) {
	t.Setenv("NDQL_SAFE_TEST_SECRET", "topsecret")
	secretFile := filepath.Join(t.TempDir(), "secret.txt")
	require.NoError(t, os.WriteFile(secretFile, []byte("k=leaked"), 0644))

	data := newNodes([]map[string]node.Data{{"k1": node.String("NDQL_SAFE_TEST_SECRET")}})

	t.Run("tmpl @file yields no nodes", func(t *testing.T) {
		r, err := parse.NewSQLParser().Parse(fmt.Sprintf(`select tmpl("@%s")`, secretFile))
		require.NoError(t, err)
		it, err := tree.AsIter(context.Background(), slices.Values(data), r.Nodes[0])
		require.NoError(t, err)
		assert.Empty(t, slices.Collect(it))
	})

	t.Run("expr @file yields no nodes", func(t *testing.T) {
		r, err := parse.NewSQLParser().Parse(fmt.Sprintf(`select expr("@%s")`, secretFile))
		require.NoError(t, err)
		it, err := tree.AsIter(context.Background(), slices.Values(data), r.Nodes[0])
		require.NoError(t, err)
		assert.Empty(t, slices.Collect(it))
	})

	t.Run("tmpl env function unavailable", func(t *testing.T) {
		_, err := tree.NewStringGenTemplate(`k={{ env "NDQL_SAFE_TEST_SECRET" }}`).Generate(context.Background(), node.New())
		assert.ErrorIs(t, err, tree.ErrGenTemplate)
	})

	t.Run("expr env map is empty", func(t *testing.T) {
		out, err := tree.NewExprGenTemplate(`"k=" + (e["NDQL_SAFE_TEST_SECRET"] ?? "empty")`).Generate(context.Background(), node.New())
		require.NoError(t, err)
		assert.Equal(t, "k=empty", string(out))
	})
}

func TestNodeAsStructuredMapBlocksMethodBypass(t *testing.T) {
	t.Setenv("NDQL_SAFE_TEST_SECRET", "topsecret")

	n := node.FromMap(map[string]node.Data{
		tree.KeyFromName("t.col").String(): node.String("NDQL_SAFE_TEST_SECRET"),
	})

	t.Run("tmpl cannot call AsOp.Env on table-qualified column", func(t *testing.T) {
		_, err := tree.NewStringGenTemplate(`secret={{ .t.col.AsOp.Env }}`).Generate(context.Background(), n)
		assert.Error(t, err)
	})

	t.Run("expr cannot call AsOp().Env() on table-qualified column", func(t *testing.T) {
		_, err := tree.NewExprGenTemplate(`string(n.t.col.AsOp().Env())`).Generate(context.Background(), n)
		assert.Error(t, err)
	})
}

func TestSafeModeGrepConfinement(t *testing.T) {
	outside := t.TempDir()
	secretFile := filepath.Join(outside, "secret.txt")
	require.NoError(t, os.WriteFile(secretFile, []byte("secret=leaked"), 0644))

	rootDir := t.TempDir()
	insideFile := filepath.Join(rootDir, "inside.txt")
	require.NoError(t, os.WriteFile(insideFile, []byte("ok=hello"), 0644))
	escapeLink := filepath.Join(rootDir, "escape.txt")
	require.NoError(t, os.Symlink(secretFile, escapeLink))

	w, err := iox.NewRootPathWalker(rootDir)
	require.NoError(t, err)
	defer func() {
		_ = w.Close()
	}()

	opts := []tree.Option{tree.WithContentCache(w.ContentCache())}

	t.Run("grep reads file inside root", func(t *testing.T) {
		runAsIterCases(t, []asIterCase{
			{
				title: "inside file",
				data:  newNodes([]map[string]node.Data{{node.KeyPath: node.String(insideFile)}}),
				query: `select grep("ok=(?P<v>.+)", "v=$v")`,
				opts:  opts,
				want: newNodes([]map[string]node.Data{
					{node.KeyPath: node.String(insideFile), "v": node.String("hello")},
				}),
			},
		})
	})

	t.Run("grep blocks AS path forgery to outside file", func(t *testing.T) {
		runAsIterCases(t, []asIterCase{
			{
				title: "forged path",
				data:  newNodes([]map[string]node.Data{{node.KeyPath: node.String(insideFile)}}),
				query: fmt.Sprintf(`select grep("(?P<k>.+)=(?P<v>.+)", "$k=$v") from (select "%s" as path)`, secretFile),
				opts:  opts,
				want:  nil,
			},
		})
	})

	t.Run("grep blocks AS path forgery to hidden or sensitive file inside root", func(t *testing.T) {
		dotEnv := filepath.Join(rootDir, ".env")
		pemFile := filepath.Join(rootDir, "server.pem")
		require.NoError(t, os.WriteFile(dotEnv, []byte("secret=env_leaked"), 0644))
		require.NoError(t, os.WriteFile(pemFile, []byte("secret=pem_leaked"), 0644))

		runAsIterCases(t, []asIterCase{
			{
				title: "forged .env path",
				data:  newNodes([]map[string]node.Data{{node.KeyPath: node.String(insideFile)}}),
				query: fmt.Sprintf(`select grep("(?P<k>.+)=(?P<v>.+)", "$k=$v") from (select "%s" as path)`, dotEnv),
				opts:  opts,
				want:  nil,
			},
			{
				title: "forged .pem path",
				data:  newNodes([]map[string]node.Data{{node.KeyPath: node.String(insideFile)}}),
				query: fmt.Sprintf(`select grep("(?P<k>.+)=(?P<v>.+)", "$k=$v") from (select "%s" as path)`, pemFile),
				opts:  opts,
				want:  nil,
			},
		})
	})

	t.Run("grep blocks symlink escaping root", func(t *testing.T) {
		runAsIterCases(t, []asIterCase{
			{
				title: "escape symlink",
				data:  newNodes([]map[string]node.Data{{node.KeyPath: node.String(escapeLink)}}),
				query: `select grep("(?P<k>.+)=(?P<v>.+)", "$k=$v")`,
				opts:  opts,
				want:  nil,
			},
		})
	})

	t.Run("grep handles missing or non-string path without panicking", func(t *testing.T) {
		runAsIterCases(t, []asIterCase{
			{
				title: "missing path",
				data:  newNodes([]map[string]node.Data{{node.KeyPath: node.String(insideFile)}}),
				query: `select grep("a", "b=1") from (select 1 as x)`,
				opts:  opts,
				want:  nil,
			},
			{
				title: "non-string path",
				data:  newNodes([]map[string]node.Data{{node.KeyPath: node.String(insideFile)}}),
				query: `select grep("a", "b=1") from (select 123 as path)`,
				opts:  opts,
				want:  nil,
			},
		})
	})
}
