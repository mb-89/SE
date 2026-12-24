package state

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/keep"
)

// This file says whether a file changed in its layout alone, so that what was said of it stands (F37.e). Only the prose of a page has a layout: where its
// lines end and how many blanks stand between two words. In all else a blank can carry meaning.

// sameFile says whether the file p says the same in both texts, whatever the ends of its lines are.
func sameFile(p, a, b string) bool {
	a, b = keep.LF(a), keep.LF(b)
	return a == b || path.Ext(p) == ".md" && samePage(a, b)
}

// samePage says whether two Markdown texts have the same words in the same form: the front matter, code and the markup of a line are as they
// were, and only the breaks of a paragraph and the blanks between its words may differ.
func samePage(a, b string) bool {
	fa, _ := keep.Cut([]byte(a))
	fb, _ := keep.Cut([]byte(b))
	return fa.Head == fb.Head && slices.Equal(prose(keep.LF(fa.Body)), prose(keep.LF(fb.Body)))
}

var (
	// opens begins a line of its own: a list, a heading or its underline, a table, a quote, a block of HTML, a comment or a definition.
	opens = regexp.MustCompile(`^(?:[-*+](?:[ \t]|$)|\d+[.)](?:[ \t]|$)|[#|><\[:]|=+$|-+$|[*_ -]+$)`)
	// raw holds text whose blanks count: SE reads such a page to the byte.
	raw = regexp.MustCompile(`(?i)<(?:pre|script|style|textarea|code|!--)`)
)

// prose gives the lines of the page as a reader sees them: a paragraph is one line, "" stands between two blocks, and code is as it is.
func prose(text string) (out []string) {
	if raw.MatchString(text) {
		return strings.Split(text, "\n")
	}
	var fence keep.Fence
	open := false // the last line can go on
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		in := l[:len(l)-len(strings.TrimLeft(l, " \t"))]
		switch {
		case fence.In(l):
			out, open = append(out, l), false
		case t == "":
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "")
			}
			open = false
		case open && !opens.MatchString(t):
			out[len(out)-1] += " " + t
		case !open && (len(in) >= 4 || strings.Contains(in, "\t")): // it can be a block of code
			out = append(out, l)
		default:
			out, open = append(out, in+t), !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "|")
		}
	}
	for i, l := range out {
		if in := len(l) - len(strings.TrimLeft(l, " \t")); in < 4 && !strings.Contains(l[:in], "\t") {
			out[i] = l[:in] + words(l[in:])
		}
	}
	if len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

// words gives the line l with one blank between its words. What stands between two runs of ` stays as it is.
func words(l string) string {
	var out strings.Builder
	for l != "" {
		i := strings.IndexByte(l, '`')
		if i < 0 {
			i = len(l)
		}
		for j, w := range strings.Fields("." + l[:i] + ".") { // the points keep the blank at an end
			if j > 0 {
				out.WriteByte(' ')
			}
			out.WriteString(w)
		}
		if l = l[i:]; l == "" {
			break
		}
		n := len(l) - len(strings.TrimLeft(l, "`"))
		end := n
		for end < len(l) { // the next run of the same length ends the code; with none, all that is left is as it is
			k := strings.IndexByte(l[end:], '`')
			if k < 0 {
				end = len(l)
				break
			}
			end += k
			m := len(l[end:]) - len(strings.TrimLeft(l[end:], "`"))
			if end += m; m == n {
				break
			}
		}
		out.WriteString(l[:end])
		l = l[end:]
	}
	return out.String()
}
