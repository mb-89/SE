package forms

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/docpath"
	"se/internal/errid"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/forms/widgets"
	"se/internal/pages/frame"
	"se/internal/sedoc"
	"se/std"
)

// PG2.2: which value stands where one answer is wrong. A value goes back where it is certain which one is meant; else the whole old list
// comes back, so no value of before is lost and none goes to another row.
//
// serves: IF5.b
func TestWhatComesBackForAWrongAnswer(t *testing.T) {
	for _, c := range [][4]string{ // the answers, what was there, the place of the wrong one, and what goes in
		{`{"a/b":2,"c~d":2}`, `{"a/b":1,"c~d":2}`, "/a~1b", `{"a/b":1,"c~d":2}`},
		{`{"a":"x"}`, `{"a":{"b":1}}`, "/a/b", `{"a":{"b":1}}`},
		{`{"a":{"b":2}}`, `{"a":"x"}`, "/a/b", `{"a":{}}`},
		{`{"l":[1,2]}`, `{"l":[1]}`, "/l/1", `{"l":[1]}`},
		{`{"l":[{"v":9}]}`, `{"l":[{"v":1}]}`, "/l/1/v", `{"l":[{"v":1}]}`}, // a page can name a row that is not there
		// a row is known by its name, wherever it stands
		{`{"l":[{"id":"y","v":3},{"id":"x","v":9}]}`, `{"l":[{"id":"x","v":1},{"id":"y","v":2}]}`, "/l/1/v", `{"l":[{"id":"y","v":3},{"id":"x","v":1}]}`},
		{`{"l":[{"id":"!","v":3}]}`, `{"l":[{"id":"x","v":1}]}`, "/l/0/id", `{"l":[{"id":"x","v":1}]}`},
		{`{"l":[{"id":"!","v":3}]}`, `{}`, "/l/0/id", `{"l":[{"v":3}]}`},
		{`{"l":[{"id":"x"},{"id":"n","v":9}]}`, `{"l":[{"id":"x"}]}`, "/l/1/v", `{"l":[{"id":"x"},{"id":"n"}]}`}, // a new row
		{`{"l":[{"id":"n","v":9}]}`, `{"l":[{"id":"x","v":1}]}`, "/l/0/v", `{"l":[{"id":"x","v":1}]}`},           // a new name, or a new row: nobody knows
		{`{"l":[{"id":"x","v":9},{"id":"x"}]}`, `{"l":[{"id":"x","v":1}]}`, "/l/0/v", `{"l":[{"id":"x","v":1}]}`},
		{`{"l":[{"id":"x","v":9}]}`, `{"l":[{"id":"x","v":1},{"id":"x","v":2}]}`, "/l/0/v", `{"l":[{"id":"x","v":1},{"id":"x","v":2}]}`},
		// a row with no name is known by its place, while nothing else of it changed
		{`{"l":[{"v":9,"w":1},{"v":5}]}`, `{"l":[{"v":1,"w":1},{"v":2}]}`, "/l/0/v", `{"l":[{"v":1,"w":1},{"v":5}]}`},
		{`{"l":[{"v":9,"w":2}]}`, `{"l":[{"v":1,"w":1}]}`, "/l/0/v", `{"l":[{"v":1,"w":1}]}`},
	} {
		if got := back(object(t, c[0]), object(t, c[1]), docpath.Tokens(c[2])); !alike(got, object(t, c[3])) {
			t.Errorf("%s over %s, wrong at %s: %v; want %s", c[0], c[1], c[2], got, c[3])
		}
	}
}

