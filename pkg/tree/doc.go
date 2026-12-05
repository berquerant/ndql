// Package tree compiles pkg/parse SQL ASTs into composable pkg/iterx iterator
// pipelines over pkg/node.Node streams, supporting built-in SQL functions,
// generators (grep, tmpl, sh, lua, expr), and concurrent worker-pool execution.
package tree
