package tree

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/iox"
	"github.com/berquerant/ndql/pkg/iterx"
	"github.com/berquerant/ndql/pkg/logx"
	"github.com/berquerant/ndql/pkg/node"
	. "github.com/berquerant/ndql/pkg/parse"
)

func (TreeVisitor) assertFuncCallArgLen(args []ExprNode, minLen, maxLen int) error {
	if len(args) >= minLen && len(args) <= maxLen {
		return nil
	}
	return fmt.Errorf("%w: argLen should be in [%d, %d] but got %d", ErrInvalidValue, minLen, maxLen, len(args))
}

func (v TreeVisitor) evalFuncCallArgs(args ...ExprNode) ([]NFunction, error) {
	r := make([]NFunction, len(args))
	for i, x := range args {
		f, err := v.VisitExpr(x)
		if err != nil {
			return nil, fmt.Errorf("%w: evalFuncCallArgs[%d]", err, i)
		}
		r[i] = f
	}
	return r, nil
}

func (v TreeVisitor) newNullaryArgUnaryRetFunction(args []ExprNode, name string, f func() (ND, error)) (NFunction, error) {
	if err := v.assertFuncCallArgLen(args, 0, 0); err != nil {
		return nil, err
	}
	return ReturnContainerValue(name, func(_ ND) (ND, error) {
		return f()
	}), nil
}

func (v TreeVisitor) newUnaryArgUnaryRetFunction(args []ExprNode, name string, f func(ND) (ND, error)) (NFunction, error) {
	if err := v.assertFuncCallArgLen(args, 1, 1); err != nil {
		return nil, err
	}
	a, err := v.evalFuncCallArgs(args...)
	if err != nil {
		return nil, err
	}
	return iterx.CombineFunction(a[0], ReturnContainerValue(name, f))
}

func (v TreeVisitor) newVariadicArgUnaryRetFunction(args []ExprNode, name string, minLen, maxLen int, f func(...ND) (ND, error)) (NFunction, error) {
	if err := v.assertFuncCallArgLen(args, minLen, maxLen); err != nil {
		return nil, err
	}
	a, err := v.evalFuncCallArgs(args...)
	if err != nil {
		return nil, err
	}
	if err := ValidateOnlyVariadicOrAllUnaryRet(a...); err != nil {
		return nil, err
	}
	switch {
	case a[0].RetArity() == iterx.Variadic:
		if minLen <= 1 {
			return iterx.CombineFunction(a[0], ReturnContainerValue(name, func(x ND) (ND, error) {
				return f(x)
			}))
		}
		return nil, fmt.Errorf("%w: variadic argument mismatched with [%d, %d]", ErrInvalidArgument, minLen, maxLen)
	default:
		return iterx.NewMapFunction(func(x *N) (*N, error) {
			xs := make([]ND, len(a))
			for i, b := range a {
				c, err := b.CallAny(x)
				if err != nil {
					return nil, fmt.Errorf("%w: function call arg[%d]", err, i)
				}
				_, d, ok := AsValueContainer(c[0]).GetFirstValue()
				if !ok {
					return nil, fmt.Errorf("%w: function call arg[%d] contain no value", ErrInvalidValue, i)
				}
				xs[i] = d
			}
			rd, err := f(xs...)
			if err != nil {
				return nil, err
			}
			r := AsValueContainer(node.New())
			r.SetContainerValue(rd)
			return r.N, nil
		}), nil
	}
}

