package cli

import (
	"strconv"
	"strings"
	"unicode"
)

// Fields splits a typed command line into words: blanks separate words, and "double" or 'single' quotes keep
// blanks in a word. Nothing is expanded and nothing runs: the line is never shell.
func Fields(s string) []string {
	var out []string
	var w strings.Builder
	in, q := false, rune(0)
	for _, r := range s {
		switch {
		case q != 0 && r == q:
			q = 0
		case q != 0:
			w.WriteRune(r)
		case r == '"' || r == '\'':
			q, in = r, true
		case unicode.IsSpace(r):
			if in {
				out = append(out, w.String())
			}
			w.Reset()
			in = false
		default:
			w.WriteRune(r)
			in = true
		}
	}
	if in {
		out = append(out, w.String())
	}
	return out
}

// Join is the line Fields splits into words: a word that is empty or holds a blank or a quote is quoted.
func Join(words []string) string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w
		if w == "" || strings.ContainsAny(w, " \t\n\"'") {
			out[i] = strconv.Quote(w)
		}
	}
	return strings.Join(out, " ")
}
