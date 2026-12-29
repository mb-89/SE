package state

import (
	"fmt"
	"regexp"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// freshLine is the line below a heading that says whether somebody with a fresh context did it. SE reads this line alone: whether a sentence about
// the writer or about nobody means a no is nothing that it can know. A no with its reason ends the step, for some agents can start no other one, and
// the gate of the chapter tells the person.
const freshLine = "Fresh context"

var saysYes, saysNo = regexp.MustCompile(`(?i)^\**yes\b`), regexp.MustCompile(`(?i)^\**no\b`)

// freshSays tells what the text below the heading of n has beside its answer; "" for a heading that anybody may answer.
func freshSays(n msg.Named) string {
	if n.Fresh == "" {
		return ""
	}
	return fmt.Sprintf(`, with a line "%s: yes, <what it got>": a subagent did it, that got only %s. Only where you can start none: "%s: no, <why nobody could be started>"; the gate then tells the person`,
		freshLine, n.Fresh, freshLine)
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
	if whyNot(body) != "" {
		return ""
	}
	todo := fmt.Sprintf(`start a subagent with only this: %s. Write what it found, and the line "%s: yes, <what it got>"`, n.Fresh, freshLine)
	if n.None {
		todo += "; or the word none alone, when there was nothing to do"
	}
	todo += fmt.Sprintf(`; only where you can start none, "%s: no, <why nobody could be started>"`, freshLine)
	if said == "" || saysYes.MatchString(said) {
		return fmt.Sprintf("%s does not say who did %q with a fresh context and what they got; when nobody did, %s", in, n.Name, todo)
	}
	return fmt.Sprintf("%q of %s was done with no fresh context, and the line does not say why, so the step stays open: %s", n.Name, strings.TrimSpace(in), todo)
}

// whyNot gives the reason of a line "Fresh context: no, <why>" of the text; "" for no such line, and for a no without a reason.
func whyNot(body string) string {
	said := line(body, freshLine)
	if why := strings.Trim(saysNo.ReplaceAllString(said, ""), " \t,.:;*-"); saysNo.MatchString(said) && says(why) {
		return why
	}
	return ""
}

// NotFresh gives the parts of a step that nobody with a fresh context did, though the process wants it, each with the reason that stands there.
func NotFresh(holds []msg.Hold, f sio.Files) (parts, whys []string, err error) {
	for _, h := range holds {
		text, err := textOf(f, h.In)
		if err != nil {
			return nil, nil, err
		}
		for _, s := range h.Sections {
			if body, ok := section(text, s.Name); ok && s.Fresh != "" && whyNot(body) != "" {
				parts, whys = append(parts, s.Name), append(whys, whyNot(body))
			}
		}
	}
	return parts, whys, nil
}
