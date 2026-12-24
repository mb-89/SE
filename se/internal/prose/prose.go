// Package prose holds the prose rules that a tool can decide (F32): the one source for a document (se/internal/checks) and for
// a message of the agent to the person (se/internal/voice). It is a pure function of a text.
//
// traces: F32
package prose

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/keep"
)

// The prose rules of E6 (F32, CR-13 #829): simple technical English after ASD-STE100, with sentences of at most 25 words, and
// common words in place of the words of the list. Each table has a header row (F32.d).

// Finding is a finding with its rule and no severity: the level in force sets it.
type Finding = api.Finding

// MaxWords is the most words a sentence has (ASD-STE100).
const MaxWords = 25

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
	proseToken = regexp.MustCompile("\\w+(?:['’./_-]+\\w+)*" + `|[.!?]+[*_"'”’)\]]*(\s|$)`)
	// codeFence begins a code block, also in a quote or a list item. Marks that close on their line are a code span.
	codeFence = regexp.MustCompile("^(?:[\\s>]|[-*+]\\s|\\d+[.)]\\s)*(?:(`{3,})[^`]*|(~{3,}).*)$")
	// researchReport is the line of the front matter that makes a document a research report.
	researchReport = regexp.MustCompile(`(?m)^template:\s*["']?research\b`)
	listItem       = regexp.MustCompile(`^\s*([-*+]|\d+[.)])\s+`)
	headingLine    = regexp.MustCompile(`^\s*#{1,6}\s+`)
	quoteMark      = regexp.MustCompile(`^\s*>\s?`)
	tableRow       = regexp.MustCompile(`^\s*\|`)
	// delimiterRow is the second line of a table with a header: dashes in each cell, with a colon at either end or none.
	delimiterRow = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(?:\|\s*:?-+:?\s*)*\|?\s*$`)
	codeSpan     = regexp.MustCompile("```.+?```|``.+?``|`[^`]*`")
	linkTarget   = regexp.MustCompile(`\]\([^)]*\)`)
	lineBreak    = regexp.MustCompile(`(?i)<br\s*/?>`)
	idList       = regexp.MustCompile(`(?:[A-Z]+-?)?\d[\w.]*(?:\s*,\s*(?:[A-Z]+-?)?\d[\w.]*)+`) // F7.a, F7.b, Q5
	// quotedText is a quote, also over the lines of a paragraph: its first mark stands before a word and its last one
	// after a word, so an inch mark (5" wide) and a mark that stands alone quote nothing. A cell or a list item ends it.
	quotedText = regexp.MustCompile(`(?m)(^|[\s(\[*_/-])("[^\s"|](?:[^"\n|]*(?:\n[ \t]*(?:[^\s"|*+#>\d-]|\d+[^\s"|\d.)])[^"\n|]*)*[^\s"|])?"|“[^”\n|]+”)`)
)

type listWord struct {
	re  *regexp.Regexp
	use string
}

// compileWords is commonWords with its patterns compiled. A text asks once, not once for each line: se check --cost shows
// what that costs.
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

