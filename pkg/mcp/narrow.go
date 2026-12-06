package mcp

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/parse"
)

const maxQueryBytes = 64 << 10 // 64 KiB cap on MCP SQL query text

var ErrInvalidRequest = errors.New("InvalidMCPRequest")

type narrowParams struct {
	Path        string
	PathInclude []string
	PathExclude []string
	MaxDepth    int
	MaxRows     int
	MaxFileSize int64
	Timeout     string
}

func validateQueryText(raw string) (string, error) {
	if len(raw) > maxQueryBytes {
		return "", fmt.Errorf("%w: query length exceeds %d bytes", capabilities.ErrLimitExceeded, maxQueryBytes)
	}
	q := strings.TrimSpace(raw)
	if q == "" {
		return "", fmt.Errorf("%w: query is required", ErrInvalidRequest)
	}
	if strings.HasPrefix(q, "@") {
		return "", fmt.Errorf("%w: @file/@stdin query sources are disabled in MCP mode", capabilities.ErrCapabilityDenied)
	}
	return q, nil
}

func validateSingleStatementQuery(raw string) (string, error) {
	q, err := validateQueryText(raw)
	if err != nil {
		return "", err
	}
	parsed, err := parse.NewSQLParser().Parse(q)
	if err != nil {
		return "", err
	}
	if len(parsed.Nodes) != 1 {
		return "", fmt.Errorf("%w: MCP ndql_query supports exactly one SQL statement per call (got %d)", ErrInvalidRequest, len(parsed.Nodes))
	}
	return q, nil
}

func validateSubdirPath(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "." {
		return ".", nil
	}
	if strings.HasPrefix(trimmed, "@") {
		return "", fmt.Errorf("%w: @file/@stdin path sources are disabled in MCP mode", capabilities.ErrCapabilityDenied)
	}
	if filepath.IsAbs(trimmed) || strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, `\`) {
		return "", fmt.Errorf("%w: path must be relative to the server root", capabilities.ErrPathDenied)
	}
	clean := filepath.Clean(trimmed)
	if clean == "." {
		return ".", nil
	}
	if !filepath.IsLocal(clean) {
		return "", fmt.Errorf("%w: path escapes server root", capabilities.ErrPathDenied)
	}
	return clean, nil
}

func parseRequestTimeout(raw string) (time.Duration, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(trimmed)
	if err != nil {
		return 0, fmt.Errorf("%w: invalid timeout %q: %w", ErrInvalidRequest, trimmed, err)
	}
	if d < 0 {
		return 0, fmt.Errorf("%w: timeout must be non-negative", capabilities.ErrInvalidCapability)
	}
	return d, nil
}

func narrowPolicy(ceiling capabilities.Policy, toolCaps capabilities.Capability, forceDenyRead bool, params narrowParams) (capabilities.Policy, string, error) {
	subdir, err := validateSubdirPath(params.Path)
	if err != nil {
		return capabilities.Policy{}, "", err
	}
	if params.MaxDepth < 0 || params.MaxRows < 0 || params.MaxFileSize < 0 {
		return capabilities.Policy{}, "", fmt.Errorf("%w: resource limits must be non-negative", capabilities.ErrInvalidCapability)
	}
	reqTimeout, err := parseRequestTimeout(params.Timeout)
	if err != nil {
		return capabilities.Policy{}, "", err
	}

	req := capabilities.Policy{
		Caps: ceiling.Caps & toolCaps,
		Path: capabilities.PathPolicy{
			IncludePatterns: params.PathInclude,
			ExcludePatterns: params.PathExclude,
		},
		Content: capabilities.ContentPolicy{
			DenyRead:    forceDenyRead,
			MaxFileSize: params.MaxFileSize,
		},
		Limits: capabilities.LimitPolicy{
			MaxDepth:      params.MaxDepth,
			MaxOutputRows: params.MaxRows,
			Timeout:       reqTimeout,
		},
	}
	if !forceDenyRead && len(ceiling.AllowedFuncs) > 0 {
		req.AllowedFuncs = maps.Clone(ceiling.AllowedFuncs)
	}
	if err := req.Validate(); err != nil {
		return capabilities.Policy{}, "", err
	}
	effective := ceiling.Narrow(req)
	if err := effective.Validate(); err != nil {
		return capabilities.Policy{}, "", err
	}
	return effective, subdir, nil
}

func sanitizeError(err error, rootDir, evalRootDir string) error {
	if err == nil {
		return nil
	}
	candidates := make([]string, 0, 4)
	for _, r := range []string{rootDir, evalRootDir, filepath.ToSlash(rootDir), filepath.ToSlash(evalRootDir)} {
		if r == "" || slices.Contains(candidates, r) {
			continue
		}
		candidates = append(candidates, r)
	}
	// Replace longest paths first so a shorter suffix (e.g. /var/folders)
	// cannot leave a prefix fragment (e.g. /private<root>) from a longer path.
	slices.SortFunc(candidates, func(a, b string) int {
		return cmp.Compare(len(b), len(a))
	})
	msg := err.Error()
	for _, r := range candidates {
		msg = strings.ReplaceAll(msg, r, "<root>")
	}
	return errors.New(msg)
}
