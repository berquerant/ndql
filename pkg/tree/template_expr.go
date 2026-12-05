package tree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/berquerant/ndql/pkg/cachex"
	"github.com/berquerant/ndql/pkg/util"
	"github.com/expr-lang/expr"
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
	expr     string
	allowEnv bool
}

func NewExprGenTemplate(expr string, opts ...Option) *ExprGenTemplate {
	o := newOptions(opts...)
	return &ExprGenTemplate{
		expr:     expr,
		allowEnv: o.Policy.AllowEnv(),
	}
}

var _ GenTemplate = &ExprGenTemplate{}

var exprGenTemplateCache = util.Must(cachex.NewExprCache())

const (
	exprGenTemplateEnvKey  = "e"
	exprGenTemplateNodeKey = "n"
)

func (g ExprGenTemplate) Generate(_ context.Context, n *N) ([]byte, error) {
	e, err := exprGenTemplateCache.Get(g.expr)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to compile expr", errors.Join(ErrGenTemplate, err))
	}

	r, err := expr.Run(e, g.newEnv(n))
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run expr", errors.Join(ErrGenTemplate, err))
	}
	return fmt.Append(nil, r), nil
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
