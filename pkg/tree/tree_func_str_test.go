package tree_test

import (
	"testing"
	"time"

	"github.com/berquerant/ndql/pkg/node"
	"github.com/berquerant/ndql/pkg/tree"
	"github.com/berquerant/ndql/pkg/util"
)

func TestAsIterStringBasic(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "len and size",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("Hello, 世界"),
				},
			}),
			query: `select len(k1) as k1, size(k1) as k2`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(9),
					"k2": node.Int(13),
				},
			}),
		},
		{
			title: "regexp",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("Hello, 世界"),
				},
				{
					"k1": node.String("unmatched"),
				},
			}),
			query: `select regexp_like(k1, "llo") as k1,
regexp_instr(k1, "llo") as k2,
regexp_substr(k1, "ll.") as k3,
regexp_replace(k1, "llo", "y") as k4,
regexp_count(k1, "llo") as k5`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(true),
					"k2": node.Int(3),
					"k3": node.String("llo"),
					"k4": node.String("Hey, 世界"),
					"k5": node.Int(1),
				},
				{
					"k1": node.Bool(false),
					"k2": node.Int(0),
					"k3": node.String(""),
					"k4": node.String("unmatched"),
					"k5": node.Int(0),
				},
			}),
		},
		{
			title: "format",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(10),
				},
			}),
			query: `select format("i=%d", k1) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("i=10"),
				},
			}),
		},
		{
			title: "lower and upper",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("aBc"),
				},
			}),
			query: `select lower(k1) as k1, upper(k1) as k2`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("abc"),
					"k2": node.String("ABC"),
				},
			}),
		},
		{
			title: "sha2",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("str"),
				},
			}),
			query: `select sha2(k1) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("8c25cb3686462e9a86d2883c5688a22fe738b0bbc85f458d2d2b5f3f667c6d5a"),
				},
			}),
		},
	})
}

func TestAsIterStringOps(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "concat_ws",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("str"),
					"k2": node.String("ing"),
				},
			}),
			query: `select concat_ws(".", k1, k2) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("str.ing"),
				},
			}),
		},
		{
			title: "instr",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("str"),
				},
			}),
			query: `select instr(k1, "t") as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(2),
				},
			}),
		},
		{
			title: "instr_count",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("str"),
				},
			}),
			query: `select instr_count(k1, "t") as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
		},
		{
			title: "substr",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("str.i.ng"),
				},
			}),
			query: `select substr(k1, 3, 3) as k1, substr_index(k1, ".", 2) as k2`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("r.i"),
					"k2": node.String("str.i"),
				},
			}),
		},
		{
			title: "replace",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("str"),
				},
			}),
			query: `select replace(k1, "t", "s") as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("ssr"),
				},
			}),
		},
		{
			title: "trim",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("  str "),
				},
			}),
			query: `select trim(k1) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("str"),
				},
			}),
		},
	})
}

func TestAsIterTime(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "strtotime",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("2026-01-02T10:00:00"),
				},
			}),
			query: `select strtotime(k1, "2006-01-02T15:04:05") as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Time(util.Must(time.Parse(time.DateTime, "2026-01-02 10:00:00"))),
				},
			}),
		},
		{
			title: "timeformat",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Time(util.Must(time.Parse(time.DateTime, "2026-01-02 03:04:05"))),
					"k2": node.String("2006-01-02T15:04:05"),
				},
			}),
			query: `select timeformat(k1, k2) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("2026-01-02T03:04:05"),
				},
			}),
		},
		{
			title: "time extraction",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Time(util.Must(time.Parse(time.DateTime, "2026-01-02 03:04:05"))),
				},
			}),
			query: `select year(k1) as k1,
month(k1) as k2,
day(k1) as k3,
hour(k1) as k4,
minute(k1) as k5,
second(k1) as k6`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(2026),
					"k2": node.Int(1),
					"k3": node.Int(2),
					"k4": node.Int(3),
					"k5": node.Int(4),
					"k6": node.Int(5),
				},
			}),
		},
		{
			title: "dayof",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Time(util.Must(time.Parse(time.DateTime, "2026-02-01 03:04:05"))),
				},
			}),
			query: `select dayofweek(k1) as k1, dayofyear(k1) as k2`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
					"k2": node.Int(32),
				},
			}),
		},
		{
			title: "newtime",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(2026),
				},
			}),
			query: `select newtime(k1, 1, 2) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Time(util.Must(time.Parse(time.DateTime, "2026-01-02 00:00:00")).UTC()),
				},
			}),
		},
	})
}

func TestAsIterMisc(t *testing.T) {
	const testEnvKey = "TestEnvKey1"
	const testEnvValue = "TestEnvValue1"
	t.Setenv(testEnvKey, testEnvValue)
	runAsIterCases(t, []asIterCase{
		{
			title: "sleep",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Duration(100 * time.Millisecond),
				},
			}),
			query: `select sleep(k1) as k1`,
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(0),
				},
			}),
		},
		{
			title: "env",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String(testEnvKey),
				},
				{
					"k1": node.String(testEnvKey + "_missing"),
				},
			}),
			query: `select envor(k1, 1) as k1, env(k1) as k2`,
			opts:  []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String(testEnvValue),
					"k2": node.String(testEnvValue),
				},
				{
					"k1": node.Int(1),
					"k2": node.NewNull(),
				},
			}),
		},
		{
			title: "path",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("/root/sub/some.zst"),
				},
			}),
			query: `select dir(k1) as k1,
basename(k1) as k2,
extension(k1) as k3,
abspath(k1) as k4,
relpath(k1, "/root") as k5`,
			opts: []tree.Option{tree.WithUnsafe(true)},
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("/root/sub"),
					"k2": node.String("some.zst"),
					"k3": node.String(".zst"),
					"k4": node.String("/root/sub/some.zst"),
					"k5": node.String("sub/some.zst"),
				},
			}),
		},
	})
}
