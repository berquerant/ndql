package capabilities

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strings"
	"sync"

	"github.com/berquerant/ndql/pkg/regexpx"
)

//go:embed sensitive_patterns.json
var defaultSensitivePatternsJSON []byte

// SensitiveDenylistConfig is the JSON schema for sensitive_patterns.json.
type SensitiveDenylistConfig struct {
	Description string   `json:"description,omitempty"`
	ExactNames  []string `json:"exact_names"`
	Extensions  []string `json:"extensions"`
	PathRegexes []string `json:"path_regexes"`
}

// SensitiveDenylist matches canonical POSIX paths against a minimal sensitive-file preset.
type SensitiveDenylist struct {
	exactNames map[string]struct{}
	extensions map[string]struct{}
	regexes    []*regexp.Regexp
}

// LoadSensitiveDenylist parses and compiles a JSON-encoded sensitive-file denylist.
func LoadSensitiveDenylist(data []byte) (*SensitiveDenylist, error) {
	var cfg SensitiveDenylistConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%w: failed to parse sensitive denylist JSON: %w", ErrInvalidCapability, err)
	}
	d := &SensitiveDenylist{
		exactNames: make(map[string]struct{}, len(cfg.ExactNames)),
		extensions: make(map[string]struct{}, len(cfg.Extensions)),
		regexes:    make([]*regexp.Regexp, 0, len(cfg.PathRegexes)),
	}
	for _, name := range cfg.ExactNames {
		if trimmed := strings.ToLower(strings.TrimSpace(name)); trimmed != "" {
			d.exactNames[trimmed] = struct{}{}
		}
	}
	for _, ext := range cfg.Extensions {
		if trimmed := strings.ToLower(strings.TrimSpace(ext)); trimmed != "" {
			if !strings.HasPrefix(trimmed, ".") {
				trimmed = "." + trimmed
			}
			d.extensions[trimmed] = struct{}{}
		}
	}
	for _, pat := range cfg.PathRegexes {
		re, err := regexpx.Compile(pat)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid sensitive pattern %q: %w", ErrInvalidCapability, pat, err)
		}
		d.regexes = append(d.regexes, re)
	}
	return d, nil
}

var defaultSensitiveDenylistOnce = sync.OnceValues(func() (*SensitiveDenylist, error) {
	return LoadSensitiveDenylist(defaultSensitivePatternsJSON)
})

// DefaultSensitiveDenylist returns the embedded minimal sensitive-file denylist.
func DefaultSensitiveDenylist() (*SensitiveDenylist, error) {
	return defaultSensitiveDenylistOnce()
}

// Match reports whether canonical POSIX path relPOSIX matches any sensitive pattern.
func (d *SensitiveDenylist) Match(relPOSIX string) bool {
	if d == nil || relPOSIX == "" || relPOSIX == "." {
		return false
	}
	base := strings.ToLower(path.Base(relPOSIX))
	if _, ok := d.exactNames[base]; ok {
		return true
	}
	if ext := strings.ToLower(path.Ext(base)); ext != "" {
		if _, ok := d.extensions[ext]; ok {
			return true
		}
	}
	lowerPath := strings.ToLower(relPOSIX)
	for _, re := range d.regexes {
		if re.MatchString(lowerPath) {
			return true
		}
	}
	return false
}
