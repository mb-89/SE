package part

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/std"
)

func service(t *testing.T) (*Service, *files.Fake) {
	t.Helper()
	fs := files.NewFake(files.Rules{Owners: Owners(files.Owners{"docs/decisions/": "E3 Guidance", sedoc.FrozenDir + "/": sedoc.ModuleName})})
	return &Service{Service: sedoc.Service{Files: fs, Std: std.FS}, Clock: clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))}, fs
}

func req(kind string, a map[string]any) *msg.Request {
	return &msg.Request{Kind: kind, Args: a, Actor: "agent"}
}

// example gives a valid example of a template, new at each call.
func example(t *testing.T, template, name string) any {
	t.Helper()
	tp, err := sedoc.Load(std.FS, template)
	if err != nil || tp.Valid[name] == nil {
		t.Fatalf("%s has no example %s: %v", template, name, err)
	}
	return tp.Valid[name]
}

func transport(t *testing.T) any { return example(t, "pugh", "transport.json") }

func hashOf(t *testing.T, a *msg.Answer) string {
	t.Helper()
	var d struct{ Hash string }
	if len(a.Lines) == 0 || json.Unmarshal([]byte(a.Lines[0]), &d) != nil {
		t.Fatalf("no document in the answer %+v", a)
	}
	return d.Hash
}

// T4 (SET1.1): a patch of three operations, the third wrong, changes nothing; a test of a stale /_hash is refused.
func TestPatchAllOrNothing(t *testing.T) {
	s, fs := service(t)
	a, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "pugh", "path": "docs/transport.md", "state": sedoc.Complete, "instance": transport(t)}))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := fs.Read("docs/transport.md")
	for name, patch := range map[string][]any{
		"wrong third": {
			map[string]any{"op": "replace", "path": "/title", "value": "New title"},
			map[string]any{"op": "replace", "path": "/criteria/0/weight", "value": 4},
			map[string]any{"op": "replace", "path": "/candidates/1/marks/cost/mark", "value": 3},
		},
		"bad pointer third": {
			map[string]any{"op": "replace", "path": "/title", "value": "New title"},
			map[string]any{"op": "replace", "path": "/criteria/0/weight", "value": 4},
			map[string]any{"op": "remove", "path": "/candidates/9"},
		},
		"stale hash": {
			map[string]any{"op": "test", "path": sedoc.HashPath, "value": "0000000000000000"},
			map[string]any{"op": "replace", "path": "/title", "value": "New title"},
		},
	} {
		_, err := s.Patch(req(sedoc.PatchName, map[string]any{"path": "docs/transport.md", "patch": patch}))
		if r, ok := err.(*msg.Refusal); !ok || r.Detail["last_good"] != nil || strings.Contains(r.Remedy, "snapshot") { // the home is good: there is nothing to restore
			t.Errorf("%s: %+v; want a refusal that names no snapshot", name, err)
		}
		if after, _ := fs.Read("docs/transport.md"); !bytes.Equal(before, after) {
			t.Errorf("%s: the home changed", name)
		}
	}
	ok := []any{map[string]any{"op": "test", "path": sedoc.HashPath, "value": hashOf(t, a)},
		map[string]any{"op": "replace", "path": "/title", "value": "New title"}}
	if _, err := s.Patch(req(sedoc.PatchName, map[string]any{"path": "docs/transport.md", "patch": ok})); err != nil {
		t.Errorf("a patch on the right base: %v", err)
	}
}

// F53.a: a request that puts an item into the backlog, or takes it out, needs the word of the sentinel; the writes beside that do not.
//
// serves: F53.a
func TestAPatchMovesNoMarkOfTheBacklog(t *testing.T) {
	s, fs := service(t)
	var asked []*msg.Action
	no := msg.Refuse(errid.ProcessPersonOnly, "item/backlog is a reserved act", "a person", "ask the person")
	allow := false
	s.Permit = func(a *msg.Action) error {
		if asked = append(asked, a); allow {
			return nil
		}
		return no
	}
	item := map[string]any{"id": "F12", "title": "Lamp", "status": "review", "statement": "The rig shall have a lamp:", "kind": "functional", "phases": []any{"1"},
		"why": "to see", "facets": []any{map[string]any{"letter": "a", "name": "On", "text": "it shines.", "verification": map[string]any{"methods": []any{"test"}, "pass": "it shines"}}}}
	create := func(p string) error {
		_, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "se-std/item/requirement", "path": p, "instance": item}))
		return err
	}
	patch := func(op, field string, v any) error {
		o := map[string]any{"op": op, "path": "/" + field}
		if v != nil {
			o["value"] = v
		}
		_, err := s.Patch(req(sedoc.PatchName, map[string]any{"path": "docs/F12.md", "patch": []any{o}}))
		return err
	}
	if err := errors.Join(create("docs/F12.md"), patch("replace", "title", "Lamp 2")); err != nil || len(asked) != 0 {
		t.Fatalf("other writes: %v, asked %d", err, len(asked))
	}
	before, _ := fs.Read("docs/F12.md")
	if err := patch("add", "state", "backlogged"); !errors.Is(err, error(no)) || len(asked) != 1 || asked[0].Act != moveMark || asked[0].Actor != "agent" {
		t.Errorf("into the backlog: %v, %+v", err, asked)
	}
	if after, _ := fs.Read("docs/F12.md"); !bytes.Equal(before, after) {
		t.Error("the refused patch changed the file")
	}
	allow = true
	if err := patch("add", "state", "backlogged"); err != nil {
		t.Fatal(err)
	}
	allow = false
	if err := patch("remove", "state", nil); err == nil {
		t.Error("an agent takes it out")
	}
	item["state"] = "backlogged"
	if err := create("docs/F13.md"); err == nil {
		t.Error("an agent makes one that is in the backlog")
	}
}