func (v TreeVisitor) newGeneratorFunction(args []ExprNode, name string, minLen, maxLen int, f func(...ND) (GenTemplate, error)) (NFunction, error) {
	if err := v.assertFuncCallArgLen(args, minLen, maxLen); err != nil {
		return nil, err
	}
	a, err := v.evalFuncCallArgs(args...)
	if err != nil {
		return nil, err
	}
	if err := ValidateOnlyVariadicOrAllUnaryRet(a...); err != nil {
		return nil, err
	}
	switch {
	case a[0].RetArity() == iterx.Variadic:
		if !(minLen <= 1) {
			return nil, fmt.Errorf("%w: generator function variadic argument mismatched with [%d, %d]", ErrInvalidArgument, minLen, maxLen)
		}
		return iterx.NewFanoutFunction(func(x *N) ([]*N, error) {
			aa, err := a[0].CallAny(x)
			if err != nil {
				return nil, fmt.Errorf("%w: generator function call arg[0]", err)
			}
			r := []*N{}
			for _, b := range aa {
				_, d, ok := AsValueContainer(b).GetFirstValue()
				if !ok {
					slog.Warn("generator function call arg[0] contain no value", logx.Err(ErrInvalidValue))
					continue
				}
				g, err := f(d)
				if err != nil {
					if errors.Is(err, ErrUnsafeOperation) || errors.Is(err, capabilities.ErrLimitExceeded) {
						return nil, err
					}
					slog.Warn("generator function failed to create template", logx.Err(err))
					continue
				}
				rv, err := GenerateAndParse(v.ctx, x, g)
				if err != nil {
					if errors.Is(err, ErrUnsafeOperation) || errors.Is(err, capabilities.ErrLimitExceeded) {
						return nil, err
					}
					slog.Warn("generator function failed to generate", logx.Err(err))
					continue
				}
				for _, d := range rv {
					y := x.Clone()
					y.Merge(d.Map) // append data to original rows
					z := node.New()
					z.Map = y
					r = append(r, z)
					if err := v.checkFanoutLimit(len(r)); err != nil {
						return nil, err
					}
				}
			}
			return r, nil
		}), nil
	default:
		return iterx.NewFanoutFunction(func(x *N) ([]*N, error) {
			xs := make([]ND, len(a))
			for i, b := range a {
				c, err := b.CallAny(x)
				if err != nil {
					return nil, fmt.Errorf("%w: generator function call arg[%d]", err, i)
				}
				_, d, ok := AsValueContainer(c[0]).GetFirstValue()
				if !ok {
					return nil, fmt.Errorf("%w: generator function call arg[%d] contain no value", ErrInvalidValue, i)
				}
				xs[i] = d
			}
			g, err := f(xs...)
			if err != nil {
				return nil, fmt.Errorf("%w: generator function failed to create template", err)
			}
			rv, err := GenerateAndParse(v.ctx, x, g)
			if err != nil {
				return nil, fmt.Errorf("%w: generator function failed to generate", err)
			}
			if err := v.checkFanoutLimit(len(rv)); err != nil {
				return nil, err
			}
			r := make([]*N, len(rv))
			for i, d := range rv {
				y := x.Clone()
				y.Merge(d.Map) // append data to original rows
				z := node.New()
				z.Map = y
				r[i] = z
			}
			return r, nil
		}), nil
	}
}

func (v TreeVisitor) checkFanoutLimit(count int) error {
	if limit := v.opts.Policy.Limits.MaxFanoutPerRow; limit > 0 && count > limit {
		return fmt.Errorf("%w: fanout %d exceeds max_fanout_per_row %d", capabilities.ErrLimitExceeded, count, limit)
	}
	return nil
}

// @file: read the file, otherwise use the string as it is.
func (v TreeVisitor) readFileOrString(d ND) ([]byte, error) {
	s, ok := d.AsOp().String()
	if !ok {
		return nil, fmt.Errorf("%w: readFileOrString requires String: %v", ErrInvalidArgument, d)
	}
	if (!v.opts.Policy.AllowFS() || v.opts.Policy.Source.DenyAtFileSource) && strings.HasPrefix(s.Raw(), "@") {
		return nil, fmt.Errorf("%w: @file source in query is disabled in safe mode (use --allow fs or --unsafe)", ErrUnsafeOperation)
	}
	src, err := iox.NewFileOrStringSource(s.Raw())
	if err != nil {
		return nil, fmt.Errorf("%w: readFileOrString failed to read", errors.Join(ErrInvalidArgument, err))
	}
	defer func() {
		_ = src.AsReadCloser().Close()
	}()
	b, err := src.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w: readFileOrString failed to read", errors.Join(ErrInvalidArgument, err))
	}
	return b, nil
}

