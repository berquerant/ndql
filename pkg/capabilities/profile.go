package capabilities

import "time"

const (
	// DefaultSafeMaxFileSize is the default per-file read limit (10 MiB) in safe mode.
	DefaultSafeMaxFileSize int64 = 10 << 20
	// DefaultMCPSearchMaxFileSize is the default per-file read limit (2 MiB) for MCP search.
	DefaultMCPSearchMaxFileSize int64 = 2 << 20
)

// ProfileCLISafe returns the default safe-mode policy for CLI invocations.
// It is equivalent to the zero value of Policy.
func ProfileCLISafe() Policy {
	return Policy{}
}

// ProfileMCPReadOnly returns a least-privilege metadata-only policy for an MCP server.
// File content reading (grep), @file expansion, hidden files, symlinks, and sensitive files
// are all disabled, host paths are redacted to root-relative paths, and tight resource
// budgets are applied.
func ProfileMCPReadOnly() Policy {
	return Policy{
		Caps: CapNone,
		Path: PathPolicy{
			EmitRelativePaths: true,
		},
		Content: ContentPolicy{
			DenyRead:   true,
			SkipBinary: true,
		},
		Source: SourcePolicy{
			DenyAtFileSource: true,
			DenyIndexSource:  true,
		},
		Limits: LimitPolicy{
			MaxDepth:        32,
			MaxWalkEntries:  10000,
			MaxOutputRows:   1000,
			MaxOutputBytes:  4 << 20,
			MaxFanoutPerRow: 100,
			Timeout:         30 * time.Second,
			MaxConcurrency:  4,
		},
	}
}

// ProfileMCPSearch returns a least-privilege policy for an MCP server that permits
// confined file-content search (grep) in addition to metadata queries, while enforcing
// hidden/sensitive/symlink exclusions, binary skipping, and tight resource budgets.
func ProfileMCPSearch() Policy {
	p := ProfileMCPReadOnly()
	p.Content.DenyRead = false
	p.Content.MaxFileSize = DefaultMCPSearchMaxFileSize
	return p
}