// T8 (SET1.1): a home edited to a wrong mark gives the errors on doc/get, and the last good snapshot stays.
func TestBrokenHomeKeepsLastGood(t *testing.T) {
	s, fs := service(t)
	a, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "pugh", "path": "docs/transport.md", "state": sedoc.Complete, "instance": transport(t)}))
	if err != nil {
		t.Fatal(err)
	}
	good := hashOf(t, a)
	b, _ := fs.Read("docs/transport.md")
	broken := strings.Replace(string(b), "mark: 2", "mark: 5", 1)
	if broken == string(b) {
		t.Fatal("no mark 2 in the home")
	}
	_ = fs.Seed("docs/transport.md", []byte(broken))
	_, err = s.Get(req(sedoc.GetName, map[string]any{"path": "docs/transport.md"}))
	r, ok := err.(*msg.Refusal)
	if !ok {
		t.Fatalf("doc/get of a broken home: %v; want a refusal", err)
	}
	if !strings.Contains(r.Cause, "is 5; allowed: -2, -1, 0, 1, 2") || !strings.Contains(r.Remedy, good) {
		t.Errorf("refusal %+v; want the wrong mark with its allowed values and the last good snapshot %s", r, good)
	}
	if last := s.last("docs/transport.md"); last == nil || last.Hash != good {
		t.Errorf("the last snapshot is %+v; want %s", last, good)
	}
}

// T9 (SET1.1): create and two patches give three lines with the right parents.
func TestHistoryLine(t *testing.T) {
	s, fs := service(t)
	a, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "pugh", "path": "docs/transport.md", "state": sedoc.Draft, "instance": transport(t)}))
	if err != nil {
		t.Fatal(err)
	}
	h1 := hashOf(t, a)
	a, err = s.Patch(req(sedoc.PatchName, map[string]any{"path": "docs/transport.md", "patch": []any{map[string]any{"op": "replace", "path": "/title", "value": "Two"}}}))
	if err != nil {
		t.Fatal(err)
	}
	h2 := hashOf(t, a)
	a, err = s.Patch(req(sedoc.PatchName, map[string]any{"path": "docs/transport.md", "state": sedoc.Complete, "patch": []any{map[string]any{"op": "replace", "path": "/title", "value": "Three"}}}))
	if err != nil {
		t.Fatal(err)
	}
	h3 := hashOf(t, a)
	b, _ := fs.Read(sedoc.HistoryPath("docs/transport.md"))
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 3 {
		t.Fatalf("%d lines; want 3:\n%s", len(lines), b)
	}
	want := [][3]string{{h1, "", "create"}, {h2, h1, "patch"}, {h3, h2, "patch"}}
	for i, l := range lines {
		var sn sedoc.Snapshot
		if err := json.Unmarshal([]byte(l), &sn); err != nil {
			t.Fatal(err)
		}
		if sn.Hash != want[i][0] || sn.Parent != want[i][1] || sn.Cause != want[i][2] || sn.Actor != "agent" || sn.Template != "se-std/pugh@1.1.0" {
			t.Errorf("line %d: %+v; want %v", i+1, sn, want[i])
		}
	}
	if last := s.last("docs/transport.md"); last.State != sedoc.Complete {
		t.Errorf("the last state is %s", last.State)
	}
}

