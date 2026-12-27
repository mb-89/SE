package lsp

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"se/internal/resolve"
)

// keyLine is a line of a YAML mapping in block form: its indent, its key, bare or in quotes, and the rest.
var keyLine = regexp.MustCompile(`^( *)("[^"]*"|'[^']*'|[^\s#:'"][^\s:]*) *:(?:( +)(.*))?$`)

// connectAt gives the port <module>.<port> of components.se.connect whose value is at the place at of text, and the
// UTF-16 columns from and to of that value; false for any other place. It reads lines and no YAML tree: a text that
// somebody writes now seldom reads. It knows the block form, one port in a line.
func connectAt(text string, at position) (key string, from, to int, ok bool) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if at.Line < 0 || at.Line >= len(lines) {
		return "", 0, 0, false
	}
	line := lines[at.Line]
	m := keyLine.FindStringSubmatchIndex(line)
	if m == nil || m[6] < 0 {
		return "", 0, 0, false
	}
	value := line[m[8]:]
	if i := strings.Index(" "+value, " #"); i >= 0 { // a comment
		value = value[:max(i-1, 0)]
	}
	value = strings.TrimRight(value, " \t")
	from, to = units(line[:m[8]]), units(line[:m[8]+len(value)])
	if value == "" && at.Character > units(line[:m[6]]) { // in the space after the colon
		from, to = at.Character, at.Character
	}
	if at.Character < from || at.Character > to {
		return "", 0, 0, false
	}
	var path []string
	indent := m[3] - m[2]
	for i := at.Line - 1; i >= 0 && indent > 0; i-- {
		p := keyLine.FindStringSubmatch(lines[i])
		if p == nil || len(p[1]) >= indent {
			continue
		}
		path, indent = append(path, bare(p[2])), len(p[1])
	}
	if !slices.Equal(path, []string{"connect", resolve.Self, "components"}) {
		return "", 0, 0, false
	}
	return bare(line[m[4]:m[5]]), from, to, true
}

func bare(key string) string { return strings.Trim(key, `"'`) }

// units gives the length of s in UTF-16 units, in which the protocol counts.
func units(s string) int { return len(utf16.Encode([]rune(s))) }
