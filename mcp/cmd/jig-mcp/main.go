// Command jig-mcp is the Jig MCP server. Agents start it over stdio; it
// exposes jig checks, framework docs and project status as tools.
package main

import (
	"fmt"
	"os"
	"runtime/debug"
)

func main() {
	v := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		v = info.Main.Version
	}
	fmt.Fprintf(os.Stderr, "jig-mcp %s: the MCP server is not implemented yet\n", v)
	os.Exit(2)
}
