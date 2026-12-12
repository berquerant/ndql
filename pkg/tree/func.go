package tree

import (
	"fmt"
	"strings"

	. "github.com/berquerant/ndql/pkg/parse"
)

// Function calls except aggregations.
//
// @title Functions
// @path syntax.functions
// @document
// - grep(pattern: String, template: String) -> []Node
// - tmpl(template: String) -> []Node
// - sh(script: String) -> []Node
// - lua(script: String, entrypoint: String) -> []Node
// - expr(expression: String) -> []Node
// - to_int(value) -> Int
// - to_float(value) -> Float
// - to_bool(value) -> Bool
// - to_string(value) -> String
// - to_time(value) -> Time
// - to_duration(value) -> Duration
// - least(value...)
// - greatest(value...)
// - coalesce(value...)
// - if(condition, then, else)
// - ifnull(expr1, expr2)
// - nullif(expr1, expr2)
// - abs(value: Float | Int) -> Float
// - sqrt(value: Float | Int) -> Float
// - degrees(value: Float | Int) -> Float
// - radians(value: Float | Int) -> Float
// - acos(value: Float | Int) -> Float
// - asin(value: Float | Int) -> Float
// - atan(value: Float | Int) -> Float
// - cos(value: Float | Int) -> Float
// - sin(value: Float | Int) -> Float
// - tan(value: Float | Int) -> Float
// - cot(value: Float | Int) -> Float
// - ln(value: Float | Int) -> Float
// - log2(value: Float | Int) -> Float
// - log10(value: Float | Int) -> Float
// - exp(value: Float | Int) -> Float
// - ceil(value: Float | Int) -> Float
// - floor(value: Float | Int) -> Float
// - round(value: Float | Int) -> Float
// - atan2(y: Float | Int, x: Float | Int) -> Float
// - pow(x: Float | Int, y: Float | Int) -> Float
// - e() -> Float
// - pi() -> Float
// - rand() -> Float
// - len(value: String) -> Int
// - size(value: String) -> Int
// - regexp_count(string: String, pattern: String) -> Int
// - regexp_instr(string: String, pattern: String) -> Int
// - regexp_substr(string: String, pattern: String) -> String
// - regexp_replace(string: String, pattern: String, replacement: String) -> String
// - regexp_like(string: String, pattern: String) -> Bool
// - format(format: String, args...) -> String
// - lower(value: String) -> String
// - upper(value: String) -> String
// - sha2(value: String) -> String
// - concat_ws(separator: String, args...: []String) -> String
// - instr(string: String, sub: String) -> Int
// - instr_count(string: String, sub: String) -> Int
// - substr(string: String, position: Int) -> String
// - substr(string: String, position: Int, length: Int) -> String
// - substr_index(string: String, delim: String, count: Int) -> String
// - replace(string: String, from: String, to: String) -> String
// - trim(string: String) -> String
// - trim(string: String, cutset: String) -> String
// - strtotime(string: String, format: String) -> Time
// - timeformat(t: Time, format: String) -> String
// - year(t: Time) -> Int
// - month(t: Time) -> Int
// - day(t: Time) -> Int
// - hour(t: Time) -> Int
// - minute(t: Time) -> Int
// - second(t: Time) -> Int
// - dayofweek(t: Time) -> Int
// - dayofyear(t: Time) -> Int
// - newtime(year: Int) -> Time
// - newtime(year: Int, month: Int) -> Time
// - newtime(year: Int, month: Int, day: Int) -> Time
// - newtime(year: Int, month: Int, day: Int, hour: Int) -> Time
// - newtime(year: Int, month: Int, day: Int, hour: Int, minute: Int) -> Time
// - newtime(year: Int, month: Int, day: Int, hour: Int, minute: Int, second: Int) -> Time
// - sleep(second: Int | Float | Duration) -> Int
// - now() -> Time
// - dir(path: String) -> String
// - basename(path: String) -> String
// - extension(path: String) -> String
// - abspath(path: String) -> String
// - relpath(path: String, base: String) -> String
// - inverse(value: Float | Int) -> Float
// - inverse(value: String) -> String
// - env(name: String) -> String | Null
// - envor(name: String, default: Any) -> String | Any
func (v TreeVisitor) VisitFuncCallExpr(n *FuncCallExpr) (NFunction, error) {
	name := n.LowerName()
	f, err := v.visitFuncCallExpr(n)
	if err != nil {
		return nil, v.newErr(err, n, "FuncCallExpr[%s]", name)
	}
	return f, nil
}

const (
	FuncArgMaxLen = 100
)

