package checks

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// A rule that comes into a project with work in it finds faults that nobody touched. Those that stood there at the last push
// are warnings, and the others stop the push. Each rule at the level error says so with its field places. chk-023 has none:
// it reads the code of SE alone, which has no old place left.
func TestANewRuleSparesTheOldPlaces(t *testing.T) {
	for _, r := range fileRules(nil) {
		if l := levels()[r.id]; (l == "error" || l == "critical") && r.places == nil && r.id != ErrRule {
			t.Errorf("the rule %s stops a push for what stood in the project before it: give it places (olds.go)", r.id)
		}
	}
}

// A push stops for the new places alone, unless the person set the level of the rule.
func TestAnOldPlaceStopsNoPush(t *testing.T) {
	const p, use = "s/s.go", "package s\nimport \"net/http\"\n"
	for name, c := range map[string]struct {
		text, se string
		stops    int
	}{
		"nothing changed":          {use, "{}\n", 0},
		"one more use":             {use + "import web \"net/http\"\n", "{}\n", 1},
		"the person set the level": {use, "rule.chk-033.level: error\n", 1},
		"it is right now":          {"package s\n", "{}\n", 0},
	} {
		x := ruleWorld(t, map[string]string{p: use, "se.yaml": "{}\n", "modules.yaml": blocked})
		if err := x.VCS.CheckoutNew("work"); err != nil {
			t.Fatal(err)
		}
		_ = x.Files.(*files.Fake).Seed(p, []byte(c.text))
		_ = x.Files.(*files.Fake).Seed("se.yaml", []byte(c.se))
		if _, err := x.VCS.(*vcs.Fake).CommitAll("work", true); err != nil {
			t.Fatal(err)
		}
		r, err := Blocking(x, []string{p, "se.yaml"})
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, f := range r.Blocking {
			if f.Rule == "chk-033" {
				n++
			}
		}
		if n != c.stops {
			t.Errorf("%s: %d findings stop the push; want %d", name, n, c.stops)
		}
	}
}

// chk-116 is a rule of one line: what the row says is its place, so a row that moves is as old as it was.
func TestStoredFileOldPlaces(t *testing.T) {
	const (
		p    = "docs/raid.md"
		head = "---\nformat: raid/1\n---\n\n| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n"
		old  = "| R1 | risk | Big | 2 | 5 |  |  | person |  |\n"
		good = "| I1 | issue | Gap |  |  |  |  | person |  |\n"
	)
	for name, c := range map[string]struct {
		text, se string
		want     string // the severities, by line
		stops    int    // the findings that stop a push
	}{
		"nothing changed":            {head + old, "{}\n", "warning", 0},
		"a right row above it":       {head + good + old, "{}\n", "warning", 0},
		"in other white space":       {head + strings.ReplaceAll(old, "  |", " |"), "{}\n", "warning", 0},
		"its words changed":          {head + strings.Replace(old, "Big", "Bigger", 1), "{}\n", "error", 1},
		"a new wrong row beside it":  {head + old + "| R2 | risk | New | 9 | 1 |  |  | person |  |\n", "{}\n", "warning error", 1},
		"a new row with the same ID": {head + old + "| R1 | risk | Other | 1 | 1 |  |  | person |  |\n", "{}\n", "warning error", 1},
		"the person set the level":   {head + old, "rule.chk-116.level: error\n", "error", 1},
		"it is right now":            {head + good, "{}\n", "", 0},
	} {
		x := ruleWorld(t, map[string]string{p: head + old, "se.yaml": "{}\n"})
		if err := x.VCS.CheckoutNew("work"); err != nil {
			t.Fatal(err)
		}
		_ = x.Files.(*files.Fake).Seed(p, []byte(c.text))
		_ = x.Files.(*files.Fake).Seed("se.yaml", []byte(c.se))
		for _, commit := range []bool{false, true} {
			if _, err := x.VCS.(*vcs.Fake).CommitAll("work", true); commit && err != nil {
				t.Fatal(err)
			}
			res, err := Paths(x, "", []string{p})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range res.of([]string{string(errid.StoredEntry)}).Found {
				got = append(got, f.Severity)
			}
			if strings.Join(got, " ") != c.want {
				t.Errorf("%s, committed %v: %q; want %q", name, commit, got, c.want)
			}
		}
		r, err := Blocking(x, []string{p, "se.yaml"})
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, f := range r.Blocking {
			if f.Rule == string(errid.StoredEntry) {
				n++
			}
		}
		if n != c.stops {
			t.Errorf("%s: %d findings stop the push; want %d", name, n, c.stops)
		}
	}
}

