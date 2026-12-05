package tree_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/berquerant/ndql/pkg/errorx"
	"github.com/berquerant/ndql/pkg/node"
	"github.com/berquerant/ndql/pkg/parse"
	"github.com/berquerant/ndql/pkg/tree"
	"github.com/berquerant/ndql/pkg/util"
	"github.com/stretchr/testify/assert"
)

type asIterCase struct {
	title string
	data  []*tree.N
	query string
	want  []*tree.N
	err   error
	opts  []tree.Option
}

func runAsIterCases(t *testing.T, cases []asIterCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			r, err := parse.NewSQLParser().Parse(tc.query)
			if !assert.Nil(t, err, "query syntax: %s", errorx.AsString(err)) {
				return
			}
			it, err := tree.AsIter(context.TODO(), slices.Values(tc.data), r.Nodes[0], tc.opts...)
			if tc.err != nil {
				assert.ErrorIs(t, err, tc.err, errorx.AsString(err))
				return
			}
			if !assert.Nil(t, err, errorx.AsString(err)) {
				return
			}
			got := slices.Collect(it)
			assert.Equal(t, tc.want, got)
		})
	}
}

func newNodes(v []map[string]node.Data) []*tree.N {
	r := make([]*tree.N, len(v))
	for i, x := range v {
		r[i] = node.FromMap(x)
	}
	return r
}

func TestAsChan(t *testing.T) {
	var (
		newNodeList = func(n int) []*tree.N {
			r := make([]*tree.N, n)
			for i := range n {
				r[i] = node.FromMap(map[string]node.Data{
					"i": node.Int(i),
				})
			}
			return r
		}
	)
	for _, tc := range []struct {
		concurrency int
		n           int
	}{
		{
			concurrency: 1,
			n:           0,
		},
		{
			concurrency: 1,
			n:           1,
		},
		{
			concurrency: 1,
			n:           100,
		},
		{
			concurrency: 2,
			n:           0,
		},
		{
			concurrency: 2,
			n:           1,
		},
		{
			concurrency: 2,
			n:           100,
		},
		{
			concurrency: 4,
			n:           1000,
		},
	} {
		t.Run(fmt.Sprintf("n%d_concurrency%d", tc.n, tc.concurrency), func(t *testing.T) {
			r, err := parse.NewSQLParser().Parse(`select *`)
			if !assert.Nil(t, err, "query syntax: %s", errorx.AsString(err)) {
				return
			}
			var (
				data  = newNodeList(tc.n)
				gotC  = make(chan *tree.N, 100)
				got   = []*tree.N{}
				doneC = make(chan struct{})
			)
			go func() {
				for x := range gotC {
					got = append(got, x)
				}
				close(doneC)
			}()
			if !assert.Nil(t, tree.AsChan(context.TODO(), slices.Values(data), r.Nodes[0], tc.concurrency, gotC)) {
				return
			}
			<-doneC
			slices.SortStableFunc(got, func(a, b *tree.N) int {
				x := util.MustOK(a.Get("i")).Any().(int64)
				y := util.MustOK(b.Get("i")).Any().(int64)
				return int(x - y)
			})
			assert.Equal(t, data, got)
		})
	}
}

func TestAsIterFromWhere(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "where",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
				{
					"k1": node.Int(0),
				},
			}),
			query: `select * where k1 > 0`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
		},
		{
			title: "from as select as",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
			query: `select t1.k1 as k10 from (select *) as t1`,
			want: newNodes([]map[string]node.Data{
				{
					tree.KeyFromName("t1.k10").String(): node.Int(1),
				},
			}),
		},
		{
			title: "from as with builtin column",
			data: newNodes([]map[string]node.Data{
				{
					node.KeySize: node.Int(100),
					"k1":         node.Int(1),
				},
				{
					"k1": node.Int(2),
				},
			}),
			query: `select * from (select *) as t1`,
			want: newNodes([]map[string]node.Data{
				{
					node.KeySize:                       node.Int(100),
					tree.KeyFromName("t1.k1").String(): node.Int(1),
				},
				{
					tree.KeyFromName("t1.k1").String(): node.Int(2),
				},
			}),
		},
		{
			title: "from as",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
			query: `select * from (select k1) as t1`,
			want: newNodes([]map[string]node.Data{
				{
					tree.KeyFromName("t1.k1").String(): node.Int(1),
				},
			}),
		},
		{
			title: "from",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
			query: `select * from (select k1)`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
		},
	})
}

func TestAsIterCaseMultiple(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "case multiple cases",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
				{
					"k1": node.Int(0),
				},
				{
					"k1": node.Int(-1),
				},
			}),
			query: `select case
  when k1 = 1 then "one"
  when k1 = 0 then "zero"
  else false
end as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("one"),
				},
				{
					"k1": node.String("zero"),
				},
				{
					"k1": node.Bool(false),
				},
			}),
		},
		{
			title: "case value multiple cases",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
				{
					"k1": node.Int(0),
				},
				{
					"k1": node.Int(-1),
				},
			}),
			query: `select case k1
  when 1 then "one"
  when 0 then "zero"
  else false
end as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("one"),
				},
				{
					"k1": node.String("zero"),
				},
				{
					"k1": node.Bool(false),
				},
			}),
		},
	})
}

func TestAsIterCaseSingle(t *testing.T) {
	runAsIterCases(t, []asIterCase{
		{
			title: "case match",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
			query: `select case when k1 > 0 then 100 end as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(100),
				},
			}),
		},
		{
			title: "case no match no else",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(-1),
				},
			}),
			query: `select case when k1 > 0 then 100 end as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.NewNull(),
				},
			}),
		},
		{
			title: "case no match",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(-1),
				},
			}),
			query: `select case when k1 > 0 then 100 else 1000 end as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1000),
				},
			}),
		},
		{
			title: "case value match",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(1),
				},
			}),
			query: `select case k1 when 1 then "one" end as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("one"),
				},
			}),
		},
		{
			title: "case value no match no else",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(2),
				},
			}),
			query: `select case k1 when 1 then "one" end as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.NewNull(),
				},
			}),
		},
		{
			title: "case value no match",
			data: newNodes([]map[string]node.Data{
				{
					"k1": node.Int(2),
				},
			}),
			query: `select case k1 when 1 then "one" else "ELSE" end as k1`,
			want: newNodes([]map[string]node.Data{
				{
					"k1": node.String("ELSE"),
				},
			}),
		},
	})
}
