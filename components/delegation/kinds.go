package delegation

import (
	"fmt"
	"regexp"
	"strings"
)

// The kinds of issue SE's commands take, the port of scripts/issue_kinds.py's table and its check
// for the commands here: a command never trusts that a number names the right kind of issue, and
// refuses another kind before it writes anything, naming the command that takes it.

// Kind is one kind of issue: its name (its issue template's), what it is called with its article,
// the labels that show it, the command that takes it and its title pattern.
type Kind struct {
	Name    string
	Noun    string
	Labels  []string
	Command string
	Title   *regexp.Regexp
}

// The kinds, in issue_kinds.py's order.
var (
	Work     = Kind{"work", "a work issue", []string{"work", "ready"}, "work_tickets.py intake --issue {number}", nil}
	Retro    = Kind{"retro", "a retro issue", []string{"retro"}, "retro.py collect {number}", regexp.MustCompile(`^docs/retro-`)}
	Overhaul = Kind{"overhaul", "an overhaul issue", []string{"discovery"}, "retro.py overhaul-read {number}", regexp.MustCompile(`^(?:docs/)?overhaul-\d{8}$`)}
	Kinds    = []Kind{Work, Retro, Overhaul}
)

// UnknownLevel is how an issue that shows no kind is taken: "warn" (one line, and the command goes
// on) while unmarked issues are still taken, then "error".
var UnknownLevel = "warn"

var templateMarker = regexp.MustCompile(`(?m)^[ \t]*<!-- se:template (?:[\w.-]+/)*([\w-]+) \S+(?: sha256:[0-9a-f]+)? -->`)

func kindNamed(name string) (Kind, bool) {
	for _, k := range Kinds {
		if k.Name == name {
			return k, true
		}
	}
	return Kind{}, false
}

func hasAny(labels map[string]bool, names []string) bool {
	for _, name := range names {
		if labels[name] {
			return true
		}
	}
	return false
}

// titleKind is the kind whose title an issue's title shows.
func titleKind(issue Issue) (Kind, bool) {
	title := strings.TrimSpace(issue.Title)
	for _, k := range Kinds {
		if k.Title != nil && k.Title.MatchString(title) {
			return k, true
		}
	}
	return Kind{}, false
}

// runSign is the run kind an issue's title shows, else a retro's label; false for any other issue.
func runSign(issue Issue) (Kind, bool) {
	if k, ok := titleKind(issue); ok {
		return k, true
	}
	if hasAny(issue.LabelSet(), Retro.Labels) {
		return Retro, true
	}
	return Kind{}, false
}

// KindOf is the kind an issue shows, strongest sign first: its template marker, then its title, then
// its labels; a run filed through the work template shows its run by its title or label. False where
// nothing shows one.
func KindOf(issue Issue) (Kind, bool) {
	if m := templateMarker.FindStringSubmatch(issue.Body); m != nil {
		if k, ok := kindNamed(m[1]); ok {
			if k.Name == Work.Name {
				if run, ok := runSign(issue); ok {
					return run, true
				}
			}
			return k, true
		}
	}
	if k, ok := titleKind(issue); ok {
		return k, true
	}
	labels := issue.LabelSet()
	for _, k := range []Kind{Retro, Work, Overhaul} {
		if hasAny(labels, k.Labels) {
			return k, true
		}
	}
	return Kind{}, false
}

// CheckKind refuses an issue of another kind than want, naming the command that takes it; an issue
// whose kind nothing shows is taken with the warning it answers (UnknownLevel "warn").
func CheckKind(issue Issue, want Kind, command string) (warning string, err error) {
	found, ok := KindOf(issue)
	if ok && found.Name == want.Name {
		return "", nil
	}
	if ok {
		return "", &Refusal{fmt.Sprintf("%s takes %s, and #%d is %s: run `%s` for it; nothing was written",
			command, want.Noun, issue.Number, found.Noun, strings.ReplaceAll(found.Command, "{number}", fmt.Sprint(issue.Number)))}
	}
	message := fmt.Sprintf("%s: nothing shows #%d's kind (no template marker, title or label of work, retro or overhaul issue); mark it with `work_tickets.py stamp %d`",
		command, issue.Number, issue.Number)
	if UnknownLevel == "error" {
		return "", &Refusal{message}
	}
	return fmt.Sprintf("warning: %s; taken as %s", message, want.Noun), nil
}
