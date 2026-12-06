# pkg/capabilities

Centralized security policy, capability bitmasks, path filtering, embedded JSON sensitive-file denylist, content-reading guards, execution resource budgets, and CLI/MCP least-privilege profiles for `ndql`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `capability.go` | `Capability` bitmask (`CapNone`, `CapFS`, `CapEnv`, `CapExec`, `CapDelay`, `CapHidden`, `CapSymlinks`, `CapSensitive`, `CapIgnored`, `CapAll`, `CapMCPAllowed`, `CapMCPForbidden`), `ParseCapabilityToken`, and sentinel errors. |
| `gitignore.go` | Zero-dependency nested `.gitignore` matcher (`GitignoreReader`, `GitignoreMatcher`, `NewGitignoreMatcher`, `IsIgnored`) with per-directory rule caching and Git directory-skip semantics. |
| `sensitive_patterns.json` | Human-editable minimal JSON denylist of sensitive filenames, extensions, and path regexes embedded via `//go:embed`. |
| `sensitive.go` | `SensitiveDenylistConfig`, `SensitiveDenylist`, `LoadSensitiveDenylist`, and `DefaultSensitiveDenylist`. |
| `path.go` | `PathPolicy`, `PathMatcher`, `CompilePathMatcher`, `CanonicalRelPath`, and `IsHiddenPath`. |
| `policy.go` | `Policy`, `ContentPolicy`, `SourcePolicy` (`DenyAtFileSource`, `DenyStdinSource`, `DenyIndexSource`), `LimitPolicy`, `ParseSpecs`, `ParseMCPSpecs`, `Validate`, `Merge`, and monotonic `Narrow`. |
| `profile.go` | Built-in least-privilege presets (`ProfileCLISafe`, `ProfileMCPMetadata`, `ProfileMCPSearch`), `ParseProfile`, and default file-size constants. |
| `policy_test.go` | Unit tests for capabilities, `ParseSpecs`, `Merge`, monotonic `Narrow`, and profiles. |
| `path_test.go` | Unit tests for hidden-file exclusion, include/exclude regexes, and `sensitive_patterns.json`. |
| `gitignore_test.go` | Unit tests for nested `.gitignore` pattern matching, negation, directory-only exclusion, `CapIgnored`, and concurrent lookups. |

## Key Invariants

- **Fail-Closed Zero Value**: `capabilities.Policy{}` enforces strict safe mode (hidden files, `.gitignore`-ignored files, symlinks, sensitive files, `exec`, `env`, `delay`, and unrestricted `fs` are all denied; file reads are capped at `DefaultSafeMaxFileSize`).
- **Dual-Layer Path Enforcement**: `PathMatcher` is applied in both `pkg/iox` walkers (`AllowDir`/`AllowFile`) and `ContentCache` (`AllowRead`) so subquery `path` forgery cannot bypass path exclusions.
- **Monotonic Narrowing (`Narrow`)**: For untrusted callers such as the MCP server (`pkg/mcp`), `serverPolicy.Narrow(reqPolicy)` intersects capabilities, ANDs include groups, unions excludes, and takes the minimum of positive resource budgets so requests can never widen permissions.

## Usage

```go
p, err := capabilities.ParseSpecs([]string{"hidden"}, nil)
if err != nil {
	return err
}
p.Path.IncludePatterns = []string{`^src/`}
p.Path.ExcludePatterns = []string{`_test\.go$`}

matcher, err := capabilities.CompilePathMatcher(p)
if err != nil {
	return err
}
allowed := matcher.AllowFile("src/main.go")
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/capabilities/...
```