const (
	FuncGrep = "grep"
	FuncTmpl = "tmpl"
	FuncSh   = "sh"
	FuncLua  = "lua"
	FuncExpr = "expr"

	FuncToInt      = "to_int"
	FuncToFloat    = "to_float"
	FuncToBool     = "to_bool"
	FuncToString   = "to_string"
	FuncToTime     = "to_time"
	FuncToDuration = "to_duration"

	FuncLeast    = "least"
	FuncGreatest = "greatest"
	FuncCoalesce = "coalesce"

	FuncIf     = "if"
	FuncIfNull = "ifnull"
	FuncNullIf = "nullif"

	FuncAbs     = "abs"
	FuncSqrt    = "sqrt"
	FuncDegrees = "degrees"
	FuncRadians = "radians"
	FuncAcos    = "acos"
	FuncAsin    = "asin"
	FuncAtan    = "atan"
	FuncCos     = "cos"
	FuncSin     = "sin"
	FuncTan     = "tan"
	FuncCot     = "cot"
	FuncLn      = "ln"
	FuncLog2    = "log2"
	FuncLog10   = "log10"
	FuncExp     = "exp"
	FuncCeil    = "ceil"
	FuncFloor   = "floor"
	FuncRound   = "round"
	FuncAtan2   = "atan2"
	FuncPow     = "pow"
	FuncE       = "e"
	FuncPi      = "pi"
	FuncRand    = "rand"

	FuncLen           = "len"
	FuncSize          = "size"
	FuncRegexpCount   = "regexp_count"
	FuncRegexpInstr   = "regexp_instr"
	FuncRegexpSubstr  = "regexp_substr"
	FuncRegexpReplace = "regexp_replace"
	FuncRegexpLike    = "regexp_like"
	FuncFormat        = "format"
	FuncLower         = "lower"
	FuncUpper         = "upper"
	FuncSha2          = "sha2"
	FuncConcatWs      = "concat_ws"
	FuncInstr         = "instr"
	FuncInstrCount    = "instr_count"
	FuncSubstr        = "substr"
	FuncSubstrIndex   = "substr_index"
	FuncReplace       = "replace"
	FuncTrim          = "trim"

	FuncStrToTime  = "strtotime"
	FuncTimeFormat = "timeformat"
	FuncYear       = "year"
	FuncMonth      = "month"
	FuncDay        = "day"
	FuncHour       = "hour"
	FuncMinute     = "minute"
	FuncSecond     = "second"
	FuncDayOfWeek  = "dayofweek"
	FuncDayOfYear  = "dayofyear"
	FuncNewTime    = "newtime"
	FuncSleep      = "sleep"
	FuncNow        = "now"

	FuncDir       = "dir"
	FuncBasename  = "basename"
	FuncExtension = "extension"
	FuncAbsPath   = "abspath"
	FuncRelPath   = "relpath"

	FuncInverse = "inverse"
	FuncEnvOr   = "envor"
	FuncEnv     = "env"
)

type funcCallHandler func(TreeVisitor, []ExprNode) (NFunction, error)

var funcCallHandlers map[string]funcCallHandler

