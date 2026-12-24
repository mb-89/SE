package forms

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/form"
	"se/internal/sedoc"
	"se/tests/pages"
)

// The real suite (SE_REAL=1) opens the form pages in Chromium, as files with the network off.

type step struct {
	Do   string `json:"do"`
	At   string `json:"at"`
	Text string `json:"text"`
}

type job struct {
	URL     string `json:"url"`
	Width   int    `json:"width"`
	Offline bool   `json:"offline"`
	Speech  string `json:"speech"`
	Steps   []step `json:"steps"`
}

type did struct {
	Read, Says, Address string
	Errors, Asked       []string
	Count               []any
	Scroll              int
}

func needNode(t *testing.T) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	if err := exec.Command("node", "-e", "require('playwright')").Run(); err != nil {
		t.Skipf("node with Playwright is not there: %v; remedy: %s", err, pages.Install)
	}
}

func drive(t *testing.T, jobs ...job) []did {
	t.Helper()
	b, _ := json.Marshal(jobs)
	f := filepath.Join(t.TempDir(), "jobs.json")
	if err := os.WriteFile(f, b, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", filepath.Join("testdata", "drive.cjs"), f)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	got, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	var out []did
	if err := json.Unmarshal(got, &out); err != nil {
		t.Fatal(err)
	}
	for i, d := range out {
		if len(d.Errors) > 0 || d.Scroll > 0 {
			t.Errorf("job %d: errors %v, %d px too wide", i, d.Errors, d.Scroll)
		}
	}
	return out
}

func (w *world) ask(name string, args map[string]any) *msg.Answer {
	w.t.Helper()
	r := &msg.Request{Kind: name, Args: args, Actor: "person"}
	a, err := map[string]func(*msg.Request) ([]msg.Message, error){data.SnapshotName: w.pages.snapshot, Name: w.pages.take}[name](r)
	if err != nil {
		w.t.Fatal(err)
	}
	return a[0].(*msg.Answer)
}

// file makes the snapshot of a form and gives its path on the disk.
func (w *world) file(page, item string) string {
	w.t.Helper()
	b, err := w.tree.Read(w.ask(data.SnapshotName, map[string]any{"page": page, "choices": "item=" + item}).Link)
	if err != nil {
		w.t.Fatal(err)
	}
	p := filepath.Join(w.t.TempDir(), page+".html")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		w.t.Fatal(err)
	}
	return p
}

func at(name string) string { return `[data-n="` + name + `"] ` }

// F-R1 (IF4.c): each form page passes the page test kit at 412 and 1280 pixels, light and dark.
func TestRealFormKit(t *testing.T) {
	needNode(t)
	w := newWorld(t, nil)
	kit := pages.Kit{Programs: programs.Real{}, Shots: os.Getenv("SE_SHOTS")}
	ps, err := form.Pages(w.pages.in)
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range ps {
		name := page.Name
		p := w.file(name, "new")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if r := kit.Check(p, b, func(string) (bool, string) { return true, "" }, nil); len(r.Findings) > 0 {
			t.Error(r)
		}
	}
}

// PG2.3 (IF4.c): on a phone, with a finger and with the keyboard open, no form scrolls to the side, each control is at least 44
// pixels, and the bar with Save covers no field that has the keyboard.
func TestRealFormOnAPhone(t *testing.T) {
	needNode(t)
	w := newWorld(t, map[string]string{"docs/req/f1.md": requirement})
	ps, err := form.Pages(w.pages.in)
	if err != nil {
		t.Fatal(err)
	}
	files := []string{w.file("form-requirement", "docs/req/f1.md")}
	for _, page := range ps {
		files = append(files, w.file(page.Name, "new"))
	}
	onPhones(t, files)
}

// PG2.3 (IF4.c): the page of a document reads on a phone without SE and without a server, also a wide matrix, a long word and a
// document that is drawn as the table of its fields.
func TestRealDocumentOnAPhone(t *testing.T) {
	needNode(t)
	in, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("Donaudampfschiff", 5)
	var files []string
	draw := func(tp *sedoc.Template, name string, doc any) {
		page, _, err := tp.Render(sedoc.Doc{Template: tp.Ref(), ID: "x", State: sedoc.Draft, Instance: doc})
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(t.TempDir(), name+".html")
		if err := os.WriteFile(p, page, 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, p)
	}
	for _, tp := range in.Docs {
		for name, doc := range tp.Valid {
			draw(tp, strings.ReplaceAll(tp.Name, "/", "-")+"-"+strings.TrimSuffix(name, ".json"), doc)
		}
		if tp.Name != "pugh" {
			continue
		}
		wide := set(t, pugh(t), "/title", long)
		for i := range 7 {
			c := wide["candidates"].([]any)[1]
			more := set(t, set(t, c, "/key", "more-"+string(rune('a'+i))), "/label", long[:16]+string(rune('a'+i)))
			wide = set(t, wide, "/candidates/-", more)
		}
		draw(tp, "wide-matrix", wide)
	}
	onPhones(t, files)
}

