package tree

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/iox"
	"github.com/berquerant/ndql/pkg/node"
	"github.com/berquerant/ndql/pkg/regexpx"
)

//
// regexp gen template
//
// grep(pattern, template)

type RegexpGenTemplate struct {
	expr           string
	tmpl           string
	cache          iox.ContentCache
	maxFanout      int
	maxOutputBytes int64
}

func NewRegexpGenTemplate(expr, tmpl string, opts ...Option) *RegexpGenTemplate {
	o := newOptions(opts...)
	return &RegexpGenTemplate{
		expr:           expr,
		tmpl:           tmpl,
		cache:          o.contentCache(),
		maxFanout:      o.Policy.Limits.MaxFanoutPerRow,
		maxOutputBytes: o.Policy.Limits.MaxOutputBytes,
	}
}

var _ GenTemplate = &RegexpGenTemplate{}

func (g RegexpGenTemplate) Generate(ctx context.Context, n *N) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	re, err := regexpx.Compile(g.expr)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to compile expr", errors.Join(ErrGenTemplate, err))
	}

	rawPath, ok := n.Get(node.KeyPath)
	if !ok {
		return nil, fmt.Errorf("%w: missing path column", ErrGenTemplate)
	}
	p, ok := rawPath.AsOp().String()
	if !ok {
		return nil, fmt.Errorf("%w: path column is not a string", ErrGenTemplate)
	}
	c, err := g.cache.Get(p.Raw())
	if err != nil {
		return nil, fmt.Errorf("%w: failed to read content to grep, file=%s", errors.Join(ErrGenTemplate, err), p.Raw())
	}

	matchLimit := -1
	if g.maxFanout > 0 {
		matchLimit = g.maxFanout + 1
	}
	matches := re.FindAllSubmatchIndex(c, matchLimit)
	if g.maxFanout > 0 && len(matches) > g.maxFanout {
		return nil, fmt.Errorf("%w: grep matches exceed max_fanout_per_row %d", errors.Join(ErrGenTemplate, capabilities.ErrLimitExceeded), g.maxFanout)
	}

	tmplBytes := []byte(g.tmpl)
	result := make([][]byte, 0, len(matches))
	var totalBytes int64
	for _, sm := range matches {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		r := re.Expand(nil, tmplBytes, c, sm)
		if len(r) == 0 {
			continue
		}
		totalBytes += int64(len(r)) + 1
		if g.maxOutputBytes > 0 && totalBytes > g.maxOutputBytes {
			return nil, fmt.Errorf("%w: grep expanded output exceeds max_output_bytes %d", errors.Join(ErrGenTemplate, capabilities.ErrLimitExceeded), g.maxOutputBytes)
		}
		result = append(result, r)
	}

	return bytes.Join(result, []byte("\n")), nil
}
