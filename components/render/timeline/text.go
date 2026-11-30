package timeline

import (
	"strings"
)

// Span is one piece of a text: a code span as CommonMark reads it (kept with its backticks), or the
// text between two.
type Span struct {
	Text string
	Code bool
}

// Spans are value cut into its pieces, each with whether it is a code span: a run of backticks,
// its text on one line, and a run of the same length.
func Spans(value string) []Span {
	var pieces []Span
	at := 0
	for start, end := codeSpan(value, 0); start >= 0; start, end = codeSpan(value, end) {
		pieces = append(pieces, Span{value[at:start], false}, Span{value[start:end], true})
		at = end
	}
	pieces = append(pieces, Span{value[at:], false})
	var kept []Span
	for _, p := range pieces {
		if p.Text != "" {
			kept = append(kept, p)
		}
	}
	return kept
}

// backticks is the length of the run of backticks at i.
func backticks(s string, i int) int {
	n := 0
	for i+n < len(s) && s[i+n] == '`' {
		n++
	}
	return n
}

// codeSpan finds the first code span at or after from: where it starts and ends, or -1.
func codeSpan(s string, from int) (int, int) {
	for i := from; i < len(s); i++ {
		if s[i] != '`' || (i > 0 && s[i-1] == '`') {
			continue
		}
		n := backticks(s, i)
		// The text runs on one line to a run of exactly n backticks, its last character none.
		for j := i + n + 1; j < len(s) && s[j-1] != '\n'; j++ {
			if s[j] == '\n' {
				break
			}
			if s[j] == '`' && s[j-1] != '`' && backticks(s, j) == n {
				return i, j + n
			}
		}
		i += n - 1
	}
	return -1, -1
}

// Code is value as one code span, its fence longer than any backtick run inside.
func Code(value string) string {
	longest := 0
	for i := 0; i < len(value); i++ {
		if value[i] == '`' {
			n := backticks(value, i)
			if n > longest {
				longest = n
			}
			i += n - 1
		}
	}
	fence := strings.Repeat("`", longest+1)
	pad := ""
	if strings.HasPrefix(value, "`") || strings.HasSuffix(value, "`") {
		pad = " "
	}
	return fence + pad + value + pad + fence
}

// wikilink finds the first wikilink or embed at or after from, `[[...]]` on one line with an
// optional `!` before it, which obs reads as a link through every escape but a code span: where it
// starts and ends, or -1.
func wikilink(s string, from int) (int, int) {
	for i := from; i+1 < len(s); i++ {
		open := i
		if s[i] == '!' {
			open = i + 1
		}
		if !strings.HasPrefix(s[open:], "[[") {
			continue
		}
		for k := open + 2; k < len(s) && s[k] != '\n'; k++ {
			if strings.HasPrefix(s[k:], "]]") {
				return i, k + 2
			}
		}
	}
	return -1, -1
}

// QuotedLinks is value with every wikilink outside a code span made a code span, so it stays text,
// and every other piece outside one passed through plain (nil: as it is); its code spans are kept
// as they are.
func QuotedLinks(value string, plain func(string) string) string {
	if plain == nil {
		plain = func(piece string) string { return piece }
	}
	var b strings.Builder
	for _, piece := range Spans(value) {
		if piece.Code {
			b.WriteString(piece.Text)
			continue
		}
		at := 0
		for start, end := wikilink(piece.Text, 0); start >= 0; start, end = wikilink(piece.Text, end) {
			b.WriteString(plain(piece.Text[at:start]))
			b.WriteString(Code(piece.Text[start:end]))
			at = end
		}
		b.WriteString(plain(piece.Text[at:]))
	}
	return b.String()
}

// punctuation is whether c is an ASCII punctuation mark, which Text escapes.
func punctuation(c byte) bool {
	return (c >= '!' && c <= '/') || (c >= ':' && c <= '@') || (c >= '[' && c <= '`') || (c >= '{' && c <= '~')
}

