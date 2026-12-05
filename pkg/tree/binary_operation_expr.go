package tree

import (
	"errors"
	"fmt"

	"github.com/berquerant/ndql/pkg/iterx"
	"github.com/berquerant/ndql/pkg/node"
	. "github.com/berquerant/ndql/pkg/parse"
	"github.com/berquerant/ndql/pkg/util"
)

func (v TreeVisitor) VisitBinaryExpr(n *BinaryExpr) (NFunction, error) {
	f, err := v.VisitExpr(n.Left)
	if err != nil {
		return nil, v.newErr(err, n, "BinaryExpr: left")
	}
	g, err := v.VisitExpr(n.Right)
	if err != nil {
		return nil, v.newErr(err, n, "BinaryExpr: right")
	}
	if !(f.RetArity() == iterx.Unary && g.RetArity() == iterx.Unary) {
		return nil, v.invalidTree(n, "BinaryExpr: left and right should be unary")
	}
	_, op, err := v.newBinaryOperation(n)
	if err != nil {
		return nil, v.newErr(err, n, "BinaryExpr: invalid operation")
	}
	return iterx.NewMapFunction(func(x *N) (*N, error) {
		l, err := f.CallAny(x)
		if err != nil {
			return nil, v.newErr(err, n, "BinaryExpr: eval left")
		}
		r, err := g.CallAny(x)
		if err != nil {
			return nil, v.newErr(err, n, "BinaryExpr: eval right")
		}
		left, right := l[0], r[0]
		_, lv, ok := AsValueContainer(left).GetFirstValue()
		if !ok {
			return nil, v.invalidValue(n, "BinaryExpr: no left value")
		}
		_, rv, ok := AsValueContainer(right).GetFirstValue()
		if !ok {
			return nil, v.invalidValue(n, "BinaryExpr: no right value")
		}
		got, err := op(lv.AsOp(), rv.AsOp())
		if err != nil {
			return nil, v.newErr(err, n, "BinaryExpr: exec")
		}
		res := AsValueContainer(node.New())
		res.SetContainerValue(got.AsData())
		return res.N, nil
	}), nil
}

func (v TreeVisitor) newBinaryOperation(n *BinaryExpr) (string, func(*OP, *OP) (*OP, error), error) {
	switch n.Op {
	case OpAnd: // AND
		return "LogicAnd", func(x, y *OP) (*OP, error) { return x.LogicalAnd(y) }, nil
	case OpOr: // OR
		return "LogicOr", func(x, y *OP) (*OP, error) { return x.LogicalOr(y) }, nil
	case OpXor: // XOR
		return "LogicXor", func(x, y *OP) (*OP, error) { return x.LogicalXor(y) }, nil
	case OpPlus: // +
		return "Plus", func(x, y *OP) (*OP, error) { return x.Add(y) }, nil
	case OpMinus: // -
		return "Minus", func(x, y *OP) (*OP, error) { return x.Subtract(y) }, nil
	case OpMul: // *
		return "Mul", func(x, y *OP) (*OP, error) { return x.Multiply(y) }, nil
	case OpDiv: // /
		return "Div", func(x, y *OP) (*OP, error) { return x.Divide(y) }, nil
	case OpMod: // %
		return "Mod", func(x, y *OP) (*OP, error) { return x.Mod(y) }, nil
	case OpLShift: // <<
		return "LeftShift", func(x, y *OP) (*OP, error) { return x.LeftShift(y) }, nil
	case OpRShift: // >>
		return "RightShift", func(x, y *OP) (*OP, error) { return x.RightShift(y) }, nil
	default:
		cmpFunc, err := v.compareBinaryOperation(n)
		if err != nil {
			return "", nil, fmt.Errorf("%w: op=%s", errors.Join(ErrNotImplemented, err), n.Op)
		}
		return "Compare", func(x, y *OP) (*OP, error) {
			return node.Bool(cmpFunc(x.Compare(y))).AsOp(), nil
		}, nil
	}
}

func (v TreeVisitor) compareBinaryOperation(n *BinaryExpr) (func(node.CompareResult) bool, error) {
	switch n.Op {
	case OpGE: // >=
		return func(r node.CompareResult) bool { return r == util.CompareGreater || r == util.CompareEqual }, nil
	case OpLE: // <=
		return func(r node.CompareResult) bool { return r == util.CompareLess || r == util.CompareEqual }, nil
	case OpEQ: // =
		return func(r node.CompareResult) bool { return r == util.CompareEqual }, nil
	case OpNE: // <>, !=
		return func(r node.CompareResult) bool { return r != util.CompareEqual && r != util.CompareUnknown }, nil
	case OpLT: // <
		return func(r node.CompareResult) bool { return r == util.CompareLess }, nil
	case OpGT: // >
		return func(r node.CompareResult) bool { return r == util.CompareGreater }, nil
	default:
		return nil, v.invalidTree(n, "BinaryExpr unknown compare code")
	}
}
