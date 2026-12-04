package tree_test

import (
	"testing"

	"github.com/berquerant/ndql/pkg/node"
)

func TestAsIterSelectUnary(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "select all",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v2"),
				},
			}),
			query: `select *`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v2"),
				},
			}),
		},
		{
			title: "select k1",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v2"),
				},
			}),
			query: `select k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
				},
			}),
		},
		{
			title: "select as",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("v1"),
					"k2": node.String("v2"),
				},
			}),
			query: `select k1 as a, k2 as b`,
			want: newNodes([]map[string]node.Data{
				{
					"a": node.String("v1"),
					"b": node.String("v2"),
				},
			}),
		},
		{
			title: "select minus",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
			query: `select -k1 as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(-1),
				},
			}),
		},
		{
			title: "select not",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(false),
				},
			}),
			query: `select not k1 as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(true),
				},
			}),
		},
		{
			title: "select bitneg",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(250),
				},
			}),
			query: `select ~k1 as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(-251),
				},
			}),
		},
	})
}

func TestAsIterPattern(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "select regexp",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("foo"),
				},
			}),
			query: `select k1 regexp 'foo', k1 regexp 'bar' as k2, k1 not regexp 'bar' as k3`,
			want: newNodes([]map[string]node.Data{
				{
					`k1 regexp 'foo'`: node.Bool(true),
					"k2":              node.Bool(false),
					"k3":              node.Bool(true),
				},
			}),
		},
		{
			title: "select like",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("foo"),
				},
			}),
			query: `select k1 like 'fo.', k1 like 'bar' as k2, k1 not like 'f%' as k3`,
			want: newNodes([]map[string]node.Data{
				{
					`k1 like 'fo.'`: node.Bool(true),
					"k2":            node.Bool(false),
					"k3":            node.Bool(false),
				},
			}),
		},
		{
			title: "parentheses",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("foo"),
				},
			}),
			query: `select (k1)`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("foo"),
				},
			}),
		},
		{
			title: "is null",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("foo"),
					"k2": node.NewNull(),
				},
			}),
			query: `select k1 is null as k1, k2 is null as k2, k1 is not null as k3, k2 is not null as k4`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(false),
					"k2": node.Bool(true),
					"k3": node.Bool(true),
					"k4": node.Bool(false),
				},
			}),
		},
		{
			title: "is truth",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(true),
					"k2": node.NewNull(),
					"k3": node.Int(0),
				},
			}),
			query: `select k1 is true as k1, k2 is true as k2, k3 is false as k3, k2 is not true as k4`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(true),
					"k2": node.Bool(false),
					"k3": node.Bool(true),
					"k4": node.Bool(true),
				},
			}),
		},
	})
}

func TestAsIterPredicate(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "in",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
					"k2": node.Bool(true),
				},
			}),
			query: `select k1 in (1) as k1, k1 in (10) as k2, k2 not in (100) as k3, k1 not in (1) as k4`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(true),
					"k2": node.Bool(false),
					"k3": node.Bool(true),
					"k4": node.Bool(false),
				},
			}),
		},
		{
			title: "between",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
			query: `select k1 between 0 and 2 as k1,
k1 between 2 and 3 as k2,
k1 between 3 and 0 as k3`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(true),
					"k2": node.Bool(false),
					"k3": node.Bool(false),
				},
			}),
		},
		{
			title: "logical and",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(false),
					"k2": node.Bool(true),
				},
			}),
			query: `select k1 and k2 as k1,
k1 or k2 as k2,
k1 xor k2 as k3`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(false),
					"k2": node.Bool(true),
					"k3": node.Bool(true),
				},
			}),
		},
	})
}

func TestAsIterOperators(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "arithmetic",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(10),
					"k2": node.Int(3),
					"k3": node.Int(2),
				},
			}),
			query: `select k1 + k2 as k1,
k1 - k2 as k2,
k1 * k2 as k3,
k1 / k3 as k4,
k1 % k2 as k5`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(13),
					"k2": node.Int(7),
					"k3": node.Int(30),
					"k4": node.Float(5),
					"k5": node.Int(1),
				},
			}),
		},
		{
			title: "shift",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(4),
				},
			}),
			query: `select k1 << 2 as k1,
k1 >> 2 as k2`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(16),
					"k2": node.Int(1),
				},
			}),
		},
		{
			title: "compare",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
					"k2": node.Int(2),
				},
			}),
			query: `select k1 < k2 as k1,
k1 = k2 as k2,
k1 > k2 as k3,
k1 <= k1 as k4,
k2 >= k1 as k5,
k1 <> k2 as k6`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(true),
					"k2": node.Bool(false),
					"k3": node.Bool(false),
					"k4": node.Bool(true),
					"k5": node.Bool(true),
					"k6": node.Bool(true),
				},
			}),
		},
	})
}
