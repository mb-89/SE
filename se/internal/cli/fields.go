package cli

import (
	"fmt"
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

// Join is the line that Fields splits into these words again: a word that is empty or holds a blank or a quote is quoted, and a double quote in
// it stands between single ones.
func Join(words []string) string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w
		if w == "" || strings.ContainsAny(w, "\"'") || strings.ContainsFunc(w, unicode.IsSpace) {
			out[i] = `"` + strings.ReplaceAll(w, `"`, `"'"'"`) + `"`
		}
	}
	return strings.Join(out, " ")
}

// Brief names the first three and counts the rest, for one line.
func Brief(ids []string) string {
	if len(ids) <= 3 {
		return strings.Join(ids, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(ids[:3], ", "), len(ids)-3)
}