//
// generator
//

// @title expr(expression: String) -> []Node
// @path syntax.functions.expr
// @document
// This is one of the available generators.
// It generates nodes using [expr-lang/expr](https://expr-lang.org/).
//
// The following variables are predefined:
//
// - e: Environment variables, equivalent to [os.Environ](https://pkg.go.dev/os#Environ) (empty map in safe mode; requires `--allow env` or `--unsafe`).
// - n: The current node.
//
// For example, the following expression determines if the size attribute is less than 1000 and stores the result in the small attribute:
//
// ```
// expr("\"small=\" + string(n.size < 1000)")
// ```
//
// If `@file` is specified as expression, the contents of the file will be used (requires `--allow fs` or `--unsafe`).
func (v TreeVisitor) funcCallExpr(args []ExprNode) (NFunction, error) {
	return v.newGeneratorFunction(args, FuncExpr, 1, 1, func(x ...ND) (GenTemplate, error) {
		b, err := v.readFileOrString(x[0])
		if err != nil {
			return nil, fmt.Errorf("%w: failed to create expr template", err)
		}
		return NewExprGenTemplate(string(b), WithPolicy(v.opts.Policy)), nil
	})
}

// @title lua(script: String, entrypoint: String) -> []Node
// @path syntax.functions.lua
// @document
// This is one of the available generators (requires `--allow exec`, `--allow func:lua`, or `--unsafe`).
// It generates nodes by executing Lua scripts.
//
// The entrypoint must specify a function predefined within the script.
// This function must accept exactly one argument and return a string.
// The first argument is the current node, passed as a Lua table.
// A global table `E` is predefined, exposing `E.get(name)` and `E.get(name, default)` to read environment variables (returning `""` or `default` when unset or empty).
//
// For example, the following expression calculates the logarithm of the size attribute and stores the result in the lsize attribute:
//
// ```
// lua("function f(n) return \"lsize=\" .. tostring(math.log(n.size, 10)) end", "f")
// ```
//
// If `@file` is specified as script, the contents of the file will be used (requires `--allow fs` or `--unsafe`).
func (v TreeVisitor) funcCallLua(args []ExprNode) (NFunction, error) {
	return v.newGeneratorFunction(args, FuncLua, 2, 2, func(x ...ND) (GenTemplate, error) {
		b, err := v.readFileOrString(x[0])
		if err != nil {
			return nil, fmt.Errorf("%w: failed to create lua template", err)
		}
		e, ok := x[1].AsOp().String()
		if !ok {
			return nil, fmt.Errorf("%w: lua template requires entrypoint", ErrInvalidArgument)
		}
		return NewLuaGenTemplate(string(b), e.Raw()), nil
	})
}

