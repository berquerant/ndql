package mcp

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/gopkg"
	"github.com/berquerant/ndql/pkg/iox"
	"github.com/berquerant/ndql/pkg/tree"
)

var (
	ErrInvalidConfig = errors.New("InvalidMCPConfig")
	ErrUnknownTool   = errors.New("UnknownMCPTool")
)

const (
	ToolQuery   = "ndql_query"
	ToolList    = "ndql_list"
	ToolDryrun  = "ndql_dryrun"
	ToolExplain = "ndql_explain"
	ToolPolicy  = "ndql_policy"
)

var allToolNames = []string{
	ToolQuery,
	ToolList,
	ToolDryrun,
	ToolExplain,
	ToolPolicy,
}

// AllToolNames returns a copy of all built-in MCP tool names.
func AllToolNames() []string {
	return slices.Clone(allToolNames)
}

// ServerConfig configures the startup permission ceiling and behavior of an ndql MCP server.
// Once validated, the derived capabilities.Policy acts as an immutable upper bound that no
// tool invocation may exceed.
type ServerConfig struct {
	Root            string
	Profile         string
	Allow           []string
	PathInclude     []string
	PathExclude     []string
	MaxDepth        int
	MaxWalkEntries  int
	MaxOutputRows   int
	MaxOutputBytes  int64
	MaxFileSize     int64
	MaxFanoutPerRow int
	Timeout         time.Duration
	MaxConcurrency  int
	Tools           []string

	Docs    *gopkg.DocumentSet
	Version string
}

// BuildCeiling validates ServerConfig and computes the immutable startup policy ceiling,
// resolved root directory path, and enabled tool set.
func (c ServerConfig) BuildCeiling() (capabilities.Policy, string, map[string]struct{}, error) {
	cleanRoot, err := validateRootDir(c.Root)
	if err != nil {
		return capabilities.Policy{}, "", nil, err
	}
	profileName := strings.TrimSpace(c.Profile)
	if profileName == "" {
		profileName = capabilities.ProfileNameReadOnly
	}
	ceiling, err := capabilities.ParseProfile(profileName)
	if err != nil {
		return capabilities.Policy{}, "", nil, err
	}
	if len(c.Allow) > 0 {
		allowPolicy, err := tree.ParseMCPPolicy(c.Allow)
		if err != nil {
			return capabilities.Policy{}, "", nil, err
		}
		ceiling.Caps |= allowPolicy.Caps
		ceiling.AllowedFuncs = allowPolicy.AllowedFuncs
	}
	ceiling.Path.IncludePatterns = append(ceiling.Path.IncludePatterns, c.PathInclude...)
	ceiling.Path.ExcludePatterns = append(ceiling.Path.ExcludePatterns, c.PathExclude...)
	if err := applyOperatorLimits(&ceiling, c); err != nil {
		return capabilities.Policy{}, "", nil, err
	}
	if ceiling.Caps&capabilities.CapMCPForbidden != capabilities.CapNone {
		return capabilities.Policy{}, "", nil, fmt.Errorf("%w: forbidden capability present in MCP ceiling", capabilities.ErrCapabilityDenied)
	}
	if err := ceiling.Validate(); err != nil {
		return capabilities.Policy{}, "", nil, err
	}
	enabledTools, err := resolveEnabledTools(c.Tools)
	if err != nil {
		return capabilities.Policy{}, "", nil, err
	}
	return ceiling, cleanRoot, enabledTools, nil
}

func validateRootDir(rawRoot string) (string, error) {
	trimmed := strings.TrimSpace(rawRoot)
	if trimmed == "" {
		return "", fmt.Errorf("%w: --root is required for MCP server mode", ErrInvalidConfig)
	}
	root, cleanDir, err := iox.OpenRootDir(trimmed)
	if err != nil {
		return "", fmt.Errorf("%w: invalid --root: %w", ErrInvalidConfig, err)
	}
	_ = root.Close()
	absDir, err := filepath.Abs(cleanDir)
	if err != nil {
		return cleanDir, nil
	}
	return absDir, nil
}

func validateNonNegativeLimits(c ServerConfig) error {
	if c.MaxDepth < 0 || c.MaxWalkEntries < 0 || c.MaxOutputRows < 0 ||
		c.MaxOutputBytes < 0 || c.MaxFileSize < 0 || c.MaxFanoutPerRow < 0 ||
		c.Timeout < 0 || c.MaxConcurrency < 0 {
		return fmt.Errorf("%w: MCP resource limits must be non-negative", capabilities.ErrInvalidCapability)
	}
	return nil
}

func applyOperatorLimits(p *capabilities.Policy, c ServerConfig) error {
	if err := validateNonNegativeLimits(c); err != nil {
		return err
	}
	setPositiveInt(&p.Limits.MaxDepth, c.MaxDepth)
	setPositiveInt(&p.Limits.MaxWalkEntries, c.MaxWalkEntries)
	setPositiveInt(&p.Limits.MaxOutputRows, c.MaxOutputRows)
	setPositiveInt64(&p.Limits.MaxOutputBytes, c.MaxOutputBytes)
	setPositiveInt64(&p.Content.MaxFileSize, c.MaxFileSize)
	setPositiveInt(&p.Limits.MaxFanoutPerRow, c.MaxFanoutPerRow)
	if c.Timeout > 0 {
		p.Limits.Timeout = c.Timeout
	}
	setPositiveInt(&p.Limits.MaxConcurrency, c.MaxConcurrency)
	return nil
}

func setPositiveInt(dst *int, v int) {
	if v > 0 {
		*dst = v
	}
}

func setPositiveInt64(dst *int64, v int64) {
	if v > 0 {
		*dst = v
	}
}

func resolveEnabledTools(requested []string) (map[string]struct{}, error) {
	known := make(map[string]struct{}, len(allToolNames))
	for _, name := range allToolNames {
		known[name] = struct{}{}
	}
	if len(requested) == 0 {
		return known, nil
	}
	enabled := make(map[string]struct{}, len(requested))
	for _, entry := range requested {
		for raw := range strings.SplitSeq(entry, ",") {
			name := strings.ToLower(strings.TrimSpace(raw))
			if name == "" {
				return nil, fmt.Errorf("%w: empty tool name", ErrUnknownTool)
			}
			if _, ok := known[name]; !ok {
				return nil, fmt.Errorf("%w: %q (available: %s)", ErrUnknownTool, name, strings.Join(allToolNames, ", "))
			}
			enabled[name] = struct{}{}
		}
	}
	return enabled, nil
}
