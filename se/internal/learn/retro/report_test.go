package retro

import (
	"regexp"
	"strings"
	"testing"

	"se/internal/learn/principles"
)

// sample is a report with one session, one missing log and, as an overhaul, one central file.
func sample(overhaul bool) Report {
	var c chatLines
	for i := range 4 {
		c.run(i*100, i*100+90, "se test se/a|b", "!bad")
	}
	r := Report{Number: 4, Notes: -1, Commits: 2, Chats: []Chat{readChat("c1", c.lines, asIs)},
		Missing:    []Missing{{"the log of session s-3", "its file is gone", "keep it"}},
		NotChecked: []Missing{{"the open notes", "no part keeps them", "ask"}},
		Leftover:   []string{"done"}}
	if overhaul {
		r.Overhaul = &Overhaul{Why: "it was asked for", Limits: DefaultLimits(),
			Hotspots: []Hotspot{{Kind: Central, File: "a.go", Reach: 0.9, Commits: 7, Cards: 6, Finding: "split by owner: x: Y"}},
			Principles: []principles.Table{{Name: "Batch by default", Rows: []principles.Row{{Place: "a.go:3", Finding: "calls `a|b`"}, {Place: "a.go:9", Finding: "f", Reason: "why"}}},
				{Name: "Locality"}}}
	}
	return r
}

var (
	linkForm = regexp.MustCompile(`\[\[([a-z0-9-]+)\|([^\]]+)\]\]`)
	listLine = regexp.MustCompile(`(?m)^ *- \[\[([a-z0-9-]+)\|([^\]]+)\]\]$`)
)

// F22.g, F22.b: the cover has exactly the two title lines; the last chapter is "Anything else?", with the default
// "Nothing else"; it names the missing log and claims no source that the run did not count.
func TestCoverAndLastChapter(t *testing.T) {
	for _, overhaul := range []bool{true, false} {
		kind := map[bool]string{true: "Overhaul", false: "Retro"}[overhaul]
		v := Vault(sample(overhaul))
		head, list, _ := strings.Cut(strings.TrimPrefix(v["manifest.md"], "---\n"), "---\n")
		if want := "title: \"SE: " + kind + " #4\"\ndocument type: " + kind + " report\n"; head != want {
			t.Errorf("the cover:\n%s\nwant\n%s", head, want)
		}
		if rest := strings.TrimSpace(listLine.ReplaceAllString(list, "")); rest != "" {
			t.Errorf("the cover holds more than the list of chapters: %q", rest)
		}
		links := listLine.FindAllStringSubmatch(list, -1)
		if last := links[len(links)-1]; last[1] != "anything-else" || last[2] != "Anything else?" {
			t.Errorf("the last chapter: %v", last)
		}
		body := v["anything-else.md"]
		if !strings.Contains(body, "This report read 1 session log and 2 commits. Missing: the log of session s-3.") ||
			!strings.Contains(body, "The answer is **Nothing else**, unless you write a comment") || strings.Contains(body, "note") || strings.Contains(body, "operation log") {
			t.Errorf("the last chapter:\n%s", body)
		}
	}
}

// Every link of the vault leads to a note, every note is in the list, and each chapter but the last has one bottom line.
func TestVaultHoldsTogether(t *testing.T) {
	v := Vault(sample(true))
	listed := map[string]bool{"manifest": true}
	for _, m := range listLine.FindAllStringSubmatch(v["manifest.md"], -1) {
		listed[m[1]] = true
	}
	for p, text := range v {
		slug, isNote := strings.CutSuffix(p, ".md")
		if !isNote {
			continue
		}
		if !listed[slug] {
			t.Errorf("%s is in no list", p)
		}
		for _, m := range linkForm.FindAllStringSubmatch(text, -1) {
			if _, ok := v[strings.TrimSuffix(m[1], "\\")+".md"]; !ok {
				t.Errorf("%s links to %s, which is not there", p, m[1])
			}
		}
		if n := strings.Count(text, "> [!bluf]"); n != 1 && slug != "manifest" && slug != "anything-else" {
			t.Errorf("%s has %d bottom lines; want 1", p, n)
		}
	}
}

