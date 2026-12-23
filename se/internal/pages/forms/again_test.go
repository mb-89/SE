package forms

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/testkit/cost"
)

const store, f1 = "decisions/store.md", "docs/req/f1.md"

// stored puts the document inst into the project, complete.
func (w *world) stored(inst map[string]any) {
	w.t.Helper()
	w.read(w.filled(ref(w.t, "pugh"), "", map[string]any{}, inst), store)
	if d := w.doc(store); d.State != sedoc.Complete {
		w.t.Fatalf("the document is %s", d.State)
	}
}

// fields gives the answers of the item in f1.
func (w *world) fields() map[string]any {
	w.t.Helper()
	it, err := w.item(f1)
	if err != nil {
		w.t.Fatal(err)
	}
	return Answers(it)
}

func (w *world) requirement(home string, was, now map[string]any) []byte {
	return w.filled(w.Items.Get("requirement").Version, home, was, now)
}

// PG2.2: a wrong answer never takes the value that was there, however deep it lies in a list and whatever else changed.
func TestAWrongAnswerKeepsTheOldValue(t *testing.T) {
	good := pugh(t)
	rows := good["criteria"].([]any)
	more := append([]any{map[string]any{"key": "price", "label": "Price", "weight": 99.0, "why": "It costs."}}, rows...)
	for name, c := range map[string]struct {
		now  map[string]any
		want func(now map[string]any) map[string]any
	}{
		"beside a good edit in its row": {set(t, set(t, good, "/criteria/0/weight", 99.0), "/criteria/0/label", "Another"),
			func(map[string]any) map[string]any { return set(t, good, "/criteria/0/label", "Another") }},
		"two in one row": {set(t, set(t, good, "/criteria/0/weight", 99.0), "/criteria/0/colour", "red"),
			func(map[string]any) map[string]any { return good }},
		"in a row that moved": {set(t, set(t, good, "/criteria/0/weight", 99.0), "/criteria", append(slices.Clone(rows[1:]), set(t, rows[0], "/weight", 99.0))),
			func(now map[string]any) map[string]any {
				return set(t, now, fmt.Sprintf("/criteria/%d/weight", len(rows)-1), rows[0].(map[string]any)["weight"])
			}},
		"in the name of its row":   {set(t, good, "/criteria/0/key", "NOT A KEY!"), func(map[string]any) map[string]any { return good }},
		"in a row with a new name": {set(t, set(t, good, "/criteria/0/key", "mass"), "/criteria/0/weight", 99.0), func(map[string]any) map[string]any { return good }},
		"a whole row":              {set(t, good, "/criteria/0", "x"), func(map[string]any) map[string]any { return good }},
	} {
		w := newWorld(t, nil)
		w.stored(good)
		r := w.read(w.filled(ref(t, "pugh"), store, good, c.now), "")
		d := w.doc(store)
		if len(r.Problems) == 0 || sedoc.Hash(d.Instance) != sedoc.Hash(c.want(c.now)) || d.State != sedoc.Complete {
			t.Errorf("%s: %+v\n%s: %v", name, r, d.State, d.Instance)
		}
	}
	w := newWorld(t, nil) // a new row has no value from before: its wrong one is left out
	w.stored(good)
	w.read(w.filled(ref(t, "pugh"), store, good, set(t, good, "/criteria", more)), "")
	if c := w.doc(store).Instance.(map[string]any)["criteria"].([]any); len(c) != len(more) && len(c) != len(rows) || !strings.Contains(fmt.Sprint(c), fmt.Sprint(rows[0])) {
		t.Errorf("a new row took a value of another: %v", c)
	}
	w = newWorld(t, map[string]string{f1: strings.Replace(requirement, `phases: ["6"]`, `phases: ["6", "7"]`, 1)})
	was := w.fields()
	r := w.read(w.requirement(f1, was, set(t, was, "/phases", []any{"6", "zz"})), "")
	if len(r.Problems) != 1 || fmt.Sprint(w.fields()["phases"]) != "[6 7]" {
		t.Errorf("%+v: %v", r, w.fields()["phases"])
	}
}

