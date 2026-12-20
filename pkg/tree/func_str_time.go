package tree

import (
	"github.com/berquerant/ndql/pkg/node"
	. "github.com/berquerant/ndql/pkg/parse"
)

func (v TreeVisitor) funcCallLen(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncLen, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Len() }))
}

// @title size(value: String) -> Int
// @path syntax.functions.size
// @document
// The number of bytes in a String.
func (v TreeVisitor) funcCallSize(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncSize, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Size() }))
}

// @title format(format: String, args...) -> String
// @path syntax.functions.format
// @document
// [fmt.Sprintf](https://pkg.go.dev/fmt#Sprintf).
func (v TreeVisitor) funcCallFormat(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncFormat, 1, FuncArgMaxLen,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Format(x[1:]...)
		}),
	)
}

func (v TreeVisitor) funcCallLower(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncLower, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Lower() }))
}
func (v TreeVisitor) funcCallUpper(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncUpper, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Upper() }))
}
func (v TreeVisitor) funcCallSha2(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncSha2, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Sha2() }))
}
func (v TreeVisitor) funcCallRegexpCount(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncRegexpCount, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].RegexpCount(x[1])
		}),
	)
}
func (v TreeVisitor) funcCallRegexpInstr(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncRegexpInstr, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].RegexpInstr(x[1])
		}),
	)
}
func (v TreeVisitor) funcCallRegexpSubstr(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncRegexpSubstr, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].RegexpSubstr(x[1])
		}),
	)
}
func (v TreeVisitor) funcCallRegexpReplace(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncRegexpReplace, 3, 3,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].RegexpReplace(x[1], x[2])
		}),
	)
}
func (v TreeVisitor) funcCallRegexpLike(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncRegexpLike, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Regexp(x[1])
		}),
	)
}
func (v TreeVisitor) funcCallConcatWs(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncConcatWs, 1, FuncArgMaxLen,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].ConcatWs(x[1:]...)
		}),
	)
}
func (v TreeVisitor) funcCallInstr(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncInstr, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Instr(x[1])
		}),
	)
}
func (v TreeVisitor) funcCallInstrCount(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncInstrCount, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].InstrCount(x[1])
		}),
	)
}
func (v TreeVisitor) funcCallSubstr(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncSubstr, 2, 3,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Substr(x[1:]...)
		}),
	)
}
func (v TreeVisitor) funcCallSubstrIndex(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncSubstrIndex, 3, 3,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].SubstrIndex(x[1], x[2])
		}),
	)
}
func (v TreeVisitor) funcCallReplace(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncReplace, 3, 3,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Replace(x[1], x[2])
		}),
	)
}
func (v TreeVisitor) funcCallTrim(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncTrim, 1, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].Trim(x[1:]...)
		}),
	)
}

//
// time
//

// @title strtotime(string: String, format: String) -> Time
// @path syntax.functions.strtotime
// @document
// Parse `string` using Go `format` layout in UTC, equivalent to [time.ParseInLocation](https://pkg.go.dev/time#ParseInLocation) with `time.UTC` (note: argument order is `(string, format)`, reversed from Go's `time.Parse(layout, value)`).
func (v TreeVisitor) funcCallStrToTime(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncStrToTime, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].StrToTime(x[1])
		}),
	)
}

// @title timeformat(t: Time, format: String) -> String
// @path syntax.functions.timeformat
// @document
// [time.Time.Format](https://pkg.go.dev/time#Time.Format).
func (v TreeVisitor) funcCallTimeFormat(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncTimeFormat, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].TimeFormat(x[1])
		}),
	)
}

