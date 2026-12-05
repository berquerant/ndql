package tree_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/ndql/pkg/node"
	"github.com/berquerant/ndql/pkg/tree"
	"github.com/stretchr/testify/require"
)

type genTestFiles struct {
	tmplFile       string
	shFile         string
	luaFile        string
	exprFile       string
	exprJSONFile   string
	grepTargetFile string
}

func setupGenTestFiles(t *testing.T) genTestFiles {
	t.Helper()
	dir := t.TempDir()
	f := genTestFiles{
		tmplFile:       filepath.Join(dir, "tmpl.txt"),
		shFile:         filepath.Join(dir, "sh.txt"),
		luaFile:        filepath.Join(dir, "lua.txt"),
		exprFile:       filepath.Join(dir, "expr.txt"),
		exprJSONFile:   filepath.Join(dir, "expr_json.txt"),
		grepTargetFile: filepath.Join(dir, "grep_target.txt"),
	}
	for _, x := range []struct {
		name, content string
	}{
		{f.tmplFile, `k2={{ .k1 }}`},
		{f.shFile, `echo k2=$(get k1)`},
		{f.luaFile, "function f(n)\n  return \"k2=\" .. n.k1\nend"},
		{f.exprFile, `"k2=" + n.k1`},
		{f.exprJSONFile, `toJSON([{"k2": n.k1},{"k2": n.k1 + "2"}])`},
		{f.grepTargetFile, "a_key1=av1\na_key2=av2\nb_key1=bv1\nb_key2=bv2"},
	} {
		require.NoError(t, os.WriteFile(x.name, []byte(x.content), 0644))
	}
	return f
}

func TestAsIterGrep(t *testing.T) {
	grepTargetFile := setupGenTestFiles(t).grepTargetFile
	runAsIterCases(t, []asIterCase{
		{
			title: "grep multiple results",
			data: newNodes([]map[string]node.Data{
				{
					node.KeyPath: node.String(grepTargetFile),
				},
			}),
			query: `select grep("(?P<k>b_[^=]+)=(?P<v>.+)", "$k=$v")`,
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					node.KeyPath: node.String(grepTargetFile),
					"b_key1":     node.String("bv1"),
				},
				{
					node.KeyPath: node.String(grepTargetFile),
					"b_key2":     node.String("bv2"),
				},
			}),
		},
		{
			title: "grep",
			data: newNodes([]map[string]node.Data{
				{
					node.KeyPath: node.String(grepTargetFile),
				},
			}),
			query: `select grep("a_key1=(?P<a1>.+)", "k1=$a1")`,
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					node.KeyPath: node.String(grepTargetFile),
					"k1":         node.String("av1"),
				},
			}),
		},
		{
			title: "grep no hit",
			data: newNodes([]map[string]node.Data{
				{
					node.KeyPath: node.String(grepTargetFile),
				},
			}),
			query: `select grep("unmatched", "k2=matched")`,
			opts:  []tree.Option{tree.WithUnsafe(true)},
		},
	})
}

func TestAsIterExpr(t *testing.T) {
	f := setupGenTestFiles(t)
	exprFile, exprJSONFile := f.exprFile, f.exprJSONFile
	runAsIterCases(t, []asIterCase{
		{
			title: "expr",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: `select expr("'k2=' + n.k1")`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
			}),
		},
		{
			title: "expr file",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: fmt.Sprintf(`select expr("@%s")`, exprFile),
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
			}),
		},
		{
			title: "expr file multiple results",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: fmt.Sprintf(`select expr("@%s")`, exprJSONFile),
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
				{
					"k1": node.String("v1"),
					"k2": node.String("v12"),
				},
			}),
		},
		{
			title: "expr multiple results",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: `select expr("'k2=' + n.k1 + '\\nk2=' + n.k1 + '2'")`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
				{
					"k1": node.String("v1"),
					"k2": node.String("v12"),
				},
			}),
		},
	})
}

func TestAsIterLua(t *testing.T) {
	luaFile := setupGenTestFiles(t).luaFile
	runAsIterCases(t, []asIterCase{
		{
			title: "lua",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: `select lua("function f(n)
  return 'k2=' .. n.k1
end", "f")`,
			opts: []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
			}),
		},
		{
			title: "lua file",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: fmt.Sprintf(`select lua("@%s", "f")`, luaFile),
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
			}),
		},
		{
			title: "lua multiple results",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: `select lua("function f(n)
  return 'k2=' .. n.k1 .. '\\nk2=' .. n.k1 .. '2'
end", "f")`,
			opts: []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
				{
					"k1": node.String("v1"),
					"k2": node.String("v12"),
				},
			}),
		},
	})
}

func TestAsIterSh(t *testing.T) {
	shFile := setupGenTestFiles(t).shFile
	runAsIterCases(t, []asIterCase{
		{
			title: "sh",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: `select sh("echo k2=$(get k1)")`,
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
			}),
		},
		{
			title: "sh file",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: fmt.Sprintf(`select sh("@%s")`, shFile),
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
			}),
		},
		{
			title: "sh multiple results",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: `select sh("echo k2=$(get k1); echo k2=$(get k1)1")`,
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
				{
					"k1": node.String("v1"),
					"k2": node.String("v11"),
				},
			}),
		},
	})
}

func TestAsIterTmpl(t *testing.T) {
	tmplFile := setupGenTestFiles(t).tmplFile
	runAsIterCases(t, []asIterCase{
		{
			title: "tmpl",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: `select tmpl("k2={{ .k1 }}")`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
			}),
		},
		{
			title: "tmpl file",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: fmt.Sprintf(`select tmpl("@%s")`, tmplFile),
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
			}),
		},
		{
			title: "tmpl multiple results",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
			query: `select tmpl("k2={{ .k1 }}
k2={{ .k1 }}2")`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v1"),
				},
				{
					"k1": node.String("v1"),
					"k2": node.String("v12"),
				},
			}),
		},
	})
}
