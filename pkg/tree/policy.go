package tree

import (
	"fmt"
	"maps"
	"strings"

	"github.com/berquerant/ndql/pkg/iox"
)

// Capability is a bitmask of coarse-grained execution permissions in safe mode.
type Capability uint8

const CapNone Capability = 0

const (
	CapFS Capability = 1 << iota // unrestricted filesystem walking/stat/grep, @file in queries, abspath
	CapEnv                       // env, envor, tmpl env/envor, expr e map
	CapExec                      // sh, lua
	CapDelay                     // sleep
	CapAll = CapFS | CapEnv | CapExec | CapDelay
)

func (c Capability) String() string {
	switch c {
	case CapNone:
		return "none"
	case CapFS:
		return "fs"
	case CapEnv:
		return "env"
	case CapExec:
		return "exec"
	case CapDelay:
		return "delay"
	case CapAll:
		return "all"
	default:
		var parts []string
		if c&CapFS != 0 {
			parts = append(parts, "fs")
		}
		if c&CapEnv != 0 {
			parts = append(parts, "env")
		}
		if c&CapExec != 0 {
			parts = append(parts, "exec")
		}
		if c&CapDelay != 0 {
			parts = append(parts, "delay")
		}
		return strings.Join(parts, ",")
	}
}

// Policy configures coarse-grained capabilities and explicit per-function allowlists.
// Its zero value enforces strict safe mode.
type Policy struct {
	Caps         Capability
	AllowedFuncs map[string]struct{}
}

func (p Policy) Allow(c Capability) bool { return p.Caps&c == c }
func (p Policy) AllowFS() bool           { return p.Allow(CapFS) }
func (p Policy) AllowEnv() bool          { return p.Allow(CapEnv) }
func (p Policy) AllowExec() bool         { return p.Allow(CapExec) }
func (p Policy) AllowDelay() bool        { return p.Allow(CapDelay) }
func (p Policy) IsUnsafe() bool          { return p.Allow(CapAll) }

// AllowFunc reports whether the named SQL function is permitted under this policy.
// Per-function entries (func:<name>) lift only function-level blocks; they never
// bypass os.Root filesystem confinement, @file expansion, or template env injection.
func (p Policy) AllowFunc(name string) bool {
	lower := strings.ToLower(name)
	req, restricted := funcRequiredCaps[lower]
	if !restricted {
		return true
	}
	if p.Allow(req) {
		return true
	}
	_, ok := p.AllowedFuncs[lower]
	return ok
}

// Merge returns a new Policy combining capabilities and allowed functions from p and other.
func (p Policy) Merge(other Policy) Policy {
	merged := Policy{
		Caps: p.Caps | other.Caps,
	}
	if len(p.AllowedFuncs) > 0 || len(other.AllowedFuncs) > 0 {
		merged.AllowedFuncs = make(map[string]struct{}, len(p.AllowedFuncs)+len(other.AllowedFuncs))
		maps.Copy(merged.AllowedFuncs, p.AllowedFuncs)
		maps.Copy(merged.AllowedFuncs, other.AllowedFuncs)
	}
	return merged
}

// ParsePolicy parses capability specifications (fs, env, exec, delay, all, or func:<name>).
// Each slice element may also be comma-separated.
func ParsePolicy(specs []string) (Policy, error) {
	var p Policy
	for _, spec := range specs {
		for raw := range strings.SplitSeq(spec, ",") {
			if err := applyPolicyToken(&p, raw); err != nil {
				return Policy{}, err
			}
		}
	}
	return p, nil
}

func applyPolicyToken(p *Policy, raw string) error {
	tok := strings.ToLower(strings.TrimSpace(raw))
	if tok == "" {
		return fmt.Errorf("%w: empty capability", ErrInvalidCapability)
	}
	switch tok {
	case "fs":
		p.Caps |= CapFS
	case "env":
		p.Caps |= CapEnv
	case "exec":
		p.Caps |= CapExec
	case "delay":
		p.Caps |= CapDelay
	case "all":
		p.Caps |= CapAll
	default:
		fn, ok := strings.CutPrefix(tok, "func:")
		if !ok {
			return fmt.Errorf("%w: unknown capability %q", ErrInvalidCapability, tok)
		}
		if fn == "" || !IsKnownFunc(fn) {
			return fmt.Errorf("%w: unknown function %q", ErrInvalidCapability, fn)
		}
		if p.AllowedFuncs == nil {
			p.AllowedFuncs = make(map[string]struct{})
		}
		p.AllowedFuncs[fn] = struct{}{}
	}
	return nil
}

// Options configures execution policy for TreeVisitor and GenTemplate backends.
// By default (zero value), safe mode is enabled (Policy == CapNone).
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
	if o.ContentCache != nil {
		return o.ContentCache
	}
	if o.Policy.AllowFS() {
		return regexpGenTemplateCache
	}
	return iox.NewDenyContentCache(ErrUnsafeOperation)
}
