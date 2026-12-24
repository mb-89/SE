package items

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// server is the Items element under test: the instance items on the test hub, on a files fake whose owner table
// is the owner rule of items/put.
type server struct {
	t    *testing.T
	hub  *hubkit.Hub
	tree *files.Fake
	x    *Index
	s    *Server
}

// newServer gives the element over the project files (path to text) and says whether it checks items against the review template.
func newServer(t *testing.T, project map[string]string, review bool) *server {
	t.Helper()
	return newServerOn(t, files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Items), Local: resolve.BuiltinTable().Local, Repo: "/r"}), project, review)
}

func newServerOn(t *testing.T, tree *files.Fake, project map[string]string, review bool) *server {
	t.Helper()
	var es []Entry
	for p, text := range project {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
		es = append(es, parse(p, []byte(text)))
	}
	x := fromEntries(es)
	h := hubkit.New(t, "items")
	s := NewServer(x, tree)
	if review {
		rep := NewReporter(h.Port())
		withTemplate(t, rep, "review", reviewSrc)
		s.Report(rep)
	}
	stop, err := s.Serve(h.Port())
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return &server{t: t, hub: h, tree: tree, x: x, s: s}
}

// contract gives the ask of an example or an error case of a request in contracts.cue.
func contract(t *testing.T, name, part, example string) *msg.Request {
	t.Helper()
	var c struct {
		Requests map[string]map[string]json.RawMessage `json:"requests"`
	}
	if err := json.Unmarshal(hubkit.ContractsJSON(t), &c); err != nil {
		t.Fatal(err)
	}
	var cases map[string]struct {
		Ask json.RawMessage `json:"ask"`
	}
	if err := json.Unmarshal(c.Requests[name][part], &cases); err != nil {
		t.Fatalf("contracts.cue %s %s: %v", name, part, err)
	}
	raw := cases[example].Ask
	if raw == nil {
		t.Fatalf("contracts.cue has no %s %s %q", name, part, example)
	}
	m, err := msg.Decode(raw)
	if err != nil {
		t.Fatalf("the ask of %s %q: %v", name, example, err)
	}
	return m.(*msg.Request)
}

// answered checks that an answer is one item that meets #Item, and gives it.
func answered(t *testing.T) func(ms []msg.Message, err error) *msg.Item {
	return func(ms []msg.Message, err error) *msg.Item {
		t.Helper()
		if err != nil {
			t.Fatalf("the answer: %v", err)
		}
		if len(ms) != 1 {
			t.Fatalf("the answer has %d messages, want one item", len(ms))
		}
		it, ok := ms[0].(*msg.Item)
		if !ok {
			t.Fatalf("the answer is a %s, want an item", msg.NameOf(ms[0]))
		}
		kit.Sends(t, it, "item/a-hand-edit-of-f12.yaml")
		if it.Path == "" || it.Hash == "" || it.Fields == nil {
			t.Errorf("the item does not meet #Item: %+v", it)
		}
		return it
	}
}

// noCalls fails when the element made a call: the examples script none.
func (s *server) noCalls() {
	s.t.Helper()
	if m := s.hub.Made(); len(m) > 0 {
		s.t.Errorf("the element made calls, the example scripts none: %+v", m)
	}
	s.hub.Done()
}

func (s *server) file(p string) string {
	s.t.Helper()
	b, err := s.tree.Read(p)
	if err != nil {
		return ""
	}
	return string(b)
}

// G1 to G4: items/get answers each example from the index.
func TestContractItemsGetAnswersExamples(t *testing.T) {
	for _, ex := range []string{"open WP-12", "the design input of WP-12", "open WP-14", "the review of gate 6"} {
		t.Run(ex, func(t *testing.T) {
			ask := contract(t, "items/get", "examples", ex)
			p := ask.Args["path"].(string)
			name := strings.TrimSuffix(p[strings.LastIndex(p, "/")+1:], ".md")
			s := newServer(t, map[string]string{
				p:                 "---\nid: " + name + "\ntemplate: package\n---\nThe text of " + name + ".\n",
				"docs/other/X.md": "---\nid: X\n---\nother\n",
			}, false)
			it := answered(t)(s.hub.AskAs("pages", "items/get", ask))
			if it.Path != p || it.Template != "package" || it.Fields["id"] != name ||
				it.Body != "The text of "+name+".\n" {
				t.Errorf("the item: %+v", it)
			}
			if h, _ := s.x.Hash(p); it.Hash != h {
				t.Errorf("the hash %s, the index has %s", it.Hash, h)
			}
			s.noCalls()
		})
	}
}

