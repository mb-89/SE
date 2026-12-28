package items

import (
	"slices"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
)

const badYAMLFixture = "finding/bad-yaml-in-f12.yaml"

// findingRig is the rig of IT1.2 whose watcher reports the index findings.
func findingRig(t *testing.T, w *world) *rig {
	t.Helper()
	x, _ := w.start()
	return watchWith(t, w, x, NewReporter(w.port))
}

// findings gives the value of findings/items as pages reads it, by id.
func (r *rig) findings() (map[string]*msg.Finding, bool) {
	r.t.Helper()
	v := r.changedOf(FindingsName)
	out := map[string]*msg.Finding{}
	for _, m := range v.Messages {
		f, ok := m.(*msg.Finding)
		if !ok {
			r.t.Fatalf("findings/items holds a %T", m)
		}
		if _, dup := out[f.ID]; dup {
			r.t.Errorf("two findings with the id %s", f.ID)
		}
		out[f.ID] = f
	}
	return out, v.Provided
}

func (r *rig) changedOf(name string) (v struct {
	Messages []msg.Message
	Provided bool
	Unknown  bool
}) {
	r.t.Helper()
	reader, err := r.bus.Port("pages") // a reader of findings/items in the wiring
	if err != nil {
		r.t.Fatal(err)
	}
	got, err := reader.Read(name)
	if err != nil {
		r.t.Fatal(err)
	}
	v.Messages, v.Provided, v.Unknown = got.Messages, got.Provided, got.Unknown
	return v
}

func ids(fs map[string]*msg.Finding) []string {
	return slices.Sorted(func(yield func(string) bool) {
		for k := range fs {
			if !yield(k) {
				return
			}
		}
	})
}

// q5 checks a finding's four parts and its invariant (#Finding).
func q5(t *testing.T, f *msg.Finding) {
	t.Helper()
	if err := kit.Check(t, f); err != nil {
		t.Errorf("%s: %v", f.ID, err)
	}
	if f.Cause == "" || f.Expectation == "" || f.Remedy == "" || f.Link == "" || f.Severity != "error" {
		t.Errorf("%s: %+v; want an error with cause, expectation, remedy and link (Q5)", f.ID, f)
	}
}

// F1: contract findings/items "Writes example 'bad YAML in F12'".
func TestContractFindingsItemsBadYAML(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/requirements/F12.md", "---\nid: F12\ntitle: [unclosed\n---\nBody.\n")
	w.seed("docs/requirements/F13.md", item("F13", "Fine", ""))
	w.commit()
	r := findingRig(t, w)
	fs, ok := r.findings()
	id := "itm-003@docs/requirements/F12.md"
	if !ok || !slices.Equal(ids(fs), []string{id}) {
		t.Fatalf("findings/items: provided %v, %v; want %s", ok, ids(fs), id)
	}
	f := fs[id]
	if f.Rule != RuleUnreadable || f.Path != "docs/requirements/F12.md" || !strings.Contains(f.Cause, "YAML") {
		t.Errorf("the finding: %+v", f)
	}
	q5(t, f)
	kit.Sends(t, f, badYAMLFixture)
}

// F2: contract findings/items "Writes the default": unknown before the first report, the empty set after one on
// a clean project.
func TestContractFindingsItemsDefault(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", "See [[F13]]."))
	w.seed("docs/F13.md", item("F13", "Two", ""))
	w.commit()
	x, _ := w.start()
	before := watchOn(t, w, x) // a watcher with no reporter writes no finding
	if v := before.changedOf(FindingsName); v.Provided || !v.Unknown {
		t.Errorf("findings/items before a report: provided %v, unknown %v; want the default #Unknown", v.Provided,
			v.Unknown)
	}
	r := watchWith(t, w, x, NewReporter(w.port))
	if fs, ok := r.findings(); !ok || len(fs) != 0 {
		t.Errorf("findings/items of a clean project: provided %v, %v; want the empty set", ok, ids(fs))
	}
}

// A link in code is an example of a link: it reaches no item, and it is no finding. The text around it is read.
func TestNoLinkInCode(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", item("A", "A", strings.Join([]string{"The form is `[[one]]`, or ``[[two]]`` [[gone]].", "", "```json",
		`{"cause": "link [[three]] names no item"}`, "```", "", "~~~~", "[[four]]", "~~~", "[[five]]", "~~~~", "", "> ```", "> [[six]]", "> ```",
		"", "[[also-gone]]"}, "\n")))
	w.commit()
	r := findingRig(t, w)
	fs, _ := r.findings()
	if want := []string{"itm-001@docs/a.md#also-gone", "itm-001@docs/a.md#gone"}; !slices.Equal(ids(fs), want) {
		t.Errorf("findings/items: %v; want %v", ids(fs), want)
	}
}

