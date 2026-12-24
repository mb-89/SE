package wording

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/checks/finds"
	"se/internal/errid"
)

// tooLong is a sentence of 26 words; the 25 words after its first word are a sentence SE's rule allows.
const tooLong = "One two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen " +
	"seventeen eighteen nineteen twenty one two three four five six."

// CR-13 #829: each word of SE's list, in any case, as a whole word; the remedy names the common word. Code (a
// fenced block, an inline span) and link targets are not prose.
func TestProseWords(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"We utilise it.", `replace "utilise" with "use"`},
		{"Utilizes it.", `replace "Utilizes" with "use"`},
		{"It is LEVERAGED.", ""},
		{"We leverage it.", `replace "leverage" with "use"`},
		{"We do it in order to win.", `replace "in order to" with "to"`},
		{"We do it in\norder to win.", ""}, // a line of its own: the match is on one line
		{"The aforementioned file.", `replace "aforementioned" with "this"`},
		{"We commence now.", `replace "commence" with "start"`},
		{"It facilitates work.", `replace "facilitates" with "helps"`},
		{"It is canonical.", `replace "canonical" with "standard"`},
		{"Subsequently, it ran.", `replace "Subsequently" with "then"`},
		{"Notwithstanding that.", `replace "Notwithstanding" with "despite"`},
		{"The deliberations ended.", `replace "deliberations" with "discussions"`},
		{"It was consolidated.", `replace "consolidated" with "joined"`},
		{"Run `leverage` now.", ""},
		{"```\nwe leverage it\n```", ""},
		{"See [the file](leverage.md).", ""},
		{"Our leverages and canonicals.", `replace "leverages" with "use"`},
	} {
		found := Check([]byte(c.text))
		var got []string
		for _, f := range found {
			got = append(got, f.Remedy)
		}
		if c.want == "" && len(got) != 0 || c.want != "" && (len(got) != 1 || got[0] != c.want) {
			t.Errorf("%q: %q, want %q", c.text, got, c.want)
		}
	}
}

// CR-13 #829: a sentence of more than 25 words is a finding on the line where it starts; 25 words are allowed. A
// sentence ends at ".", "!" or "?" before a space or the end, and at a blank line, a heading, a list item, a
// table row or a table cell. Code is not prose.
func TestProseSentences(t *testing.T) {
	short := strings.TrimPrefix(tooLong, "One ")
	for _, c := range []struct {
		text  string
		lines []int
	}{
		{short, nil},
		{tooLong, []int{1}},
		{"# Title\n\nA short one. " + tooLong, []int{3}},
		{"First.\n\n" + strings.Replace(tooLong, " eleven ", "\neleven ", 1), []int{3}},
		{"- " + short + "\n- " + short, nil},
		{"- " + strings.TrimSuffix(short, ".") + "\n  more words here.", []int{1}},
		{short + "\n\n" + short, nil},
		{"```\n" + tooLong + "\n```", nil},
		{"Version 1.2.3 of it. " + short, nil},
		{"Is it? " + short + " Yes!", nil},
		{"Run `a b c d e f g h i j k l m n o p q r s t u v w x y z` now.", nil},
		{"---\ntitle: x\n---\n" + tooLong, []int{4}},
		{"# " + tooLong, []int{1}},
		{"| a | b |\n|---|---|\n| " + strings.Repeat("word ", 20) + "| x |\n| " + strings.Repeat("word ", 20) + "| y |", nil},
		{"Text before\n| a | b |\n" + strings.TrimSuffix(strings.TrimPrefix(tooLong, "One "), "."), nil},
		{"| " + strings.Repeat("word ", 20) + "| " + strings.Repeat("word ", 20) + "|", nil}, // a cell ends a sentence
		{"| x | " + strings.TrimSuffix(tooLong, ".") + " |", []int{1}},
		{strings.Replace(short, " three four ", " hub-wide F51.a ", 1), nil},                    // one word each (ASD-STE100)
		{`One "` + strings.TrimSuffix(tooLong, ".") + `" two`, nil},                             // quoted words are another's
		{`One "It ran." ` + tooLong, []int{1}},                                                  // the end mark in the quote ends the sentence
		{`One "` + strings.Replace(tooLong, " eleven ", "\neleven ", 1) + `" two`, nil},         // a quote over two lines
		{"- a \"mark\n- " + tooLong + " \"", []int{2}},                                          // no quote over two items
		{`The key " starts here.` + "\n1. " + tooLong + "\n2. The key \" ends here.", []int{2}}, // marks that quote nothing
		{`A 5" pipe and ` + strings.TrimSuffix(tooLong, ".") + ` on 7" only.`, []int{1}},
		{"| 5\" | " + tooLong + " | 6\" |", []int{1}},
		{`"` + tooLong + `"`, []int{1}}, // the page's own sentence
		{"Yes. “" + tooLong + "”", []int{1}},
		{"The person: \"" + tooLong + `"`, nil},
		{"A mark “\"” alone, or \"É\".", nil},
		{`Yes. "o` + tooLong[1:] + `"`, nil},
		{`> "` + tooLong + `"`, nil},
		{"See " + strings.Repeat("F7.a, ", 30) + "Q5.", nil},                                   // a list of ids
		{"| " + strings.Repeat("word ", 20) + "<br>" + strings.Repeat("word ", 20) + "|", nil}, // a break in a cell
		{strings.Replace(short, " three four ", " SE's se/internal ", 1), nil},
		{"**Want.** " + short, nil}, // a closing mark after the end
		{"(It ran.) " + short, nil},
	} {
		var got []int
		for _, f := range Check([]byte(c.text)) {
			if strings.HasPrefix(f.Cause, "SE.Sentences") {
				got = append(got, f.Line)
			}
		}
		if len(got) != len(c.lines) || len(got) > 0 && got[0] != c.lines[0] {
			t.Errorf("%q: lines %v, want %v", c.text, got, c.lines)
		}
	}
}