// G5 and P4: an ask with v: 2 is refused with Q5; nothing is written.
func TestContractItemsRefuseNewer(t *testing.T) {
	s := newServer(t, map[string]string{"docs/packages/WP-12.md": "---\nid: WP-12\n---\n"}, false)
	for _, c := range []struct{ name, part, ex string }{
		{"items/get", "examples", "open WP-12"},
		{"items/put", "examples", "a field report without an issue"},
	} {
		ask := contract(t, c.name, c.part, c.ex)
		data, err := msg.Encode(ask)
		if err != nil {
			t.Fatal(err)
		}
		var raw map[string]any
		_ = json.Unmarshal(data, &raw)
		raw["v"] = msg.Version("request") + 1
		data, _ = json.Marshal(raw)
		_, err = s.s.Raw(data)
		if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Remedy, "update se") {
			t.Errorf("%s: the remedy %q", c.name, r.Remedy)
		}
	}
	if f := s.file("docs/findings/field-report-WP-12.md"); f != "" {
		t.Errorf("a newer put was written: %q", f)
	}
	s.noCalls()
}

// G6: a path that is no item is refused.
func TestItemsGetMissing(t *testing.T) {
	s := newServer(t, nil, false)
	ask := &msg.Request{Kind: "items/get", Args: map[string]any{"path": "docs/packages/WP-99.md"}, Actor: "person",
		Proof: "page button"}
	_, err := s.hub.AskAs("pages", "items/get", ask)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "docs/packages/WP-99.md") {
		t.Errorf("the cause %q names no path", r.Cause)
	}
	for _, args := range []map[string]any{{}, {"path": 3}, {"path": "a.md", "ref": "HEAD"}} {
		_, err := s.hub.AskAs("pages", "items/get", &msg.Request{Kind: "items/get", Args: args, Actor: "person"})
		kit.Refused(t, err)
	}
}

// P1: example "a field report without an issue".
func TestContractItemsPutFieldReport(t *testing.T) {
	s := newServer(t, nil, false)
	ask := contract(t, "items/put", "examples", "a field report without an issue")
	it := answered(t)(s.hub.AskAs("learn", "items/put", ask))
	p := "docs/findings/field-report-WP-12.md"
	if it.Path != p || !strings.HasPrefix(it.Template, "finding") || it.Fields["package"] != "WP-12" ||
		it.Body != "the rig needs a second sensor\n" {
		t.Errorf("the item: %+v", it)
	}
	want := "---\npackage: WP-12\ntemplate: finding\n---\nthe rig needs a second sensor\n"
	if f := s.file(p); f != want {
		t.Errorf("the file:\n%s\nwant:\n%s", f, want)
	}
	if e, ok := s.x.Get(p); !ok || e.Hash != it.Hash || e.Template != "finding" {
		t.Errorf("the index: %+v, %v", e, ok)
	}
	s.noCalls()
}

