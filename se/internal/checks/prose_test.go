package checks

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// longSentence is a sentence of 26 words; the 25 words after its first word are a sentence SE's rule allows.
const longSentence = "One two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen " +
	"seventeen eighteen nineteen twenty one two three four five six."

// proseWorld is an SE project with the prose file docs/a.md, committed. No program is taught: the prose rules need
// none (CR-13 #829).
func proseWorld(t *testing.T, settings, text string) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte(settings))
	_ = tree.Seed("docs/a.md", []byte(text))
	if _, err := g.CommitAll("start\n\nSE-Setting: x=y", false); err != nil {
		t.Fatal(err)
	}
	return sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{}, Hub: kvHub(t)}, tree
}

// CR-13 #829 (E6, F32): SE checks its two prose rules itself: a sentence of more than 25 words, and a word
// of its list. Each break is a finding of its rule, chk-009 or chk-011, at the level in force (warnings now), with the texts Vale gave.
func TestProseFindings(t *testing.T) {
	text := "# A\n\nThis text leverages the tool.\n" + longSentence + "\n"
	x, _ := proseWorld(t, "", text)
	want := "2 findings\n" +
		`docs/a.md:3: chk-011 warning (SE.Words: Use the common word 'use', not 'leverages' (ASD-STE100).); remedy: replace "leverages" with "use"` + "\n" +
		`docs/a.md:4: chk-009 warning (SE.Sentences: Write shorter sentences: at most 25 words (ASD-STE100).); remedy: split this sentence into shorter ones`
	if a := Check(x, []string{"docs/a.md"}); a.Kind != cli.Done || a.Result != want {
		t.Fatalf("got %+v\nwant %q", a, want)
	}
	if open := openOf(x); len(open) != 2 || open[0].Rule != "chk-011" || open[0].Line != 3 || open[1].Severity != "warning" {
		t.Fatalf("open: %+v", open)
	}
	_ = x.Files.(*files.Fake).Seed("docs/a.md", []byte("# A\n\nThis text uses the tool.\n"+strings.TrimPrefix(longSentence, "One ")+"\n"))
	if a := Check(x, []string{"--all"}); a.Kind != cli.Done || a.Result != "checked 2 files: 0 findings" {
		t.Fatalf("fixed: %+v", a)
	}
	if open := openOf(x); len(open) != 0 {
		t.Fatalf("open after the fix: %+v", open)
	}
	// The person's level of the rule applies; a rule switched off finds nothing.
	x, _ = proseWorld(t, "rule.chk-011.level: error\n", text)
	if a := Check(x, []string{"docs/a.md"}); !strings.Contains(a.Result, "chk-011 error") || !strings.Contains(a.Result, "chk-009 warning") {
		t.Fatalf("level error: %+v", a)
	}
	x, _ = proseWorld(t, "rule.chk-011.on: false\n", text)
	if a := Check(x, []string{"docs/a.md"}); !strings.HasPrefix(a.Result, "1 finding\n") || strings.Contains(a.Result, "chk-011") {
		t.Fatalf("off: %+v", a)
	}
}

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
		found := Prose([]byte(c.text))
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
	short := strings.TrimPrefix(longSentence, "One ")
	for _, c := range []struct {
		text  string
		lines []int
	}{
		{short, nil},
		{longSentence, []int{1}},
		{"# Title\n\nA short one. " + longSentence, []int{3}},
		{"First.\n\n" + strings.Replace(longSentence, " eleven ", "\neleven ", 1), []int{3}},
		{"- " + short + "\n- " + short, nil},
		{"- " + strings.TrimSuffix(short, ".") + "\n  more words here.", []int{1}},
		{short + "\n\n" + short, nil},
		{"```\n" + longSentence + "\n```", nil},
		{"Version 1.2.3 of it. " + short, nil},
		{"Is it? " + short + " Yes!", nil},
		{"Run `a b c d e f g h i j k l m n o p q r s t u v w x y z` now.", nil},
		{"---\ntitle: x\n---\n" + longSentence, []int{4}},
		{"# " + longSentence, []int{1}},
		{"| a | b |\n|---|---|\n| " + strings.Repeat("word ", 20) + "| x |\n| " + strings.Repeat("word ", 20) + "| y |", nil},
		{"Text before\n| a | b |\n" + strings.TrimSuffix(strings.TrimPrefix(longSentence, "One "), "."), nil},
		{"| " + strings.Repeat("word ", 20) + "| " + strings.Repeat("word ", 20) + "|", nil}, // a cell ends a sentence
		{"| x | " + strings.TrimSuffix(longSentence, ".") + " |", []int{1}},
		{strings.Replace(short, " three four ", " hub-wide F51.a ", 1), nil},                         // one word each (ASD-STE100)
		{`One "` + strings.TrimSuffix(longSentence, ".") + `" two`, nil},                             // quoted words are another's
		{`One "It ran." ` + longSentence, []int{1}},                                                  // the end mark in the quote ends the sentence
		{`One "` + strings.Replace(longSentence, " eleven ", "\neleven ", 1) + `" two`, nil},         // a quote over two lines
		{"- a \"mark\n- " + longSentence + " \"", []int{2}},                                          // no quote over two items
		{`The key " starts here.` + "\n1. " + longSentence + "\n2. The key \" ends here.", []int{2}}, // marks that quote nothing
		{`A 5" pipe and ` + strings.TrimSuffix(longSentence, ".") + ` on 7" only.`, []int{1}},
		{"| 5\" | " + longSentence + " | 6\" |", []int{1}},
		{`"` + longSentence + `"`, []int{1}}, // the page's own sentence
		{"Yes. “" + longSentence + "”", []int{1}},
		{"The person: \"" + longSentence + `"`, nil},
		{"A mark “\"” alone, or \"É\".", nil},
		{`Yes. "o` + longSentence[1:] + `"`, nil},
		{`> "` + longSentence + `"`, nil},
		{"See " + strings.Repeat("F7.a, ", 30) + "Q5.", nil},                                   // a list of ids
		{"| " + strings.Repeat("word ", 20) + "<br>" + strings.Repeat("word ", 20) + "|", nil}, // a break in a cell
		{strings.Replace(short, " three four ", " SE's se/internal ", 1), nil},
		{"**Want.** " + short, nil}, // a closing mark after the end
		{"(It ran.) " + short, nil},
	} {
		var got []int
		for _, f := range Prose([]byte(c.text)) {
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
		var found []Finding
		for _, f := range Prose([]byte(c.text)) {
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
	if e, _ := Expectation("chk-031"); !strings.HasSuffix(e, "each table has a header row (Key and Value on a key-value table)") {
		t.Errorf("the expectation of the prose rule is %q", e)
	}
}

// CR-13 #829: a finding of chk-037 that Vale left on a prose file closes at the next check: no tool runs.
func TestProseClosesToolFinding(t *testing.T) {
	x, _ := proseWorld(t, "", "# A\n")
	if err := Apply(x, []Finding{{Rule: "chk-037", Path: "docs/a.md", Severity: "warning", Cause: "Vale is not installed", Remedy: "r"}}); err != nil {
		t.Fatal(err)
	}
	if a := Check(x, []string{"docs/a.md"}); a.Result != "0 findings" {
		t.Fatalf("%+v", a)
	}
	if open := openOf(x); len(open) != 0 {
		t.Fatalf("open: %+v", open)
	}
}

// Review r2 #9 (C04: no setting is locked): each of SE's rules has rule.<id>.on and rule.<id>.level.
func TestEveryRuleHasSettings(t *testing.T) {
	s := Settings()
	for _, id := range []string{"chk-034", "chk-035", "chk-036", "chk-033", "chk-028", "chk-043", "chk-044"} {
		if _, ok := s["rule."+id+".on"]; !ok {
			t.Errorf("no rule.%s.on", id)
		}
	}
}

// Finding 7 of the wave 4 review (C29 use 6, E6, F32): after a Write or an Edit of a prose file, the prose rules
// run on it and their findings go to the agent.
func TestAfterRunsProse(t *testing.T) {
	x, _ := proseWorld(t, "", "# A\n\nThis text leverages the tool.\n"+longSentence+"\n")
	for _, tool := range []string{"Write", "Edit", "MultiEdit"} {
		a := After(x, sio.Event{Kind: "post-tool", Name: tool, Args: `{"file_path": "docs/a.md"}`}, nil)
		if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "2 findings\ndocs/a.md:3: chk-011 warning") {
			t.Fatalf("%s: %+v", tool, a)
		}
	}
	if open := openOf(x); len(open) != 2 {
		t.Fatalf("open: %+v", open)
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
		for _, f := range Prose([]byte(c.text)) {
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
