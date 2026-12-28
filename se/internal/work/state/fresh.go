package state

import (
	"fmt"
	"regexp"
	"strings"

	"se/internal/msg"
)

// freshLine is the line below a heading that says whether somebody with a fresh context did it. SE reads this line alone: whether a sentence about
// the writer or about nobody means a no is nothing that it can know.
const freshLine = "Fresh context"

var saysYes = regexp.MustCompile(`(?i)^\**yes\b`)

// freshSays tells what the text below the heading of n has beside its answer; "" for a heading that anybody may answer.
func freshSays(n msg.Named) string {
	if n.Fresh == "" {
		return ""
	}
	return fmt.Sprintf(`, with a line "%s: yes, <what it got>": a subagent did it, that got only %s`, freshLine, n.Fresh)
}

// notFresh says what is wrong when nobody with a fresh context did what stands below the heading of n; "" when somebody did.
func notFresh(in string, n msg.Named, body string) string {
	if n.Fresh == "" {
		return ""
	}
	said := line(body, freshLine)
	got := saysYes.ReplaceAllString(said, "")
	if saysYes.MatchString(said) && tells(got) {
		return ""
	}
	todo := fmt.Sprintf(`start a subagent with only this: %s. Write what it found, and the line "%s: yes, <what it got>"`, n.Fresh, freshLine)
	if n.None {
		todo += "; or the word none alone, when there was nothing to do"
	}
	if said == "" || saysYes.MatchString(said) {
		return fmt.Sprintf("%s does not say who did %q with a fresh context and what they got; when nobody did, %s", in, n.Name, todo)
	}
	return fmt.Sprintf("%q of %s was done with no fresh context, so the step stays open: %s", n.Name, strings.TrimSpace(in), todo)
}