// P2, the card: a write by a non-owner is refused with the contract's text, and nothing is written.
func TestContractItemsPutRefusesNonOwner(t *testing.T) {
	s := newServer(t, map[string]string{"docs/requirements/F12.md": "---\nid: F12\n---\nCold start.\n"}, false)
	before := s.file("docs/requirements/F12.md")
	ask := contract(t, "items/put", "errors", "a path the caller does not own")
	_, err := s.hub.AskAs("learn", "items/put", ask)
	if r := kit.Refused(t, err); r != nil {
		if r.Cause != "learn does not own docs/requirements/F12.md" ||
			r.Expectation != "a caller writes only the paths it owns" ||
			r.Remedy != "write the field report under docs/findings/" {
			t.Errorf("the refusal is not the contract's: %+v", r)
		}
	}
	if s.file("docs/requirements/F12.md") != before {
		t.Error("the refused put changed the file")
	}
	s.noCalls()

	put := func(fields map[string]any, args ...any) *msg.Request {
		a := map[string]any{"template": "t", "fields": fields}
		for i := 0; i+1 < len(args); i += 2 {
			a[args[i].(string)] = args[i+1]
		}
		return &msg.Request{Kind: "items/put", Args: a, Actor: "worker", Session: "w-12"}
	}
	for _, c := range []struct {
		name, caller string
		ask          *msg.Request
	}{
		{"benchmark in docs", "benchmark", put(map[string]any{}, "path", "docs/plan.md")},
		{"process in findings", "process", put(map[string]any{}, "path", "docs/findings/a.md")},
		{"process in retro", "process", put(map[string]any{}, "path", ".se/retros/r.md")},
		{"process outside docs", "process", put(map[string]any{}, "path", "src/a.md")},
		{"learn out by dots", "learn", put(map[string]any{}, "path", "docs/findings/../requirements/F12.md")},
		{"learn absolute", "learn", put(map[string]any{}, "path", "/r/docs/findings/a.md")},
		{"not Markdown", "learn", put(map[string]any{}, "path", "docs/findings/a.txt")},
		{"pages with a body", "pages", put(map[string]any{"F12": "yes"}, "path", "docs/review/gate-6.md", "body", "x", "was", "")},
		{"pages without what it read", "pages", put(map[string]any{"F12": "yes"}, "path", "docs/review/gate-6.md")},
		{"a file that is not there now", "learn", put(map[string]any{}, "path", "docs/findings/a.md", "was", "b1")},
		{"a file that is there now", "pages", put(map[string]any{}, "path", "docs/requirements/F12.md", "was", "")},
		{"no fields", "learn", &msg.Request{Kind: "items/put", Args: map[string]any{"path": "docs/findings/a.md",
			"template": "t"}, Actor: "worker"}},
		{"an unknown arg", "learn", put(map[string]any{}, "path", "docs/findings/a.md", "owner", "process")},
		{"no writer", "items", put(map[string]any{}, "path", "docs/findings/a.md")},
	} {
		t.Run(c.name, func(t *testing.T) {
			var err error
			if c.caller == "items" {
				// The instance itself is no writer of items/put: its own ask comes through Raw.
				data, _ := msg.Encode(&msg.Request{Source: "items", Kind: c.ask.Kind,
					Args: c.ask.Args, Actor: c.ask.Actor})
				_, err = s.s.Raw(data)
			} else {
				_, err = s.hub.AskAs(c.caller, "items/put", c.ask)
			}
			kit.Refused(t, err)
		})
	}
	for p := range s.tree.Snapshot() {
		if p != "docs/requirements/F12.md" {
			t.Errorf("a refused put wrote %s", p)
		}
	}
}

// reviewSrc is a review template: each answer is yes or no.
const reviewSrc = `template: {name: "item/review", version: "1.0.0", ancestry: [], home: "front-matter"}

// A review of a gate.
#Review: {
	id!:       string
	template?: string
	// The answer on F12.
	F12?: "yes" | "no"
}
`

// P3: error case "an answer the template does not allow": an answer, and a finding in findings/items.
func TestContractItemsPutTemplateFinding(t *testing.T) {
	p := "docs/review/gate-6.md"
	s := newServer(t, map[string]string{p: "---\nid: gate-6\ntemplate: review\n---\nThe review of gate 6.\n"},
		true)
	ask := contract(t, "items/put", "errors", "an answer the template does not allow")
	hash := func() string { h, _ := s.x.Hash(p); return h }
	ask.Args["was"] = hash()
	it := answered(t)(s.hub.AskAs("pages", "items/put", ask))
	if it.Path != p || it.Fields["F12"] != "maybe" {
		t.Errorf("the item: %+v", it)
	}
	v := s.hub.Read("findings/items")
	if !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("findings/items: %+v", v)
	}
	f := v.Messages[0].(*msg.Finding)
	kit.Sends(t, f, "finding/an-answer-the-template-does-not-allow.yaml")
	if f.Path != p || f.Severity != "error" || f.ID != "itm-005@"+p+"#F12" ||
		!strings.Contains(f.Cause, "maybe") || f.Line == 0 {
		t.Errorf("the finding: %+v", f)
	}
	s.noCalls()

	// A later allowed answer clears the finding.
	ask.Args["fields"], ask.Args["was"] = map[string]any{"F12": "yes"}, hash()
	answered(t)(s.hub.AskAs("pages", "items/put", ask))
	if v := s.hub.Read("findings/items"); !v.Provided || len(v.Messages) != 0 {
		t.Errorf("findings/items after an allowed answer: %+v", v.Messages)
	}
}

