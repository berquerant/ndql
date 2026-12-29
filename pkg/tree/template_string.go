package tree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"text/template"

	"github.com/berquerant/ndql/pkg/cachex"
	"github.com/berquerant/ndql/pkg/util"
)

//
// string gen template (text/template)
//
// tmpl(template)
//
// Data object is a node.
// Additional functions are defined.
//
// ## Functions
// ### env
// os.Getenv.

// ### envor
// os.Getenv with default value, like 'envor "KEY" "default_value"'.
type StringGenTemplate struct {
	text           string
	allowEnv       bool
	maxOutputBytes int64
}

func NewStringGenTemplate(text string, opts ...Option) *StringGenTemplate {
	o := newOptions(opts...)
	return &StringGenTemplate{
		text:           text,
		allowEnv:       o.Policy.AllowEnv(),
		maxOutputBytes: o.Policy.Limits.MaxOutputBytes,
	}
}

const (
	genTemplateFuncEnv   = "env"
	genTemplateFuncEnvOr = "envor"
	// genTemplateFuncGet   = "get"
	// genTemplateFuncGetOr = "getor"
)

var _ GenTemplate = &StringGenTemplate{}

func (g StringGenTemplate) Generate(ctx context.Context, n *N) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cache := safeStringGenTemplateCache
	if g.allowEnv {
		cache = stringGenTemplateCache
	}
	t, err := cache.Get(g.text)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot get text template", errors.Join(ErrGenTemplate, err))
	}
	out := limitedBuffer{limit: g.maxOutputBytes}
	if err := t.Execute(&out, NodeAsStructuredMap(n)); err != nil {
		return nil, fmt.Errorf("%w: failed to execute", errors.Join(ErrGenTemplate, err))
	}
	return out.buf.Bytes(), nil
}

func newTextTemplateCache(fm template.FuncMap) *cachex.LRU[string, *template.Template] {
	return util.Must(cachex.NewLRU(100, func(text string) (*template.Template, error) {
		return template.New(util.Hash(text)).Funcs(fm).Parse(text)
	}))
}

var (
	safeStringGenTemplateCache = newTextTemplateCache(template.FuncMap{})
	stringGenTemplateCache     = newTextTemplateCache(template.FuncMap{
		genTemplateFuncEnv:   os.Getenv,
		genTemplateFuncEnvOr: genTemplateEnvOr,
		// genTemplateFuncGetOr: genTemplateGetOr,
		// genTemplateFuncGet:   genTemplateGet,
	})
)
