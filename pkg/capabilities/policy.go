package capabilities

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// ContentPolicy guards file-content reading (e.g. grep).
type ContentPolicy struct {
	DenyRead        bool  // deny all file content reads (e.g. metadata-only MCP profile)
	MaxFileSize     int64 // 0 = DefaultSafeMaxFileSize in safe mode, < 0 = unlimited
	AllowNonRegular bool  // default false: reject FIFOs, sockets, devices
	SkipBinary      bool  // reject content containing NUL bytes in prefix
}

// SourcePolicy controls input source expansion (e.g. @FILENAME, @stdin).
type SourcePolicy struct {
	DenyAtFileSource bool // block @FILENAME expansion in CLI/MCP parameters
	DenyStdinSource  bool // block @stdin/@- expansion (e.g. in MCP stdio servers)
	DenyIndexSource  bool // block --index streams
}

// LimitPolicy bounds traversal, execution, and output resources.
// Zero values mean unlimited unless set by a profile or CLI flag.
type LimitPolicy struct {
	MaxDepth        int
	MaxWalkEntries  int
	MaxOutputRows   int
	MaxOutputBytes  int64
	MaxFanoutPerRow int
	Timeout         time.Duration
	MaxConcurrency  int
}

// Policy is the unified security and resource-control configuration for ndql.
// Its zero value enforces strict CLI safe mode (fail-closed / deny-by-default).
type Policy struct {
	Caps         Capability
	AllowedFuncs map[string]struct{}
	Path         PathPolicy
	Content      ContentPolicy
	Source       SourcePolicy
	Limits       LimitPolicy
}

func (p Policy) Allow(c Capability) bool { return p.Caps&c == c }
func (p Policy) AllowFS() bool           { return p.Allow(CapFS) }
func (p Policy) AllowEnv() bool          { return p.Allow(CapEnv) }
func (p Policy) AllowExec() bool         { return p.Allow(CapExec) }
func (p Policy) AllowDelay() bool        { return p.Allow(CapDelay) }
func (p Policy) AllowHidden() bool       { return p.Allow(CapHidden) }
func (p Policy) AllowSymlinks() bool     { return p.Allow(CapSymlinks) }
func (p Policy) AllowSensitive() bool    { return p.Allow(CapSensitive) }
func (p Policy) AllowIgnored() bool      { return p.Allow(CapIgnored) }
func (p Policy) IsUnsafe() bool          { return p.Allow(CapAll) }

// EffectiveMaxFileSize returns the maximum readable bytes per file (0 means unlimited).
func (p Policy) EffectiveMaxFileSize() int64 {
	if p.Content.MaxFileSize < 0 {
		return 0
	}
	if p.Content.MaxFileSize > 0 {
		return p.Content.MaxFileSize
	}
	if p.IsUnsafe() {
		return 0
	}
	return DefaultSafeMaxFileSize
}

// AllowFunc reports whether the named SQL function is permitted under this policy.
// requiredCap maps a lowercased function name to its required Capability if restricted.
func (p Policy) AllowFunc(name string, requiredCap func(string) (Capability, bool)) bool {
	lower := strings.ToLower(name)
	if requiredCap == nil {
		return true
	}
	req, restricted := requiredCap(lower)
	if !restricted {
		return true
	}
	if p.Allow(req) {
		return true
	}
	_, ok := p.AllowedFuncs[lower]
	return ok
}

// Clone returns a deep copy of Policy so callers cannot mutate shared maps or slices.
func (p Policy) Clone() Policy {
	c := p
	if len(p.AllowedFuncs) > 0 {
		c.AllowedFuncs = maps.Clone(p.AllowedFuncs)
	}
	c.Path.IncludePatterns = slices.Clone(p.Path.IncludePatterns)
	c.Path.IncludeGroups = cloneGroups(p.Path.IncludeGroups, nil)
	c.Path.ExcludePatterns = slices.Clone(p.Path.ExcludePatterns)
	return c
}

// Validate checks that all regexes and resource limits in Policy are valid.
func (p Policy) Validate() error {
	if _, err := CompilePathMatcher(p); err != nil {
		return err
	}
	if p.Limits.MaxDepth < 0 || p.Limits.MaxWalkEntries < 0 ||
		p.Limits.MaxOutputRows < 0 || p.Limits.MaxOutputBytes < 0 ||
		p.Limits.MaxFanoutPerRow < 0 || p.Limits.Timeout < 0 ||
		p.Limits.MaxConcurrency < 0 {
		return fmt.Errorf("%w: resource limits must be non-negative", ErrInvalidCapability)
	}
	return nil
}

