package guard

import (
	"regexp"
	"slices"
	"strings"

	"se/internal/msg"
	"se/internal/process/guards/line"
	"se/internal/process/guards/shell"
)

// ready gives the remedy of the command r that the entry c refuses: the whole line of the agent with the line of SE in the place of
// each command that c refuses, ready to copy. Where the line holds what this cannot tell apart, such as a quote or a
// variable, it is the line of SE for r alone. "" where SE knows none.
func (e *Element) ready(a *msg.Action, runs []shell.Run, r shell.Run, c line.Entry, at Place) string {
	if e.instead == nil {
		return ""
	}
	one := e.instead(c.Rule, r.Words, at)
	if one == "" || !shell.Shell(a.Tool) {
		return one
	}
	parts, between, ok := parted(strings.Join(a.Args, " "))
	if !ok {
		return one
	}
	of := map[string]string{}
	for _, x := range runs {
		if _, meets := c.Meets(x.Words, x.Vars); meets {
			l := e.instead(c.Rule, x.Words, at)
			if l == "" {
				return one
			}
			of[strings.Join(x.Words, " ")] = l
		}
	}
	var out strings.Builder
	found := false
	for i := 0; i < len(parts); i++ {
		l, is := of[parts[i]]
		if found = found || is; !is {
			l = parts[i]
		}
		out.WriteString(l)
		for is && i < len(between) && between[i] == "|" && shortens(parts[i+1]) { // the answer of SE is short
			i++
		}
		if i < len(between) {
			out.WriteString(strings.TrimPrefix(" "+between[i]+" ", map[bool]string{true: " "}[between[i] == ";"]))
		}
	}
	if !found {
		return one
	}
	return out.String()
}

// separator parts the commands of a line.
var separator = regexp.MustCompile(`&&|\|\||;|\||\n`)

// parted gives the commands of a plain line, each with one space between its words, and what stands between them. ok is false for a line with
// anything more: a quote, a variable, a substitution, a redirection to a file, a comment or a command in the background.
func parted(text string) (parts, between []string, ok bool) {
	text = strings.ReplaceAll(strings.TrimRight(text, " \t\n;"), "2>&1", " ")
	if strings.ContainsAny(text, "'\"`$(){}<>\\#") || strings.Contains(strings.ReplaceAll(text, "&&", ""), "&") {
		return nil, nil, false
	}
	for _, p := range separator.Split(text, -1) {
		parts = append(parts, strings.Join(strings.Fields(p), " "))
	}
	for _, b := range separator.FindAllString(text, -1) {
		if b == "\n" {
			b = ";"
		}
		between = append(between, b)
	}
	return parts, between, !slices.Contains(parts, "")
}

// shortens says whether the command only takes a part of a long answer.
func shortens(command string) bool {
	return slices.Contains([]string{"tail", "head", "grep", "cat"}, strings.SplitN(command, " ", 2)[0])
}