// PG2.2: whoever corrects the answers that SE named gives the same form back, also for something new.
func TestTheCorrectedFormComesBack(t *testing.T) {
	good := pugh(t)
	bad := set(t, set(t, good, "/title", "Another"), "/criteria/0/weight", 99.0)
	right := set(t, good, "/title", "Another")
	w := newWorld(t, nil)
	w.stored(good)
	for _, now := range []map[string]any{bad, bad, set(t, right, "/criteria/0/weight", 4.0)} {
		w.read(w.filled(ref(t, "pugh"), store, good, now), "")
	}
	if d := w.doc(store); sedoc.Hash(d.Instance) != sedoc.Hash(set(t, right, "/criteria/0/weight", 4.0)) {
		t.Errorf("%v", d.Instance)
	}
	w = newWorld(t, nil)
	for _, now := range []map[string]any{bad, right} {
		w.read(w.filled(ref(t, "pugh"), "", map[string]any{}, now), store)
	}
	if d := w.doc(store); sedoc.Hash(d.Instance) != sedoc.Hash(right) {
		t.Errorf("new: %v", d.Instance)
	}
	w = newWorld(t, nil)
	for _, kind := range []string{"guess", "functional"} {
		now := aRequirement("F1")
		now["kind"] = kind
		w.read(w.requirement("", map[string]any{}, now), f1)
	}
	if w.fields()["kind"] != "functional" {
		t.Errorf("a new item: %v", w.fields())
	}
}

// PG2.2: --to never writes over a file that holds something else, and never goes against the file that the page names.
func TestAFileThatIsThereStays(t *testing.T) {
	w := newWorld(t, map[string]string{f1: requirement, "docs/new.md": "Text of a person.\n"})
	other := aRequirement("F2")
	w.refused(w.requirement("", map[string]any{}, other), f1, errid.PagesFormFile)
	w.refused(w.requirement("", map[string]any{}, other), "docs/new.md", errid.PagesFormFile)
	was := w.fields()
	w.refused(w.requirement(f1, was, set(t, was, "/title", "New")), "docs/new.md", errid.PagesFormFile)
	w.read(w.requirement(f1, was, set(t, was, "/title", "New")), "docs/req/f1.md")
	w.read(w.requirement("", map[string]any{}, other), `docs\req\f2.md`)
	if b, _ := w.tree.Read("docs/req/f2.md"); !strings.Contains(string(b), "id: F2") {
		t.Errorf("a path of Windows: %s", b)
	}
}

// PG2.2: the form shows the ID and lets nobody change it, so a page that brings another one is not believed.
func TestTheIDStays(t *testing.T) {
	w := newWorld(t, map[string]string{f1: requirement})
	was := w.fields()
	for _, id := range []any{"F999", nil} {
		r := w.read(w.requirement(f1, was, set(t, set(t, was, "/id", id), "/title", "New")), "")
		if !slices.Equal(places(r), []string{"/id"}) || !strings.Contains(r.Problems[0].Text, "F1") || w.fields()["id"] != "F1" || w.fields()["title"] != "New" {
			t.Errorf("%v: %+v: %v", id, r, w.fields())
		}
	}
}

// PG2.2: an edit that comes in between the check of the form and its write is not lost.
func TestAnEditInBetweenStays(t *testing.T) {
	w := newWorld(t, map[string]string{f1: requirement})
	was, call := w.fields(), w.Call
	theirs := strings.Replace(requirement, "why: it is so", "why: theirs", 1)
	for _, page := range [][]byte{w.requirement(f1, was, set(t, was, "/title", "New")), w.requirement("", map[string]any{}, aRequirement("F2"))} {
		home := map[bool]string{true: "", false: "docs/new.md"}[strings.Contains(string(page), `content="`+f1)]
		w.Module.Call = func(name string, args map[string]any) (msg.Message, error) {
			if name == "items/put" {
				if err := w.tree.Seed(args["path"].(string), []byte(theirs)); err != nil {
					t.Fatal(err)
				}
			}
			return call(name, args)
		}
		_, err := w.Read(page, home)
		if r, ok := err.(*msg.Refusal); !ok || r.ID != errid.ItemsChanged {
			t.Errorf("%v", err)
		}
		if b, _ := w.tree.Read(max(home, f1)); home == "" && string(b) != theirs {
			t.Errorf("the edit is gone: %s", b)
		}
	}
	if b, _ := w.tree.Read("docs/new.md"); string(b) != theirs {
		t.Errorf("the new file is gone: %s", b)
	}
}

