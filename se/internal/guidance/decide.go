// Package guidance is E3 Guidance.
package guidance

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
)

const (
	owner        = "E3 Guidance"
	decisionsDir = "docs/decisions"
)

// template is the decision record (C07, MADR 4.0): status, context, options, outcome, consequences.
// %[1]s is the title, %[2]s the date, %[3]s the options, one list item each.
const template = `---
format: madr/4
status: proposed
date: %[2]s
---

# %[1]s

## Context and Problem Statement

{The context and the problem, in two or three sentences.}

## Considered Options

%[3]s
## Decision Outcome

Chosen option: "{one of the options}", because {justification}.

### Consequences

* Good, because {positive consequence}
* Bad, because {negative consequence}
`

// Decide is `se decide "<title>" --option <A> --option <B> ...` (C07): it writes the next decision record of
// docs/decisions/ from the template, with the options. Only in an SE project (C13).
func Decide(x sio.IO, args []string) cli.Answer {
	usage := `se decide "<title>" --option "<A>" --option "<B>"`
	var words, options []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--option" && i+1 < len(args):
			i++
			options = append(options, args[i])
		case strings.HasPrefix(a, "--option="):
			options = append(options, strings.TrimPrefix(a, "--option="))
		case strings.HasPrefix(a, "-"):
			return cli.Refuse("unknown option "+a, usage)
		default:
			words = append(words, a)
		}
	}
	title := strings.TrimSpace(strings.Join(words, " "))
	slug := Slug(title)
	switch {
	case state.Mode(x.Files) != "SE":
		return cli.Refuse("foreign project: SE writes no decision here", "se new <name> starts an SE project")
	case slug == "":
		return cli.Refuse("a decision needs a title", usage)
	case len(options) < 2:
		return cli.Refuse("a decision names at least two options", "add --option twice: "+usage)
	}
	names, err := x.Files.List(decisionsDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail("cannot list "+decisionsDir+" ("+err.Error()+")", "check the folder and run se decide again")
	}
	p := fmt.Sprintf("%s/%04d-%s.md", decisionsDir, Next(names), slug)
	list := ""
	for _, o := range options {
		list += "* " + o + "\n"
	}
	text := fmt.Sprintf(template, title, x.Clock.Now().UTC().Format("2006-01-02"), list)
	if err := x.Files.Write(p, []byte(text), owner); err != nil {
		return cli.Fail("cannot write "+p+" ("+err.Error()+")", "check the folder and run se decide again")
	}
	return cli.Result("wrote " + p)
}

// Next is the number after the highest record number among the file names ("0006-x.md" -> 7).
func Next(names []string) int {
	top := 0
	for _, n := range names {
		num, _, ok := strings.Cut(n, "-")
		if i, err := strconv.Atoi(num); ok && err == nil && strings.HasSuffix(n, ".md") && i > top {
			top = i
		}
	}
	return top + 1
}

// Slug is the title in lower case, with one "-" for each run of other characters than letters and digits.
func Slug(title string) string {
	f := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(f, "-")
}