// Story 15: what becomes of a value that a form and somebody else may both have changed, and what the person reads of an answer that
// was not taken. follows says whether only the form changed it.
//
// serves: IF5.b
func TestTwoWhoChangeOneDocument(t *testing.T) {
	const not, out = " since the form went out. This answer was not taken: ", " since the form went out. The answer that takes it out was not taken."
	for _, c := range []struct {
		was, now, answers, want string
		follows                 bool
		lost                    string // the places and texts
	}{
		{`{"a":1,"b":1}`, `{"a":2,"b":1}`, `{"a":2,"b":9}`, `{"a":2,"b":9}`, true, ""}, // SE took one answer of this form before
		{`{"a":1}`, `{"a":3}`, `{"a":2}`, `{"a":3}`, false, "/a It says 3" + not + "2."},
		{`{"a":1}`, `{"a":"x"}`, `{}`, `{"a":"x"}`, false, `/a It says "x"` + out},
		{`{"a":1,"b":1}`, `{"b":1}`, `{"a":2,"b":2}`, `{"b":2}`, false, "/a It says nothing" + not + "2."},
		{`{"a":1}`, `{"a":{"x":1}}`, `{"a":5}`, `{"a":{"x":1}}`, false, `/a It says {"x":1}` + not + "5."},
		{`{}`, `{"x/y":1,"z~":{"k":1}}`, `{"x/y":2,"z~":{"k":2,"m":3}}`, `{"x/y":1,"z~":{"k":1,"m":3}}`, false, "/x~1y It says 1" + not + "2. /z~0/k It says 1" + not + "2."},
		// rows with names are joined one by one: those that are there first, then the new ones of the form
		{`{"l":[{"id":"x","v":1,"w":1},{"id":"y"}]}`, `{"l":[{"id":"x","v":2,"w":1},{"id":"n"},{"id":"y"}]}`, `{"l":[{"id":"m"},{"id":"x","v":1,"w":3}]}`, `{"l":[{"id":"x","v":2,"w":3},{"id":"n"},{"id":"m"}]}`, false, ""},
		{`{"l":[{"id":"x","v":1},{"id":"y","v":1}]}`, `{"l":[{"id":"y","v":2},{"id":"x","v":1}]}`, `{"l":[{"id":"y","v":2},{"id":"x","v":5}]}`, `{"l":[{"id":"y","v":2},{"id":"x","v":5}]}`, true, ""},
		// a form for something new: the file has some of its rows already, and nothing else
		{`{}`, `{"l":[{"id":"x"}]}`, `{"l":[{"id":"x"},{"id":"y"}]}`, `{"l":[{"id":"x"},{"id":"y"}]}`, true, ""},
		// rows without names, where somebody changed another place since SE took one of them: each is known by its place
		{`{"l":[{"v":1},{"v":1}],"b":1}`, `{"l":[{"v":2},{"v":1}],"b":7}`, `{"l":[{"v":2},{"v":3}],"b":1}`, `{"l":[{"v":2},{"v":3}],"b":7}`, false, ""},
		// nobody can say which row is meant: the list is one value
		{`{"l":[1]}`, `{"l":[1,2]}`, `{"l":[1,3]}`, `{"l":[1,2]}`, false, "/l It says [1,2]" + not + "[1,3]."},
		{`{"l":[{"id":"x"}]}`, `{"l":[{"id":"x"},{"id":"x","v":1}]}`, `{"l":[]}`, `{"l":[{"id":"x"},{"id":"x","v":1}]}`, false, `/l It says [{"id":"x"},{"id":"x","v":1}]` + not + "[]."},
	} {
		was, now, answers := object(t, c.was), object(t, c.now), object(t, c.answers)
		var lost []widgets.Problem
		var says []string
		got := join(was, now, answers, "", &lost)
		for _, p := range lost {
			says = append(says, p.Pointer+" "+p.Text)
		}
		if f := follows(now, was, answers); !alike(got, object(t, c.want)) || strings.Join(says, " ") != c.lost || f != c.follows {
			t.Errorf("%s, then %s and %s: %v, only the form %v; want %s\n%q; want %q", c.was, c.now, c.answers, got, f, c.want, says, c.lost)
		}
	}
}

// PG2.2: what the person reads of a returned form: how many answers went in, each problem in words and their comment. No word of a page reaches the terminal raw, and none is cut in silence.
//
// serves: IF5.b
func TestTheWordsOfAReturnedForm(t *testing.T) {
	ps := slices.Repeat([]widgets.Problem{{Pointer: "/a/b", Text: "No."}}, maxShown+1)
	line, long := errid.PagesFormAnswer.String()+" a/b: No.", strings.Repeat("ä", 80)
	for want, r := range map[string]Result{
		"Saved 0 answers in a.md.":                                                                {Item: "a.md"},
		"Saved 1 answer in a.md. 1 answer needs a look:|" + line:                                  {Item: "a.md", Saved: 1, Problems: ps[:1]},
		"Saved nothing. C. 2 answers need a look:|" + line + "|" + line:                           {Problems: ps[:2], Comment: "C."},
		"Saved nothing. 51 answers need a look:|" + strings.Repeat(line+"|", maxShown) + "1 more": {Problems: ps},
	} {
		if a := r.Answer(); strings.Join(append([]string{a.Text}, a.Lines...), "|") != want || a.Link != r.Item {
			t.Errorf("%q %q; want %q", a.Text, a.Lines, want)
		}
	}
	for want, e := range map[string]sedoc.Error{
		"These answers do not go together.": {Rule: sedoc.RuleBroken, Observed: "x"}, "This answer is missing.": {Path: "/none", Rule: sedoc.RuleMissing},
		"This answer is missing: a number.": {Path: "/n", Rule: sedoc.RuleMissing}, "There is no such field here. There is: a b, c.": {Path: "/n", Rule: sedoc.RuleUnknown, Allowed: "a_b, c"},
		`"a\tb" is not allowed here. Allowed: a number.`: {Path: "/n", Rule: sedoc.RuleValue, Observed: "a\tb"}, long + "… is not allowed here. Allowed: a number.": {Path: "/n", Rule: sedoc.RuleValue, Observed: long + "x"},
		"This is not allowed here. Allowed: a number.": {Path: "/n", Rule: sedoc.RuleValue, Observed: `{"a":1}`},
	} {
		if b := problem(e, map[string]string{"/n": "a number"}[e.Path]); b.Text != want || b.Pointer != e.Path || b.wrong != (e.Rule != sedoc.RuleMissing) {
			t.Errorf("%+v says %+v; want %q", e, b, want)
		}
	}
	for _, c := range [][4]string{{"", " \n ", "somebody with no name", ""}, {"Kim &quot;K&quot;", "a\x1b[2J &lt;b&gt;\n\tc", `Kim "K"`, "a [2J <b> c"}, {long + "x", "y", long + "…", "y"}} {
		page := `<input id="se-who" type="text" value="` + c[0] + `"><textarea id="se-comment" rows="3">` + c[1] + `</textarea>`
		if who, says := comment([]byte(page)); who != c[2] || says != c[3] {
			t.Errorf("%q wrote %q; want %q, %q", who, says, c[2], c[3])
		}
	}
}

