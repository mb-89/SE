package index

import (
	"strings"
	"testing"

	"se/internal/items"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// valueProject is a project with one named value and two documents that use it.
func valueProject() map[string]string {
	return map[string]string{
		"docs/F12.md": "---\nid: F12\ntemplate: req\nvalues:\n  max-pressure: 300 bar\n  start: 2026-03-01\n---\n# F12\n\n" +
			"## Context\n\nThe pump.\n",
		"docs/A.md": "---\nid: A\ntemplate: req\n---\nA holds [[F12#max-pressure]].\n",
		"docs/B.md": "---\nid: B\ntemplate: req\nlimit: \"[[F12#max-pressure]]\"\n---\nB starts on [[F12#start]].\n",
	}
}

// get asks items/get for p as pages and gives the item.
func (s *server) get(p string) *msg.Item {
	s.t.Helper()
	ask := &msg.Request{Kind: items.GetName, Args: map[string]any{"path": p}, Actor: "person", Proof: "page button"}
	return answered(s.t)(s.hub.AskAs("pages", items.GetName, ask))
}

// uses gives the se.values of an item by link.
func uses(t *testing.T, it *msg.Item) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	list, _ := it.Fields["se.values"].([]any)
	for _, u := range list {
		m, ok := u.(map[string]any)
		if !ok {
			t.Fatalf("a use is a %T", u)
		}
		out[m["link"].(string)] = m
	}
	return out
}

// V-1 (the card, F63.a, F63.b): a named value shows in two documents.
// serves: F63.a, F63.b
func TestValueShowsInTwoDocuments(t *testing.T) {
	s := newServer(t, valueProject(), false)
	for _, p := range []string{"docs/A.md", "docs/B.md"} {
		it := s.get(p)
		u, ok := uses(t, it)["F12#max-pressure"]
		if !ok {
			t.Errorf("%s: no use of F12#max-pressure in %v", p, it.Fields["se.values"])
			continue
		}
		if u["value"] != 300.0 || u["unit"] != "bar" || u["shown"] != "300 bar" || u["item"] != "docs/F12.md" ||
			u["name"] != "max-pressure" || u["href"] != "docs/F12.md#max-pressure" || u["guess"] != false {
			t.Errorf("%s: the use %v", p, u)
		}
		if f, _ := s.x.Get(p); strings.Contains(f.Body, "300") {
			t.Errorf("%s: the value was copied into the file: %q", p, f.Body)
		}
	}
	if u := uses(t, s.get("docs/B.md"))["F12#start"]; u["value"] != "2026-03-01" || u["shown"] != "2026-03-01" {
		t.Errorf("the date use %v", u)
	}
	if it := s.get("docs/F12.md"); it.Fields["se.values"] != nil || it.Fields["se.shown"] != nil {
		t.Errorf("an item with no uses has derived fields: %v", it.Fields)
	}
	s.noCalls()
}

// V-8 (bless): items/get shows each use as the number, linking to the named value, with the name as title.
func TestShownUseIsTheNumberAsLink(t *testing.T) {
	s := newServer(t, valueProject(), false)
	it := s.get("docs/A.md")
	want := "A holds [300 bar](docs/F12.md#max-pressure \"F12#max-pressure\").\n"
	if it.Fields["se.shown"] != want {
		t.Errorf("se.shown %q, want %q", it.Fields["se.shown"], want)
	}
	if it.Body != "A holds [[F12#max-pressure]].\n" {
		t.Errorf("the body changed: %q", it.Body)
	}
}

// findingsOf gives the index findings of a project, by id.
func findingsOf(t *testing.T, project map[string]string) map[string]msg.Finding {
	t.Helper()
	s := newServer(t, project, false)
	out := map[string]msg.Finding{}
	for _, f := range s.x.Findings() {
		out[f.ID] = f
	}
	return out
}

// V-2 (the card, F63.e): a link to a name that does not exist is one error finding, with its line.
// serves: F63.e
func TestLinkToMissingNameIsAnError(t *testing.T) {
	p := valueProject()
	p["docs/C.md"] = "---\nid: C\n---\nline one\n\nC needs [[F12#min-pressure]] and [[F12#min-pressure]].\n"
	fs := findingsOf(t, p)
	f, ok := fs["itm-011@docs/C.md#F12#min-pressure"]
	if !ok || len(fs) != 1 {
		t.Fatalf("findings %v; want one itm-011", fs)
	}
	q5(t, &f)
	if f.Rule != string(RuleValueMissing) || f.Path != "docs/C.md" || f.Line != 6 ||
		!strings.Contains(f.Cause, "F12 has no value min-pressure") ||
		!strings.Contains(f.Remedy, "name the value in F12") {
		t.Errorf("the finding %+v", f)
	}
}

// V-4: a value name that equals a heading of its item is a clash.
func TestClashWithHeading(t *testing.T) {
	fs := findingsOf(t, map[string]string{
		"docs/F12.md": "---\nid: F12\nvalues:\n  context: 3\n---\n## Context\n",
	})
	f, ok := fs["itm-012@docs/F12.md#context"]
	if !ok || len(fs) != 1 {
		t.Fatalf("findings %v; want one itm-012", fs)
	}
	q5(t, &f)
	if f.Rule != string(RuleValueClash) || f.Path != "docs/F12.md" {
		t.Errorf("the finding %+v", f)
	}
}

// V-5: a bad definition is a finding on the defining item; its good values still show.
func TestBadDefinitionKeepsOthersInItems(t *testing.T) {
	p := map[string]string{
		"docs/F12.md": "---\nid: F12\ntemplate: req\nvalues:\n  Bad Name: 1\n  good: 7 kg\n---\n",
		"docs/A.md":   "---\ntemplate: req\n---\nA uses [[F12#good]].\n",
	}
	fs := findingsOf(t, p)
	f, ok := fs["itm-013@docs/F12.md#Bad Name"]
	if !ok || len(fs) != 1 {
		t.Fatalf("findings %v; want one itm-013", fs)
	}
	q5(t, &f)
	s := newServer(t, p, false)
	if u := uses(t, s.get("docs/A.md"))["F12#good"]; u["shown"] != "7 kg" {
		t.Errorf("the good value: %v", u)
	}
}

// V-6: a put of a derived field is refused; nothing is written.
func TestPutRefusesDerivedField(t *testing.T) {
	s := newServer(t, nil, false)
	ask := &msg.Request{Kind: items.PutName, Args: map[string]any{"path": "docs/findings/x.md", "template": "finding",
		"fields": map[string]any{"se.values": []any{}}}, Actor: "agent"}
	_, err := s.hub.AskAs("learn", items.PutName, ask)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "se.values") {
		t.Errorf("the cause %q", r.Cause)
	}
	if f := s.file("docs/findings/x.md"); f != "" {
		t.Errorf("written: %q", f)
	}
}

// V-7: links to headings, to blocks and to items keep working and give no finding.
func TestHeadingLinksStillWork(t *testing.T) {
	p := valueProject()
	p["docs/D.md"] = "---\ntemplate: req\n---\n[[F12#Context]] [[F12#context]] [[F12]] [[F12#^block1]] [[F12#F12#Context]] [[F12|alias]]\n"
	if fs := findingsOf(t, p); len(fs) != 0 {
		t.Errorf("findings %v; want none", fs)
	}
	s := newServer(t, p, false)
	if it := s.get("docs/D.md"); it.Fields["se.values"] != nil {
		t.Errorf("heading links gave uses: %v", it.Fields["se.values"])
	}
}