func escape(piece string) string {
	var b strings.Builder
	for i := 0; i < len(piece); i++ {
		if punctuation(piece[i]) {
			b.WriteByte('\\')
		}
		b.WriteByte(piece[i])
	}
	return b.String()
}

// Text is value as Markdown text that shows as written, its whitespace runs made one space: its
// code spans kept, its wikilinks made code spans (obs reads one through any backslash) and every
// other ASCII punctuation mark escaped, so issue text never becomes a link, a tag, markup or HTML.
func Text(value string) string {
	return QuotedLinks(strings.Join(fields(value), " "), escape)
}

// headingRun is the length of the run of # at i of a line, where it is one to six long and a
// character of the class next follows it.
func headingRun(runes []rune, i int, next func(rune) bool) int {
	n := 0
	for i+n < len(runes) && runes[i+n] == '#' {
		n++
	}
	if n < 1 || n > 6 || i+n >= len(runes) || !next(runes[i+n]) {
		return 0
	}
	return n
}

// goalSection is the text of the body's Goal section, `^#{1,6}\s*Goal\s*\n` up to the next heading
// line `^#{1,6}\s` or the end, and whether the body has one.
func goalSection(text string) (string, bool) {
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		if i > 0 && runes[i-1] != '\n' {
			continue
		}
		n := headingRun(runes, i, func(r rune) bool { return true })
		if n == 0 {
			continue
		}
		j := i + n
		for j < len(runes) && isSpace(runes[j]) {
			j++
		}
		if !strings.HasPrefix(string(runes[j:min(j+4, len(runes))]), "Goal") {
			continue
		}
		j += 4
		start := -1
		for k := j; k < len(runes) && isSpace(runes[k]); k++ {
			if runes[k] == '\n' {
				start = k + 1
			}
		}
		if start < 0 {
			continue
		}
		for end := start; end < len(runes); end++ {
			if (end == 0 || runes[end-1] == '\n') && headingRun(runes, end, isSpace) > 0 {
				return string(runes[start:end]), true
			}
		}
		return string(runes[start:]), true
	}
	return "", false
}

// paragraphs are the source cut at every blank line, `\n\s*\n`.
func paragraphs(source string) []string {
	runes := []rune(source)
	var blocks []string
	at := 0
	for i := 0; i < len(runes); i++ {
		if runes[i] != '\n' {
			continue
		}
		last := -1
		for k := i + 1; k < len(runes) && isSpace(runes[k]); k++ {
			if runes[k] == '\n' {
				last = k
			}
		}
		if last < 0 {
			continue
		}
		blocks = append(blocks, string(runes[at:i]))
		at = last + 1
		i = last
	}
	return append(blocks, string(runes[at:]))
}

// removeComments is text without its HTML comments, `<!--.*?-->` across lines.
func removeComments(text string) string {
	var b strings.Builder
	for {
		start := strings.Index(text, "<!--")
		if start < 0 {
			break
		}
		end := strings.Index(text[start+4:], "-->")
		if end < 0 {
			break
		}
		b.WriteString(text[:start])
		text = text[start+4+end+3:]
	}
	b.WriteString(text)
	return b.String()
}

// Goal is the first paragraph of the body's Goal section, or of the body where it has none, as one
// line of Markdown: its code spans kept and its bold markers removed outside them.
func Goal(body string) string {
	text := removeComments(strings.ReplaceAll(body, "\r\n", "\n"))
	source, found := goalSection(text)
	if !found {
		source = text
	}
	for _, block := range paragraphs(source) {
		var lines []string
		for _, line := range splitLines(strip(block)) {
			line = strip(line)
			runes := []rune(line)
			if line == "" || headingRun(runes, 0, isSpace) > 0 {
				continue
			}
			lines = append(lines, line)
		}
		if len(lines) == 0 {
			continue
		}
		var b strings.Builder
		for _, piece := range Spans(strings.Join(lines, " ")) {
			if piece.Code {
				b.WriteString(piece.Text)
			} else {
				b.WriteString(strings.NewReplacer("**", "", "__", "").Replace(piece.Text))
			}
		}
		return b.String()
	}
	return ""
}
