package items

// This file cuts a page: its front matter, its text, and its links.

import (
	"regexp"
	"strings"

	"se/internal/keep"
)

// Fenced gives the text between the two front matter rulers and the body after them. A text with no front matter
// gives its whole text as the body. Ported from quackitect (src/index/front.go).
func Fenced(text string) (head, body string, ok bool) {
	f, ok := keep.Cut([]byte(text))
	return strings.TrimSuffix(keep.LF(f.Head), "\n"), keep.Plain(f.Body), ok
}

// quotes are the marks of a quotation at the start of a line.
var quotes = regexp.MustCompile(`^(?:[ \t]*> ?)+`)

// Links gives the [[...]] targets of the front matter and the body of a page; code holds only an example of one.
func Links(head, body string) []string { return append(bracketed(head), bracketed(uncoded(body))...) }

// uncoded gives a Markdown text without its fenced code, and with a space for each code span.
func uncoded(body string) string {
	var out strings.Builder
	var fence keep.Fence
	for l := range strings.Lines(body) {
		if fence.In(quotes.ReplaceAllString(l, "")) { // also in a quotation
			continue
		}
		out.WriteString(codeSpan.ReplaceAllString(l, " "))
	}
	return out.String()
}

// bracketed gives what stands inside every [[ ]] of a text. A link that names a placeholder in angle brackets,
// like [[<name>]], is no link. Ported from quackitect (src/index/front.go).
func bracketed(said string) []string {
	var out []string
	rest := said
	for {
		open := strings.Index(rest, "[[")
		if open < 0 {
			return out
		}
		rest = rest[open+2:]
		shut := strings.Index(rest, "]]")
		if shut < 0 {
			return out
		}
		target := strings.TrimSpace(rest[:shut])
		if target != "" && !strings.ContainsAny(target, "<>\n") {
			out = append(out, target)
		}
		rest = rest[shut+2:]
	}
}
