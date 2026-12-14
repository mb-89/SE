package checks

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
)

// The element tests of the monitors (CK1.3). A fake host stands for the hub: it keeps the open set and the sidecar
// of each workspace and pushes them with each ask. A fake repository answers vc/read; any other call fails the test.

// fakeRepo is the version control of one workspace, as vc/read gives it. Every other call is recorded.
type fakeRepo struct {
	head  string
	files map[string]string // the tree at head
	asks  []*msg.Request
	other []string
}

func newRepo(head string, files map[string]string) *fakeRepo {
	if files == nil {
		files = map[string]string{}
	}
	return &fakeRepo{head: head, files: files}
}

// commit moves the head and changes the tree.
func (r *fakeRepo) commit(head string, change map[string]string) {
	r.head = head
	for p, s := range change {
		if s == "" {
			delete(r.files, p)
		} else {
			r.files[p] = s
		}
	}
}

func (r *fakeRepo) Call(name string, ask msg.Message) ([]msg.Message, error) {
	req, ok := ask.(*msg.Request)
	if name != "vc/read" || !ok {
		r.other = append(r.other, name)
		return nil, &msg.Refusal{Cause: "no " + name, Expectation: "vc/read only", Remedy: "none"}
	}
	r.asks = append(r.asks, req)
	op, _ := req.Args["op"].(string)
	fields, body := map[string]any{}, ""
	switch op {
	case "log":
		fields["log"] = []any{map[string]any{"id": r.head, "message": "m", "files": []any{}}}
	case "files":
		var ps []any
		for _, p := range slices.Sorted(mapKeysAny(r.files)) {
			ps = append(ps, p)
		}
		fields["files"] = ps
	case "show":
		p, _ := req.Args["path"].(string)
		s, ok := r.files[p]
		if !ok {
			return nil, &msg.Refusal{Cause: p + " is not at " + r.head, Expectation: "show reads a file the ref holds",
				Remedy: "ask vc/read files"}
		}
		fields["path"], body = p, s
	default:
		return nil, &msg.Refusal{Cause: "op " + op, Expectation: "log, show, files", Remedy: "none"}
	}
	return []msg.Message{&msg.Item{Path: "git:" + op, Template: "vc/" + op, Hash: "0", Fields: fields, Body: body}}, nil
}

func (r *fakeRepo) Write(name string, _ ...msg.Message) error {
	r.other = append(r.other, "write "+name)
	return errors.New("no write")
}
func (r *fakeRepo) Read(name string) (sio.Value, error) {
	r.other = append(r.other, "read "+name)
	return sio.Value{}, errors.New("no read")
}
func (r *fakeRepo) Watch(name string, _ func(sio.Value)) (func(), error) {
	r.other = append(r.other, "watch "+name)
	return nil, errors.New("no watch")
}
func (r *fakeRepo) Answer(name string, _ func(msg.Message) ([]msg.Message, error)) (func(), error) {
	r.other = append(r.other, "answer "+name)
	return nil, errors.New("no answer")
}