// The answer to a write of a draft names the next open field, with what the template allows there, so a document is filled in
// from the answers alone. When nothing is open, the answer names the step that ends it.
func TestTheAnswerNamesTheNextField(t *testing.T) {
	s, _ := service(t)
	a, err := s.Create(req("doc/create", map[string]any{"template": "se-std/pugh", "path": "docs/m.md", "instance": map[string]any{}}))
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]any{"/title": "Which way?", "/criteria": []any{map[string]any{"key": "cost", "label": "Cost", "weight": 2}},
		"/candidates": []any{map[string]any{"key": "car", "label": "Car", "marks": map[string]any{"cost": map[string]any{"mark": 0}}}}, "/datum": "car"}
	for range len(values) {
		_, rest, ok := strings.Cut(a.Text, "; next: ")
		field, allowed, _ := strings.Cut(rest, ", which takes ")
		if !ok || values[field] == nil || allowed == "" {
			t.Fatalf("the answer %q; want the next open field with what it takes", a.Text)
		}
		if a, err = s.Patch(req("doc/patch", map[string]any{"path": "docs/m.md", "patch": []any{map[string]any{"op": "add", "path": field, "value": values[field]}}})); err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		delete(values, field)
	}
	if !strings.HasSuffix(a.Text, "; nothing is open: doc/patch with the state complete ends it") {
		t.Errorf("a filled draft: %q", a.Text)
	}
	if a, err = s.Patch(req("doc/patch", map[string]any{"path": "docs/m.md", "state": "complete", "patch": []any{map[string]any{"op": "replace", "path": "/title", "value": "Which?"}}})); err != nil || strings.Contains(a.Text, "open") {
		t.Errorf("a complete document: %+v %v", a, err)
	}
}

// A draft with every field filled in can still break a rule over several fields. The answer then names the rule, and not the
// step that would be refused.
func TestTheAnswerNamesARuleThatStillFails(t *testing.T) {
	s, _ := service(t)
	inst := map[string]any{"title": "The ways", "box": []any{map[string]any{"id": "O1", "function": "light", "option": "lamp", "source": "us"},
		map[string]any{"id": "O2", "function": "hold", "option": "clip", "source": "us"}}, "looked_in": []any{"shops"},
		"candidates": []any{map[string]any{"name": "One", "takes": []any{"O1"}}}}
	a, err := s.Create(req("doc/create", map[string]any{"template": "se-std/form/options", "path": "docs/o.md", "instance": inst}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(a.Text, "nothing is open") || !strings.Contains(a.Text, "each candidate takes one option for each function") {
		t.Errorf("%q; want the rule that still fails", a.Text)
	}
}

// A patch that cannot be written around what a person wrote changes nothing: it names the lines and the way on.
func TestAPatchThatCannotKeepTheTextIsRefused(t *testing.T) {
	s, fs := service(t)
	const p = "docs/transport.md"
	if _, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "pugh", "path": p, "state": sedoc.Complete, "instance": transport(t)})); err != nil {
		t.Fatal(err)
	}
	b, _ := fs.Read(p)
	title := transport(t).(map[string]any)["title"].(string)
	home := strings.Replace(string(b), "\ntitle: "+title, "\ntitle: &t "+title, 1)
	home = strings.Replace(home, "\nse:\n", "\nmine: 1\nse:\n", 1)
	line := 1 + strings.Count(home[:strings.Index(home, "title: &t")], "\n")
	// another field holds the same text through the anchor of the person
	at := strings.Index(home, "criteria:")
	label := strings.Index(home[at:], "label: ")
	if label < 0 {
		t.Fatalf("no label in\n%s", home)
	}
	end := at + label + strings.IndexByte(home[at+label:], '\n')
	home = home[:at+label] + "label: *t" + home[end:]
	_ = fs.Seed(p, []byte(home))
	_, err := s.Patch(req(sedoc.PatchName, map[string]any{"path": p, "patch": []any{map[string]any{"op": "replace", "path": "/title", "value": "New"}}}))
	r, ok := err.(*msg.Refusal)
	if !ok || !strings.Contains(r.Cause, fmt.Sprintf("line %d: title: &t", line)) || !strings.Contains(r.Cause, "nothing is written") || !strings.Contains(r.Remedy, "by hand") {
		t.Errorf("%v; want a refusal that names line %d", err, line)
	}
	if now, _ := fs.Read(p); string(now) != home {
		t.Errorf("the home changed:\n%s", now)
	}
}