// blocked are the modules of a project where gitio alone may use net/http.
const blocked = "format: modules/1\nmodule:\n  - name: gitio\n    folder: gitio\n    io: true\n    suite: gitio/g_test.go\n    blocks: [net/http]\n"

// pastWorld is one case of a rule: the project at the last push, what changes after it, and the severities of the rule's
// findings then, by file. A text of "-" removes the file.
type pastWorld struct {
	name          string
	start, change map[string]string
	want          map[string]string
}

// spares checks each case with the change in the work tree and in a commit.
func spares(t *testing.T, rule string, cases []pastWorld, set func(*sio.IO)) {
	t.Helper()
	for _, c := range cases {
		x := ruleWorld(t, c.start)
		if set != nil {
			set(&x)
		}
		if err := x.VCS.CheckoutNew("work"); err != nil {
			t.Fatal(err)
		}
		for p, text := range c.change {
			if tree := x.Files.(*files.Fake); text == "-" {
				if err := tree.Remove(p, ""); err != nil {
					t.Fatal(err)
				}
			} else {
				_ = tree.Seed(p, []byte(text))
			}
		}
		x = withIndex(t, x)
		for _, commit := range []bool{false, true} {
			if commit {
				if _, err := x.VCS.(*vcs.Fake).CommitAll("work", true); err != nil {
					t.Fatal(err)
				}
			}
			for p, want := range c.want {
				res, err := Paths(x, "", []string{p})
				if err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, f := range res.of([]string{rule}).Found {
					got = append(got, f.Severity)
				}
				if strings.Join(got, " ") != want {
					t.Errorf("%s, %s, committed %v, %s: %q; want %q", rule, c.name, commit, p, got, want)
				}
			}
		}
	}
}

// chk-029: a contract with no user that stood there is old, also beside a new one; one that lost its user now is new.
func TestContractWithNoUserOldPlaces(t *testing.T) {
	const p = "ch6/contracts.json"
	start := map[string]string{p: `{"contracts": {"C1": {"users": []}, "C2": {"users": ["A"]}}}`}
	spares(t, "chk-029", []pastWorld{
		{"nothing changed", start, nil, map[string]string{p: "warning"}},
		{"a new one with no user", start, map[string]string{p: `{"contracts": {"C1": {"users": []}, "C2": {"users": ["A"]}, "C3": {"users": []}}}`}, map[string]string{p: "warning error"}},
		{"one lost its user", start, map[string]string{p: `{"contracts": {"C1": {"users": []}, "C2": {"users": []}}}`}, map[string]string{p: "warning error"}},
	}, nil)
}

// chk-038: a stored file with no format line that stood there is old, also with other words in it; one that lost the line now is new.
func TestNoFormatOldPlaces(t *testing.T) {
	const p, bare, good = "docs/raid.md", "# Raid\n", "---\nformat: raid/1\n---\n"
	spares(t, "chk-038", []pastWorld{
		{"nothing changed", map[string]string{p: bare}, nil, map[string]string{p: "warning"}},
		{"other words", map[string]string{p: bare}, map[string]string{p: bare + "More.\n"}, map[string]string{p: "warning"}},
		{"the line went", map[string]string{p: good}, map[string]string{p: bare}, map[string]string{p: "error"}},
		{"a new file", map[string]string{}, map[string]string{p: bare}, map[string]string{p: "error"}},
	}, nil)
}

