package tree_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/iox"
	"github.com/berquerant/ndql/pkg/node"
	"github.com/berquerant/ndql/pkg/parse"
	"github.com/berquerant/ndql/pkg/tree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePolicy(t *testing.T) {
	t.Run("parses coarse capabilities and comma lists", func(t *testing.T) {
		p, err := tree.ParsePolicy([]string{"FS, env", "delay"})
		require.NoError(t, err)
		assert.True(t, p.AllowFS())
		assert.True(t, p.AllowEnv())
		assert.True(t, p.AllowDelay())
		assert.False(t, p.AllowExec())
		assert.False(t, p.IsUnsafe())
	})

	t.Run("all sets CapAll", func(t *testing.T) {
		p, err := tree.ParsePolicy([]string{"all"})
		require.NoError(t, err)
		assert.True(t, p.IsUnsafe())
		assert.Equal(t, "all", p.Caps.String())
	})

	t.Run("parses per-function allowlist", func(t *testing.T) {
		p, err := tree.ParsePolicy([]string{"func:Sleep", "func:abspath", "func:dir"})
		require.NoError(t, err)
		assert.True(t, tree.AllowFunc(p, "sleep"))
		assert.True(t, tree.AllowFunc(p, "abspath"))
		assert.True(t, tree.AllowFunc(p, "dir"))
		assert.False(t, tree.AllowFunc(p, "env"))
		assert.False(t, tree.AllowFunc(p, "sh"))
		assert.False(t, p.AllowFS())
		assert.False(t, p.AllowDelay())
	})

	t.Run("rejects invalid capability or unknown function", func(t *testing.T) {
		for _, bad := range [][]string{
			{""},
			{"fs,"},
			{"unknown"},
			{"func:"},
			{"func:not_a_real_func"},
		} {
			_, err := tree.ParsePolicy(bad)
			assert.ErrorIs(t, err, tree.ErrInvalidCapability, "input=%v", bad)
		}
	})
}

func TestCoarseCapabilityIsolation(t *testing.T) {
	t.Setenv("NDQL_CAP_TEST_ENV", "env_ok")
	tmpFile := filepath.Join(t.TempDir(), "tmpl.txt")
	require.NoError(t, os.WriteFile(tmpFile, []byte("k=from_file"), 0644))

	t.Run("CapEnv allows env/envor/tmpl/expr env only", func(t *testing.T) {
		envOpt := []tree.Option{tree.WithCapabilities(tree.CapEnv)}
		runAsIterCases(t, []asIterCase{
			{
				title: "env allowed",
				data:  newNodes([]map[string]node.Data{{"x": node.Int(1)}}),
				query: `select env("NDQL_CAP_TEST_ENV") as v`,
				opts:  envOpt,
				want:  newNodes([]map[string]node.Data{{"v": node.String("env_ok")}}),
			},
			{
				title: "sh still blocked",
				query: `select sh("echo a=1")`,
				opts:  envOpt,
				err:   tree.ErrUnsafeOperation,
			},
			{
				title: "abspath still blocked",
				query: `select abspath("foo")`,
				opts:  envOpt,
				err:   tree.ErrUnsafeOperation,
			},
			{
				title: "sleep still blocked",
				query: `select sleep(0)`,
				opts:  envOpt,
				err:   tree.ErrUnsafeOperation,
			},
		})

		out, err := tree.NewStringGenTemplate(`v={{ env "NDQL_CAP_TEST_ENV" }}`, envOpt...).Generate(context.Background(), node.New())
		require.NoError(t, err)
		assert.Equal(t, "v=env_ok", string(out))

		out, err = tree.NewExprGenTemplate(`"v=" + e["NDQL_CAP_TEST_ENV"]`, envOpt...).Generate(context.Background(), node.New())
		require.NoError(t, err)
		assert.Equal(t, "v=env_ok", string(out))
	})

	t.Run("CapFS allows abspath and @file but blocks env/exec/delay", func(t *testing.T) {
		fsOpt := []tree.Option{tree.WithCapabilities(tree.CapFS)}
		runAsIterCases(t, []asIterCase{
			{
				title: "tmpl @file allowed",
				data:  newNodes([]map[string]node.Data{{"x": node.Int(1)}}),
				query: fmt.Sprintf(`select tmpl("@%s")`, tmpFile),
				opts:  fsOpt,
				want:  newNodes([]map[string]node.Data{{"x": node.Int(1), "k": node.String("from_file")}}),
			},
			{
				title: "env still blocked",
				query: `select env("NDQL_CAP_TEST_ENV")`,
				opts:  fsOpt,
				err:   tree.ErrUnsafeOperation,
			},
			{
				title: "sh still blocked",
				query: `select sh("echo a=1")`,
				opts:  fsOpt,
				err:   tree.ErrUnsafeOperation,
			},
		})
	})

	t.Run("CapDelay allows sleep but blocks env/exec", func(t *testing.T) {
		delayOpt := []tree.Option{tree.WithCapabilities(tree.CapDelay)}
		runAsIterCases(t, []asIterCase{
			{
				title: "sleep allowed",
				data:  newNodes([]map[string]node.Data{{"x": node.Int(1)}}),
				query: `select sleep(0) as s`,
				opts:  delayOpt,
				want:  newNodes([]map[string]node.Data{{"s": node.Int(0)}}),
			},
			{
				title: "env still blocked",
				query: `select env("NDQL_CAP_TEST_ENV")`,
				opts:  delayOpt,
				err:   tree.ErrUnsafeOperation,
			},
		})
	})
}

