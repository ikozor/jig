package setup

import (
	"fmt"
	"strings"
)

type Error struct {
	Problems []error
}

func (e *Error) Error() string {
	var message strings.Builder
	fmt.Fprintf(&message, "jig: the site setup has %d problem(s):", len(e.Problems))
	for _, problem := range e.Problems {
		message.WriteString("\n  - " + problem.Error())
	}
	return message.String()
}

func (e *Error) Unwrap() []error { return e.Problems }