// chk-033: a use of another module's own thing that stood there is old; one more in the same file is new.
func TestBlockUseOldPlaces(t *testing.T) {
	const p, old = "s/s.go", "package s\nimport \"net/http\"\n"
	start := map[string]string{p: old, "modules.yaml": blocked}
	spares(t, "chk-033", []pastWorld{
		{"nothing changed", start, nil, map[string]string{p: "warning"}},
		{"a line above it", start, map[string]string{p: "// about s\n" + old}, map[string]string{p: "warning"}},
		{"one more use", start, map[string]string{p: old + "import web \"net/http\"\n"}, map[string]string{p: "warning error"}},
		{"the file moved", start, map[string]string{p: "-", "s/t.go": old}, map[string]string{"s/t.go": "warning"}},
		{"a copy of it", start, map[string]string{"s/t.go": old}, map[string]string{p: "warning", "s/t.go": "error"}},
	}, nil)
}

// chk-035: an entry of a contract that had no test is old; one whose test goes now, or that comes now, is new.
func TestUntestedOldPlaces(t *testing.T) {
	const p, q = "ch6/contracts.json", "a_test.go"
	start := map[string]string{p: `{"contracts": {"C1": {"uses": ["a", "b"], "users": ["A"]}}}`, q: "package a\n\n// serves: C1.u1\n"}
	spares(t, "chk-035", []pastWorld{
		{"nothing changed", start, nil, map[string]string{p: "warning"}},
		{"a new use", start, map[string]string{p: `{"contracts": {"C1": {"uses": ["a", "b", "c"], "users": ["A"]}}}`}, map[string]string{p: "warning error"}},
		{"the test lost its line", start, map[string]string{q: "package a\n"}, map[string]string{p: "error warning"}},
		{"the file of the test went", start, map[string]string{q: "-"}, map[string]string{p: "error warning"}},
	}, nil)
}

// chk-036: a module whose suite did not pass at the last push is old in each file that nobody touched, and new in one that
// changed; one that the change itself made stale is new.
func TestStaleSuiteOldPlaces(t *testing.T) {
	const p, q = "gitio/g.go", "gitio/h.go"
	start := map[string]string{p: "package gitio\n", q: "package gitio\n", "modules.yaml": "format: modules/1\nmodule:\n  - name: gitio\n    folder: gitio\n    io: true\n    suite: gitio/g_test.go\n"}
	change := map[string]string{p: "package gitio\n\nvar a int\n"}
	staleWhen := func(passed string) func(*sio.IO) { // the suite passed with this text of the file
		return func(x *sio.IO) {
			x.Calls = sio.Calls{"E7.io_stale": func(x sio.IO, _ json.RawMessage) (any, error) {
				b, err := x.Files.Read(p)
				return string(b) != passed, err
			}}
		}
	}
	spares(t, "chk-036", []pastWorld{
		{"nothing changed", start, nil, map[string]string{p: "warning", q: "warning"}},
		{"one file changed", start, change, map[string]string{p: "error", q: "warning"}},
	}, staleWhen("another text"))
	spares(t, "chk-036", []pastWorld{{"stale by the change", start, change, map[string]string{p: "error", q: "error"}}}, staleWhen(start[p]))
}

// chk-025: two files with one ID that stood there are old; an ID that two files share only now is new, and the finding stands
// on the file that took it.
func TestDuplicateIDOldPlaces(t *testing.T) {
	item := func(id string) string { return "---\nid: " + id + "\nkind: story\n---\n" }
	both := map[string]string{"a.md": item("Story 1"), "b.md": item("Story 1")}
	apart := map[string]string{"a.md": item("Story 1"), "b.md": item("Story 2")}
	spares(t, "chk-025", []pastWorld{
		{"nothing changed", both, nil, map[string]string{"b.md": "warning"}},
		{"other words", both, map[string]string{"b.md": item("Story 1") + "More.\n"}, map[string]string{"b.md": "warning"}},
		{"one more", both, map[string]string{"c.md": item("Story 1")}, map[string]string{"b.md": "warning", "c.md": "error"}},
		{"the newer one took it", apart, map[string]string{"b.md": item("Story 1")}, map[string]string{"b.md": "error"}},
		{"the first one took it", apart, map[string]string{"a.md": item("Story 2")}, map[string]string{"a.md": "error"}}, // b.md had it at the last push
	}, nil)
}