// Merge returns a new Policy combining additive settings from p and other.
func (p Policy) Merge(other Policy) Policy {
	merged := Policy{
		Caps: p.Caps | other.Caps,
		Path: PathPolicy{
			IncludePatterns:   append(slices.Clone(p.Path.IncludePatterns), other.Path.IncludePatterns...),
			IncludeGroups:     cloneGroups(p.Path.IncludeGroups, other.Path.IncludeGroups),
			ExcludePatterns:   append(slices.Clone(p.Path.ExcludePatterns), other.Path.ExcludePatterns...),
			EmitRelativePaths: p.Path.EmitRelativePaths || other.Path.EmitRelativePaths,
		},
		Content: ContentPolicy{
			DenyRead:        p.Content.DenyRead || other.Content.DenyRead,
			MaxFileSize:     mergeInt64(p.Content.MaxFileSize, other.Content.MaxFileSize),
			AllowNonRegular: p.Content.AllowNonRegular || other.Content.AllowNonRegular,
			SkipBinary:      p.Content.SkipBinary || other.Content.SkipBinary,
		},
		Source: SourcePolicy{
			DenyAtFileSource: p.Source.DenyAtFileSource || other.Source.DenyAtFileSource,
			DenyStdinSource:  p.Source.DenyStdinSource || other.Source.DenyStdinSource,
			DenyIndexSource:  p.Source.DenyIndexSource || other.Source.DenyIndexSource,
		},
		Limits: LimitPolicy{
			MaxDepth:        narrowPositiveInt(p.Limits.MaxDepth, other.Limits.MaxDepth),
			MaxWalkEntries:  narrowPositiveInt(p.Limits.MaxWalkEntries, other.Limits.MaxWalkEntries),
			MaxOutputRows:   narrowPositiveInt(p.Limits.MaxOutputRows, other.Limits.MaxOutputRows),
			MaxOutputBytes:  narrowPositiveInt64(p.Limits.MaxOutputBytes, other.Limits.MaxOutputBytes),
			MaxFanoutPerRow: narrowPositiveInt(p.Limits.MaxFanoutPerRow, other.Limits.MaxFanoutPerRow),
			Timeout:         narrowPositiveDuration(p.Limits.Timeout, other.Limits.Timeout),
			MaxConcurrency:  narrowPositiveInt(p.Limits.MaxConcurrency, other.Limits.MaxConcurrency),
		},
	}
	if len(p.AllowedFuncs) > 0 || len(other.AllowedFuncs) > 0 {
		merged.AllowedFuncs = make(map[string]struct{}, len(p.AllowedFuncs)+len(other.AllowedFuncs))
		maps.Copy(merged.AllowedFuncs, p.AllowedFuncs)
		maps.Copy(merged.AllowedFuncs, other.AllowedFuncs)
	}
	return merged
}

// Narrow returns a policy that is strictly at least as restrictive as p.
// Intended for untrusted callers (e.g. MCP tool requests): req can add path restrictions
// or lower resource limits, but can never widen capabilities, lift exclusions, or raise budgets.
func (p Policy) Narrow(req Policy) Policy {
	narrowed := Policy{
		Caps: p.Caps & req.Caps,
		Path: PathPolicy{
			IncludeGroups:     cloneGroups(p.Path.allIncludeGroups(), req.Path.allIncludeGroups()),
			ExcludePatterns:   append(slices.Clone(p.Path.ExcludePatterns), req.Path.ExcludePatterns...),
			EmitRelativePaths: p.Path.EmitRelativePaths || req.Path.EmitRelativePaths,
		},
		Content: ContentPolicy{
			DenyRead:        p.Content.DenyRead || req.Content.DenyRead,
			MaxFileSize:     narrowMaxFileSize(p.EffectiveMaxFileSize(), req.Content.MaxFileSize),
			AllowNonRegular: p.Content.AllowNonRegular && req.Content.AllowNonRegular,
			SkipBinary:      p.Content.SkipBinary || req.Content.SkipBinary,
		},
		Source: SourcePolicy{
			DenyAtFileSource: p.Source.DenyAtFileSource || req.Source.DenyAtFileSource,
			DenyStdinSource:  p.Source.DenyStdinSource || req.Source.DenyStdinSource,
			DenyIndexSource:  p.Source.DenyIndexSource || req.Source.DenyIndexSource,
		},
		Limits: LimitPolicy{
			MaxDepth:        narrowPositiveInt(p.Limits.MaxDepth, req.Limits.MaxDepth),
			MaxWalkEntries:  narrowPositiveInt(p.Limits.MaxWalkEntries, req.Limits.MaxWalkEntries),
			MaxOutputRows:   narrowPositiveInt(p.Limits.MaxOutputRows, req.Limits.MaxOutputRows),
			MaxOutputBytes:  narrowPositiveInt64(p.Limits.MaxOutputBytes, req.Limits.MaxOutputBytes),
			MaxFanoutPerRow: narrowPositiveInt(p.Limits.MaxFanoutPerRow, req.Limits.MaxFanoutPerRow),
			Timeout:         narrowPositiveDuration(p.Limits.Timeout, req.Limits.Timeout),
			MaxConcurrency:  narrowPositiveInt(p.Limits.MaxConcurrency, req.Limits.MaxConcurrency),
		},
	}
	if len(p.AllowedFuncs) > 0 && len(req.AllowedFuncs) > 0 {
		for fn := range p.AllowedFuncs {
			if _, ok := req.AllowedFuncs[fn]; ok {
				if narrowed.AllowedFuncs == nil {
					narrowed.AllowedFuncs = make(map[string]struct{})
				}
				narrowed.AllowedFuncs[fn] = struct{}{}
			}
		}
	}
	return narrowed
}

