package cli

import (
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
	a := strings.ToLower(t.line())
	return a == "y" || a == "yes"
}

// Ask asks the question and reads one line, without the blanks around it. No answer is "".
func (t Term) Ask(question string) string {
	fmt.Fprint(t.Out, question+" ")
	return t.line()
}

// line reads one line of In, a byte at a time: it reads nothing past the line, so the next question gets the next
// line (CR-13 #846).
func (t Term) line() string {
	if t.In == nil {
		return ""
	}
	var b strings.Builder
	one := make([]byte, 1)
	for {
		n, err := t.In.Read(one)
		if n == 1 {
			if one[0] == '\n' {
				break
			}
			b.WriteByte(one[0])
		}
		if err != nil {
			break
		}
	}
	return strings.TrimSpace(b.String())
}
