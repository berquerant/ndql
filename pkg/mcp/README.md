# pkg/mcp

Least-privilege Model Context Protocol (MCP) server for `ndql`, backed by `github.com/modelcontextprotocol/go-sdk/mcp` and strictly bounded by `pkg/capabilities`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `config.go` | `ServerConfig`, `AllToolNames`, `BuildCeiling`, mandatory `--root` validation, profile/allow/budget resolution, and `--tools` allowlist validation. |
| `narrow.go` | Per-tool and per-request monotonic narrowing (`narrowPolicy`), relative subdirectory and `@` source rejection, and host root error sanitization (`sanitizeError`). |
| `server.go` | `Server`, `NewServer`, `Ceiling`, `EnabledTools`, `MCPServer`, `Run`, and read-only annotated tool registration. |
| `tools_query.go` | `ndql_query` and `ndql_list` handlers, NDJSON row decoding, and `BasePolicy` ceiling wiring into `pkg/run`. |
| `tools_meta.go` | `ndql_dryrun`, `ndql_explain`, and `ndql_policy` handlers (zero filesystem access; host `--root` path is never exposed). |
| `config_test.go` | Unit tests for fail-closed startup validation, forbidden capabilities, defaults, and `--tools` filtering. |
| `server_test.go` | In-memory MCP client/server E2E tests (`mcp.NewInMemoryTransports`) for all 5 tools and profiles. |
| `security_test.go` | Adversarial security tests verifying startup ceiling enforcement, path traversal/symlink blocking, `.gitignore` enforcement and `--allow ignored` opt-in, `@stdin`/`@file` rejection, and error path redaction. |

## Security Model

- **Immutable Startup Ceiling**: `ServerConfig.BuildCeiling()` computes a single `capabilities.Policy` at server startup (`--root` is required; default profile is `metadata`; `fs`, `env`, `exec`, `delay`, and `all` are permanently forbidden; only safe opt-ins `hidden`, `symlinks`, `sensitive`, `ignored`, and safe `func:<name>` may be granted via `--allow`). Nested `.gitignore` rules inside `--root` are enforced by default across both listing and content reads unless `--allow ignored` is configured.
- **Monotonic Narrowing**: Every tool invocation derives its effective policy via `ceiling.Narrow(req)` and passes it as `config.Config.BasePolicy`. Callers cannot supply `allow`, `unsafe`, `root`, or `index` parameters; optional filters (`path`, `path_include`, `path_exclude`) and budgets (`max_depth`, `max_rows`, `max_file_size`, `timeout`) can only tighten the ceiling.
- **Per-Tool Least Privilege**: `ndql_list` always forces `Content.DenyRead = true`; `ndql_dryrun`, `ndql_explain`, and `ndql_policy` never touch the filesystem.
- **Stdio & Path Hardening**: `@file`, `@stdin`/`@-`, and `--index` sources are disabled; `EmitRelativePaths` is always enabled; errors redact host `--root` paths to `<root>`.

## Usage

```go
srv, err := mcp.NewServer(mcp.ServerConfig{
	Root:    "/path/to/workspace",
	Profile: capabilities.ProfileNameMetadata,
	Version: "v1.0.0",
})
if err != nil {
	return err
}
return srv.Run(ctx, &gomcp.StdioTransport{})
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/mcp/...
```