// ParseSpecs parses capability specifications (fs, env, exec, delay, hidden, symlinks,
// sensitive, ignored, all, or func:<name>). Each slice element may be comma-separated.
func ParseSpecs(specs []string, isKnownFunc func(string) bool) (Policy, error) {
	var p Policy
	for _, spec := range specs {
		for raw := range strings.SplitSeq(spec, ",") {
			if err := applyPolicyToken(&p, raw, isKnownFunc); err != nil {
				return Policy{}, err
			}
		}
	}
	return p, nil
}

// ParseMCPSpecs parses capability specifications for an MCP server, rejecting any
// coarse capability outside CapMCPAllowed (e.g. fs, env, exec, delay, all) and any
// per-function override whose required capability intersects CapMCPForbidden.
func ParseMCPSpecs(specs []string, requiredCap func(string) (Capability, bool), isKnownFunc func(string) bool) (Policy, error) {
	p, err := ParseSpecs(specs, isKnownFunc)
	if err != nil {
		return Policy{}, err
	}
	if forbidden := p.Caps & CapMCPForbidden; forbidden != CapNone {
		return Policy{}, fmt.Errorf("%w: capability %q is forbidden in MCP server mode", ErrCapabilityDenied, forbidden.String())
	}
	if len(p.AllowedFuncs) > 0 && requiredCap == nil {
		return Policy{}, fmt.Errorf("%w: function capability resolver is required in MCP server mode", ErrCapabilityDenied)
	}
	for fn := range p.AllowedFuncs {
		if req, restricted := requiredCap(fn); restricted && req&CapMCPForbidden != CapNone {
			return Policy{}, fmt.Errorf("%w: function %q requires capability %q which is forbidden in MCP server mode", ErrCapabilityDenied, fn, req.String())
		}
	}
	return p, nil
}

func applyPolicyToken(p *Policy, raw string, isKnownFunc func(string) bool) error {
	tok := strings.ToLower(strings.TrimSpace(raw))
	if tok == "" {
		return fmt.Errorf("%w: empty capability", ErrInvalidCapability)
	}
	if c, ok := ParseCapabilityToken(tok); ok && tok != "none" {
		p.Caps |= c
		return nil
	}
	fn, ok := strings.CutPrefix(tok, "func:")
	if !ok {
		return fmt.Errorf("%w: unknown capability %q", ErrInvalidCapability, tok)
	}
	if fn == "" || (isKnownFunc != nil && !isKnownFunc(fn)) {
		return fmt.Errorf("%w: unknown function %q", ErrInvalidCapability, fn)
	}
	if p.AllowedFuncs == nil {
		p.AllowedFuncs = make(map[string]struct{})
	}
	p.AllowedFuncs[fn] = struct{}{}
	return nil
}

func cloneGroups(a, b [][]string) [][]string {
	total := len(a) + len(b)
	if total == 0 {
		return nil
	}
	out := make([][]string, 0, total)
	for _, g := range a {
		if len(g) > 0 {
			out = append(out, slices.Clone(g))
		}
	}
	for _, g := range b {
		if len(g) > 0 {
			out = append(out, slices.Clone(g))
		}
	}
	return out
}

func mergeInt64(a, b int64) int64 {
	if b != 0 {
		return b
	}
	return a
}

func narrowMaxFileSize(ceiling, req int64) int64 {
	if req <= 0 {
		return ceiling
	}
	if ceiling == 0 || req < ceiling {
		return req
	}
	return ceiling
}

func narrowPositiveInt(a, b int) int {
	switch {
	case a <= 0:
		return b
	case b <= 0:
		return a
	case b < a:
		return b
	default:
		return a
	}
}

func narrowPositiveInt64(a, b int64) int64 {
	switch {
	case a <= 0:
		return b
	case b <= 0:
		return a
	case b < a:
		return b
	default:
		return a
	}
}

func narrowPositiveDuration(a, b time.Duration) time.Duration {
	switch {
	case a <= 0:
		return b
	case b <= 0:
		return a
	case b < a:
		return b
	default:
		return a
	}
}
