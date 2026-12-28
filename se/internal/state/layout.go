package state

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

// This file says whether a file changed in its layout alone, so that what was said of it stands (F37.e). Only the prose of a page has a layout: where its
// lines end and how many blanks stand between two words. In all else a blank can carry meaning.

// sameFile says whether the file p says the same in both texts, whatever the ends of its lines are.
func sameFile(p, a, b string) bool {
	a, b = lf(a), lf(b)
	return a == b || path.Ext(p) == ".md" && samePage(a, b)
}

// samePage says whether two Markdown texts have the same words in the same form: the front matter, code and the markup of a line are as they
// were, and only the breaks of a paragraph and the blanks between its words may differ.
func samePage(a, b string) bool {
	headA, bodyA := cutFront(lf(a))
	headB, bodyB := cutFront(lf(b))
	return headA == headB && slices.Equal(prose(bodyA), prose(bodyB))
}

var (
	// opens begins a line of its own: a list, a heading or its underline, a table, a quote, a block of HTML, a comment or a definition.
	opens = regexp.MustCompile(`^(?:[-*+](?:[ \t]|$)|\d+[.)](?:[ \t]|$)|[#|><\[:]|=+$|-+$|[*_ -]+$)`)
	// raw holds text whose blanks count: SE reads such a page to the byte.
	raw = regexp.MustCompile(`(?i)<(?:pre|script|style|textarea|code|!--)`)
)

// prose gives the lines of the page as a reader sees them: a paragraph is one line, "" stands between two blocks, and code is as it is.
func prose(text string) []string {
	out := blocks(text)
	if raw.MatchString(text) {
		return out
	}
	for i, l := range out {
		if in := len(l) - len(strings.TrimLeft(l, " \t")); in < 4 && !strings.Contains(l[:in], "\t") {
			out[i] = l[:in] + words(l[in:])
		}
	}
	return out
}

// blocks gives the lines of the page with each paragraph on one line.
func blocks(text string) (out []string) {
	if raw.MatchString(text) {
		return strings.Split(text, "\n")
	}
	var code fence
	open := false // the last line can go on
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		in := l[:len(l)-len(strings.TrimLeft(l, " \t"))]
		switch {
		case code.in(l):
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

// bom is the mark of the byte order, which some editors on Windows put before a text.
const bom = "\ufeff"

func lf(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// cutFront cuts a Markdown text at its front matter; with none, body is the whole text.
func cutFront(s string) (head, body string) {
	rest, ok := strings.CutPrefix(strings.TrimPrefix(s, bom), "---\n")
	if !ok {
		return "", s
	}
	if strings.HasPrefix(rest, "---") { // an empty one
		_, body, _ = strings.Cut(rest, "\n")
		return "", body
	}
	head, body, ok = strings.Cut(rest, "\n---")
	if !ok {
		return "", s
	}
	_, body, _ = strings.Cut(body, "\n")
	return head, body
}

// fence follows the blocks of code of a Markdown text, line by line. The zero value stands outside one.
type fence struct {
	mark string
	col  int // where the text of the item begins on whose line the block opened: a text left of it ends the item, and the block with it
}

// bullets are the marks of a list before a text: a block of code can begin on their line.
var bullets = regexp.MustCompile(`^(?:(?:[-*+]|\d+[.)])[ \t]+)+`)

// in takes the next line and says whether it belongs to a block of code, as its first and last line do. A line such as "```go test```
// runs it" opens none: a block of ` has no more of them on its first line.
func (f *fence) in(line string) bool {
	line = strings.TrimRight(strings.TrimPrefix(line, bom), " \t\r\n")
	l := strings.TrimLeft(line, " \t")
	in := len(line) - len(l) + 3*strings.Count(line[:len(line)-len(l)], "\t")
	if f.mark != "" && l != "" && in < f.col {
		f.mark = ""
	}
	bullet := len(bullets.FindString(l))
	if f.mark == "" {
		l = l[bullet:]
	}
	c := byte('`')
	if strings.HasPrefix(l, "~") {
		c = '~'
	}
	n := 0
	for n < len(l) && l[n] == c {
		n++
	}
	if f.mark != "" {
		if n == len(l) && strings.HasPrefix(l, f.mark) {
			f.mark = ""
		}
		return true
	}
	if n >= 3 && (c == '~' || !strings.Contains(l[n:], "`")) {
		f.mark, f.col = l[:n], 0
		if bullet > 0 {
			f.col = in + bullet
		}
		return true
	}
	return false
}