// onPhones opens the pages on two phones and fails for each thing that a person would trip over.
func onPhones(t *testing.T, files []string) {
	t.Helper()
	b, _ := json.Marshal(files)
	list := filepath.Join(t.TempDir(), "pages.json")
	if err := os.WriteFile(list, b, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", filepath.Join("testdata", "phone.cjs"), list)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	var faults []string
	if err != nil || json.Unmarshal(b, &faults) != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	for _, f := range faults {
		t.Error(f)
	}
}

// theRest gives the steps that fill the form of a requirement, but for its ID.
func theRest() []step {
	add := func(name, entry, what string) []step {
		return []step{{"click", at(name) + "> .btn[data-act=add]", ""}, {map[bool]string{true: "select", false: "fill"}[entry == "select"], at(name) + ".list " + entry, what}}
	}
	out := []step{{"check", at("status") + `input[value='"review"']`, ""}, {"fill", at("statement") + "textarea", "SE shall name the road"},
		{"check", at("kind") + `input[value='"functional"']`, ""}, {"fill", at("why") + "textarea", "It is so"}}
	out = append(out, add("phases", "select", "6")...)
	out = append(out, add("traces", "input", "UC1")...)
	out = append(out, step{"click", at("facets") + "> .btn[data-act=add]", ""}, step{"fill", at("pass") + "textarea", "Test: it does"})
	return append(out, add("methods", "select", "test")...)
}

// F-R2 (IF5.b, IT24): with the network off, the form of a requirement is filled, saved, opened again and read by SE. With one
// bad answer SE names one, and takes the others.
// serves: IF5.b
func TestRealFormFilledOffline(t *testing.T) {
	needNode(t)
	w := newWorld(t, nil)
	fill := append([]step{{"fill", at("id") + "input", "F31"}, {"fill", at("title") + "textarea", "The record names the road"}}, theRest()...)
	dir := t.TempDir()
	good, bad := filepath.Join(dir, "good.html"), filepath.Join(dir, "bad.html")
	url := "file://" + w.file("form-requirement", "new")
	got := drive(t,
		job{URL: url, Offline: true, Steps: append(slices.Clone(fill), step{"save", "", good}, step{"open", "", good}, step{"count", ".dictate", ""}, step{"count", ".dictate-wrap .dictate-wrap", ""}, step{"value", at("title") + "textarea", ""})},
		job{URL: url, Offline: true, Steps: append(slices.Clone(fill), step{"fill", at("id") + "input", "31"}, step{"save", "", bad})})
	if want := `{"id":"F31","title":"The record names the road","kind":"functional","status":"review","statement":"SE shall name the road","phases":["6"],"facets":[{"verification":{"methods":["test"],"pass":"Test: it does"}}],"why":"It is so","traces":["UC1"]}`; !same(t, got[0].Read, want) {
		t.Errorf("the saved form holds %s; want %s", got[0].Read, want)
	}
	if c := got[0].Count; len(c) != 3 || c[0] == 0.0 || c[1] != 0.0 || c[2] != "The record names the road" {
		t.Errorf("the saved form opened again: %v", c)
	}
	for file, want := range map[string]int{good: 0, bad: 1} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := w.tree.Seed("back.html", b); err != nil {
			t.Fatal(err)
		}
		a := w.ask(Name, map[string]any{"file": "back.html", "to": "docs/req/" + strings.TrimSuffix(filepath.Base(file), ".html") + ".md"})
		if len(a.Lines) != want || a.Link == "" {
			t.Errorf("%s: %+v", file, a)
		}
	}
	if b, _ := w.tree.Read("docs/req/good.md"); !strings.Contains(string(b), "id: F31") {
		t.Errorf("the item: %s", b)
	}
}

func same(t *testing.T, a, b string) bool {
	t.Helper()
	return sedoc.Hash(object(t, a)) == sedoc.Hash(object(t, b))
}

// F-R4 (IF4.g): spoken words land in the field and in the answers, and nothing is sent; without a speech service the
// microphone shows the hint of the device. A number and a choice have no microphone.
func TestRealDictation(t *testing.T) {
	needNode(t)
	w := newWorld(t, nil)
	url := "file://" + w.file("form-se-std-pugh", "new")
	mic := at("title") + ".dictate"
	got := drive(t,
		job{URL: url, Speech: "the store of the records", Steps: []step{{"click", at("title") + "textarea", ""}, {"click", mic, ""}, {"wait", "", "200"},
			{"click", at("criteria") + ".btn[data-act=add]", ""}, {"count", at("weight") + ".dictate", ""}, {"count", at("criteria") + ".item .dictate", ""}}},
		job{URL: url, Speech: "none", Steps: []step{{"click", mic, ""}, {"text", at("title") + ".dictate-pop.hint", ""}}})
	if !strings.Contains(got[0].Read, `"title":"the store of the records"`) || len(got[0].Asked) != 1 || got[0].Count[0] != 0.0 || got[0].Count[1] == 0.0 {
		t.Errorf("%+v", got[0])
	}
	if !strings.Contains(got[1].Count[0].(string), "no dictation") {
		t.Errorf("%+v", got[1])
	}
}

