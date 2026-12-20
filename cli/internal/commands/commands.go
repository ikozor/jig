package commands

import (
	"fmt"
	"io"
	"runtime/debug"
	"slices"

	"github.com/ikozor/jig/cli/internal/output"
)

type command struct {
	name    string
	summary string
	run     func(p *output.Printer, args []string) *output.Error
}

// The commands from DESIGN §12, in the order they're listed in help.
var commands = []command{
	{"init", "create a new site from the starter template", todo("init")},
	{"dev", "run the site locally with live reload", todo("dev")},
	{"check", "run every check (--static: no browser or database)", todo("check")},
	{"ship", "check, commit and push to main to deploy", todo("ship")},
	{"provision", "create the site's DigitalOcean infrastructure", todo("provision")},
	{"rollback", "redeploy a previous compatible release", todo("rollback")},
	{"migrate", "create or retire migrations (new, retire-column, retire-table)", todo("migrate")},
	{"trash", "list or restore retired data", todo("trash")},
	{"restore", "restore the database from a pre-migration dump", todo("restore")},
	{"add", "vendor a front-end library", todo("add")},
	{"upgrade", "upgrade Jig and regenerate generated files", todo("upgrade")},
	{"doctor", "check the local toolchain and config (--prod: the live site)", todo("doctor")},
	{"version", "print the CLI version and protocol", runVersion},
}

// Run runs the CLI with the given arguments (without the program name) and
// returns the process exit code. --json may appear anywhere.
func Run(args []string, stdout, stderr io.Writer) int {
	p := &output.Printer{
		JSON:   slices.Contains(args, "--json"),
		Stdout: stdout,
		Stderr: stderr,
	}
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--json" })

	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		help(stdout)
		return 0
	}
	for _, c := range commands {
		if c.name == args[0] {
			if err := c.run(p, args[1:]); err != nil {
				p.Fail(err)
				return exitCode(err)
			}
			return 0
		}
	}
	p.Fail(&output.Error{
		Code:    output.CodeUsage,
		Message: fmt.Sprintf("unknown command %q", args[0]),
		Next:    "Run `jig help` to see the available commands.",
	})
	return 2
}

func exitCode(err *output.Error) int {
	switch err.Code {
	case output.CodeUsage, output.CodeNotImplemented:
		return 2
	default:
		return 1
	}
}

func help(w io.Writer) {
	fmt.Fprintln(w, "jig builds and ships secure small-business sites.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage: jig <command> [flags] [--json]")
	fmt.Fprintln(w)
	for _, c := range commands {
		fmt.Fprintf(w, "  %-10s %s\n", c.name, c.summary)
	}
}

func todo(name string) func(*output.Printer, []string) *output.Error {
	return func(*output.Printer, []string) *output.Error {
		return &output.Error{
			Code:    output.CodeNotImplemented,
			Message: fmt.Sprintf("jig %s is not implemented yet", name),
			Next:    "Update jig with the install command once a release includes it.",
		}
	}
}

func runVersion(p *output.Printer, _ []string) *output.Error {
	v := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		v = info.Main.Version
	}
	p.Result(fmt.Sprintf("jig %s (protocol %d)", v, output.Protocol),
		map[string]any{"name": "jig", "version": v, "protocol": output.Protocol})
	return nil
}