func mapKeysAny[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// host is the fake hub: per workspace the open set, the sidecar and the count of writes.
type host struct {
	open   map[string][]msg.Finding
	side   map[string]Sidecar
	writes map[string]int
}

func newHost() *host {
	return &host{open: map[string][]msg.Finding{}, side: map[string]Sidecar{}, writes: map[string]int{}}
}

// ask pushes the inputs with the workspace's open set and sidecar, and keeps what comes back.
func (h *host) ask(ws string, in Inputs) Outputs {
	in.Open = h.open[ws]
	out, side := Run(in, h.side[ws])
	h.side[ws] = side
	if out.Write {
		h.open[ws] = out.Findings
		h.writes[ws]++
	}
	return out
}

// item gives a changed item with a template, as items/changed holds it.
func changedItem(p, body string) msg.Item {
	sum := sha256.Sum256([]byte(body))
	return msg.Item{Stamp: msg.Stamp{Type: "item", V: 1}, Path: p, Template: "note/1",
		Hash: hex.EncodeToString(sum[:6]), Fields: map[string]any{"id": "X"}, Body: body}
}

// gone gives the item of a deleted file.
func gone(p string) msg.Item {
	return msg.Item{Stamp: msg.Stamp{Type: "item", V: 1}, Path: p, Template: "note/1", Hash: "gone",
		Fields: map[string]any{"gone": true}}
}

// planBody is a plan whose line 14 links a file that is not there.
func planBody(link string) string {
	var lines []string
	for i := 1; i < 14; i++ {
		lines = append(lines, fmt.Sprintf("Line %d.", i))
	}
	return strings.Join(append(lines, "See [the requirement]("+link+")."), "\n") + "\n"
}

// byRule gives the ids of the findings of rule.
func byRule(fs []msg.Finding, rule string) []string {
	var out []string
	for _, f := range fs {
		if f.Rule == rule {
			out = append(out, f.ID)
		}
	}
	return out
}

func find(fs []msg.Finding, id string) (msg.Finding, bool) {
	for _, f := range fs {
		if f.ID == id {
			return f, true
		}
	}
	return msg.Finding{}, false
}

// O-1 (the card): a seeded breach is in the output of the ask that carries the change; no call but vc/read.
func TestSeededBreachReportedWithoutATurn(t *testing.T) {
	r := newRepo("c1", map[string]string{"docs/F12.md": "# F12\n"})
	h := newHost()
	out := h.ask("w", Inputs{Port: r, Changed: []msg.Item{changedItem("docs/plan.md", planBody("F99.md"))}})
	f, ok := find(out.Findings, "doc-001@docs/plan.md:14")
	if !out.Write || !ok {
		t.Fatalf("no doc-001@docs/plan.md:14 in %v (write %v)", findingIDs(out.Findings), out.Write)
	}
	if err := f.Check(); err != nil || f.Severity != "warning" || f.Expectation == "" || f.Link != "se help doc-001" {
		t.Errorf("the finding %+v: %v", f, err)
	}
	if len(r.other) > 0 {
		t.Errorf("calls besides vc/read: %v", r.other)
	}
}

// O-2: the next change with the link fixed removes the finding.
func TestFixRemovesFinding(t *testing.T) {
	r := newRepo("c1", map[string]string{"docs/F12.md": "# F12\n"})
	h := newHost()
	h.ask("w", Inputs{Port: r, Changed: []msg.Item{changedItem("docs/plan.md", planBody("F99.md"))}})
	out := h.ask("w", Inputs{Port: r, Changed: []msg.Item{changedItem("docs/plan.md", planBody("F12.md"))}})
	if !out.Write || len(byRule(out.Findings, "doc-001")) != 0 {
		t.Fatalf("after the fix: write %v, %v", out.Write, findingIDs(out.Findings))
	}
}

// O-3: the findings of a deleted item go.
func TestDeletedItemDropsItsFindings(t *testing.T) {
	r := newRepo("c1", nil)
	h := newHost()
	h.ask("w", Inputs{Port: r, Changed: []msg.Item{changedItem("docs/plan.md", planBody("F99.md")),
		changedItem("docs/other.md", planBody("F98.md"))}})
	out := h.ask("w", Inputs{Port: r, Changed: []msg.Item{gone("docs/plan.md")}})
	if got := byRule(out.Findings, "doc-001"); !out.Write || !reflect.DeepEqual(got, []string{"doc-001@docs/other.md:14"}) {
		t.Fatalf("after the delete: write %v, %v", out.Write, got)
	}
}

// counter is a tree rule that counts its runs.
func counter(n *int) Rule {
	return Rule{ID: "test.tree", Severity: "warning", Expectation: "the test tree rule runs once per head", Tree: true,
		Find: func(Ctx, Doc) []Hit { *n++; return []Hit{{Cause: "ran", Remedy: "none"}} }}
}

// O-4: a new head runs the tree rules once; the same head does not. des-004 reads the committed contracts.
func TestTreeRuleOnNewHead(t *testing.T) {
	r := newRepo("c1", map[string]string{"a/contracts.json": `{"contracts": {"C1": {"users": []}}}`})
	h := newHost()
	n := 0
	rules := append(Rules(), counter(&n))
	out := h.ask("w", Inputs{Port: r, rules: rules})
	if n != 1 || len(byRule(out.Findings, "des-004")) != 1 || h.side["w"].Head != "c1" {
		t.Fatalf("first head: runs %d, %v, sidecar %+v", n, findingIDs(out.Findings), h.side["w"])
	}
	h.ask("w", Inputs{Port: r, rules: rules})
	h.ask("w", Inputs{Port: r, rules: rules, Changed: []msg.Item{changedItem("docs/a.md", "# A\n")}})
	if n != 1 {
		t.Fatalf("the same head ran the tree rules %d times", n)
	}
	r.commit("c2", map[string]string{"a/contracts.json": `{"contracts": {"C1": {"users": ["E2"]}}}`})
	out = h.ask("w", Inputs{Port: r, rules: rules})
	if n != 2 || len(byRule(out.Findings, "des-004")) != 0 || !out.Write {
		t.Fatalf("new head: runs %d, %v", n, findingIDs(out.Findings))
	}
}

// O-5: a rule that fails gives one critical finding; the other rules still report.
func TestRuleFailureIsCritical(t *testing.T) {
	boom := Rule{ID: "test.boom", Severity: "error", Expectation: "never fails",
		Reads: func(string) bool { return true }, Find: func(Ctx, Doc) []Hit { panic("boom") }}
	r := newRepo("c1", nil)
	h := newHost()
	out := h.ask("w", Inputs{Port: r, rules: append(Rules(), boom),
		Changed: []msg.Item{changedItem("docs/plan.md", planBody("F99.md")), changedItem("docs/b.md", "# B\n")}})
	f, ok := find(out.Findings, "checks.monitor@test.boom")
	if !ok || f.Severity != "critical" || !strings.Contains(f.Cause, "boom") || f.Check() != nil {
		t.Fatalf("no critical of the failing rule: %v", findingIDs(out.Findings))
	}
	if len(byRule(out.Findings, "checks.monitor")) != 1 || len(byRule(out.Findings, "doc-001")) != 1 {
		t.Fatalf("want one critical and the link finding: %v", findingIDs(out.Findings))
	}
}

// O-6: an ask that changes nothing writes nothing.
func TestNoChangeNoWrite(t *testing.T) {
	r := newRepo("c1", nil)
	h := newHost()
	in := Inputs{Port: r, Changed: []msg.Item{changedItem("docs/plan.md", planBody("F99.md"))}}
	if out := h.ask("w", in); !out.Write {
		t.Fatal("the first ask wrote nothing")
	}
	if out := h.ask("w", in); out.Write {
		t.Fatalf("the same ask wrote again: %v", findingIDs(out.Findings))
	}
	if h.writes["w"] != 1 {
		t.Fatalf("%d writes", h.writes["w"])
	}
}

// O-7: the level of settings/effective applies; off drops the rule.
func TestLevelFromSettings(t *testing.T) {
	ch := []msg.Item{changedItem("docs/plan.md", planBody("F99.md"))}
	set := func(v string) []msg.Settings {
		return []msg.Settings{{Stamp: msg.Stamp{Type: "settings", V: 1}, Key: "finding.doc-001", Value: v, Origin: "session", By: "person"}}
	}
	out, _ := Run(Inputs{Port: newRepo("c1", nil), Changed: ch, Settings: set("error")}, Sidecar{})
	if f, ok := find(out.Findings, "doc-001@docs/plan.md:14"); !ok || f.Severity != "error" {
		t.Fatalf("error: %+v", f)
	}
	out, _ = Run(Inputs{Port: newRepo("c1", nil), Changed: ch, Settings: set("off")}, Sidecar{})
	if got := byRule(out.Findings, "doc-001"); len(got) != 0 {
		t.Fatalf("off: %v", got)
	}
}

// O-8 (DEC-U46): the same changes with the module restarted between them give equal outputs: all that the
// monitor keeps is what the hub holds. The tree rule does not run twice for one head.
func TestSameFindingsAfterRestart(t *testing.T) {
	first := []msg.Item{changedItem("docs/plan.md", planBody("F99.md"))}
	second := []msg.Item{changedItem("docs/b.md", planBody("F97.md"))}
	n1, n2 := 0, 0
	r1 := newRepo("c1", map[string]string{"a/contracts.json": `{"contracts": {"C1": {"users": []}}}`})
	h1 := newHost()
	h1.ask("w", Inputs{Port: r1, Changed: first, rules: append(Rules(), counter(&n1))})
	a := h1.ask("w", Inputs{Port: r1, Changed: second, rules: append(Rules(), counter(&n1))})

	r2 := newRepo("c1", map[string]string{"a/contracts.json": `{"contracts": {"C1": {"users": []}}}`})
	h2 := newHost()
	h2.ask("w", Inputs{Port: r2, Changed: first, rules: append(Rules(), counter(&n2))})
	h3 := newHost() // the restart: only what the hub holds goes over
	h3.open["w"], h3.side["w"] = h2.open["w"], h2.side["w"]
	b := h3.ask("w", Inputs{Port: r2, Changed: second, rules: append(Rules(), counter(&n2))})
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("after a restart:\n%v\nwant\n%v", findingIDs(b.Findings), findingIDs(a.Findings))
	}
	if n1 != 1 || n2 != 1 {
		t.Fatalf("tree runs %d and %d; want 1 each", n1, n2)
	}
}

