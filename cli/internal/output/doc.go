// Package output prints command results for people or, with --json, as stable
// JSON with error codes that agents and the MCP server can rely on
// (DESIGN §11). Every human-mode failure ends with one sentence on what to do
// next.
package output
