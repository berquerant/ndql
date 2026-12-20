package capabilities

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/berquerant/ndql/pkg/regexpx"
)

// PathPolicy configures regex-based path filtering and path output normalization.
// Hidden-file, symlink, sensitive-file, and .gitignore overrides are governed by Policy.Caps.
type PathPolicy struct {
	IncludePatterns   []string   // OR-ed allowlist regexes (combined as one group)
	IncludeGroups     [][]string // AND-ed groups of OR-ed allowlist regexes (used by Narrow)
	ExcludePatterns   []string   // denylist regexes (deny-over-allow)
	EmitRelativePaths bool       // emit root-relative paths instead of joining baseDir
}

func (pp PathPolicy) allIncludeGroups() [][]string {
	var groups [][]string
	if len(pp.IncludePatterns) > 0 {
		groups = append(groups, pp.IncludePatterns)
	}
	for _, g := range pp.IncludeGroups {
		if len(g) > 0 {
			groups = append(groups, g)
		}
	}
	return groups
}

// PathMatcher evaluates compiled path access rules against canonical root-relative POSIX paths.
type PathMatcher struct {
	allowHidden       bool
	allowSymlinks     bool
	allowSensitive    bool
	allowIgnored      bool
	emitRelativePaths bool
	includeGroups     [][]*regexp.Regexp
	excludes          []*regexp.Regexp
	sensitive         *SensitiveDenylist
	ignore            *GitignoreMatcher
}

// CompilePathMatcher compiles Policy into a reusable PathMatcher.
func CompilePathMatcher(p Policy) (*PathMatcher, error) {
	m := &PathMatcher{
		allowHidden:       p.AllowHidden(),
		allowSymlinks:     p.AllowSymlinks(),
		allowSensitive:    p.AllowSensitive(),
		allowIgnored:      p.AllowIgnored(),
		emitRelativePaths: p.Path.EmitRelativePaths,
	}
	if !m.allowSensitive {
		denylist, err := DefaultSensitiveDenylist()
		if err != nil {
			return nil, err
		}
		m.sensitive = denylist
	}
	for _, group := range p.Path.allIncludeGroups() {
		compiled := make([]*regexp.Regexp, 0, len(group))
		for _, pat := range group {
			re, err := regexpx.Compile(pat)
			if err != nil {
				return nil, fmt.Errorf("%w: invalid path-include regex %q: %w", ErrInvalidCapability, pat, err)
			}
			compiled = append(compiled, re)
		}
		m.includeGroups = append(m.includeGroups, compiled)
	}
	for _, pat := range p.Path.ExcludePatterns {
		re, err := regexpx.Compile(pat)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid path-exclude regex %q: %w", ErrInvalidCapability, pat, err)
		}
		m.excludes = append(m.excludes, re)
	}
	return m, nil
}

// CanonicalRelPath normalizes a root-relative OS path into a clean POSIX slash path.
func CanonicalRelPath(rel string) string {
	slash := filepath.ToSlash(rel)
	cleaned := path.Clean(slash)
	cleaned = strings.TrimPrefix(cleaned, "./")
	return cleaned
}

// IsHiddenPath reports whether any segment of a canonical POSIX path starts with ".".
// The root indicator "." itself is not considered hidden.
func IsHiddenPath(relPOSIX string) bool {
	if relPOSIX == "" || relPOSIX == "." {
		return false
	}
	for seg := range strings.SplitSeq(relPOSIX, "/") {
		if len(seg) > 1 && strings.HasPrefix(seg, ".") && seg != ".." {
			return true
		}
	}
	return false
}

func (m *PathMatcher) FollowSymlinks() bool    { return m.allowSymlinks }
func (m *PathMatcher) EmitRelativePaths() bool { return m.emitRelativePaths }

// SetIgnoreMatcher attaches a root-scoped .gitignore matcher to m unless
// CapIgnored is enabled on the underlying Policy.
func (m *PathMatcher) SetIgnoreMatcher(ig *GitignoreMatcher) {
	if m == nil || m.allowIgnored {
		return
	}
	m.ignore = ig
}

// AllowDir reports whether a directory may be entered and yielded during traversal.
// IncludePatterns are not applied to directories so nested matching files can still be reached.
func (m *PathMatcher) AllowDir(rel string) bool {
	canonical := CanonicalRelPath(rel)
	if canonical == "." {
		return true
	}
	if m.isDenied(canonical) {
		return false
	}
	if m.ignore != nil && m.ignore.IsIgnored(canonical, true) {
		return false
	}
	return true
}

// AllowFile reports whether a file path is permitted for both listing and content reading.
func (m *PathMatcher) AllowFile(rel string) bool {
	canonical := CanonicalRelPath(rel)
	if canonical == "" || canonical == "." {
		return false
	}
	if m.isDenied(canonical) {
		return false
	}
	if m.ignore != nil && m.ignore.IsIgnored(canonical, false) {
		return false
	}
	return m.matchesIncludes(canonical)
}

// AllowRead reports whether reading the content of rel (e.g. via grep) is permitted.
func (m *PathMatcher) AllowRead(rel string) bool {
	return m.AllowFile(rel)
}

func (m *PathMatcher) isDenied(canonical string) bool {
	if strings.HasPrefix(canonical, "/") || canonical == ".." || strings.HasPrefix(canonical, "../") {
		return true
	}
	if !m.allowHidden && IsHiddenPath(canonical) {
		return true
	}
	for prefix := range pathPrefixes(canonical) {
		if m.isSinglePathDenied(prefix) {
			return true
		}
	}
	return false
}

func (m *PathMatcher) isSinglePathDenied(p string) bool {
	if !m.allowSensitive && m.sensitive != nil && m.sensitive.Match(p) {
		return true
	}
	for _, re := range m.excludes {
		if re.MatchString(p) {
			return true
		}
	}
	return false
}

func pathPrefixes(canonical string) func(func(string) bool) {
	return func(yield func(string) bool) {
		for i := 0; i < len(canonical); i++ {
			if canonical[i] == '/' {
				if !yield(canonical[:i]) {
					return
				}
			}
		}
		yield(canonical)
	}
}

func (m *PathMatcher) matchesIncludes(canonical string) bool {
	for _, group := range m.includeGroups {
		matched := false
		for _, re := range group {
			if re.MatchString(canonical) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}