// O-9: two workspaces in turn each get only their own findings.
func TestTwoWorkspacesDoNotMix(t *testing.T) {
	ra := newRepo("a1", map[string]string{"a/contracts.json": `{"contracts": {"CA": {"users": []}}}`})
	rb := newRepo("b1", nil)
	h := newHost()
	h.ask("a", Inputs{Port: ra, Changed: []msg.Item{changedItem("docs/a.md", planBody("A9.md"))}})
	h.ask("b", Inputs{Port: rb, Changed: []msg.Item{changedItem("docs/b.md", planBody("B9.md"))}})
	h.ask("a", Inputs{Port: ra})
	for ws, want := range map[string][]string{"a": {"des-004@a/contracts.json:1", "doc-001@docs/a.md:14"},
		"b": {"doc-001@docs/b.md:14"}} {
		var got []string
		for _, f := range h.open[ws] {
			if f.Rule == "doc-001" || f.Rule == "des-004" {
				got = append(got, f.ID)
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("workspace %s: %v; want %v", ws, got, want)
		}
	}
}

// ported is a repository where each of the nine ported rules has one break.
func ported() (*fakeRepo, []msg.Item) {
	r := newRepo("c1", map[string]string{
		"a/contracts.json": `{"contracts": {"C1": {"users": [], "uses": ["a"], "errors": []}}}`,
		"se.toml":          "name = \"x\"\n",
		"modules.toml": "format = \"modules/1\"\n\n[[module]]\nname = \"gitio\"\nfolder = \"gitio\"\nio = true\n" +
			"suite = \"gitio/g_test.go\"\nblocks = [\"net/http\"]\n",
		"gitio/g.go": "// traces: gitio\npackage gitio\n",
		"s/s.go":     "// traces: gitio\npackage s\nimport \"net/http\"\n",
		"src/b.go":   "package src\n",
		"process/model.toml": "format = \"process/1\"\n\n[[step]]\nid = \"a\"\nname = \"A\"\ninputs = []\nowns = [\"n/\"]\n" +
			"gate = false\nrepeatable = false\nrenamed_from = []\ntemplate = \"note\"\n",
		"templates/note.md": "# Note\n\n## Goal\n\n## Result\n",
	})
	return r, []msg.Item{
		changedItem("docs/plan.md", planBody("F99.md")),
		changedItem("docs/long.md", "This text leverages the tool.\n"),
		changedItem("n/x.md", "# Note\n\n## Goal\n"),
	}
}

// O-10 (B1): each ported rule reports on its planted sample, in the one shape.
func TestEveryPortedRuleReports(t *testing.T) {
	r, ch := ported()
	out, _ := Run(Inputs{Port: r, Changed: ch, ResultsKnown: true}, Sidecar{})
	seen := map[string]bool{}
	for _, f := range out.Findings {
		seen[f.Rule] = true
		if err := f.Check(); err != nil {
			t.Errorf("%s: %v", f.ID, err)
		}
		if f.Rule == "checks.monitor" {
			t.Errorf("a rule failed: %+v", f)
		}
	}
	for _, rule := range []string{"des-004", "se-002", "doc-001", "doc-003", "tpl-001", "mod-001", "tst-002",
		"tst-003", "trc-001"} {
		if !seen[rule] {
			t.Errorf("no finding of %s in %v", rule, findingIDs(out.Findings))
		}
		if !slices.ContainsFunc(Rules(), func(r Rule) bool { return r.ID == rule }) {
			t.Errorf("%s is not in Rules()", rule)
		}
	}
}

// O-11 (B2): the old settings of the ported rules are gone; each rule of the list has finding.<rule>.
func TestOldPathIsGone(t *testing.T) {
	s := Settings()
	for _, r := range Rules() {
		for _, id := range r.reports() {
			if _, ok := s["rule."+id+".level"]; ok {
				t.Errorf("rule.%s.level is still a setting", id)
			}
			if _, ok := s["finding."+id]; !ok {
				t.Errorf("finding.%s is not a setting", id)
			}
		}
	}
}

func findingIDs(fs []msg.Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.ID)
	}
	return out
}

// O-12 (B3): se check runs the same rule list: the same file gives the same finding as the monitor.
func TestCheckCommandUsesTheRuleList(t *testing.T) {
	body := planBody("F99.md")
	x := ruleWorld(t, map[string]string{"docs/plan.md": body})
	found, _, err := Paths(x, "", []string{"docs/plan.md"})
	if err != nil {
		t.Fatal(err)
	}
	out, _ := Run(Inputs{Port: newRepo("c1", nil), Changed: []msg.Item{changedItem("docs/plan.md", body)}}, Sidecar{})
	m, ok := find(out.Findings, "doc-001@docs/plan.md:14")
	if !ok {
		t.Fatalf("the monitor: %v", findingIDs(out.Findings))
	}
	i := slices.IndexFunc(found, func(f Finding) bool { return f.Rule == "doc-001" })
	if i < 0 || found[i].Line != 14 || found[i].Cause != m.Cause || found[i].Remedy != m.Remedy || found[i].Severity != m.Severity {
		t.Fatalf("se check: %+v; the monitor: %+v", found, m)
	}
}
