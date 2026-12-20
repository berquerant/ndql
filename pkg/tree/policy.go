package tree

import (
	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/iox"
)

// Capability is an alias for capabilities.Capability.
type Capability = capabilities.Capability

// Policy is an alias for capabilities.Policy.
type Policy = capabilities.Policy

const (
	CapNone      = capabilities.CapNone
	CapFS        = capabilities.CapFS
	CapEnv       = capabilities.CapEnv
	CapExec      = capabilities.CapExec
	CapDelay     = capabilities.CapDelay
	CapHidden    = capabilities.CapHidden
	CapSymlinks  = capabilities.CapSymlinks
	CapSensitive = capabilities.CapSensitive
	CapIgnored   = capabilities.CapIgnored
	CapAll       = capabilities.CapAll
)

func lookupFuncRequiredCap(lowerName string) (Capability, bool) {
	req, ok := funcRequiredCaps[lowerName]
	return req, ok
}

// AllowFunc reports whether the named SQL function is permitted under p.
// Per-function entries (func:<name>) lift only function-level blocks; they never
// bypass os.Root filesystem confinement, @file expansion, or template env injection.
func AllowFunc(p Policy, name string) bool {
	return p.AllowFunc(name, lookupFuncRequiredCap)
}

// ParsePolicy parses capability specifications (fs, env, exec, delay, hidden,
// symlinks, sensitive, ignored, all, or func:<name>). Each slice element may be comma-separated.
func ParsePolicy(specs []string) (Policy, error) {
	return capabilities.ParseSpecs(specs, IsKnownFunc)
}

// ParseMCPPolicy parses capability specifications for an MCP server, rejecting
// capabilities and functions that require CapMCPForbidden (fs, env, exec, delay).
func ParseMCPPolicy(specs []string) (Policy, error) {
	return capabilities.ParseMCPSpecs(specs, lookupFuncRequiredCap, IsKnownFunc)
}

// Options configures execution policy for TreeVisitor and GenTemplate backends.
// By default (zero value), safe mode is enabled (zero Policy{}, Policy.Caps == CapNone).
type Options struct {
	Policy       Policy
	ContentCache iox.ContentCache
}

type Option func(*Options)

// WithUnsafe controls whether all unsafe operations are permitted.
// WithUnsafe(true) enables CapAll; WithUnsafe(false) resets the policy to strict safe mode (zero Policy).
func WithUnsafe(unsafe bool) Option {
	return func(o *Options) {
		if unsafe {
			o.Policy.Caps |= CapAll
		} else {
			o.Policy = Policy{}
		}
	}
}

// WithPolicy merges p into the execution policy.
func WithPolicy(p Policy) Option {
	return func(o *Options) {
		o.Policy = o.Policy.Merge(p)
	}
}

// WithCapabilities enables the given coarse-grained capabilities.
func WithCapabilities(caps Capability) Option {
	return func(o *Options) {
		o.Policy.Caps |= caps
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
	if o.Policy.Content.DenyRead {
		return iox.NewDenyContentCache(ErrUnsafeOperation)
	}
	if o.ContentCache != nil {
		return o.ContentCache
	}
	if o.Policy.AllowFS() {
		return iox.NewFileContentCache(iox.WithPolicy(o.Policy))
	}
	return iox.NewDenyContentCache(ErrUnsafeOperation)
}
