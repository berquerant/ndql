package node_test

import (
	"math"
	"testing"

	"github.com/berquerant/ndql/pkg/node"
)

func TestConcatWs(t *testing.T) {
	runVariadicOpTest(t, func(v ...node.Data) (node.Data, error) {
		xs := DataListToOpList(v...)
		r, err := xs[0].ConcatWs(xs[1:]...)
		if err != nil {
			return nil, err
		}
		return r.AsData(), nil
	}, []*variadicOpTestacase{
		{
			v: []node.Data{node.Int(1)},
		},
		{
			v:    []node.Data{node.String(",")},
			want: node.String(""),
		},
		{
			v: []node.Data{
				node.String(","),
				node.String("a"),
			},
			want: node.String("a"),
		},
		{
			v: []node.Data{
				node.String(","),
				node.String("a"),
				node.String("b"),
			},
			want: node.String("a,b"),
		},
		{
			v: []node.Data{
				node.String(","),
				node.String("a"),
				node.String("b"),
				node.String("c"),
			},
			want: node.String("a,b,c"),
		},
		{
			v: []node.Data{
				node.String(","),
				node.String("a"),
				node.String("b"),
				node.String("c"),
				node.NewNull(),
			},
		},
	})
}

func TestInstr(t *testing.T) {
	bb := defaultFailedBinaryOpTestcaseBuilder()
	bb.
		perm(bb.except(bb.s())...)
	runBinaryOpTest(t, func(left, right node.Data) (node.Data, error) {
		x, err := left.AsOp().Instr(right.AsOp())
		if err != nil {
			return nil, err
		}
		return x.AsData(), nil
	}, bb.build(), []*binaryOpTestacase{
		{
			left:  node.String("a"),
			right: node.String("a"),
			want:  node.Int(1),
		},
		{
			left:  node.String("b"),
			right: node.String("a"),
			want:  node.Int(0),
		},
		{
			left:  node.String("abc"),
			right: node.String("b"),
			want:  node.Int(2),
		},
	})
}

func TestInstrCount(t *testing.T) {
	bb := defaultFailedBinaryOpTestcaseBuilder()
	bb.
		perm(bb.except(bb.s())...)
	runBinaryOpTest(t, func(left, right node.Data) (node.Data, error) {
		x, err := left.AsOp().InstrCount(right.AsOp())
		if err != nil {
			return nil, err
		}
		return x.AsData(), nil
	}, bb.build(), []*binaryOpTestacase{
		{
			left:  node.String("a"),
			right: node.String("a"),
			want:  node.Int(1),
		},
		{
			left:  node.String("b"),
			right: node.String("a"),
			want:  node.Int(0),
		},
		{
			left:  node.String("abca"),
			right: node.String("a"),
			want:  node.Int(2),
		},
	})
}

func TestSubstr(t *testing.T) {
	runVariadicOpTest(t, func(v ...node.Data) (node.Data, error) {
		xs := DataListToOpList(v...)
		r, err := xs[0].Substr(xs[1:]...)
		if err != nil {
			return nil, err
		}
		return r.AsData(), nil
	}, []*variadicOpTestacase{
		{
			v: []node.Data{
				node.String(""),
				node.Int(1),
			},
			want: node.String(""),
		},
		{
			v: []node.Data{
				node.String("abcd"),
				node.Int(1),
			},
			want: node.String("abcd"),
		},
		{
			v: []node.Data{
				node.String("abcd"),
				node.Int(2),
			},
			want: node.String("bcd"),
		},
		{
			v: []node.Data{
				node.String("abcd"),
				node.Int(2),
				node.Int(2),
			},
			want: node.String("bc"),
		},
		{
			v: []node.Data{
				node.String("abcd"),
				node.Int(-1),
			},
			want: node.String("d"),
		},
		{
			v: []node.Data{
				node.String("abcd"),
				node.Int(-2),
			},
			want: node.String("cd"),
		},
		{
			v: []node.Data{
				node.String("abcd"),
				node.Int(-3),
			},
			want: node.String("bcd"),
		},
		{
			v: []node.Data{
				node.String("abcd"),
				node.Int(-4),
			},
			want: node.String("abcd"),
		},
	})
}