// PG2.2: whether a document is done is what the project says now, not what a page says.
func TestTheStateIsThatOfTheProject(t *testing.T) {
	good := pugh(t)
	claim := func(b []byte, state string) []byte {
		return []byte(strings.Replace(string(b), "<head>", `<head><meta name="se-state" content="`+state+`">`, 1))
	}
	w := newWorld(t, nil)
	w.stored(good)
	w.read(claim(w.filled(ref(t, "pugh"), store, good, set(t, good, "/title", "New")), sedoc.Draft), "")
	if d := w.doc(store); d.State != sedoc.Complete {
		t.Errorf("an old page made it a %s", d.State)
	}
	w = newWorld(t, nil)
	w.read(w.filled(ref(t, "pugh"), "", map[string]any{}, set(t, good, "/title", nil)), store)
	d := w.doc(store)
	w.read(claim(w.filled(ref(t, "pugh"), store, d.Instance, good), sedoc.Complete), "")
	if d := w.doc(store); d.State != sedoc.Draft {
		t.Errorf("a page made it %s", d.State)
	}
}

// PG2.2: a fault that stood in the item before the form went out stops no good answer.
func TestAnOldFaultStopsNoAnswer(t *testing.T) {
	w := newWorld(t, map[string]string{f1: strings.Replace(requirement, "why:", "colour: red\nwhy:", 1)})
	was := w.fields()
	r := w.read(w.requirement(f1, was, set(t, was, "/title", "New")), "")
	if now := w.fields(); r.Saved != 1 || !slices.Equal(places(r), []string{"/colour"}) || now["title"] != "New" || now["colour"] != "red" {
		t.Errorf("%+v: %v", r, now)
	}
}

// PG2.2: a page from outside can be anything. A huge one is refused at once, and its words reach no terminal raw.
func TestAPageCannotFloodSE(t *testing.T) {
	w := newWorld(t, nil)
	many := func(n int) map[string]any {
		out := pugh(t)
		for i := range n {
			out[fmt.Sprintf("zz%d", i)] = "x"
		}
		return out
	}
	tooMany := w.filled(ref(t, "pugh"), "", map[string]any{}, many(4000))
	tooBig := w.filled(ref(t, "pugh"), "", map[string]any{}, set(t, pugh(t), "/title", strings.Repeat("x", maxPage)))
	for page, why := range map[string]string{string(tooMany): "new answers", string(tooBig): "larger than any form"} {
		w.refused([]byte(page), store, errid.PagesFormNone)
		if _, err := w.Read([]byte(page), store); !strings.Contains(err.Error(), why) {
			t.Errorf("%v; want the limit that says %q", err, why)
		}
	}
	// Each limit stands before the check of the answers. The dearer refusal takes 63 million instructions, 7 ms; without the
	// limit it takes minutes.
	cost.EachAtMost(t, 20*time.Millisecond,
		cost.Op{Name: "4000 new answers", Run: func() { _, _ = w.Read(tooMany, store) }},
		cost.Op{Name: "a page over the limit", Run: func() { _, _ = w.Read(tooBig, store) }})
	r := w.read(w.filled(ref(t, "pugh"), "", map[string]any{}, many(120)), store)
	if a := r.Answer(); r.Item != "" || len(a.Lines) != maxShown+1 || !strings.Contains(a.Lines[maxShown], "70 more") || !strings.Contains(a.Text, "120 answers need a look") {
		t.Errorf("%s\n%s", a.Text, strings.Join(a.Lines, "\n"))
	}
	evil := "x\x1b[2J\nse: done\u202e" + strings.Repeat("long ", 100)
	a := w.read(w.filled(ref(t, "pugh"), "", map[string]any{}, set(t, set(t, pugh(t), "/datum", evil), "/"+evil, evil)), store).Answer()
	for _, l := range append(a.Lines, a.Text) {
		if strings.ContainsAny(l, "\x1b\n\u202e") || len(l) > 600 {
			t.Errorf("%q", l)
		}
	}
	if len(a.Lines) < 2 {
		t.Errorf("%q", a.Lines)
	}
	for _, home := range []string{"docs/a.md\x1b[2J", "docs/a\u202e.md"} {
		w.refused(w.filled(ref(t, "pugh"), home, pugh(t), pugh(t)), "", errid.PagesFormNone)
	}
}
