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
)

const (
	owner        = "E3 Guidance"
	decisionsDir = "docs/decisions"
)

// template is the decision record (C07, MADR 4.0): status, context, options, outcome, consequences.
// %[1]s is the title, %[2]s the date.
const template = `---
format: madr/4
status: proposed
date: %[2]s
---

# %[1]s

## Context and Problem Statement

{The context and the problem, in two or three sentences.}

## Considered Options

* {title of option 1}
* {title of option 2}

## Decision Outcome

Chosen option: "{title of option 1}", because {justification}.

### Consequences

* Good, because {positive consequence}
* Bad, because {negative consequence}
`

// Decide is `se decide <title>` (C07): it writes the next decision record of docs/decisions/ from the template.
func Decide(x sio.IO, args []string) cli.Answer {
	title := strings.TrimSpace(strings.Join(args, " "))
	slug := Slug(title)
	if slug == "" {
		return cli.Refuse("a decision needs a title", `se decide "<title>"`)
	}
	names, err := x.Files.List(decisionsDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail("cannot list "+decisionsDir+" ("+err.Error()+")", "check the folder and run se decide again")
	}
	p := fmt.Sprintf("%s/%04d-%s.md", decisionsDir, Next(names), slug)
	text := fmt.Sprintf(template, title, x.Clock.Now().UTC().Format("2006-01-02"))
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
