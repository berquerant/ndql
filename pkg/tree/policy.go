package tree

import "github.com/berquerant/ndql/pkg/iox"

// Options configures execution policy for TreeVisitor and GenTemplate backends.
// By default (zero value), safe mode is enabled (Unsafe == false).
type Options struct {
	Unsafe       bool
	ContentCache iox.ContentCache
}

type Option func(*Options)

// WithUnsafe controls whether unsafe operations (sh, lua, env, envor, abspath,
// sleep, @file in query expressions, and unrestricted file reads) are permitted.
func WithUnsafe(unsafe bool) Option {
	return func(o *Options) {
		o.Unsafe = unsafe
	}
}

// WithContentCache injects the ContentCache used by grep().
func WithContentCache(c iox.ContentCache) Option {
	return func(o *Options) {
		o.ContentCache = c
	}
}

func newOptions(opts ...Option) Options {
	var o Options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return o
}

func (o Options) contentCache() iox.ContentCache {
	if o.ContentCache != nil {
		return o.ContentCache
	}
	if o.Unsafe {
		return regexpGenTemplateCache
	}
	return iox.NewDenyContentCache(ErrUnsafeOperation)
}