// UC21: the person presses Save, and SE does not answer any more. The page then gives its file, with all that they typed, and says what
// to do with it. The file is a form that comes back (IF5.b).
//
// serves: IF4.h
func TestRealSaveWithNoSELosesNothing(t *testing.T) {
	needNode(t)
	w := newWorld(t, nil)
	var page []byte
	s := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			http.Error(rw, "broken", http.StatusInternalServerError)
			return
		}
		_, _ = rw.Write(page)
	}))
	defer s.Close()
	var err error
	if page, err = w.pages.draw(&live{by: &msg.Request{Actor: "person"}, page: "form-requirement", item: form.New, to: "docs/new.md"}); err != nil {
		t.Fatal(err)
	}
	kept := filepath.Join(t.TempDir(), "kept.html")
	got := drive(t, job{URL: s.URL, Steps: []step{{"fill", at("title") + "textarea", "The road"}, {"save", "", kept}, {"says", "", "Put it into the chat"}}})
	if !strings.Contains(got[0].Says, "SE does not answer") {
		t.Errorf("the page says %q", got[0].Says)
	}
	b, err := os.ReadFile(kept)
	if err != nil || strings.Contains(string(b), "data-send") || !strings.Contains(string(b), `"title":"The road"`) {
		t.Errorf("the file: %v", err)
	}
	if r := w.read(b, "docs/new.md"); r.Item != "docs/new.md" || r.Saved != 1 {
		t.Errorf("SE reads the file: %+v", r)
	}
}

// UC21: a person corrects an answer on the same page, and types while a Save is under way. No word is lost, and each Save brings what the
// field says. A Save that SE refuses gives a file. The page and SE's reader are the real ones; the door is a stand-in.
//
// serves: IF4.h
func TestRealCorrectionsOnOnePage(t *testing.T) {
	needNode(t)
	w := newWorld(t, nil)
	l := &live{by: &msg.Request{Actor: "person"}, page: "form-requirement", item: form.New, to: "docs/new.md", until: w.pages.Clock.Now().Add(OpenFor)}
	w.pages.open(doorKey, l)
	refuses := false
	s := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		args := map[string]any{"key": doorKey}
		if r.Method == http.MethodPost {
			var sent struct{ Page string }
			if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
				t.Error(err)
			}
			args["page"] = sent.Page
			if refuses {
				_, _ = rw.Write([]byte(`{"text":"SE did not take the answers: no.","refused":true,"open":true}`))
				return
			}
			clock.Real{}.Sleep(400 * time.Millisecond)
		}
		w.pages.mu.Lock()
		defer w.pages.mu.Unlock()
		ms, err := w.pages.served(&msg.Request{Args: args, Actor: "person"})
		if err != nil {
			t.Error(err)
			return
		}
		_, _ = rw.Write([]byte(ms[0].(*msg.Answer).Text))
	}))
	defer s.Close()
	title, saved := at("title")+"textarea", step{"says", "", "Saved 1 answer in docs/new.md"}
	click, clear := step{"click", "#se-act", ""}, step{"wait", "", "600"}
	did := drive(t, job{URL: s.URL, Steps: []step{{"fill", at("id") + "input", "F1"}, {"fill", title, "First"}, {"fill", "#se-comment", "Look here"}, click, {"says", "", "Saved 2 answers in docs/new.md"},
		{"value", "#se-comment", ""}, {"fill", title, "Second"}, click, saved, {"fill", title, "Third"}, click, {"fill", title, "Fourth"}, {"says", "", "You typed more since: press Save again."}}})[0]
	if len(did.Count) != 1 || did.Count[0] != "" {
		t.Errorf("the comment stays, and would be a second note: %v", did.Count)
	}
	if b, _ := w.tree.Read("docs/new.md"); !strings.Contains(string(b), "title: Third") {
		t.Errorf("%s\n%s", did.Says, b)
	}
	drive(t, job{URL: s.URL, Steps: []step{{"fill", title, "Fifth"}, click, clear, {"fill", title, "Sixth"}, click, clear}})
	if b, _ := w.tree.Read("docs/new.md"); !strings.Contains(string(b), "title: Sixth") {
		t.Errorf("the page opened again: %s", b)
	}
	refuses = true
	kept := filepath.Join(t.TempDir(), "kept.html")
	did = drive(t, job{URL: s.URL, Steps: []step{{"fill", title, "Seventh"}, {"save", "", kept}, {"says", "", "Your answers are in this file: form-requirement.html in your downloads."}}})[0]
	b, err := os.ReadFile(kept)
	if err != nil || !strings.Contains(string(b), `"title":"Seventh"`) || !strings.Contains(did.Says, "SE did not take the answers: no.") {
		t.Errorf("a refused Save: %v %q", err, did.Says)
	}
	if r := w.read(b, ""); r.Saved != 1 || len(r.Problems) == 0 {
		t.Errorf("SE reads that file: %+v", r)
	}
}