// PG2.2: a store that fails, or answers with something else, is said: nothing reads as saved, and a comment that is kept nowhere says so.
//
// serves: IF5.b
func TestAStoreThatFailsIsSaid(t *testing.T) {
	broken, good := errors.New("the store is gone"), pugh(t)
	w := newWorld(t, map[string]string{f1: requirement})
	w.stored(good)
	was, call, act := w.fields(), w.Call, ""
	var reply msg.Message // nil: the act fails
	w.Module.Call = func(name string, args map[string]any) (msg.Message, error) {
		switch {
		case name != act:
			return call(name, args)
		case reply != nil:
			return reply, nil
		}
		return nil, broken
	}
	const says = `<textarea id="se-comment">Too slow.</textarea>`
	doc, item := w.filled(ref(t, "pugh"), store, good, set(t, good, "/title", "New")), w.requirement(f1, was, set(t, was, "/title", "New"))
	for _, c := range []struct {
		act   string
		reply msg.Message
		page  []byte
	}{
		{sedoc.PatchName, nil, doc}, {sedoc.GetName, nil, doc}, {"items/put", nil, item}, {"items/get", nil, item},
		{sedoc.GetName, &msg.Answer{}, doc}, {sedoc.GetName, &msg.Item{}, doc}, {"items/get", &msg.Answer{}, item},
	} {
		act, reply = c.act, c.reply
		before := w.text()
		for _, more := range []string{"", says} {
			res, err := w.Read([]byte(string(c.page)+more), "")
			var r *msg.Refusal
			if gone := errors.As(err, &r) && r.ID == errid.PagesFormGone; (reply == nil) != errors.Is(err, broken) || (reply != nil) != gone || res.Item != "" || w.text() != before {
				t.Errorf("%s answers %v: %+v, %v", act, reply, res, err)
			} else if gone && strings.Contains(r.Cause, "a comment of somebody with no name, which is not kept yet") != (more != "") {
				t.Errorf("%s: the comment: %v", act, err)
			}
		}
	}
	act, reply = notesAdd, nil
	if r := w.read(append(doc, says...), ""); r.Saved != 1 || r.Comment != `Comment of somebody with no name: "Too slow.". It is kept nowhere (the store is gone): write it down.` {
		t.Errorf("%+v", r)
	}
}

// PG2.2: a form of one template never goes into a file of another one, and a whole document that loses an answer is a draft again.
//
// serves: IF5.b
func TestAFormFitsItsFile(t *testing.T) {
	w := newWorld(t, map[string]string{f1: requirement})
	good := pugh(t)
	w.stored(good)
	w.refused(w.filled(ref(t, "retro"), store, good, good), "", errid.PagesFormChanged)
	w.refused(w.filled(w.refOf("stepitem"), f1, w.fields(), w.fields()), "", errid.PagesFormChanged)
	w.refused(w.filled(ref(t, "retro"), "", map[string]any{}, map[string]any{"title": "X"}), store, errid.PagesFormFile)
	r := w.read(w.filled(ref(t, "pugh"), store, good, set(t, good, "/title", nil)), "./decisions//store.md") // one path, written in another way
	if d := w.doc(store); d.State != sedoc.Draft || r.Saved != 1 || !slices.Equal(places(r), []string{"/title"}) || !alike(d.Instance, set(t, good, "/title", nil)) {
		t.Errorf("%+v: %s %v", r, d.State, d.Instance)
	}
	was, now := object(t, `{"a/b":1,"c":2,"d":3}`), object(t, `{"a/b":9,"~e":1,"d":3}`)
	b, _ := json.Marshal(diff(was, now))
	if want := `[{"op":"remove","path":"/c"},{"op":"add","path":"/a~1b","value":9},{"op":"add","path":"/~0e","value":1}]`; string(b) != want || changed(was, now) != 3 {
		t.Errorf("%s, %d changed", b, changed(was, now))
	}
}