func init() {
	funcCallHandlers = map[string]funcCallHandler{
		FuncExpr:          (TreeVisitor).funcCallExpr,
		FuncLua:           (TreeVisitor).funcCallLua,
		FuncGrep:          (TreeVisitor).funcCallGrep,
		FuncSh:            (TreeVisitor).funcCallSh,
		FuncTmpl:          (TreeVisitor).funcCallTmpl,
		FuncToInt:         (TreeVisitor).funcCallToInt,
		FuncToFloat:       (TreeVisitor).funcCallToFloat,
		FuncToBool:        (TreeVisitor).funcCallToBool,
		FuncToString:      (TreeVisitor).funcCallToString,
		FuncToTime:        (TreeVisitor).funcCallToTime,
		FuncToDuration:    (TreeVisitor).funcCallToDuration,
		FuncLeast:         (TreeVisitor).funcCallLeast,
		FuncGreatest:      (TreeVisitor).funcCallGreatest,
		FuncCoalesce:      (TreeVisitor).funcCallCoalesce,
		FuncIf:            (TreeVisitor).funcCallIf,
		FuncIfNull:        (TreeVisitor).funcCallIfNull,
		FuncNullIf:        (TreeVisitor).funcCallNullIf,
		FuncInverse:       (TreeVisitor).funcCallInverse,
		FuncAbs:           (TreeVisitor).funcCallAbs,
		FuncSqrt:          (TreeVisitor).funcCallSqrt,
		FuncDegrees:       (TreeVisitor).funcCallDegrees,
		FuncRadians:       (TreeVisitor).funcCallRadians,
		FuncAcos:          (TreeVisitor).funcCallAcos,
		FuncAsin:          (TreeVisitor).funcCallAsin,
		FuncAtan:          (TreeVisitor).funcCallAtan,
		FuncCos:           (TreeVisitor).funcCallCos,
		FuncSin:           (TreeVisitor).funcCallSin,
		FuncTan:           (TreeVisitor).funcCallTan,
		FuncCot:           (TreeVisitor).funcCallCot,
		FuncLn:            (TreeVisitor).funcCallLn,
		FuncLog2:          (TreeVisitor).funcCallLog2,
		FuncLog10:         (TreeVisitor).funcCallLog10,
		FuncExp:           (TreeVisitor).funcCallExp,
		FuncCeil:          (TreeVisitor).funcCallCeil,
		FuncFloor:         (TreeVisitor).funcCallFloor,
		FuncRound:         (TreeVisitor).funcCallRound,
		FuncAtan2:         (TreeVisitor).funcCallAtan2,
		FuncPow:           (TreeVisitor).funcCallPow,
		FuncE:             (TreeVisitor).funcCallE,
		FuncPi:            (TreeVisitor).funcCallPi,
		FuncRand:          (TreeVisitor).funcCallRand,
		FuncLen:           (TreeVisitor).funcCallLen,
		FuncSize:          (TreeVisitor).funcCallSize,
		FuncRegexpCount:   (TreeVisitor).funcCallRegexpCount,
		FuncRegexpInstr:   (TreeVisitor).funcCallRegexpInstr,
		FuncRegexpSubstr:  (TreeVisitor).funcCallRegexpSubstr,
		FuncRegexpReplace: (TreeVisitor).funcCallRegexpReplace,
		FuncRegexpLike:    (TreeVisitor).funcCallRegexpLike,
		FuncFormat:        (TreeVisitor).funcCallFormat,
		FuncLower:         (TreeVisitor).funcCallLower,
		FuncUpper:         (TreeVisitor).funcCallUpper,
		FuncSha2:          (TreeVisitor).funcCallSha2,
		FuncConcatWs:      (TreeVisitor).funcCallConcatWs,
		FuncInstr:         (TreeVisitor).funcCallInstr,
		FuncInstrCount:    (TreeVisitor).funcCallInstrCount,
		FuncSubstr:        (TreeVisitor).funcCallSubstr,
		FuncSubstrIndex:   (TreeVisitor).funcCallSubstrIndex,
		FuncReplace:       (TreeVisitor).funcCallReplace,
		FuncTrim:          (TreeVisitor).funcCallTrim,
		FuncStrToTime:     (TreeVisitor).funcCallStrToTime,
		FuncTimeFormat:    (TreeVisitor).funcCallTimeFormat,
		FuncYear:          (TreeVisitor).funcCallYear,
		FuncMonth:         (TreeVisitor).funcCallMonth,
		FuncDay:           (TreeVisitor).funcCallDay,
		FuncHour:          (TreeVisitor).funcCallHour,
		FuncMinute:        (TreeVisitor).funcCallMinute,
		FuncSecond:        (TreeVisitor).funcCallSecond,
		FuncDayOfWeek:     (TreeVisitor).funcCallDayOfWeek,
		FuncDayOfYear:     (TreeVisitor).funcCallDayOfYear,
		FuncNewTime:       (TreeVisitor).funcCallNewTime,
		FuncSleep:         (TreeVisitor).funcCallSleep,
		FuncEnvOr:         (TreeVisitor).funcCallEnvOr,
		FuncEnv:           (TreeVisitor).funcCallEnv,
		FuncNow:           (TreeVisitor).funcCallNow,
		FuncDir:           (TreeVisitor).funcCallDir,
		FuncBasename:      (TreeVisitor).funcCallBasename,
		FuncExtension:     (TreeVisitor).funcCallExtension,
		FuncAbsPath:       (TreeVisitor).funcCallAbsPath,
		FuncRelPath:       (TreeVisitor).funcCallRelPath,
	}
}

var funcRequiredCaps = map[string]Capability{
	FuncSh:      CapExec,
	FuncLua:     CapExec,
	FuncEnv:     CapEnv,
	FuncEnvOr:   CapEnv,
	FuncAbsPath: CapFS,
	FuncSleep:   CapDelay,
}

// IsKnownFunc reports whether name is a registered built-in SQL function.
func IsKnownFunc(name string) bool {
	_, ok := funcCallHandlers[strings.ToLower(name)]
	return ok
}

func (v TreeVisitor) visitFuncCallExpr(n *FuncCallExpr) (NFunction, error) {
	name := n.LowerName()
	handler, ok := funcCallHandlers[name]
	if !ok {
		return nil, ErrNotImplemented
	}
	if !AllowFunc(v.opts.Policy, name) {
		req := funcRequiredCaps[name]
		return nil, fmt.Errorf("%w: %s is disabled in safe mode (use --allow %s, --allow func:%s, or --unsafe)", ErrUnsafeOperation, name, req.String(), name)
	}
	return handler(v, n.Args)
}
