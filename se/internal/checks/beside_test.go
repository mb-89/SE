package checks

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/items"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/std"
)

// se check --all lists what the status bar counts: the findings of the other parts too, and says which of them stop a push.
func TestCheckAllListsTheFindingsOfTheOtherParts(t *testing.T) {
	x, _ := kvIO(t, kvHub(t))
	if a := Check(x, []string{"--all"}); strings.Contains(a.Result, "other parts") {
		t.Fatalf("no other part has a finding: %s", a.Result)
	}
	p, err := x.Hub.Port("items")
	if err != nil {
		t.Fatal(err)
	}
	f := &msg.Finding{Type: "finding", V: 1, ID: "itm-001@docs/a.md#gone", Rule: "itm-001", Severity: "error", Path: "docs/a.md", Line: 4,
		Cause: "the link [[NOPE1]] names no item", Expectation: "each link names an item", Remedy: "correct the link", Link: "se help itm-001"}
	if err := p.Write("findings/items", f); err != nil {
		t.Fatal(err)
	}
	a := Check(x, []string{"--all"})
	if want := "and 1 open in the other parts of SE; an error in a document stops the push that changes it:\ndocs/a.md:4: itm-001 error (the link [[NOPE1]] names no item)"; !strings.Contains(a.Result, want) {
		t.Errorf("got\n%s\nwant %q", a.Result, want)
	}
}

// F26.a, F44.d: a requirement that does not fit its form stops the push that changes it, and so does a link to nothing. A warning, a draft,
// planted test data and a file that the push does not hold stop none. The files say it, and no finding that was kept before.
func TestAWrongDocumentStopsItsPush(t *testing.T) {
	const good = "---\nid: F1\ntitle: One\ntemplate: requirement\nstatement: SE shall do it.\nfacets: [{verification: {methods: [test], pass: Test}}]\nstatus: done\nkind: functional\nphases: [\"5a\"]\nwhy: So\ntraces: [every]\n---\n"
	bad := strings.Replace(good, "title: One\n", "title: One\ncolour: red\n", 1)
	for name, c := range map[string]struct {
		files map[string]string
		se    string
		want  string // the rules that stop
	}{
		"it fits":              {map[string]string{"docs/F1.md": good}, "{}\n", ""},
		"a wrong field":        {map[string]string{"docs/F1.md": bad}, "{}\n", "itm-006"},
		"a warning by setting": {map[string]string{"docs/F1.md": bad}, "rule.itm-006.level: warning\n", ""},
		"a draft":              {map[string]string{"docs/F1.md": strings.Replace(bad, "---\n", "---\nse-state: draft\n", 1)}, "{}\n", ""},
		"test data":            {map[string]string{"x/testdata/F1.md": bad}, "{}\n", ""},
		"another file":         {map[string]string{"docs/a.md": "A.\n"}, "{}\n", ""},
		"a link to nothing":    {map[string]string{"docs/a.md": "See [[F9]].\n"}, "{}\n", "itm-001"},
		"a link to an ID":      {map[string]string{"docs/a.md": "See [[F2]].\n"}, "{}\n", ""},
		"a link to a name":     {map[string]string{"docs/a.md": "See [[second]].\n"}, "{}\n", ""},
		"a picture beside it":  {map[string]string{"docs/a.md": "![[docs/pic.png]] and ![[pic.png|200]].\n", "docs/pic.png": "P"}, "{}\n", ""},
		"an older file":        {map[string]string{"docs/a.md": "See [[plan.pdf#page=2]].\n"}, "{}\n", ""},
		"no such picture":      {map[string]string{"docs/a.md": "![[gone.png]]\n"}, "{}\n", "itm-001"},
		"two of that name":     {map[string]string{"docs/a.md": "![[pic.png]]\n", "docs/pic.png": "P", "notes/pic.png": "Q"}, "{}\n", "itm-002"},
		"no front matter read": {map[string]string{"docs/a.md": "---\nid: [\n---\n"}, "{}\n", "itm-003"},
		"of a tool":            {map[string]string{".claude/a.md": "---\nid: [\n---\n"}, "{}\n", ""},
	} {
		at := map[string]string{"docs/second.md": strings.Replace(good, "F1", "F2", 1), "docs/F3.md": strings.Replace(bad, "F1", "F3", 1), "docs/plan.pdf": "%PDF"}
		maps.Copy(at, c.files)
		at["se.yaml"] = c.se
		x := ruleWorld(t, at)
		p, err := x.Hub.Port("items")
		if err != nil {
			t.Fatal(err)
		}
		kept := items.CheckText("docs/a.md", []byte(bad), &sedoc.Service{Std: std.FS})[0] // of a text that is gone
		if err := p.Write("findings/items", &kept); err != nil {
			t.Fatal(err)
		}
		r, err := Blocking(x, slices.Sorted(maps.Keys(c.files)))
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range r.Blocking {
			got = append(got, f.Rule)
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: %v stop the push; want %q", name, got, c.want)
		}
	}
}
