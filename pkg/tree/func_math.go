package tree

import (
	"github.com/berquerant/ndql/pkg/node"
	. "github.com/berquerant/ndql/pkg/parse"
)

func (v TreeVisitor) funcCallToInt(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncToInt, func(x ND) (ND, error) { return x.AsOp().AsInt() })
}

// @title to_float(value) -> Float
// @path syntax.functions.to_float
// @document
// See data.cast
func (v TreeVisitor) funcCallToFloat(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncToFloat, func(x ND) (ND, error) { return x.AsOp().AsFloat() })
}

// @title to_bool(value) -> Bool
// @path syntax.functions.to_bool
// @document
// See data.cast
func (v TreeVisitor) funcCallToBool(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncToBool, func(x ND) (ND, error) { return x.AsOp().AsBool() })
}

// @title to_string(value) -> String
// @path syntax.functions.to_string
// @document
// See data.cast
func (v TreeVisitor) funcCallToString(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncToString, func(x ND) (ND, error) { return x.AsOp().AsString() })
}

// @title to_time(value) -> Time
// @path syntax.functions.to_time
// @document
// See data.cast
func (v TreeVisitor) funcCallToTime(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncToTime, func(x ND) (ND, error) { return x.AsOp().AsTime() })
}

// @title to_duration(value) -> Duration
// @path syntax.functions.to_duration
// @document
// See data.cast
func (v TreeVisitor) funcCallToDuration(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncToDuration, func(x ND) (ND, error) { return x.AsOp().AsDuration() })
}

//
// common
//

func (v TreeVisitor) funcCallLeast(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncLeast, 1, FuncArgMaxLen,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Least(x[1:]...), nil
		}))
}
func (v TreeVisitor) funcCallGreatest(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncGreatest, 1, FuncArgMaxLen,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Greatest(x[1:]...), nil
		}))
}
func (v TreeVisitor) funcCallCoalesce(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncCoalesce, 1, FuncArgMaxLen,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Coalesce(x[1:]...), nil
		}))
}

//
// control
//

func (v TreeVisitor) funcCallIf(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncIf, 3, 3,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].If(x[1], x[2]), nil
		}))
}
func (v TreeVisitor) funcCallIfNull(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncIfNull, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].IfNull(x[1]), nil
		}))
}
func (v TreeVisitor) funcCallNullIf(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncNullIf, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].NullIf(x[1]), nil
		}))
}

//
// math
//

func (v TreeVisitor) funcCallAbs(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncAbs, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Abs() }))
}
func (v TreeVisitor) funcCallSqrt(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncSqrt, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Sqrt() }))
}
func (v TreeVisitor) funcCallDegrees(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncDegrees, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Degrees() }))
}
func (v TreeVisitor) funcCallRadians(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncRadians, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Radians() }))
}
func (v TreeVisitor) funcCallAcos(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncAcos, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Acos() }))
}
func (v TreeVisitor) funcCallAsin(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncAsin, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Asin() }))
}
func (v TreeVisitor) funcCallAtan(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncAtan, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Atan() }))
}
func (v TreeVisitor) funcCallCos(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncCos, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Cos() }))
}
func (v TreeVisitor) funcCallSin(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncSin, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Sin() }))
}
func (v TreeVisitor) funcCallTan(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncTan, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Tan() }))
}
func (v TreeVisitor) funcCallCot(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncCot, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Cot() }))
}
func (v TreeVisitor) funcCallLn(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncLn, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Ln() }))
}
func (v TreeVisitor) funcCallLog2(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncLog2, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Log2() }))
}
func (v TreeVisitor) funcCallLog10(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncLog10, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Log10() }))
}
func (v TreeVisitor) funcCallExp(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncExp, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Exp() }))
}
func (v TreeVisitor) funcCallCeil(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncCeil, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Ceil() }))
}
func (v TreeVisitor) funcCallFloor(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncFloor, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Floor() }))
}
func (v TreeVisitor) funcCallRound(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncRound, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Round() }))
}
func (v TreeVisitor) funcCallAtan2(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncAtan2, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Atan2(x[1])
		}),
	)
}
func (v TreeVisitor) funcCallPow(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncPow, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Pow(x[1])
		}),
	)
}
func (v TreeVisitor) funcCallE(args []ExprNode) (NFunction, error) {
	return v.newNullaryArgUnaryRetFunction(args, FuncE, func() (ND, error) {
		return node.E().AsData(), nil
	})
}
func (v TreeVisitor) funcCallPi(args []ExprNode) (NFunction, error) {
	return v.newNullaryArgUnaryRetFunction(args, FuncPi, func() (ND, error) {
		return node.Pi().AsData(), nil
	})
}
func (v TreeVisitor) funcCallRand(args []ExprNode) (NFunction, error) {
	return v.newNullaryArgUnaryRetFunction(args, FuncRand, func() (ND, error) {
		return node.Rand().AsData(), nil
	})
}

//
// string
//

// @title len(value: String) -> Int
// @path syntax.functions.len
// @document
// The number of characters in a String.