func TestSubstrEdgeCases(t *testing.T) {
	runVariadicOpTest(t, func(v ...node.Data) (node.Data, error) {
		xs := DataListToOpList(v...)
		r, err := xs[0].Substr(xs[1:]...)
		if err != nil {
			return nil, err
		}
		return r.AsData(), nil
	}, []*variadicOpTestacase{
		{
			v:    []node.Data{node.String(""), node.Int(-1)},
			want: node.String(""),
		},
		{
			v:    []node.Data{node.String("abc"), node.Int(0), node.Int(2)},
			want: node.String(""),
		},
		{
			v:    []node.Data{node.String("abc"), node.Int(10)},
			want: node.String(""),
		},
		{
			v:    []node.Data{node.String("abc"), node.Int(1), node.Int(-5)},
			want: node.String(""),
		},
		{
			v:    []node.Data{node.String("abc"), node.Int(2), node.Int(math.MaxInt64)},
			want: node.String("bc"),
		},
		{
			v:    []node.Data{node.String("abcd"), node.Int(math.MinInt64), node.Int(2)},
			want: node.String("ab"),
		},
	})
}

func TestSubstrIndex(t *testing.T) {
	runVariadicOpTest(t, func(v ...node.Data) (node.Data, error) {
		xs := DataListToOpList(v...)
		r, err := xs[0].SubstrIndex(xs[1], xs[2])
		if err != nil {
			return nil, err
		}
		return r.AsData(), nil
	}, []*variadicOpTestacase{
		{
			v: []node.Data{
				node.String("a.b.c"),
				node.String("."),
				node.Int(1),
			},
			want: node.String("a"),
		},
		{
			v: []node.Data{
				node.String("a.b.c"),
				node.String("."),
				node.Int(2),
			},
			want: node.String("a.b"),
		},
		{
			v: []node.Data{
				node.String("a.b.c"),
				node.String("."),
				node.Int(3),
			},
			want: node.String("a.b.c"),
		},
		{
			v: []node.Data{
				node.String("a.b.c"),
				node.String("."),
				node.Int(4),
			},
			want: node.String("a.b.c"),
		},
		{
			v: []node.Data{
				node.String("a.b.c"),
				node.String("."),
				node.Int(0),
			},
			want: node.String(""),
		},
		{
			v: []node.Data{
				node.String("a.b.c"),
				node.String("."),
				node.Int(-1),
			},
			want: node.String("c"),
		},
		{
			v: []node.Data{
				node.String("a.b.c"),
				node.String("."),
				node.Int(-2),
			},
			want: node.String("b.c"),
		},
		{
			v: []node.Data{
				node.String("a.b.c"),
				node.String("."),
				node.Int(math.MinInt64),
			},
			want: node.String("a.b.c"),
		},
	})
}

func TestReplace(t *testing.T) {
	runVariadicOpTest(t, func(v ...node.Data) (node.Data, error) {
		xs := DataListToOpList(v...)
		r, err := xs[0].Replace(xs[1], xs[2])
		if err != nil {
			return nil, err
		}
		return r.AsData(), nil
	}, []*variadicOpTestacase{
		{
			v: []node.Data{
				node.String("a.b.c"),
				node.String("."),
				node.String("|"),
			},
			want: node.String("a|b|c"),
		},
		{
			v: []node.Data{
				node.String(""),
				node.String("."),
				node.String("|"),
			},
			want: node.String(""),
		},
	})
}

func TestTrim(t *testing.T) {
	runVariadicOpTest(t, func(v ...node.Data) (node.Data, error) {
		xs := DataListToOpList(v...)
		r, err := xs[0].Trim(xs[1:]...)
		if err != nil {
			return nil, err
		}
		return r.AsData(), nil
	}, []*variadicOpTestacase{
		{
			v: []node.Data{
				node.String("  space "),
			},
			want: node.String("space"),
		},
		{
			v: []node.Data{
				node.String("xxxXXXyyxx"),
				node.String("xy"),
			},
			want: node.String("XXX"),
		},
	})
}
