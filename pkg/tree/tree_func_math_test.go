package tree_test

import (
	"math"
	"testing"
	"time"

	"github.com/berquerant/ndql/pkg/node"
	"github.com/berquerant/ndql/pkg/util"
)

func TestAsIterCastControl(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "cast",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.String("1"),
					"k2": node.String("10s"),
					"k3": node.String("2026-01-02 10:00:00"),
					"k4": node.Float(1.2),
				},
			}),
			query: `select to_int(k1) as k1,
to_float(k1) as k2,
to_bool(k1) as k3,
to_string(k4) as k4,
to_time(k3) as k5,
to_duration(k2) as k6`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
					"k2": node.Float(1),
					"k3": node.Bool(true),
					"k4": node.String("1.2"),
					"k5": node.Time(util.Must(time.Parse(time.DateTime, "2026-01-02 10:00:00"))),
					"k6": node.Duration(time.Second * 10),
				},
			}),
		},
		{
			title: "common",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
			query: `select least(k1) as k1, greatest(k1) as k2, coalesce(k1) as k3,
least(k1, 0) as k4, greatest(k1, 10) as k5, coalesce(NULL, k1) as k6,
least(k1, true) as k7, greatest(k1, true) as k8, coalesce(NULL, NULL) as k9`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
					"k2": node.Int(1),
					"k3": node.Int(1),
					"k4": node.Int(0),
					"k5": node.Int(10),
					"k6": node.Int(1),
					"k7": node.NewNull(),
					"k8": node.NewNull(),
					"k9": node.NewNull(),
				},
			}),
		},
		{
			title: "control",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
					"k2": node.Int(2),
				},
				{
					"k1": node.Int(0),
					"k2": node.NewNull(),
				},
			}),
			query: `select if(k1 > 0, 100, 10) as k1,
ifnull(k2, 100) as k2,
nullif(k1, 1) as k3`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(100),
					"k2": node.Int(2),
					"k3": node.NewNull(),
				},
				{
					"k1": node.Int(10),
					"k2": node.Int(100),
					"k3": node.Int(0),
				},
			}),
		},
	})
}

func TestAsIterMathBasic(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "inverse",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(2),
					"k2": node.Float(0.5),
					"k3": node.String("str"),
				},
			}),
			query: `select inverse(k1) as k1,
inverse(k2) as k2,
inverse(k3) as k3`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(0.5),
					"k2": node.Float(2),
					"k3": node.String("rts"),
				},
			}),
		},
		{
			title: "abs",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
				{
					"k1": node.Int(-1),
				},
			}),
			query: `select abs(k1) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(1),
				},
				{
					"k1": node.Float(1),
				},
			}),
		},
		{
			title: "sqrt",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
				{
					"k1": node.Int(4),
				},
			}),
			query: `select sqrt(k1) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(1),
				},
				{
					"k1": node.Float(2),
				},
			}),
		},
		{
			title: "degrees",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(0),
				},
				{
					"k1": node.Float(math.Pi),
				},
			}),
			query: `select degrees(k1) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(0),
				},
				{
					"k1": node.Float(180),
				},
			}),
		},
	})
}

func TestAsIterMathTrig(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "radians",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(0),
				},
				{
					"k1": node.Int(180),
				},
			}),
			query: `select radians(k1) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(0),
				},
				{
					"k1": node.Float(math.Pi),
				},
			}),
		},
		{
			title: "arctri",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(0.5),
					"k2": node.Int(1),
				},
			}),
			query: `select acos(k2) as k1,
asin(k1) as k2,
atan(k2) as k3,
atan2(k2, 1) as k4`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(0),
					"k2": node.Float(math.Pi / 6),
					"k3": node.Float(math.Pi / 4),
					"k4": node.Float(math.Pi / 4),
				},
			}),
		},
		{
			title: "tri",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(0),
					"k2": node.Float(math.Pi / 6),
				},
			}),
			query: `select cos(k1) as k1,
sin(k2) as k2,
tan(k1) as k3,
cot(k1) as k4`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(1),
					"k2": node.Float(0.5),
					"k3": node.Float(0),
					"k4": node.NewNull(),
				},
			}),
		},
		{
			title: "log",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(math.E),
					"k2": node.Int(2),
					"k3": node.Int(100),
				},
			}),
			query: `select ln(k1) as k1,
log2(k2) as k2,
log10(k3) as k3`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(1),
					"k2": node.Float(1),
					"k3": node.Float(2),
				},
			}),
		},
	})
}

func TestAsIterMathExpRound(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "exp",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(1),
				},
			}),
			query: `select exp(k1) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(math.E),
				},
			}),
		},
		{
			title: "rounds",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(0.5),
				},
				{
					"k1": node.Float(1.2),
				},
				{
					"k1": node.Float(1.7),
				},
			}),
			query: `select round(k1) as k1,
ceil(k1) as k2,
floor(k1) as k3`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(1),
					"k2": node.Float(1),
					"k3": node.Float(0),
				},
				{
					"k1": node.Float(1),
					"k2": node.Float(2),
					"k3": node.Float(1),
				},
				{
					"k1": node.Float(2),
					"k2": node.Float(2),
					"k3": node.Float(1),
				},
			}),
		},
	})
}

func TestAsIterMathPowConst(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "pow",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(2),
					"k2": node.Float(1),
				},
				{
					"k1": node.Float(2),
					"k2": node.Float(3),
				},
				{
					"k1": node.Float(2),
					"k2": node.Float(-1),
				},
			}),
			query: `select pow(k1, k2) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(2),
				},
				{
					"k1": node.Float(8),
				},
				{
					"k1": node.Float(0.5),
				},
			}),
		},
		{
			title: "const",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
			query: `select e() as k1, pi() as k2`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Float(math.E),
					"k2": node.Float(math.Pi),
				},
			}),
		},
		{
			title: "rand",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
			query: `select (rand() < 10) as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Bool(true),
				},
			}),
		},
	})
}