// A link that starts with ./ or ../ counts from the folder of its page, as Obsidian and each viewer of Markdown read it.
func TestALinkFromTheFolderOfItsPage(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/list.md", item("L", "L", "[[../ch1/kickoff/kickoff|Kickoff ../ 1]] [[./b]] [[../b]] [[../../b]]"))
	w.seed("docs/b.md", item("B2", "B", ""))
	w.seed("ch1/kickoff/kickoff.md", item("K", "K", ""))
	w.commit()
	r := findingRig(t, w)
	fs, _ := r.findings()
	if want := []string{"itm-001@docs/list.md#../b"}; !slices.Equal(ids(fs), want) {
		t.Errorf("findings/items: %v; want %v", ids(fs), want)
	}
}

// A tool reads the front matter in its own folder by its own rule: Claude Code takes a description with a colon.
func TestTheFrontMatterOfATool(t *testing.T) {
	const head = "---\nname: a\ndescription: The agent: it keeps the loop running.\n---\nBody.\n"
	w := newWorld(t)
	w.seed(".claude/agents/a.md", head)
	w.seed("docs/a.md", head)
	w.commit()
	r := findingRig(t, w)
	fs, _ := r.findings()
	if want := []string{"itm-003@docs/a.md"}; !slices.Equal(ids(fs), want) {
		t.Errorf("findings/items: %v; want %v", ids(fs), want)
	}
}

// F3: contract findings/items "Writes within the invariant".
func TestContractFindingsItemsInvariant(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", item("A", "A", "[[gone]] and [[gone]] and [[also-gone|text]] and [[c]]"))
	w.seed("docs/c.md", item("C1", "C", ""))
	w.seed("docs/sub/c.md", item("C2", "C", ""))
	w.seed("docs/bad.md", "---\n: : :\n---\n")
	w.commit()
	r := findingRig(t, w)
	fs, _ := r.findings()
	if len(fs) != 4 {
		t.Errorf("findings/items: %v; want 4 (two missing targets, one ambiguous, one unreadable)", ids(fs))
	}
	for _, f := range fs {
		q5(t, f)
		kit.Sends(t, f, badYAMLFixture)
	}
}

// F4 (the card, F31.e): a link to a deleted item gives an error finding; the item back, the finding goes.
func TestLinkToADeletedItem(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", "See [[F13]]."))
	w.seed("docs/F14.md", item("F14", "Three", "Also [[docs/F13]]."))
	w.seed("docs/F13.md", item("F13", "Two", ""))
	w.commit()
	r := findingRig(t, w)
	if fs, ok := r.findings(); !ok || len(fs) != 0 {
		t.Fatalf("findings/items before the delete: %v", ids(fs))
	}
	w.tree.Delete("docs/F13.md")
	r.src.Remove("docs/F13.md")
	r.burst()
	fs, _ := r.findings()
	want := []string{"itm-001@docs/F12.md#F13", "itm-001@docs/F14.md#docs/F13"}
	if !slices.Equal(ids(fs), want) {
		t.Fatalf("findings/items after the delete: %v; want %v", ids(fs), want)
	}
	f := fs[want[0]]
	if f.Rule != RuleLinkMissing || f.Path != "docs/F12.md" || !strings.Contains(f.Cause, "[[F13]]") ||
		!strings.Contains(f.Remedy, "F13") {
		t.Errorf("the finding: %+v", f)
	}
	q5(t, f)
	r.seed("docs/F13.md", item("F13", "Two", ""))
	r.src.Write("docs/F13.md")
	r.burst()
	if fs, _ := r.findings(); len(fs) != 0 {
		t.Errorf("findings/items after the item is back: %v; want none", ids(fs))
	}
}