func TestPerFunctionAllowlist(t *testing.T) {
	t.Setenv("NDQL_CAP_TEST_ENV", "env_ok")

	t.Run("func:env allows env() only, not envor() or tmpl env", func(t *testing.T) {
		p, err := tree.ParsePolicy([]string{"func:env"})
		require.NoError(t, err)
		opts := []tree.Option{tree.WithPolicy(p)}

		runAsIterCases(t, []asIterCase{
			{
				title: "env allowed",
				data:  newNodes([]map[string]node.Data{{"x": node.Int(1)}}),
				query: `select env("NDQL_CAP_TEST_ENV") as v`,
				opts:  opts,
				want:  newNodes([]map[string]node.Data{{"v": node.String("env_ok")}}),
			},
			{
				title: "envor still blocked",
				query: `select envor("NDQL_CAP_TEST_ENV", "fb")`,
				opts:  opts,
				err:   tree.ErrUnsafeOperation,
			},
		})

		_, err = tree.NewStringGenTemplate(`v={{ env "NDQL_CAP_TEST_ENV" }}`, opts...).Generate(context.Background(), node.New())
		assert.ErrorIs(t, err, tree.ErrGenTemplate)
	})

	t.Run("func:sh allows inline sh but blocks lua", func(t *testing.T) {
		p, err := tree.ParsePolicy([]string{"func:sh"})
		require.NoError(t, err)
		opts := []tree.Option{tree.WithPolicy(p)}

		runAsIterCases(t, []asIterCase{
			{
				title: "inline sh allowed",
				data:  newNodes([]map[string]node.Data{{"x": node.Int(1)}}),
				query: `select sh("echo k=ok")`,
				opts:  opts,
				want:  newNodes([]map[string]node.Data{{"x": node.Int(1), "k": node.String("ok")}}),
			},
			{
				title: "lua still blocked",
				query: `select lua("function f(n) return 'k=ok' end", "f")`,
				opts:  opts,
				err:   tree.ErrUnsafeOperation,
			},
		})
	})

	t.Run("func:grep does not bypass rootless grep confinement", func(t *testing.T) {
		p, err := tree.ParsePolicy([]string{"func:grep"})
		require.NoError(t, err)
		runAsIterCases(t, []asIterCase{
			{
				title: "rootless grep still blocked",
				query: `select grep("a", "k=1")`,
				opts:  []tree.Option{tree.WithPolicy(p)},
				err:   tree.ErrUnsafeOperation,
			},
		})
	})

	t.Run("Content.DenyRead blocks grep even with ContentCache", func(t *testing.T) {
		p := capabilities.ProfileMCPReadOnly()
		w, err := iox.NewRootPathWalker(t.TempDir())
		require.NoError(t, err)
		defer func() {
			_ = w.Close()
		}()
		runAsIterCases(t, []asIterCase{
			{
				title: "grep blocked by Content.DenyRead",
				query: `select grep("a", "k=1")`,
				opts:  []tree.Option{tree.WithPolicy(p), tree.WithContentCache(w.ContentCache())},
				err:   tree.ErrUnsafeOperation,
			},
		})
	})

	t.Run("Limits.MaxFanoutPerRow stops excessive fanout in AsChan", func(t *testing.T) {
		p := capabilities.Policy{
			Limits: capabilities.LimitPolicy{MaxFanoutPerRow: 1},
		}
		parsed, err := parse.NewSQLParser().Parse(`select tmpl("k=1\nk=2")`)
		require.NoError(t, err)
		data := newNodes([]map[string]node.Data{{"x": node.Int(1)}})
		recvC := make(chan *tree.N, 10)
		err = tree.AsChan(context.Background(), func(yield func(*tree.N) bool) {
			for _, d := range data {
				if !yield(d) {
					return
				}
			}
		}, parsed.Nodes[0], 1, recvC, tree.WithPolicy(p))
		assert.ErrorIs(t, err, capabilities.ErrLimitExceeded)
	})
}