// Codeless gives the lines of a Markdown text with its code spans blanked; a line of a fenced code block, and with
// front one of the front matter, is "" and ok false.
func Codeless(b []byte, front bool) (lines []string, ok []bool) {
	lines = strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	ok = make([]bool, len(lines))
	fence, inFront := "", front && strings.TrimSpace(lines[0]) == "---" // the marks that began the code block
	for i, l := range lines {
		switch {
		case inFront:
			inFront = i == 0 || strings.TrimSpace(l) != "---"
			lines[i] = ""
		case fence != "":
			if end := strings.Trim(l, "> \t"); strings.HasPrefix(end, fence) && strings.Trim(end, fence[:1]) == "" {
				fence = ""
			}
			lines[i] = ""
		case codeFence.MatchString(l):
			m := codeFence.FindStringSubmatch(l)
			fence, lines[i] = m[1]+m[2], ""
		default:
			lines[i], ok[i] = blank(codeSpan, l), true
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

// At is a finding with its column in bytes, where the word or the sentence starts.
type At struct {
	Finding
	Col int
}

// Check gives the breaks of the prose rules in a Markdown text (Find), without their columns.
func Check(b []byte) []Finding {
	var out []Finding
	for _, f := range Find(b) {
		out = append(out, f.Finding)
	}
	return out
}

// Find gives the breaks of the prose rules in a Markdown text, by line: a sentence of more than 25 words (on the
// line where it starts), each word of SE's list, a table without its header row (on its first line), and a research report
// that does not answer first. Code is not prose. The findings have their rule and no severity (the level in force sets it).
func Find(b []byte) []At {
	lines, ok := Codeless(b, true)
	found := tables(strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"), lines, ok)
	words := compileWords()
	for i, l := range lines {
		l = blank(linkTarget, l)
		lines[i] = l
		for _, w := range words {
			for _, m := range w.re.FindAllStringIndex(l, -1) {
				match := l[m[0]:m[1]]
				found = append(found, At{Finding{Rule: string(errid.ProseWords), Line: i + 1,
					Cause:  fmt.Sprintf("SE.Words: Use the common word '%s', not '%s' (ASD-STE100).", w.use, match),
					Remedy: fmt.Sprintf("replace %q with %q", match, w.use)}, m[0]})
			}
		}
	}
	found = append(found, answerFirst(b, lines, ok)...)
	found = append(found, sentences(lines, ok)...)
	slices.SortStableFunc(found, func(a, b At) int {
		if a.Line != b.Line {
			return a.Line - b.Line
		}
		return a.Col - b.Col
	})
	return found
}

// cells gives the texts of a table row. line is raw with its code blanked: a mark in code, or after a backslash, splits
// nothing.
func cells(raw, line string) []string {
	var out []string
	from := strings.Index(line, "|") + 1
	for i := from; i < len(line); i++ {
		if line[i] == '|' && line[i-1] != '\\' {
			out = append(out, strings.TrimSpace(raw[from:i]))
			from = i + 1
		}
	}
	if last := strings.TrimSpace(raw[from:]); last != "" { // a row may leave out its last mark
		out = append(out, last)
	}
	return out
}

// tables gives a finding for each table with no header row, and for each table of keys and values whose header is not
// Key and Value (F32.d). raw holds the lines with their code, so a header of code only is not empty.
func tables(raw, lines []string, ok []bool) []At {
	const header = `write the header "| Key | Value |"`
	var out []At
	for i, l := range lines {
		if !ok[i] || !tableRow.MatchString(l) || i > 0 && ok[i-1] && tableRow.MatchString(lines[i-1]) {
			continue
		}
		delimited := i+1 < len(lines) && ok[i+1] && delimiterRow.MatchString(lines[i+1])
		if !delimited && !strings.HasSuffix(strings.TrimSpace(l), "|") {
			continue // a sentence that starts with a mark, such as |x|
		}
		row := cells(raw[i], l)
		named := func(col int, name string) bool { return strings.EqualFold(strings.Trim(row[col], "*_ "), name) }
		cause, remedy := "", ""
		switch empty := strings.Join(row, "") == ""; {
		case !delimited || empty:
			cause = "SE.Tables: Give each table a header row."
			switch {
			case len(row) != 2:
				remedy = "add a header row that names each column, and a delimiter row under it"
			case empty && delimited:
				remedy = header // its empty header row is there to fill
			default:
				remedy = `add the header "| Key | Value |" and "|---|---|" above the first row`
			}
		case len(row) == 2 && named(0, "Key") != named(1, "Value"):
			cause, remedy = "SE.Tables: Name the columns of a key-value table Key and Value.", header
		default:
			continue
		}
		out = append(out, At{Finding{Rule: string(errid.ProseTable), Line: i + 1, Cause: cause, Remedy: remedy}, 0})
	}
	return out
}

// maxAsked is the most questions a research report asks before the work can go on.
const maxAsked = 3

// answerFirst gives a finding for a research report (template: research) whose first paragraph ends with a question, and
// one when its sections of questions ask more than maxAsked, on the first question too many.
func answerFirst(b []byte, lines []string, ok []bool) []At {
	if f, has := keep.Cut(b); !has || !researchReport.MatchString(keep.LF(f.Head)) {
		return nil
	}
	var out []At
	add := func(line int, cause, remedy string) {
		out = append(out, At{Finding{Rule: string(errid.ReportAnswer), Line: line + 1, Cause: cause, Remedy: remedy}, 0})
	}
	asks := func(l string) bool { return strings.HasSuffix(strings.TrimRight(l, " *_\"”)"), "?") }
	first, last, opened := -1, "", false // the first paragraph: where it starts, and its last line
	asked, inQuestions := 0, false
	for i, l := range append(slices.Clone(lines), "") {
		blankLine := i == len(lines) || !ok[i] || strings.TrimSpace(l) == ""
		heading := !blankLine && headingLine.MatchString(l)
		if heading {
			inQuestions = strings.Contains(strings.ToLower(l), "question")
		}
		switch {
		case opened:
		case first >= 0 && (blankLine || heading):
			if opened = true; asks(last) {
				add(first, "the report opens with a question", "open with the answer that the evidence gives, and ask after it")
			}
		case !blankLine && !heading:
			if first < 0 {
				first = i
			}
			last = l
		}
		if !blankLine && !heading && inQuestions && listItem.MatchString(l) && asks(l) {
			if asked++; asked == maxAsked+1 {
				add(i, fmt.Sprintf("the report asks more than %d questions", maxAsked), "keep the questions that stop the work, and answer the others from the evidence")
			}
		}
	}
	return out
}

// sentences gives a finding for each sentence of more than MaxWords words. A sentence ends at ".", "!" or "?"
// before a space or the end of a line, and at the end of its block: a blank line, a line that is no prose, a
// heading, the start of a list item, a table row, a table cell, or a <br>.
func sentences(lines []string, ok []bool) []At {
	var out []At
	n, line, col, quote := 0, 0, 0, ""
	end := func() {
		if n == 1 && quote != "" { // the quote is the whole sentence, so the page itself says it: its own words count
			in := strings.Split(quote, "\n")
			for _, f := range sentences(in, slices.Repeat([]bool{true}, len(in))) {
				f.Line += line - 1
				out = append(out, f)
			}
		}
		if n > MaxWords {
			out = append(out, At{Finding{Rule: string(errid.ProseSentence), Line: line, Cause: "SE.Sentences: Write shorter sentences: at most 25 words (ASD-STE100).",
				Remedy: "split this sentence into shorter ones"}, col})
		}
		n, quote = 0, ""
	}
	// quoted words are another's, so nobody can split them, and a list of ids is no sentence: one word each
	text, quotes := []byte(strings.Join(lines, "\n")), map[int]string{}
	for _, m := range quotedText.FindAllSubmatchIndex(text, -1) {
		q := string(text[m[4]:m[5]])
		copy(text[m[4]:], oneWord(q))
		q = strings.Trim(q, `"“”`)
		if r, _ := utf8.DecodeRuneInString(q); unicode.IsUpper(r) { // with a small letter it goes on with another's words
			quotes[m[4]] = q
		}
	}
	next := 0
	for i, l := range strings.Split(idList.ReplaceAllStringFunc(string(text), oneWord), "\n") {
		from := next
		next += len(l) + 1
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
				line, col, quote = i+1, m[0], quotes[from+m[0]]
				if quoteMark.MatchString(lines[i]) {
					quote = "" // a block of another's words
				}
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