// F32.d: each table has a header row, and a table of keys and values names its columns so.
func TestProseTables(t *testing.T) {
	const (
		none    = "SE.Tables: Give each table a header row."
		keys    = "SE.Tables: Name the columns of a key-value table Key and Value."
		addTwo  = `add the header "| Key | Value |" and "|---|---|" above the first row`
		addMore = "add a header row that names each column, and a delimiter row under it"
		write   = `write the header "| Key | Value |"`
	)
	for name, c := range map[string]struct {
		text, cause, remedy string
		line                int
	}{
		"no delimiter row":     {"Text.\n\n| port | 80 |\n| host | a |\n", none, addTwo, 3},
		"no header, wide":      {"| a | b | c |\n| d | e | f |\n", none, addMore, 1},
		"one row alone":        {"| port | 80 |\n", none, addTwo, 1},
		"empty header":         {"| | |\n|---|---|\n| port | 80 |\n", none, write, 1},
		"empty header, wide":   {"| | | |\n|---|:-:|--:|\n| a | b | c |\n", none, addMore, 1},
		"Field and Value":      {"| Field | Value |\n|---|---|\n| port | 80 |\n", keys, write, 1},
		"Key and Meaning":      {"| **Key** | Meaning |\n|---|---|\n| port | 80 |\n", keys, write, 1},
		"after a code block":   {"```\n| a | b |\n```\n| port | 80 |\n| host | a |\n", none, addTwo, 4},
		"lines of Windows":     {"| port | 80 |\r\n| host | a |\r\n", none, addTwo, 1},
		"Key and Value":        {"| Key | Value |\n|---|---|\n| port | 80 |\n", "", "", 0},
		"small letters":        {"| key | value |\n| :-- | --: |\n| port | 80 |\n", "", "", 0},
		"columns with meaning": {"| Tool | Checks |\n|---|---|\n| vet | code |\n", "", "", 0},
		"three columns":        {"| Key | Value | Why |\n|---|---|---|\n| port | 80 | web |\n", "", "", 0},
		"code as header":       {"| `a` | `b` |\n|---|---|\n| 1 | 2 |\n", "", "", 0},
		"a mark in code":       {"| Key | Value `a|b` |\n|---|---|\n| 1 | 2 |\n", keys, write, 1},
		"an escaped mark":      {"| Key \\| name | Checks |\n|---|---|\n| 1 | 2 |\n", "", "", 0},
		"a fenced table":       {"```\n| port | 80 |\n| host | a |\n```\n", "", "", 0},
		"no table":             {"|x| is the size of x.\n", "", "", 0},
	} {
		var found []finds.Finding
		for _, f := range Check([]byte(c.text)) {
			if strings.HasPrefix(f.Cause, "SE.Tables") {
				found = append(found, f)
			}
		}
		if c.cause == "" {
			if len(found) > 0 {
				t.Errorf("%s: %+v; want no finding", name, found)
			}
			continue
		}
		if len(found) != 1 || found[0].Line != c.line || found[0].Cause != c.cause || found[0].Remedy != c.remedy {
			t.Errorf("%s: %+v; want line %d, %s, %s", name, found, c.line, c.cause, c.remedy)
		}
	}
	if e, _ := finds.Expectation("chk-031"); !strings.HasSuffix(e, "each table has a header row (Key and Value on a key-value table)") {
		t.Errorf("the expectation of the prose rule is %q", e)
	}
}

// F32.a: a research report answers from the evidence first, and asks at most three questions after it. No other document
// has the rule.
func TestResearchReportAnswersFirst(t *testing.T) {
	const report = "---\ntemplate: research\n---\n# Which cache?\n\n"
	four := "- One?\n- Two?\n1. **Three?**\n- Four?\n- Five?\n"
	for name, c := range map[string]struct {
		text string
		want []string
	}{
		"answers first":              {report + "Take B. It costs least.\n\n## Open questions\n\n- Do we keep A?\n", nil},
		"opens with a question":      {report + "The evidence is thin.\nShall we\ntake B?\n\nB costs least.\n", []string{"6 opens"}},
		"a heading ends it":          {report + "Shall we take B?\n## Why\n\nIt costs least.\n", []string{"6 opens"}},
		"asks too many":              {report + "Take B.\n\n## Blocking questions\n\n" + four, []string{"13 asks"}},
		"questions of another kind":  {report + "Take B.\n\n## What we asked\n\n" + four, nil},
		"another document":           {"# A\n\nShall we take B?\n\n## Questions\n\n" + four, nil},
		"another template":           {"---\ntemplate: use-case\n---\nShall we?\n", nil},
		"only the title":             {report, nil},
		"the end of the file is one": {report + "Shall we take B?", []string{"6 opens"}},
	} {
		var got []string
		for _, f := range Check([]byte(c.text)) {
			if f.Rule == string(errid.ReportAnswer) {
				word := "opens"
				if strings.Contains(f.Cause, "asks") {
					word = "asks"
				}
				got = append(got, strconv.Itoa(f.Line)+" "+word)
			}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q; want %q", name, got, c.want)
		}
	}
}
