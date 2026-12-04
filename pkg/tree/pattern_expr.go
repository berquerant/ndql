package tree

import (
	"fmt"

	"github.com/berquerant/ndql/pkg/iterx"
	"github.com/berquerant/ndql/pkg/node"
	. "github.com/berquerant/ndql/pkg/parse"
)

// REGEXP
func (v TreeVisitor) VisitRegexpExpr(n *RegexpExpr) (NFunction, error) {
	f, err := v.VisitExpr(n.Expr)
	if err != nil {
		return nil, v.newErr(err, n, "RegexpExpr expr")
	}
	g, err := v.visitValueExpr(n.Pattern)
	if err != nil {
		return nil, v.newErr(err, n, "RegexpExpr pattern")
	}
	return iterx.CombineFunction(f, ReturnContainerValue("RegexpExpr", func(x ND) (ND, error) {
		r, err := x.AsOp().Regexp(g.AsOp())
		if err != nil {
			return nil, fmt.Errorf("%w: eval", err)
		}
		if n.Not {
			if r, err = r.Not(); err != nil {
				return nil, fmt.Errorf("%w: not", err)
			}
		}
		return r.AsData(), nil
	}))
}

// LIKE
func (v TreeVisitor) VisitLikeExpr(n *LikeExpr) (NFunction, error) {
	f, err := v.VisitExpr(n.Expr)
	if err != nil {
		return nil, v.newErr(err, n, "LikeExpr expr")
	}
	g, err := v.visitValueExpr(n.Pattern)
	if err != nil {
		return nil, v.newErr(err, n, "LikeExpr pattern")
	}
	return iterx.CombineFunction(f, ReturnContainerValue("LikeExpr", func(x ND) (ND, error) {
		r, err := x.AsOp().Like(g.AsOp())
		if err != nil {
			return nil, fmt.Errorf("%w: eval", err)
		}
		if n.Not {
			if r, err = r.Not(); err != nil {
				return nil, fmt.Errorf("%w: not", err)
			}
		}
		return r.AsData(), nil
	}))
}

// IN (...)
func (v TreeVisitor) VisitInExpr(n *InExpr) (NFunction, error) {
	f, err := v.VisitExpr(n.Expr)
	if err != nil {
		return nil, v.newErr(err, n, "InExpr expr")
	}
	list := make([]*OP, len(n.List))
	for i, x := range n.List {
		d, err := v.visitValueExpr(x)
		if err != nil {
			return nil, v.newErr(err, n, "InExpr list[%d]", i)
		}
		list[i] = d.AsOp()
	}
	return iterx.CombineFunction(f, ReturnContainerValue("InExpr", func(x ND) (ND, error) {
		return node.Bool(x.AsOp().In(list...) != n.Not), nil
	}))
}

// BETWEEN ... AND ...
func (v TreeVisitor) VisitBetweenExpr(n *BetweenExpr) (NFunction, error) {
	f, err := v.VisitExpr(n.Expr)
	if err != nil {
		return nil, v.newErr(err, n, "BetweenExpr expr")
	}
	left, err := v.visitValueExpr(n.Left)
	if err != nil {
		return nil, v.newErr(err, n, "BetweenExpr left")
	}
	right, err := v.visitValueExpr(n.Right)
	if err != nil {
		return nil, v.newErr(err, n, "BetweenExpr right")
	}
	return iterx.CombineFunction(f, ReturnContainerValue("BetweenExpr", func(x ND) (ND, error) {
		b, err := x.AsOp().Between(left.AsOp(), right.AsOp())
		if err != nil {
			return nil, err
		}
		return node.Bool(b != n.Not), nil
	}))
}