// P5: a put keeps the other front matter keys, their order, comments and the body.
func TestItemsPutMerges(t *testing.T) {
	p := "docs/review/gate-6.md"
	s := newServer(t, map[string]string{p: "---\nid: gate-6\n# the answers\nF12: \"\"\ntemplate: review\n---\nBody.\n"},
		false)
	before, _ := s.x.Hash(p)
	ask := &msg.Request{Kind: "items/put", Args: map[string]any{"path": p, "template": "review",
		"fields": map[string]any{"F12": "yes", "F13": "no"}, "was": before}, Actor: "person", Proof: "page button"}
	it := answered(t)(s.hub.AskAs("pages", "items/put", ask))
	want := "---\nid: gate-6\n# the answers\nF12: \"yes\"\ntemplate: review\nF13: \"no\"\n---\nBody.\n"
	if f := s.file(p); f != want {
		t.Errorf("the file:\n%s\nwant:\n%s", f, want)
	}
	got := answered(t)(s.hub.AskAs("pages", "items/get", &msg.Request{Kind: "items/get",
		Args: map[string]any{"path": p}, Actor: "person", Proof: "page button"}))
	if got.Hash == before || got.Hash != it.Hash || got.Fields["F12"] != "yes" || got.Body != "Body.\n" {
		t.Errorf("items/get after the put: %+v (before %s)", got, before)
	}
}

// P6: the files port refuses a writer that its table does not name, and the refusal comes back with Q5.
func TestItemsPutFilesPortRefuses(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{"docs/": "process"}, Repo: "/r"})
	s := newServerOn(t, tree, nil, false)
	ask := contract(t, "items/put", "examples", "a field report without an issue")
	_, err := s.hub.AskAs("learn", "items/put", ask)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "owned by process") {
		t.Errorf("the cause %q is not the files port's", r.Cause)
	}
	if len(tree.Snapshot()) != 0 {
		t.Error("the refused put wrote")
	}
}

// P7: the hub stamps the caller; a source named in the ask does not count.
func TestItemsPutSourceIsTheStamp(t *testing.T) {
	s := newServer(t, nil, false)
	ask := &msg.Request{Source: "process", Kind: "items/put",
		Args:  map[string]any{"path": "docs/requirements/F12.md", "template": "requirement", "fields": map[string]any{}},
		Actor: "worker", Session: "w-12"}
	_, err := s.hub.AskAs("learn", "items/put", ask)
	if r := kit.Refused(t, err); r != nil && !strings.HasPrefix(r.Cause, "learn does not own") {
		t.Errorf("the cause %q", r.Cause)
	}
}

// PG2.2: a returned form may make a new item in a path that an element owns, and in no other.
func TestAPageMakesANewItem(t *testing.T) {
	s := newServer(t, nil, false)
	ask := func(p string) *msg.Request {
		return &msg.Request{Kind: PutName, Actor: "person", Args: map[string]any{"path": p, "template": "requirement", "fields": map[string]any{"id": "F9"}, "was": ""}}
	}
	if it := answered(t)(s.hub.AskAs("pages", PutName, ask("docs/req/f9.md"))); it.Fields["id"] != "F9" {
		t.Errorf("the new item: %+v", it)
	}
	if _, err := s.hub.AskAs("pages", PutName, ask("src/f9.md")); err == nil || !strings.Contains(err.Error(), "does not own") {
		t.Errorf("a path that no element owns: %v", err)
	}
}

// PG2.2: an answer that the person cleared goes out of the item; the null of another caller stays a value.
func TestAClearedAnswerGoesOut(t *testing.T) {
	s := newServer(t, map[string]string{"docs/req/f9.md": "---\nid: F9\nrationale: why\ntitle: T\n---\nBody.\n"}, false)
	was, _ := s.x.Hash("docs/req/f9.md")
	ask := &msg.Request{Kind: PutName, Actor: "person", Args: map[string]any{"path": "docs/req/f9.md", "template": "requirement", "fields": map[string]any{"rationale": nil}, "was": was}}
	it := answered(t)(s.hub.AskAs("pages", PutName, ask))
	if _, there := it.Fields["rationale"]; there || it.Fields["title"] != "T" || it.Body != "Body.\n" {
		t.Errorf("%+v", it)
	}
	ask.Source = ""
	delete(ask.Args, "was")
	it = answered(t)(s.hub.AskAs("process", PutName, ask))
	if _, there := it.Fields["rationale"]; !there {
		t.Errorf("a null of process: %+v", it)
	}
}

// V-6: a put of a field with a name of SE is refused; nothing is written.
func TestPutRefusesAFieldOfSE(t *testing.T) {
	s := newServer(t, nil, false)
	ask := &msg.Request{Kind: PutName, Args: map[string]any{"path": "docs/findings/x.md", "template": "finding",
		"fields": map[string]any{"se.mine": []any{}}}, Actor: "agent"}
	_, err := s.hub.AskAs("learn", PutName, ask)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "se.mine") {
		t.Errorf("the cause %q", r.Cause)
	}
	if f := s.file("docs/findings/x.md"); f != "" {
		t.Errorf("written: %q", f)
	}
}