// F5: a link by a file name that two files have gives items.link-ambiguous, which names both files.
func TestAmbiguousLink(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", item("A", "A", "See [[c]]."))
	w.seed("docs/c.md", item("C1", "C", ""))
	w.seed("docs/sub/c.md", item("C2", "C", ""))
	w.commit()
	r := findingRig(t, w)
	fs, _ := r.findings()
	f := fs["itm-002@docs/a.md#c"]
	if f == nil {
		t.Fatalf("findings/items: %v; want itm-002@docs/a.md#c", ids(fs))
	}
	if f.Rule != RuleLinkAmbiguous || !strings.Contains(f.Cause, "docs/c.md") || !strings.Contains(f.Cause, "docs/sub/c.md") {
		t.Errorf("the finding: %+v; want the rule and both files in the cause", f)
	}
	if len(fs) != 1 {
		t.Errorf("findings/items: %v; want only the ambiguous link", ids(fs))
	}
	q5(t, f)
}

// F6: put findings and index findings are in one value; each change keeps the other part.
func TestPutAndIndexFindingsTogether(t *testing.T) {
	w := newWorldWith(t, files.Owners(resolve.BuiltinTable().Items))
	w.seed("docs/review/gate-6.md", "---\nid: gate-6\ntemplate: review\n---\nSee [[F99]].\n")
	w.seed("docs/F12.md", "---\nid: F12\n---\nSee [[F13]].\n") // no template: not checked
	w.seed("docs/F13.md", "---\nid: F13\n---\n")
	w.commit()
	x, _ := w.start()
	rep := NewReporter(w.port)
	rep.Templates(reviewTemplates(t))
	r := watchWith(t, w, x, rep)
	s := NewServer(x, w.tree)
	s.Report(rep)
	missing := "itm-001@docs/review/gate-6.md#F99"
	put := func(answer string) {
		t.Helper()
		ask := &msg.Request{Kind: PutName, Args: map[string]any{"path": "docs/review/gate-6.md", "template": "review",
			"fields": map[string]any{"F12": answer}}, Actor: "person", Proof: "page button", Session: "s-41"}
		ask.Source = "pages"
		if _, err := s.Ask(ask); err != nil {
			t.Fatalf("put: %v", err)
		}
	}
	put("maybe")
	fs, _ := r.findings()
	if want := []string{missing, "itm-005@docs/review/gate-6.md#F12"}; !slices.Equal(ids(fs), want) {
		t.Errorf("after a put that the template does not allow: %v; want %v", ids(fs), want)
	}
	// A burst (a delete) keeps the put finding.
	w.tree.Delete("docs/F13.md")
	r.src.Remove("docs/F13.md")
	r.burst()
	fs, _ = r.findings()
	want := []string{"itm-001@docs/F12.md#F13", missing, "itm-005@docs/review/gate-6.md#F12"}
	if !slices.Equal(ids(fs), want) {
		t.Errorf("after a delete: %v; want %v", ids(fs), want)
	}
	// An allowed answer clears the put finding and keeps the link findings.
	put("yes")
	fs, _ = r.findings()
	if want := want[:2]; !slices.Equal(ids(fs), want) {
		t.Errorf("after an allowed answer: %v; want %v", ids(fs), want)
	}
}

// F7: a second report with no change computes nothing and writes nothing.
func TestReportOncePerChange(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", "See [[gone]]."))
	w.commit()
	x, _ := w.start()
	rep := NewReporter(w.port)
	if err := rep.Index(x); err != nil {
		t.Fatal(err)
	}
	writes := rep.Writes()
	x.mu.RLock()
	k, kept := x.states[stateFindings]
	x.mu.RUnlock()
	if !kept || k.gen != x.generation() {
		t.Errorf("the index findings are not kept for this generation: %v %+v", kept, k)
	}
	if err := rep.Index(x); err != nil {
		t.Fatal(err)
	}
	if rep.Writes() != writes {
		t.Errorf("a second report with no change: %d writes; want none", rep.Writes()-writes)
	}
	if got := IndexFindings(x); len(got) != 1 || got[0].ID != "itm-001@docs/F12.md#gone" {
		t.Errorf("IndexFindings: %+v", got)
	}
}