func (v TreeVisitor) funcCallYear(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncYear, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Year() }))
}
func (v TreeVisitor) funcCallMonth(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncMonth, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Month() }))
}
func (v TreeVisitor) funcCallDay(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncDay, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Day() }))
}
func (v TreeVisitor) funcCallHour(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncHour, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Hour() }))
}
func (v TreeVisitor) funcCallMinute(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncMinute, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Minute() }))
}
func (v TreeVisitor) funcCallSecond(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncSecond, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Second() }))
}
func (v TreeVisitor) funcCallDayOfWeek(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncDayOfWeek, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.DayOfWeek() }))
}
func (v TreeVisitor) funcCallDayOfYear(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncDayOfYear, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.DayOfYear() }))
}
func (v TreeVisitor) funcCallNewTime(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncNewTime, 1, 6,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].NewTime(x[1:]...)
		}),
	)
}
// @title sleep(second: Int | Float | Duration) -> Int
// @path syntax.functions.sleep
// @document
// Pause execution for the specified duration (requires `--allow delay`, `--allow func:sleep`, or `--unsafe`).
func (v TreeVisitor) funcCallSleep(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncSleep, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.SleepContext(v.ctx) }))
}
func (v TreeVisitor) funcCallNow(args []ExprNode) (NFunction, error) {
	return v.newNullaryArgUnaryRetFunction(args, FuncNow, func() (ND, error) { return node.Now().AsData(), nil })
}

//
// path
//

// @title dir(path: String) -> String
// @path syntax.functions.dir
// @document
// [filepath.Dir](https://pkg.go.dev/path/filepath#Dir).
func (v TreeVisitor) funcCallDir(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncDir, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Dir() }))
}

// @title basename(path: String) -> String
// @path syntax.functions.basename
// @document
// [filepath.Base](https://pkg.go.dev/path/filepath#Base).
func (v TreeVisitor) funcCallBasename(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncBasename, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Basename() }))
}

// @title extension(path: String) -> String
// @path syntax.functions.extension
// @document
// [filepath.Ext](https://pkg.go.dev/path/filepath#Ext).
func (v TreeVisitor) funcCallExtension(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncExtension, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Extension() }))
}

// @title abspath(path: String) -> String
// @path syntax.functions.abspath
// @document
// [filepath.Abs](https://pkg.go.dev/path/filepath#Abs) (requires `--allow fs`, `--allow func:abspath`, or `--unsafe`).
func (v TreeVisitor) funcCallAbsPath(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncAbsPath, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.AbsPath() }))
}

// @title relpath(path: String, base: String) -> String
// @path syntax.functions.relpath
// @document
// [filepath.Rel](https://pkg.go.dev/path/filepath#Rel) (note: argument order is `(path, base)`, reversed from Go's `filepath.Rel(basepath, targpath)`).
func (v TreeVisitor) funcCallRelPath(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncRelPath, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].RelPath(x[1])
		}),
	)
}

//
// etc
//

// @title inverse(value: Float | Int) -> Float, inverse(value: String) -> String
// @path syntax.functions.inverse
// @document
// ## Float, Int
// Calculate inverse of the value.
//
// ## String
// Reverse the String.
func (v TreeVisitor) funcCallInverse(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncInverse, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Inverse() }))
}

// @title envor(name: String, default: Any) -> String | Any
// @path syntax.functions.envor
// @document
// [os.Getenv](https://pkg.go.dev/os#Getenv), returning `default` (any type, as-is) if unset or empty (requires `--allow env`, `--allow func:envor`, or `--unsafe`).
func (v TreeVisitor) funcCallEnvOr(args []ExprNode) (NFunction, error) {
	return v.newVariadicArgUnaryRetFunction(args, FuncEnvOr, 2, 2,
		AsVariadicArgUnaryRetNodeDataFunction(func(x ...*OP) (*OP, error) {
			return x[0].EnvOr(x[1])
		}),
	)
}

// @title env(name: String) -> String | Null
// @path syntax.functions.env
// @document
// [os.Getenv](https://pkg.go.dev/os#Getenv), returning `Null` if unset or empty (requires `--allow env`, `--allow func:env`, or `--unsafe`).
func (v TreeVisitor) funcCallEnv(args []ExprNode) (NFunction, error) {
	return v.newUnaryArgUnaryRetFunction(args, FuncEnv, AsUnaryArgUnaryRetNodeDataFunction(func(x *OP) (*OP, error) { return x.Env() }))
}
