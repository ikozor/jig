// Command jig is the Jig CLI. Install it with
// go install github.com/ikozor/jig/cli/cmd/jig@latest.
package main

import (
	"os"

	"github.com/ikozor/jig/cli/internal/commands"
)

func main() {
	os.Exit(commands.Run(os.Args[1:], os.Stdout, os.Stderr))
}
