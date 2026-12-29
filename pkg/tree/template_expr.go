package tree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/berquerant/ndql/pkg/cachex"
	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/util"
	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

//
// expr gen template
//
// expr(expression)
//
// ## Environment
//
// - e: environment variables from os.Environ
// - n: node

type ExprGenTemplate struct {
	expr           string
	allowEnv       bool
	maxOutputBytes int64
}

func NewExprGenTemplate(expr string, opts ...Option) *ExprGenTemplate {
	o := newOptions(opts...)
	return &ExprGenTemplate{
		expr:           expr,
		allowEnv:       o.Policy.AllowEnv(),
		maxOutputBytes: o.Policy.Limits.MaxOutputBytes,
	}
}

var _ GenTemplate = &ExprGenTemplate{}

var exprGenTemplateCache = util.Must(cachex.NewLRU(100, func(text string) (*vm.Program, error) {
	return expr.Compile(text, expr.AsKind(reflect.String))
}))

const (
	exprGenTemplateEnvKey  = "e"
	exprGenTemplateNodeKey = "n"
)

const exprBoundedMemoryBudget = 100_000

func (g ExprGenTemplate) Generate(ctx context.Context, n *N) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	e, err := exprGenTemplateCache.Get(g.expr)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to compile expr", errors.Join(ErrGenTemplate, err))
	}

	var machine vm.VM
	if g.maxOutputBytes > 0 {
		machine.MemoryBudget = exprBoundedMemoryBudget
	}
	r, err := machine.Run(e, g.newEnv(n))
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run expr", errors.Join(ErrGenTemplate, err))
	}
	out := fmt.Append(nil, r)
	if g.maxOutputBytes > 0 && int64(len(out)) > g.maxOutputBytes {
		return nil, fmt.Errorf("%w: expr output exceeds max_output_bytes %d", errors.Join(ErrGenTemplate, capabilities.ErrLimitExceeded), g.maxOutputBytes)
	}
	return out, nil
}

func (g ExprGenTemplate) newEnv(n *N) map[string]any {
	env := make(map[string]any)
	if g.allowEnv {
		env = g.environAsMap()
	}
	return map[string]any{
		exprGenTemplateEnvKey:  env,
		exprGenTemplateNodeKey: NodeAsStructuredMap(n),
	}
}

func (ExprGenTemplate) environAsMap() map[string]any {
	d := make(map[string]any)
	for _, x := range os.Environ() {
		xs := strings.SplitN(x, "=", 2)
		d[xs[0]] = xs[1]
	}
	return d
}
