package checks

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The prose rules of E6 (F32, CR-13 #829): SE checks its two rules a tool can decide itself, in simple technical
// English after ASD-STE100: sentences of at most 25 words, and common words in place of the words of its list.

// proseRule is the rule of each break of the prose rules (F32).
const proseRule = "doc-003"

// maxWords is the most words a sentence has (ASD-STE100).
const maxWords = 25

// commonWords is SE's word list: a word (a pattern, any case, a whole word) and the common word to use in its place.
func commonWords() []struct{ re, use string } {
	return []struct{ re, use string }{
		{"aforementioned", "this"}, {"notwithstanding", "despite"}, {"leverages?", "use"}, {"utili[sz]es?", "use"},
		{"consolidated", "joined"}, {"canonical", "standard"}, {"deliberations", "discussions"},
		{"subsequently", "then"}, {"commence", "start"}, {"facilitates?", "helps"}, {"in order to", "to"},
	}
}

var (
	// proseToken is a word or the end of a sentence. A hyphenated word, a name with an apostrophe and an identifier
	// (F51.a, se/internal) are one word each, as ASD-STE100 counts them (rules 8.6 and 8.7). The end of a sentence
	// may stand before a closing mark: "(It ran.)", "**Want.**".
	proseToken  = regexp.MustCompile("\\w+(?:['’./_-]+\\w+)*" + `|[.!?]+[*_"'”’)\]]*(\s|$)`)
	codeFence   = regexp.MustCompile("^\\s*(```|~~~)")
	listItem    = regexp.MustCompile(`^\s*([-*+]|\d+[.)])\s+`)
	headingLine = regexp.MustCompile(`^\s*#{1,6}\s+`)
	quoteMark   = regexp.MustCompile(`^\s*>\s?`)
	tableRow    = regexp.MustCompile(`^\s*\|`)
	codeSpan    = regexp.MustCompile("`[^`]*`")
	linkTarget  = regexp.MustCompile(`\]\([^)]*\)`)
	lineBreak   = regexp.MustCompile(`(?i)<br\s*/?>`)
	idList      = regexp.MustCompile(`(?:[A-Z]+-?)?\d[\w.]*(?:\s*,\s*(?:[A-Z]+-?)?\d[\w.]*)+`) // F7.a, F7.b, Q5
	quotedText  = regexp.MustCompile(`"[^"\n]+(?:\n[ \t]*[^\s"|*+#>-][^"\n]*)*"|“[^”\n]+”`)    // over the lines of a paragraph
)

type listWord struct {
	re  *regexp.Regexp
	use string
}

func compileWords() []listWord {
	var out []listWord
	for _, w := range commonWords() {
		out = append(out, listWord{regexp.MustCompile(`(?i)\b(?:` + w.re + `)\b`), w.use})
	}
	return out
}

// blank gives s with each match of re replaced by spaces: the columns of the rest stay.
func blank(re *regexp.Regexp, s string) string {
	return re.ReplaceAllStringFunc(s, func(m string) string { return strings.Repeat(" ", len(m)) })
}

// proseLines gives the lines of a Markdown text that are prose, with code spans and link targets blanked; a line
// that is no prose (front matter, a fenced code block) is "" and ok false.
func proseLines(b []byte) (lines []string, ok []bool) {
	lines = strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	ok = make([]bool, len(lines))
	inFence, inFront := false, len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"
	for i, l := range lines {
		switch {
		case inFront:
			inFront = i == 0 || strings.TrimSpace(l) != "---"
			lines[i] = ""
		case codeFence.MatchString(l):
			inFence = !inFence
			lines[i] = ""
		case inFence:
			lines[i] = ""
		default:
			lines[i], ok[i] = blank(linkTarget, blank(codeSpan, l)), true
		}
	}
	return lines, ok
}

// oneWord gives s as one word, with its line breaks and an end mark before a closing mark, which ends the sentence.
func oneWord(s string) string {
	_, last := utf8.DecodeLastRuneInString(s)
	body := []byte(s[:len(s)-last])
	for i, c := range body {
		if c != '\n' && (i < len(body)-1 || !strings.ContainsRune(".!?", rune(c))) {
			body[i] = ' '
		}
	}
	body[0] = 'q'
	return string(body) + s[len(s)-last:]
}

// at is a finding with its column, for the order of the findings.
type at struct {
	Finding
	col int
}

// Prose gives the breaks of the prose rules in a Markdown text, by line: a sentence of more than 25 words (on the
// line where it starts), and each word of SE's list. Code is not prose. The findings have no rule and no severity
// (the level in force sets it).
func Prose(b []byte) []Finding {
	lines, ok := proseLines(b)
	var found []at
	for i, l := range lines {
		for _, w := range compileWords() {
			for _, m := range w.re.FindAllStringIndex(l, -1) {
				match := l[m[0]:m[1]]
				found = append(found, at{Finding{Line: i + 1,
					Cause:  fmt.Sprintf("SE.Words: Use the common word '%s', not '%s' (ASD-STE100).", w.use, match),
					Remedy: fmt.Sprintf("replace %q with %q", match, w.use)}, m[0]})
			}
		}
	}
	found = append(found, sentences(lines, ok)...)
	slices.SortStableFunc(found, func(a, b at) int {
		if a.Line != b.Line {
			return a.Line - b.Line
		}
		return a.col - b.col
	})
	var out []Finding
	for _, f := range found {
		out = append(out, f.Finding)
	}
	return out
}

// sentences gives a finding for each sentence of more than maxWords words. A sentence ends at ".", "!" or "?"
// before a space or the end of a line, and at the end of its block: a blank line, a line that is no prose, a
// heading, the start of a list item, a table row, a table cell, or a <br>.
func sentences(lines []string, ok []bool) []at {
	var out []at
	n, line, col := 0, 0, 0
	end := func() {
		if n > maxWords {
			out = append(out, at{Finding{Line: line, Cause: "SE.Sentences: Write shorter sentences: at most 25 words (ASD-STE100).",
				Remedy: "split this sentence into shorter ones"}, col})
		}
		n = 0
	}
	// quoted words are another's, so nobody can split them, and a list of ids is no sentence: one word each
	text := quotedText.ReplaceAllStringFunc(strings.Join(lines, "\n"), oneWord)
	for i, l := range strings.Split(idList.ReplaceAllStringFunc(text, oneWord), "\n") {
		head := headingLine.MatchString(l) || tableRow.MatchString(l) // a block of its own
		if !ok[i] || strings.TrimSpace(l) == "" || head || listItem.MatchString(l) {
			end()
		}
		if !ok[i] {
			continue
		}
		for _, re := range []*regexp.Regexp{headingLine, quoteMark, listItem} {
			l = blank(re, l)
		}
		if tableRow.MatchString(l) {
			l = strings.ReplaceAll(l, "|", ".") // each cell ends a sentence
		}
		l = lineBreak.ReplaceAllString(l, ".   ")
		for _, m := range proseToken.FindAllStringIndex(l, -1) {
			if t := l[m[0]:m[1]]; strings.ContainsAny(t[:1], ".!?") {
				end()
				continue
			}
			if n == 0 {
				line, col = i+1, m[0]
			}
			n++
		}
		if head {
			end()
		}
	}
	end()
	return out
}
