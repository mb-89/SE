// Package request writes the file of a change request, for the tests: a person or an agent writes it by hand.
package request

import (
	"fmt"
	"strings"

	"se/internal/work/state"
)

// Text is the file of the request.
func Text(c state.Request) []byte {
	when, reason := "", ""
	if c.When != "" {
		when = "when: " + c.When + "\n"
	}
	if c.Reason != "" {
		reason = "reason: " + c.Reason + "\n"
	}
	return fmt.Appendf(nil, "---\nformat: %s\nid: %s\nenters: %s\n%schanges: [%s]\nstate: %s\n%s---\n\n%s\n",
		state.ChangeFormat, c.ID, c.Enters, when, strings.Join(c.Changes, ", "), c.State, reason, c.Idea)
}
