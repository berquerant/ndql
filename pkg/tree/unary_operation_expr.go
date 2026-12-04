package tree

import (
	"github.com/berquerant/ndql/pkg/iterx"
	. "github.com/berquerant/ndql/pkg/parse"
)

func (v TreeVisitor) VisitUnaryExpr(n *UnaryExpr) (NFunction, error) {
	f, err := v.VisitExpr(n.Expr)
	if err != nil {
		return nil, v.newErr(err, n, "UnaryExpr expr")
	}
	name, g, err := v.newUnaryOperationNodeDataMapper(n)
	if err != nil {
		return nil, err
	}
	return iterx.CombineFunction(f, ReturnContainerValue(name, func(x ND) (ND, error) {
		r, err := g(x.AsOp())
		if err != nil {
			return nil, err
		}
		return r.AsData(), nil
	}))
}

func (v TreeVisitor) newUnaryOperationNodeDataMapper(n *UnaryExpr) (string, func(*OP) (*OP, error), error) {
	switch n.Op {
	case UnaryMinus, UnaryNot: // -, NOT
		return "Not", func(v *OP) (*OP, error) {
			return v.Not()
		}, nil
	case UnaryBitNot: // ~
		return "BitNot", func(v *OP) (*OP, error) {
			return v.BitNot()
		}, nil
	default:
		return "", nil, v.notImplemented(n, "unknown UnaryExpr op")
	}
}
