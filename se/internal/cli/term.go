package cli

import (
	"bytes"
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
	var out []byte
	for one, err := make([]byte, 1), error(nil); err == nil && !bytes.HasSuffix(out, []byte("\n")); {
		n := 0
		n, err = t.In.Read(one)
		out = append(out, one[:n]...)
	}
	return strings.TrimSpace(string(out))
}
