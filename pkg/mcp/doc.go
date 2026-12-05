// Package mcp implements a least-privilege Model Context Protocol (MCP) server for ndql.
//
// All filesystem access, capability checks, path filters, and resource budgets are
// bounded by an immutable startup-configured capabilities.Policy ceiling that tool
// invocations can only monotonically narrow.
package mcp
