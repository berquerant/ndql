package tree

import (
	"fmt"

	"github.com/berquerant/ndql/pkg/errorx"
	"github.com/berquerant/ndql/pkg/iterx"
	"github.com/berquerant/ndql/pkg/node"
	. "github.com/berquerant/ndql/pkg/parse"
)

func (v TreeVisitor) VisitValueExpr(n *ValueExpr) (NFunction, error) {
	x, err := v.visitValueExprData(n)
	if err != nil {
		return nil, v.newErr(err, n, "ValueExpr")
	}
	return ReturnContainerValue("ValueExpr", func(_ ND) (ND, error) {
		return x, nil
	}), nil
}

func (v TreeVisitor) visitValueExprData(n *ValueExpr) (ND, error) {
	switch n.Kind {
	case ValueNull:
		return node.NewNull(), nil
	case ValueBool:
		return node.Bool(n.BoolVal), nil
	case ValueInt:
		return node.Int(n.IntVal), nil
	case ValueUint:
		return node.Int(int64(n.UintVal)), nil
	case ValueFloat:
		return node.Float(n.FloatVal), nil
	case ValueString:
		return node.String(n.StrVal), nil
	default:
		return nil, v.notImplemented(n, "unknown ValueExpr(kind=%s)", n.Kind)
	}
}

// A single value as a Node.
type ValueContainer struct {
	*N
}

func AsValueContainer(n *N) *ValueContainer {
	if n == nil {
		n = node.New()
	}
	return &ValueContainer{n}
}

func (c *ValueContainer) SetContainerValue(v ND)        { c.Set(NodeValueKey, v) }
func (c *ValueContainer) GetContainerValue() (ND, bool) { return c.Get(NodeValueKey) }

// GetFirstValue unwraps the value.
// Returns the key, value and exists value or not.
func (c *ValueContainer) GetFirstValue() (string, ND, bool) {
	keys := c.Keys()
	if len(keys) == 0 {
		return "", nil, false
	}
	v, ok := c.Get(keys[0])
	return keys[0], v, ok
}

// Create a function that converts a ValueContainer.
func ReturnContainerValue(name string, f func(ND) (ND, error)) NFunction {
	return iterx.NewMapFunction(func(n *N) (*N, error) {
		key, value, ok := AsValueContainer(n).GetFirstValue()
		if !ok {
			return nil, fmt.Errorf("%w: %s no upstream value", errorx.WithVerbose(ErrInvalidValue, n), name)
		}
		got, err := f(value)
		if err != nil {
			return nil, fmt.Errorf("%w: %s failed, key=%s", errorx.WithVerbose(err, n), name, key)
		}
		r := AsValueContainer(node.New())
		r.SetContainerValue(got)
		return r.N, nil
	})
}

// Extract a single value from Expr.
func (v TreeVisitor) visitValueExpr(n ExprNode) (ND, error) {
	switch n := n.(type) {
	case *ValueExpr:
		return v.visitValueExprData(n)
	default:
		return nil, v.notImplemented(n, "want ValueExpr")
	}
}
