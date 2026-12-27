package resolve

import (
	"errors"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

// RefusedLine gives an error as the refusal line: se: refused: <id>: <cause>; expected: <expectation>; remedy: <remedy>.
// An error that is no *msg.Refusal is the cause of errid.SeUnexpected.
func RefusedLine(err error) string {
	var all *Refused
	if errors.As(err, &all) { // a refused start: every error of the wiring, one line each (MOD1.2)
		lines := make([]string, 0, len(all.Errors))
		for _, e := range all.Errors {
			lines = append(lines, "se: refused: "+msg.Line(errid.Text(e.ID), e.Cause, e.Expectation, e.Remedy))
		}
		return strings.Join(lines, "\n")
	}
	var r *msg.Refusal
	if !errors.As(err, &r) {
		r = msg.Refuse(errid.SeUnexpected, err.Error(), "the command runs", "report it with this line")
	}
	return "se: refused: " + msg.Line(errid.Text(r.ID), r.Cause, r.Expectation, r.Remedy)
}
