package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Term is the terminal of a command: the person's answers come on In, a question goes to Out.
type Term struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer // the progress lines (C43 use 8); nil: none
}

// Confirm asks the question and reads one line: true only for y or yes, in any letter case. No answer (an agent's
// call has none) is no.
func (t Term) Confirm(question string) bool {
	fmt.Fprint(t.Out, question+" [y/N] ")
	if t.In == nil {
		return false
	}
	line, _ := bufio.NewReader(t.In).ReadString('\n')
	a := strings.ToLower(strings.TrimSpace(line))
	return a == "y" || a == "yes"
}