// Each table row has the cells of its head: a bar in a command or a finding does not split its cell.
func TestTablesKeepTheirCells(t *testing.T) {
	cells := func(l string) int { return strings.Count(strings.ReplaceAll(l, "\\|", ""), "|") }
	for p, text := range Vault(sample(true)) {
		want := 0
		for _, l := range strings.Split(text, "\n") {
			switch {
			case !strings.HasPrefix(l, "|"):
				want = 0
			case want == 0:
				want = cells(l)
			case cells(l) != want:
				t.Errorf("%s: a row with other cells than its head: %s", p, l)
			}
		}
	}
}

// F22.d: the findings come by class, each with its evidence and one action; every instance of a class stands in it.
func TestClasses(t *testing.T) {
	got := map[string][]Finding{}
	for _, c := range Classes(sample(true)) {
		got[c.Name] = c.Findings
	}
	for class, want := range map[string]string{"Missing logs": "s-3", "Costly steps": "`se test`", "Commands that failed again and again": "4 failed",
		"Leftover branches": "`done`", "Central files": "90 % of the packages", "Design principles": "1 place without"} {
		if fs := got[class]; len(fs) != 1 || !strings.Contains(fs[0].What+" "+fs[0].Evidence, want) || fs[0].Action == "" {
			t.Errorf("%s: %+v; want one finding with %q", class, fs, want)
		}
	}
	if fs := Classes(Report{Notes: -1, Squashed: []string{"sq"}}); len(fs) != 1 || fs[0].Findings[0].Action != "`git branch -D sq`" {
		t.Errorf("a branch merged by squash: %+v; want the command that git does not refuse", fs)
	}
	if fs := Classes(Report{Notes: -1}); len(fs) != 0 {
		t.Errorf("an empty report has findings: %+v", fs)
	}
}

// F22.h: with no session log, the report says so first and measures no time.
func TestReportWithoutSessions(t *testing.T) {
	r := Report{Number: 1, Notes: -1}
	if !strings.HasPrefix(BottomLine(r), "No session log is on this machine") {
		t.Errorf("%q", BottomLine(r))
	}
	later := r
	later.Since = later.Since.AddDate(2026, 0, 0)
	if !strings.HasPrefix(BottomLine(later), "No session log is newer than the last retro") {
		t.Errorf("%q", BottomLine(later))
	}
	if v := Vault(r); !strings.Contains(v["time.md"], "Not measured") || !strings.Contains(v["anything-else.md"], "read no source.") {
		t.Errorf("time:\n%s\nlast:\n%s", v["time.md"], v["anything-else.md"])
	}
}

// A long table is cut on the page, says so, and stands whole in rows/.
func TestLongTableIsCut(t *testing.T) {
	b := &book{files: map[string]string{}}
	var rows [][]string
	for range 30 {
		rows = append(rows, []string{code("a|b")})
	}
	s := b.table("x", []string{"H"}, rows)
	if strings.Count(s, "`a\\|b`") != mostRows || !strings.Contains(s, "The first 12 of 30 rows") {
		t.Errorf("%s", s)
	}
	if all := b.files["rows/x.csv"]; strings.Count(all, "a|b\n") != 30 {
		t.Errorf("%q", all)
	}
}

// The bottom line is what a person reads first: it says that parts were not checked, with how many.
func TestBottomLineSaysWhatIsNotWhole(t *testing.T) {
	r := Report{Number: 1}
	if got := BottomLine(r); strings.Contains(got, "not checked") {
		t.Errorf("a whole report: %q", got)
	}
	r.NotChecked = []Missing{{What: "the commits", Why: "there is none", Remedy: "commit"}, {What: "the reach", Why: "no go", Remedy: "install go"}}
	if got := BottomLine(r); !strings.HasSuffix(got, "2 parts were not checked.") {
		t.Errorf("two parts not checked: %q", got)
	}
}

// F57.h: which files are the report of a retro, with its report on the notes.
func TestIsFile(t *testing.T) {
	for p, want := range map[string]bool{"docs/retros/x.md": true, "docs/retros/retro-1.md": true, "ch7/i2/night1/retro.md": true, "a\\Retro-12.MD": true,
		"retro.md": true, ".se/retros/retro-2.md": false, ".se/retros/retro-2/manifest.md": false, "docs/retro/notes-3.md": true, ".se/retros/notes-3.md": false,
		"docs/retro-notes.md": false, "se/internal/learn/retro.go": false, "retro-a.md": false} {
		if got := IsFile(p); got != want {
			t.Errorf("%s: %v, want %v", p, got, want)
		}
	}
}
