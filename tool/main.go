// Command tool runs version-locked framework checks inside a site.
//
// The jig CLI runs it as `go run github.com/ikozor/jig/tool <command> --json`
// from the site's directory, so the checks always come from the exact Jig
// version the site pins. Its JSON output is a contract versioned by
// jig.ToolProtocol.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/ikozor/jig"
)

type command struct {
	name, summary string
	run           func(jsonOut bool) int
}

var commands = []command{
	{"version", "print the framework version and tool protocol", runVersion},
	{"lint", "run Go lints on the site", notImplemented("lint")},
	{"migrate-lint", "lint the site's migrations", notImplemented("migrate-lint")},
	{"validate-config", "validate jig.yaml", notImplemented("validate-config")},
	{"gen-agents", "generate AGENTS.md and CLAUDE.md", notImplemented("gen-agents")},
}

func main() {
	args := os.Args[1:]
	jsonOut := slices.Contains(args, "--json")
	args = slices.DeleteFunc(args, func(a string) bool { return a == "--json" })
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	for _, c := range commands {
		if c.name == args[0] {
			os.Exit(c.run(jsonOut))
		}
	}
	fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
	usage()
	os.Exit(2)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: tool <command> [--json]")
	for _, c := range commands {
		fmt.Fprintf(os.Stderr, "  %-16s %s\n", c.name, c.summary)
	}
}

func runVersion(jsonOut bool) int {
	if jsonOut {
		json.NewEncoder(os.Stdout).Encode(map[string]any{
			"module":   jig.ModulePath,
			"version":  jig.Version(),
			"protocol": jig.ToolProtocol,
		})
		return 0
	}
	fmt.Printf("jig framework %s (tool protocol %d)\n", jig.Version(), jig.ToolProtocol)
	return 0
}

func notImplemented(name string) func(bool) int {
	return func(jsonOut bool) int {
		if jsonOut {
			json.NewEncoder(os.Stdout).Encode(map[string]any{
				"ok":    false,
				"code":  "not_implemented",
				"error": name + " is not implemented yet",
			})
		} else {
			fmt.Fprintf(os.Stderr, "%s is not implemented yet.\n", name)
		}
		return 2
	}
}