// The first block of a document is its data, as it always was. A document with a second one, an example or an older version, is read, and a
// patch of it is refused with the lines of both.
func TestASecondBlockIsNoGuess(t *testing.T) {
	const p = "docs/transport.md"
	for name, add := range map[string]string{
		"an older version below": "\n## Before\n\n```se:pugh\ntitle: old\n```\n",
		"an example below":       "\n````md\n```se:pugh\ntitle: an example\n```\n````\n",
	} {
		s, fs := service(t)
		if _, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "pugh", "path": p, "state": sedoc.Complete, "instance": transport(t)})); err != nil {
			t.Fatal(err)
		}
		b, _ := fs.Read(p)
		home := strings.Replace(string(b), "```se:pugh\n", "- ```sh\n  run\n  ```\n\n```se:pugh\n", 1) + add
		_ = fs.Seed(p, []byte(home))
		if d, err := sedoc.ReadHome([]byte(home)); err != nil || sedoc.Hash(d.Instance) != sedoc.Hash(transport(t)) {
			t.Errorf("%s: read as other data: %v", name, err)
		}
		_, err := s.Patch(req(sedoc.PatchName, map[string]any{"path": p, "patch": []any{map[string]any{"op": "replace", "path": "/title", "value": "New"}}}))
		r, ok := err.(*msg.Refusal)
		if now, _ := fs.Read(p); !ok || strings.Count(r.Cause, "```se:pugh") != 2 || !strings.Contains(r.Cause, "more than one block") || string(now) != home {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A field may hold the line that begins the block of its own document: the next patch goes through.
func TestAFieldHoldsTheMarkOfItsBlock(t *testing.T) {
	const p = "docs/transport.md"
	s, _ := service(t)
	inst := transport(t).(map[string]any)
	inst["title"] = "Two\n```se:pugh\ntitle: x\n```\n"
	if _, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "pugh", "path": p, "state": sedoc.Complete, "instance": inst})); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Patch(req(sedoc.PatchName, map[string]any{"path": p, "patch": []any{map[string]any{"op": "replace", "path": "/title", "value": "New"}}})); err != nil {
		t.Error(err)
	}
}

// T1 (SET1.4, card): a card with no estimate_min is refused with its path and a remedy; a right card is written as
// front matter, and reads back as the same instance.
func TestCardThroughTheGate(t *testing.T) {
	s, fsys := service(t)
	bad := example(t, "item/card", "package-card.json")
	delete(bad.(map[string]any), "estimate_min")
	_, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "se-std/item/card@2.0.0", "path": "cards/PS2.6.md",
		"state": sedoc.Complete, "instance": bad}))
	if err == nil || !strings.Contains(err.Error(), "/estimate_min") || !strings.Contains(err.Error(), "is missing") || !strings.Contains(err.Error(), "Remedy: add /estimate_min") {
		t.Fatalf("a card without estimate_min: want a refusal at /estimate_min, got %v", err)
	}
	if _, rerr := fsys.Read("cards/PS2.6.md"); rerr == nil {
		t.Error("the refused card was written")
	}
	a, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "se-std/item/card@2.0.0", "path": "cards/PS2.6.md",
		"state": sedoc.Complete, "instance": example(t, "item/card", "package-card.json")}))
	if err != nil {
		t.Fatalf("a right card: %v", err)
	}
	home, _ := fsys.Read("cards/PS2.6.md")
	if !bytes.HasPrefix(home, []byte("---\nid: PS2.6\n")) || bytes.Contains(home, []byte("```")) {
		t.Errorf("the home is no front matter home:\n%s", home)
	}
	g, err := s.Get(req(sedoc.GetName, map[string]any{"path": "cards/PS2.6.md"}))
	if err != nil {
		t.Fatalf("a read of the card: %v", err)
	}
	if hashOf(t, g) != hashOf(t, a) {
		t.Error("the card read back is another instance")
	}
	patch := []any{map[string]any{"op": "replace", "path": "/estimate_min", "value": -1}}
	if _, err := s.Patch(req(sedoc.PatchName, map[string]any{"path": "cards/PS2.6.md", "patch": patch})); err == nil {
		t.Error("a patch with a negative estimate_min passed")
	}
}

// T5 (SET1.2): a pull through a push-only adapter is refused with doc.pull.pushonly; the HTML page pulls.
func TestPullPushOnlyRefused(t *testing.T) {
	s, _ := service(t)
	if _, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "pugh", "path": "docs/transport.md", "state": sedoc.Complete, "instance": transport(t)})); err != nil {
		t.Fatal(err)
	}
	a, err := s.Render(req(sedoc.RenderName, map[string]any{"path": "docs/transport.md", "adapter": "markdown"}))
	if err != nil || a.Link != "docs/transport.render.md" {
		t.Fatalf("markdown render: %+v %v", a, err)
	}
	_, err = s.Get(req(sedoc.GetName, map[string]any{"from": "docs/transport.render.md"}))
	if r, ok := err.(*msg.Refusal); !ok || r.ID != errid.DocPullPushonly || r.Remedy != "edit the home file" {
		t.Errorf("pull of the markdown render: %v; want doc.pull.pushonly", err)
	}
	if _, err := s.Render(req(sedoc.RenderName, map[string]any{"path": "docs/transport.md"})); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(req(sedoc.GetName, map[string]any{"from": "docs/transport.html"})); err != nil {
		t.Errorf("pull of the HTML page: %v", err)
	}
}
