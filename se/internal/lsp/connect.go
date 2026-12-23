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
// UTF-16 columns from and to of that value; false for any other place. It knows the block form, one port in a line.
func connectAt(text string, at position) (key string, from, to int, ok bool) {
	lines := linesOf(text)
	path, value, start, ok := valueAt(lines, at.Line)
	if !ok || !slices.Equal(path[:len(path)-1], []string{"components", resolve.Self, "connect"}) {
		return "", 0, 0, false
	}
	if from, to, ok = within(lines[at.Line], value, start, at.Character); !ok {
		return "", 0, 0, false
	}
	return path[len(path)-1], from, to, true
}

func linesOf(text string) []string {
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}

// valueAt gives the value in line n of a YAML text: the keys down to it, its text without a comment, and its first byte in the
// line. ok is false for a line with no key, or with no space after the colon. It reads lines and no YAML tree: a text that
// somebody writes now seldom reads.
func valueAt(lines []string, n int) (path []string, value string, start int, ok bool) {
	if n < 0 || n >= len(lines) {
		return nil, "", 0, false
	}
	line := lines[n]
	m := keyLine.FindStringSubmatchIndex(line)
	if m == nil || m[6] < 0 {
		return nil, "", 0, false
	}
	return append(above(lines, n, m[3]-m[2]), bare(line[m[4]:m[5]])), uncommented(line[m[8]:]), m[8], true
}

// above gives the keys, from the top, that hold what stands in line n with the indent.
func above(lines []string, n, indent int) (path []string) {
	for i := n - 1; i >= 0 && indent > 0; i-- {
		if p := keyLine.FindStringSubmatch(lines[i]); p != nil && len(p[1]) < indent {
			path, indent = append(path, bare(p[2])), len(p[1])
		}
	}
	slices.Reverse(path)
	return path
}

// uncommented gives a value without its comment and the space at its end.
func uncommented(value string) string {
	if i := strings.Index(" "+value, " #"); i >= 0 {
		value = value[:max(i-1, 0)]
	}
	return strings.TrimRight(value, " \t")
}

// within gives the columns of the value that starts at the byte start of line; ok says whether the cursor at column is in it.
// An empty value stands at the cursor, anywhere in the space before start.
func within(line, value string, start, column int) (from, to int, ok bool) {
	from, to = units(line[:start]), units(line[:start+len(value)])
	if value == "" && column > units(strings.TrimRight(line[:start], " ")) && column < from {
		from, to = column, column
	}
	return from, to, column >= from && column <= to
}

func bare(key string) string { return strings.Trim(key, `"'`) }

// units gives the length of s in UTF-16 units, in which the protocol counts.
func units(s string) int { return len(utf16.Encode([]rune(s))) }