// @title grep(pattern: String, template: String) -> []Node
// @path syntax.functions.grep
// @document
// This is one of the available generators.
// It greps the file pointed to by the path attribute using a specified pattern, then applies the captured strings to a template.
// In safe mode (default), file reads are confined to the target `PATH` root or `--root DIR` via `os.Root`, and `grep` is disabled when no root is present (e.g., `--index` or `@stdin` without `--root`; use `--root DIR`, `--allow fs`, or `--unsafe`).
// Safe mode also enforces `pkg/capabilities` path and content guards on every read: dot-prefixed hidden files (`--allow hidden`), nested `.gitignore` rules (`--allow ignored`), embedded sensitive-file patterns (`--allow sensitive`), `--path-include`/`--path-exclude` regexes, symlinks (`--allow symlinks`), non-regular files (e.g., FIFOs), and a 10 MiB per-file limit (`--max-file-size`) are rejected even if the `path` column is forged in a subquery.
//
// For example, the following expression roughly extracts Go function definitions and stores the function names in the func attribute:
//
// ```
// grep("func (?P<name>[^(]+)", "func=$name")
// ```
func (v TreeVisitor) funcCallGrep(args []ExprNode) (NFunction, error) {
	if v.opts.Policy.Content.DenyRead {
		return nil, fmt.Errorf("%w: grep is disabled by content policy", ErrUnsafeOperation)
	}
	if !v.opts.Policy.AllowFS() && v.opts.ContentCache == nil {
		return nil, fmt.Errorf("%w: grep requires --root DIR, --allow fs, or --unsafe", ErrUnsafeOperation)
	}
	return v.newGeneratorFunction(args, FuncGrep, 2, 2, func(x ...ND) (GenTemplate, error) {
		expr, ok := x[0].AsOp().String()
		if !ok {
			return nil, fmt.Errorf("%w: grep template requires expr", ErrInvalidArgument)
		}
		tmpl, ok := x[1].AsOp().String()
		if !ok {
			return nil, fmt.Errorf("%w: grep template requires tmpl", ErrInvalidArgument)
		}
		return NewRegexpGenTemplate(expr.Raw(), tmpl.Raw(), WithPolicy(v.opts.Policy), WithContentCache(v.opts.ContentCache)), nil
	})
}

// @title sh(script: String) -> []Node
// @path syntax.functions.sh
// @document
// This is one of the available generators (requires `--allow exec`, `--allow func:sh`, or `--unsafe`).
// It generates nodes by executing bash scripts.
//
// Environment variables are available directly within the script.
// To retrieve attribute values from a node, use the following functions:
//
// - get NAME: Retrieves the value of the specified attribute. Returns an empty string if the attribute is not found.
// - get_or NAME DEFAULT_VALUE: Retrieves the value of the specified attribute. Returns DEFAULT_VALUE if the attribute is not found.
//
// For example, the following expression retrieves the first line of the file pointed to by the path attribute and stores it in the head attribute:
//
// ```
// sh("echo head=$(head -n1 $(get path))")
// ```
//
// If `@file` is specified as script, the contents of the file will be used (requires `--allow fs` or `--unsafe`).
func (v TreeVisitor) funcCallSh(args []ExprNode) (NFunction, error) {
	return v.newGeneratorFunction(args, FuncSh, 1, 1, func(x ...ND) (GenTemplate, error) {
		b, err := v.readFileOrString(x[0])
		if err != nil {
			return nil, fmt.Errorf("%w: failed to create sh template", err)
		}
		return NewShellGenTemplate(string(b)), nil
	})
}

// @title tmpl(template: String) -> []Node
// @path syntax.functions.tmpl
// @document
// This is one of the available generators.
// It generates nodes using [text/template](https://pkg.go.dev/text/template).
// The current node is passed as the data for the template.
//
// Additionally, the following functions are predefined (requires `--allow env` or `--unsafe`):
//
// - env: Wrapper for [os.Getenv](https://pkg.go.dev/os#Getenv).
// - envor: Similar to [os.Getenv](https://pkg.go.dev/os#Getenv), but allows a default value as the second argument. It returns the default value if os.Getenv returns an empty string.
//
// For example, the following expression sets the type attribute to "dir" if the is_dir attribute is true, and "file" otherwise:
//
// ```
// tmpl("type={{if .is_dir}}dir{{else}}file{{end}}")
// ```
//
// If `@file` is specified as template, the contents of the file will be used (requires `--allow fs` or `--unsafe`).
func (v TreeVisitor) funcCallTmpl(args []ExprNode) (NFunction, error) {
	return v.newGeneratorFunction(args, FuncTmpl, 1, 1, func(x ...ND) (GenTemplate, error) {
		b, err := v.readFileOrString(x[0])
		if err != nil {
			return nil, fmt.Errorf("%w: failed to create tmpl template", err)
		}
		return NewStringGenTemplate(string(b), WithPolicy(v.opts.Policy)), nil
	})
}

//
// cast
//

// @title to_int(value) -> Int
// @path syntax.functions.to_int
// @document
// See data.cast