// PG2.3, Story 15: what the pages of a project find by an ID or by a file, and what they say of the rest. Without obs nobody knows the places of a
// document, and its comments come in all the same.
//
// serves: IF5.a, IF4.c
func TestWhatTheProjectHolds(t *testing.T) {
	own := data.ReviewDir + ".gitignore"
	w := newWorld(t, map[string]string{f1: requirement, "docs/req/noid.md": strings.Replace(requirement, "id: F1\n", "", 1), "docs/new.md": "Text.\n", own: "*.html\n"})
	w.stored(pugh(t))
	by := &msg.Request{Actor: "person", Proof: "typed command"}
	for id, want := range map[string]string{"F1": f1 + " F1", store: store + " ", "docs/req/noid.md": "docs/req/noid.md noid"} {
		if e, err := w.pages.find(by, id); err != nil || !strings.HasPrefix(e.Home+" "+e.ID, want) || e.Template == "" || e.State == "" || len(e.Instance) == 0 {
			t.Errorf("%s: %+v %v", id, e, err)
		}
	}
	for id, want := range map[string]string{"F9": "nothing in the project has this ID", "docs/new.md": "the file names no template", "docs/none.md": "docs/none.md"} {
		if e, err := w.pages.find(by, id); err == nil || !strings.Contains(err.Error(), want) || e.Home != "" {
			t.Errorf("%s: %+v %v; want %q", id, e, err, want)
		}
	}
	err := w.pages.comments("docs/a b.md").Write("x.json", []byte("{}"))
	b, _ := w.tree.Read(data.ReviewDir + "comments/docs-a b.md/x.json")
	if ignore, _ := w.tree.Read(own); err != nil || string(b) != "{}" || string(ignore) != "*.html\n" { // the person wrote that one
		t.Errorf("%v: %q, and .gitignore %q", err, b, ignore)
	}
	for _, e := range []error{msg.Refuse(errid.PagesObs, "a", "b", "c"), msg.Refuse(errid.PagesUnknown, "a", "b", "c"), errors.New("broken link")} {
		w.pages.Build = func(frame.Page) ([]byte, error) { return nil, e }
		var r *msg.Refusal
		if p, err := w.pages.today("docs/new.md"); p.Name != "docs/new.md" || p.Nodes != nil || (err == nil) != (errors.As(e, &r) && r.ID == errid.PagesObs) {
			t.Errorf("%v: %+v %v", e, p, err)
		}
	}
	if _, err := w.pages.document("docs/none.md"); err == nil || !strings.Contains(err.Error(), "the document docs/none.md cannot be read: not found") {
		t.Error(err)
	}
}

// Two mistakes at once: an old key in the marks and a wrong name of the winner. What is allowed for the name comes from the candidates, and these
// stay in, though a check of the whole document finds their fault at the candidate and not at the mark.
//
// serves: IF5.b
func TestTheChoicesStayWhereAnotherAnswerIsWrong(t *testing.T) {
	w := newWorld(t, nil)
	pugh, err := sedoc.Load(std.FS, "pugh")
	if err != nil {
		t.Fatal(err)
	}
	k, err := w.kind(pugh.Ref())
	if err != nil {
		t.Fatal(err)
	}
	b, err := std.FS.ReadFile("pugh/examples/valid/bike-light.json")
	if err != nil {
		t.Fatal(err)
	}
	doc := object(t, string(b))
	marks := doc["candidates"].([]any)[1].(map[string]any)["marks"].(map[string]any)
	marks["old-key"] = map[string]any{"mark": 1.0}
	doc["winner"].(map[string]any)["candidate"] = "nobody"
	said := ""
	for _, p := range k.check(doc) {
		if p.Pointer == "/winner/candidate" {
			said = p.Text
		}
	}
	if !strings.Contains(said, "today, sensor, dynamo") {
		t.Errorf("the winner: %q", said)
	}
}
