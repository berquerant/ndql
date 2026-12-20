package tree

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/berquerant/ndql/pkg/capabilities"
)

type GenTemplate interface {
	// @title Generator
	// @path syntax.generator
	// @document
	// A function that generates a new node from a node is called a generator.
	// It must return a string in one of the following formats:
	//
	// - An array of JSON objects
	// - A single JSON object
	// - An "equal pair" list
	//
	// The "equal pair" format is as follows:
	//
	// ```
	// key1=value11,key2=value12,...
	// key1=value21,key2=value22,...
	// ...
	//```
	//
	// This is equivalent to the following JSON structure:
	//
	// ```
	// [
	//   {"key1":"value11","key2":"value12",...},
	//   {"key1":"value21","key2":"value22",...},
	//   ...
	// ]
	// ```
	//
	// Each JSON object corresponds to a single node.
	// Note that nodes are not required to have the same set of keys.
	Generate(ctx context.Context, n *N) ([]byte, error)
}

func GenerateAndParse(ctx context.Context, n *N, g GenTemplate) ([]*N, error) {
	b, err := g.Generate(ctx, n)
	if err != nil {
		return nil, err
	}
	return ParseGenResult(b)
}

func NodeAsEnviron(n *N) []string {
	xs := []string{}
	for k, v := range n.Unwrap() {
		s, err := v.AsOp().AsString()
		if err != nil {
			continue
		}
		xs = append(xs, k+"="+s.Raw())
	}
	return append(os.Environ(), xs...)
}

func genTemplateEnvOr(key, v string) string {
	if x := os.Getenv(key); x != "" {
		return x
	}
	return v
}

func NodeAsStructuredMap(n *N) map[string]any {
	r := make(map[string]any)
	for k, v := range n.Unwrap() {
		value := v.Any()
		key := KeyFromString(k)
		if key.Table == "" {
			r[k] = value
			continue
		}
		if d, ok := r[key.Table]; ok {
			if dv, ok := d.(map[string]any); ok {
				dv[key.Column] = value
				continue
			}
		}
		r[key.Table] = map[string]any{
			key.Column: value,
		}
	}
	return r
}

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int64
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.limit > 0 && int64(b.buf.Len())+int64(len(p)) > b.limit {
		return 0, fmt.Errorf("%w: generator output exceeds max_output_bytes %d", capabilities.ErrLimitExceeded, b.limit)
	}
	return b.buf.Write(p)
}
