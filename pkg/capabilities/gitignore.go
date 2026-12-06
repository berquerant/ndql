package capabilities

import (
	"path"
	"regexp"
	"strings"
	"sync"

	"github.com/berquerant/ndql/pkg/regexpx"
)

// GitignoreReader reads the raw bytes of the .gitignore file inside the given
// root-relative POSIX directory ("." for root, or "a/b"). It returns (nil, false)
// when no readable regular .gitignore exists in dir.
type GitignoreReader func(dir string) ([]byte, bool)

type gitignoreRule struct {
	re       *regexp.Regexp
	negated  bool
	dirOnly  bool
	anchored bool
}

// GitignoreMatcher evaluates nested .gitignore rules within a single root directory.
// Parsed rules are cached per directory and safe for concurrent use across walkers
// and ContentCache lookups.
type GitignoreMatcher struct {
	read  GitignoreReader
	mu    sync.RWMutex
	cache map[string][]gitignoreRule
}

// NewGitignoreMatcher returns a GitignoreMatcher backed by read.
// Returns nil if read is nil.
func NewGitignoreMatcher(read GitignoreReader) *GitignoreMatcher {
	if read == nil {
		return nil
	}
	return &GitignoreMatcher{
		read:  read,
		cache: make(map[string][]gitignoreRule),
	}
}

// IsIgnored reports whether relPOSIX (canonical root-relative POSIX path) is ignored
// by nested .gitignore files under the root. Per gitignore(5), if any ancestor directory
// is ignored, its descendants remain ignored regardless of nested negation rules.
func (m *GitignoreMatcher) IsIgnored(relPOSIX string, isDir bool) bool {
	if m == nil {
		return false
	}
	canonical := CanonicalRelPath(relPOSIX)
	if canonical == "" || canonical == "." {
		return false
	}
	for i := 0; i < len(canonical); i++ {
		if canonical[i] == '/' {
			if m.matchSingle(canonical[:i], true) {
				return true
			}
		}
	}
	return m.matchSingle(canonical, isDir)
}

func (m *GitignoreMatcher) matchSingle(target string, isDir bool) bool {
	ignored := false
	for _, dir := range ancestorDirs(target) {
		rules := m.rulesForDir(dir)
		if len(rules) == 0 {
			continue
		}
		relToDir := target
		if dir != "." {
			relToDir = strings.TrimPrefix(target, dir+"/")
		}
		base := path.Base(relToDir)
		for _, r := range rules {
			if r.dirOnly && !isDir {
				continue
			}
			subject := base
			if r.anchored {
				subject = relToDir
			}
			if r.re.MatchString(subject) {
				ignored = !r.negated
			}
		}
	}
	return ignored
}

func (m *GitignoreMatcher) rulesForDir(dir string) []gitignoreRule {
	m.mu.RLock()
	rules, ok := m.cache[dir]
	m.mu.RUnlock()
	if ok {
		return rules
	}
	var parsed []gitignoreRule
	if data, exists := m.read(dir); exists && len(data) > 0 {
		parsed = parseGitignore(string(data))
	}
	m.mu.Lock()
	if existing, exists := m.cache[dir]; exists {
		m.mu.Unlock()
		return existing
	}
	m.cache[dir] = parsed
	m.mu.Unlock()
	return parsed
}

func ancestorDirs(target string) []string {
	dirs := []string{"."}
	for i := 0; i < len(target); i++ {
		if target[i] == '/' {
			dirs = append(dirs, target[:i])
		}
	}
	return dirs
}

func parseGitignore(content string) []gitignoreRule {
	var rules []gitignoreRule
	for rawLine := range strings.SplitSeq(content, "\n") {
		if r, ok := parseGitignoreLine(rawLine); ok {
			rules = append(rules, r)
		}
	}
	return rules
}

func parseGitignoreLine(raw string) (gitignoreRule, bool) {
	line := trimTrailingUnescapedSpaces(strings.TrimSuffix(raw, "\r"))
	if line == "" || strings.HasPrefix(line, "#") {
		return gitignoreRule{}, false
	}
	negated := false
	if strings.HasPrefix(line, "!") {
		negated = true
		line = line[1:]
	}
	if line == "" {
		return gitignoreRule{}, false
	}
	dirOnly := false
	if strings.HasSuffix(line, "/") {
		dirOnly = true
		line = strings.TrimSuffix(line, "/")
	}
	if line == "" {
		return gitignoreRule{}, false
	}
	anchored := false
	if strings.HasPrefix(line, "/") {
		anchored = true
		line = line[1:]
	} else if strings.Contains(line, "/") {
		anchored = true
	}
	if line == "" {
		return gitignoreRule{}, false
	}
	re, err := compileGitignorePattern(line)
	if err != nil {
		return gitignoreRule{}, false
	}
	return gitignoreRule{
		re:       re,
		negated:  negated,
		dirOnly:  dirOnly,
		anchored: anchored,
	}, true
}

func trimTrailingUnescapedSpaces(s string) string {
	end := len(s)
	for end > 0 && s[end-1] == ' ' {
		bs := 0
		for i := end - 2; i >= 0 && s[i] == '\\'; i-- {
			bs++
		}
		if bs%2 == 1 {
			break
		}
		end--
	}
	return s[:end]
}

func compileGitignorePattern(pattern string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteByte('^')
	for i := 0; i < len(pattern); {
		i = appendGlobToken(&b, pattern, i)
	}
	b.WriteByte('$')
	return regexpx.Compile(b.String())
}

func appendGlobToken(b *strings.Builder, pattern string, i int) int {
	switch pattern[i] {
	case '\\':
		if i+1 < len(pattern) {
			b.WriteString(regexp.QuoteMeta(pattern[i+1 : i+2]))
			return i + 2
		}
		b.WriteString(`\\`)
		return i + 1
	case '*':
		return appendStarGlob(b, pattern, i)
	case '?':
		b.WriteString(`[^/]`)
		return i + 1
	case '[':
		return appendCharClassGlob(b, pattern, i)
	default:
		b.WriteString(regexp.QuoteMeta(pattern[i : i+1]))
		return i + 1
	}
}

func appendStarGlob(b *strings.Builder, pattern string, i int) int {
	if i+1 < len(pattern) && pattern[i+1] == '*' {
		if i+2 < len(pattern) && pattern[i+2] == '/' {
			b.WriteString(`(?:.*/)?`)
			return i + 3
		}
		b.WriteString(`.*`)
		return i + 2
	}
	b.WriteString(`[^/]*`)
	return i + 1
}

func appendCharClassGlob(b *strings.Builder, pattern string, i int) int {
	j := i + 1
	if j < len(pattern) && (pattern[j] == '!' || pattern[j] == '^') {
		j++
	}
	if j < len(pattern) && pattern[j] == ']' {
		j++
	}
	for j < len(pattern) && pattern[j] != ']' {
		if pattern[j] == '\\' && j+1 < len(pattern) {
			j += 2
			continue
		}
		j++
	}
	if j >= len(pattern) {
		b.WriteString(`\[`)
		return i + 1
	}
	inner := pattern[i+1 : j]
	if strings.HasPrefix(inner, "!") {
		inner = "^" + inner[1:]
	}
	b.WriteByte('[')
	b.WriteString(inner)
	b.WriteByte(']')
	return j + 1
}
