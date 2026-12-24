package forms

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/sedoc"
)

const doorKey = "a1b2"

// opened is a world whose agent answers door/page, as the local door does; with no door it refuses.
func opened(t *testing.T, door bool, project map[string]string) *world {
	t.Helper()
	w := newWorld(t, project)
	stop, err := w.pages.Serve()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	stop, err = w.agent.Answer(doorPageName, func(msg.Message) ([]msg.Message, error) {
		if !door {
			return nil, msg.Refuse(errid.AgentDoorNone, "no local port of SE is open", "a port", "install SE")
		}
		return []msg.Message{&msg.Answer{Text: doorKey, Link: "http://127.0.0.1:27190/form/" + doorKey}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return w
}

// call asks the pages as the agent module, and gives the answer or the refusal.
func (w *world) call(name string, args map[string]any) (*msg.Answer, *msg.Refusal) {
	w.t.Helper()
	port := w.agent
	if name == FilledName { // a command of the shell waits
		port = w.shell
	}
	ms, err := port.Call(name, &msg.Request{Kind: name, Actor: "agent", Session: "s-1", Args: args})
	var no *msg.Refusal
	if errors.As(err, &no) {
		return nil, no
	}
	if err != nil {
		w.t.Fatal(err)
	}
	return ms[0].(*msg.Answer), nil
}

// filledPage puts the answers into the page that the browser got, as its script does.
func (w *world) filledPage(page string, answers string) string {
	w.t.Helper()
	at := answersBlock.FindStringSubmatchIndex(page)
	if at == nil {
		w.t.Fatal("the page has no answers")
	}
	return page[:at[2]] + answers + page[at[3]:]
}

// waiting asks pages/filled for the wait of that name, and gives its answer or refusal once it ends.
func (w *world) waiting(name string) <-chan any {
	w.t.Helper()
	out := make(chan any, 1)
	go func() {
		a, no := w.call(FilledName, map[string]any{"key": name})
		if no != nil {
			out <- no
			return
		}
		out <- a
	}()
	return out
}

// save presses Save on the page with the answers, and gives what the page gets, and the page as its script changes it then.
func (w *world) save(page, answers string) (saved, string) {
	w.t.Helper()
	page = w.filledPage(page, answers)
	a, no := w.call(ServedName, map[string]any{"key": doorKey, "page": page})
	if no != nil {
		w.t.Fatal(no)
	}
	var s saved
	if err := json.Unmarshal([]byte(a.Text), &s); err != nil {
		w.t.Fatal(err)
	}
	if s.Home == "" {
		return s, page
	}
	head, _, _ := strings.Cut(page, "<title>")
	page = regexp.MustCompile(`<meta name="se-h(ome|ash)"[^>]*>\n`).ReplaceAllString(head, "") + `<meta name="se-home" content="` + s.Home + `"><meta name="se-hash" content="` + s.Hash + `">` + page[len(head):]
	at := regexp.MustCompile(`(?s)id="se-instance">(.*?)</script>`).FindStringSubmatchIndex(page)
	return s, page[:at[2]] + s.Instance + page[at[3]:]
}

func got[T any](t *testing.T, c <-chan any) T {
	t.Helper()
	select {
	case v := <-c:
		out, ok := v.(T)
		if !ok {
			t.Fatalf("%+v", v)
		}
		return out
	case <-time.After(5 * time.Second):
		t.Fatal("the wait does not end")
	}
	panic("no")
}

// UC21: a person fills in the form of an item at their computer and presses Save, and the agent goes on by itself. An answer that is
// not allowed is named on the page, which stays open; the page closes once the form is complete.
//
// serves: IF4.h
func TestAPersonFillsInAFormAndTheAgentGoesOn(t *testing.T) {
	w := opened(t, true, map[string]string{"docs/req/f1.md": requirement})
	a, no := w.call(Name, map[string]any{"file": "F1"})
	if no != nil {
		t.Fatal(no)
	}
	if !a.NeedsPerson || a.Link != "http://127.0.0.1:27190/form/"+doorKey || !strings.Contains(a.Text, "docs/req/f1.md in the browser on this computer") ||
		!strings.Contains(strings.Join(a.Lines, "\n"), "se form wait "+waitName(doorKey, 0)+";") {
		t.Errorf("the link: %+v", a)
	}
	shown, no := w.call(ServedName, map[string]any{"key": doorKey})
	if no != nil || !strings.Contains(shown.Text, "data-send") || !strings.Contains(shown.Text, "SE writes your answers into the project") || strings.Contains(shown.Text, "give the file back") {
		t.Fatalf("the page: %v %.300s", no, shown.Text)
	}

	agent := w.waiting(waitName(doorKey, 0))
	said, page := w.save(shown.Text, strings.Replace(wholeRequirement, `"functional"`, `"guess"`, 1))
	if !said.Open || !strings.Contains(said.Text, "1 answer needs a look, listed below. You can correct it here and press Save again.") || len(said.Lines) == 0 || !strings.Contains(said.Lines[0], "guess") ||
		strings.Contains(said.Text+strings.Join(said.Lines, ""), "pag-") {
		t.Fatalf("a wrong answer: %+v", said)
	}
	if b, _ := w.tree.Read("docs/req/f1.md"); !strings.Contains(string(b), "title: The road") || strings.Contains(string(b), "guess") {
		t.Errorf("the good answers are not in the item: %s", b)
	}
	told := got[*msg.Answer](t, agent)
	if last := told.Lines[len(told.Lines)-1]; !strings.HasPrefix(told.Text, "Saved ") || !strings.HasSuffix(last, "se form wait "+waitName(doorKey, 1)) {
		t.Errorf("the agent hears %+v", told)
	}

	agent = w.waiting(waitName(doorKey, 1)) // the correction
	said, _ = w.save(page, wholeRequirement)
	if said.Open || !strings.Contains(said.Text, "The form is complete, and you can close this page.") {
		t.Fatalf("all good: %+v", said)
	}
	if told := got[*msg.Answer](t, agent); len(told.Lines) != 0 || told.Link != "docs/req/f1.md" {
		t.Errorf("the agent hears %+v", told)
	}
	if b, _ := w.tree.Read("docs/req/f1.md"); !strings.Contains(string(b), "kind: functional") {
		t.Errorf("the item: %s", b)
	}
	if _, no := w.call(ServedName, map[string]any{"key": doorKey}); no == nil || no.ID != errid.PagesFormClosed {
		t.Errorf("a complete form is still open: %v", no)
	}
	if a, no := w.call(FilledName, map[string]any{"key": waitName(doorKey, 0)}); no != nil || a.Link != "docs/req/f1.md" { // an agent that waits only now
		t.Errorf("a late wait: %+v %v", a, no)
	}
	w.pages.Clock.(*clock.Fake).Advance(after)
	for _, name := range []string{waitName(doorKey, 2), waitName(doorKey, 0) + ".-1", waitName(doorKey, 0) + ".x", doorKey, "0"} {
		if _, no := w.call(FilledName, map[string]any{"key": name}); no == nil || no.ID != errid.PagesFormClosed {
			t.Errorf("a wait for %s, which nothing ends: %v", name, no)
		}
	}
	if _, no := w.call(ServedName, map[string]any{"key": doorKey, "page": page}); no == nil || no.ID != errid.PagesFormClosed {
		t.Errorf("a complete form takes a Save after its time: %v", no)
	}
}

// The form of something new makes its file at the first Save. With nobody who waits, the page says what the person does.
//
// serves: IF4.h
func TestAFormForSomethingNew(t *testing.T) {
	w := opened(t, true, nil)
	a, no := w.call(Name, map[string]any{"file": "docs/form-requirement", "to": "docs/new.md"}) // the command line puts the folder before the name
	if no != nil || !strings.Contains(a.Text, "docs/new.md") {
		t.Fatal(no, a)
	}
	shown, _ := w.call(ServedName, map[string]any{"key": doorKey})
	said, page := w.save(shown.Text, `{"id":"F1","title":"The road"}`)
	if !said.Open || !strings.Contains(said.Text, "If nothing happens in the chat, write there that you filled in the form.") {
		t.Fatalf("%+v", said)
	}
	for _, title := range []string{"The long road", "The short road"} { // an answer is corrected on the same page, as often as a person likes
		if said, page = w.save(page, `{"id":"F1","title":"`+title+`"}`); !strings.HasPrefix(said.Text, "Saved 1 answer in docs/new.md.") {
			t.Errorf("%s: %+v", title, said)
		}
		if b, _ := w.tree.Read("docs/new.md"); !strings.Contains(string(b), "title: "+title) {
			t.Errorf("%s is not in the document: %s", title, b)
		}
	}
	if again, no := w.call(ServedName, map[string]any{"key": doorKey}); no != nil || sedoc.Meta([]byte(again.Text), sedoc.HomeMeta) != "docs/new.md" || !strings.Contains(again.Text, "<h1>F1 The short road</h1>") {
		t.Errorf("the page opened again does not hold what is there now: %v", no)
	}
	_ = w.tree.Seed("requirements/F7.md", []byte(strings.Replace(requirement, "id: F1", "id: F7", 1)))
	w.pages.Owners = files.Owners{"docs/": "process"}
	for _, c := range []struct {
		file, to string
		id       errid.ID
	}{{"form-requirement", "", errid.PagesFormFile}, {"form-requirement", "docs/new.md", errid.PagesFormFile}, {"F1", "docs/other.md", errid.PagesFormFile},
		{"form-requirement", "src/x.md", errid.PagesFormFile}, {"form-requirement", "../../out.md", errid.PagesFormFile}, {"form-requirement", "docs/x.txt", errid.PagesFormFile}, {"requirements/F7.md", "", errid.PagesFormFile}, {"F9", "", errid.PagesFormGone}, {"docs/none.md", "", errid.PagesFormGone}, {"form-nothing", "docs/x.md", errid.PagesUnknown}, {"back.html", "", errid.PagesFormNone}} {
		args := map[string]any{"file": c.file}
		if c.to != "" {
			args["to"] = c.to
		}
		if _, no := w.call(Name, args); no == nil || no.ID != c.id || no.Remedy == "" {
			t.Errorf("%v: %v; want %s", args, no, c.id)
		}
	}
}

// Where the browser of the person does not reach SE, the form is a file, and the answer says why and what each one does: in a cloud
// session, on a computer behind a network, and with no door.
//
// serves: IF4.h
func TestWhereNoBrowserReachesTheFormIsAFile(t *testing.T) {
	for want, c := range map[string]struct {
		env  map[string]string
		door bool
	}{"SE runs in a cloud session": {map[string]string{"CLAUDE_CODE_REMOTE": "true"}, true}, "over the network": {map[string]string{"SSH_CONNECTION": "a b"}, true},
		"SE has no address for it here": {nil, false}} {
		w := opened(t, c.door, map[string]string{"docs/req/f1.md": requirement})
		w.pages.Away = away(c.env)
		a, no := w.call(Name, map[string]any{"file": "docs/req/f1.md"})
		if no != nil {
			t.Fatal(no)
		}
		all := a.Text + "\n" + strings.Join(a.Lines, "\n")
		if !a.NeedsPerson || !strings.HasPrefix(a.Link, "review/") || !strings.Contains(all, want) || !strings.Contains(all, "put the saved file into the chat") || strings.Contains(all, "http") {
			t.Errorf("%s: %+v", want, a)
		}
		if b, err := w.tree.Read(a.Link); err != nil || strings.Contains(string(b), "data-send") || !strings.Contains(string(b), "give the file back") {
			t.Errorf("%s: the file: %v", want, err)
		}
		if len(w.pages.live) != 0 {
			t.Error("an address is open for nobody")
		}
	}
	if s := away(map[string]string{"CLAUDE_CODE_REMOTE": "false"}); s != "" {
		t.Errorf("at the computer of the person: %s", s)
	}
}

// told is a clock that says when somebody begins to wait on it.
type tells chan struct{}

type told struct {
	*clock.Fake
	begun tells
}

func (c told) After(d time.Duration) <-chan time.Time {
	at := c.Fake.After(d)
	select {
	case c.begun <- struct{}{}:
	default:
	}
	return at
}

// Story 15: somebody else changes the file between two Saves of one page. What the person did not touch stays as the other one left it,
// and a value that both changed is named, also at the second Save.
//
// serves: IF4.h
func TestSomebodyElseBetweenTwoSaves(t *testing.T) {
	w := opened(t, true, map[string]string{"docs/req/f1.md": requirement})
	if _, no := w.call(Name, map[string]any{"file": "F1"}); no != nil {
		t.Fatal(no)
	}
	shown, _ := w.call(ServedName, map[string]any{"key": doorKey})
	with := func(title, why string) string {
		return strings.NewReplacer("The road", title, "It is so", why, `"kind":"functional",`, "").Replace(wholeRequirement)
	}
	_, page := w.save(shown.Text, with("One", "It is so"))
	b, _ := w.tree.Read("docs/req/f1.md")
	if err := w.tree.Seed("docs/req/f1.md", []byte(strings.Replace(string(b), "why: It is so", "why: Theirs", 1))); err != nil {
		t.Fatal(err)
	}
	said, page := w.save(page, with("Two", "It is so"))
	if b, _ := w.tree.Read("docs/req/f1.md"); !strings.Contains(string(b), "title: Two") || !strings.Contains(string(b), "why: Theirs") {
		t.Errorf("%+v: %s", said, b)
	}
	for range 2 { // it is named again until the person gives in
		said, page = w.save(page, with("Two", "Mine"))
		if !strings.Contains(strings.Join(said.Lines, "\n"), "It says Theirs") && !strings.Contains(strings.Join(said.Lines, "\n"), `It says "Theirs"`) {
			t.Errorf("a value that both changed: %+v", said)
		}
	}
	if b, _ := w.tree.Read("docs/req/f1.md"); !strings.Contains(string(b), "why: Theirs") {
		t.Errorf("the words of the other one are gone: %s", b)
	}
}

// The address closes by itself. The one who waits is told that nobody came, and a wait ends with SE.
//
// serves: IF4.h
func TestAFormClosesByItself(t *testing.T) {
	w := opened(t, true, map[string]string{"docs/req/f1.md": requirement})
	if _, no := w.call(Name, map[string]any{"file": "F1"}); no != nil {
		t.Fatal(no)
	}
	late := make(tells, 1)
	now := w.pages.Clock.(*clock.Fake)
	w.pages.Clock = told{now, late}
	agent := w.waiting(waitName(doorKey, 0))
	<-late // it waits
	now.Advance(OpenFor)
	if no := got[*msg.Refusal](t, agent); no.ID != errid.PagesFormQuiet {
		t.Error(no)
	}
	for name, key := range map[string]string{ServedName: doorKey, FilledName: waitName(doorKey, 0)} {
		if _, no := w.call(name, map[string]any{"key": key}); no == nil || no.ID != errid.PagesFormClosed {
			t.Errorf("%s after its time: %v", name, no)
		}
	}
	if len(w.pages.live) != 0 {
		t.Error("a closed form is kept")
	}

	l := newWorld(t, map[string]string{"docs/req/f1.md": requirement})
	gone := make(chan struct{})
	l.pages.open(doorKey, &live{until: l.pages.Clock.Now().Add(OpenFor)})
	close(gone)
	if _, err := l.pages.filled(&msg.Request{Args: map[string]any{"key": waitName(doorKey, 0)}}, gone); err == nil || !strings.Contains(err.Error(), "SE starts again") {
		t.Errorf("SE ends: %v", err)
	}
}

// wholeRequirement is each answer of a requirement.
const wholeRequirement = `{"id":"F1","title":"The road","kind":"functional","status":"review","statement":"SE shall name the road","phases":["6"],"facets":[{"verification":{"methods":["test"],"pass":"Test: it does"}}],"why":"It is so","traces":["UC1"]}`
