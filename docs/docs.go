// Package docs holds the framework's documentation and agent instruction
// templates. The CLI and MCP server read these files from the module cache
// for the Jig version a site pins; internal/agentsdoc embeds the templates.
package docs

import "embed"

// Agents contains the AGENTS.md and CLAUDE.md templates.
//
//go:embed agents
var Agents embed.FS
