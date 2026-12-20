package output

import (
	"encoding/json"
	"fmt"
	"io"
)

// Protocol is the version of the CLI's --json output. Bump it on any
// breaking change; the MCP server checks it.
const Protocol = 1

// Stable error codes. Never change the meaning of an existing code.
const (
	CodeUsage          = "usage"
	CodeNotImplemented = "not_implemented"
)

// Error is a command failure with a stable code and one sentence on what to
// do next.
type Error struct {
	Code    string
	Message string
	Next    string
}

func (e *Error) Error() string { return e.Message }

// Printer writes results for people or as JSON.
type Printer struct {
	JSON   bool
	Stdout io.Writer
	Stderr io.Writer
}

// Result prints a successful result. In human mode text is printed; in JSON
// mode data is encoded with "ok": true.
func (p *Printer) Result(text string, data map[string]any) {
	if p.JSON {
		out := map[string]any{"ok": true}
		for k, v := range data {
			out[k] = v
		}
		json.NewEncoder(p.Stdout).Encode(out)
		return
	}
	fmt.Fprintln(p.Stdout, text)
}

// Fail prints a failure.
func (p *Printer) Fail(e *Error) {
	if p.JSON {
		json.NewEncoder(p.Stdout).Encode(map[string]any{
			"ok": false, "code": e.Code, "error": e.Message, "next": e.Next,
		})
		return
	}
	fmt.Fprintf(p.Stderr, "Error: %s\n%s\n", e.Message, e.Next)
}
