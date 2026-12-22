package forms

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/sedoc"
	"se/tests/pages"
)

// The real suite (SE_REAL=1) opens the form pages in Chromium: as files with the network off, and served by SE.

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
	a, err := map[string]func(*msg.Request) (*msg.Answer, error){ShowName: w.pages.show, data.SnapshotName: w.pages.snapshot, Name: w.pages.take}[name](r)
	if err != nil {
		w.t.Fatal(err)
	}
	return a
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

// F-R1 (IF4.c): the pages pass the page test kit at 412 and 1280 pixels, light and dark.
func TestRealFormKit(t *testing.T) {
	needNode(t)
	w := newWorld(t, nil)
	kit := pages.Kit{Programs: programs.Real{}, Shots: os.Getenv("SE_SHOTS")}
	for _, name := range []string{"form-se-std-pugh", "form-requirement"} {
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

// F-R3: Send writes the answers; a wrong one comes back marked, with what was typed. An open page is never drawn again by
// itself. A saved file holds no address of SE. When SE is gone the page offers Save.
func TestRealSend(t *testing.T) {
	needNode(t)
	w := newWorld(t, nil)
	link := w.ask(ShowName, map[string]any{"page": "form-requirement"}).Link
	file := filepath.Join(t.TempDir(), "f.html")
	got := drive(t, job{URL: link, Steps: append(append([]step{
		{"fill", at("title") + "textarea", "Typed"}, {"wait", "", "5500"}, {"value", at("title") + "textarea", ""},
		{"click", "#se-act", ""}, {"says", "", "Name the file"},
		{"fill", "#se-file", "docs/req/f31.md"}, {"fill", at("id") + "input", "31"}}, theRest()...), step{"click", "#se-act", ""}, step{"says", "", "needs a look"},
		step{"value", at("id") + "input", ""}, step{"text", at("id") + ".err", ""}, step{"count", ".dictate", ""}, step{"shot", "", shot(t, "send.png")},
		step{"fill", at("id") + "input", "F31"}, step{"click", "#se-act", ""}, step{"says", "", "Saved 1 answer in docs/req/f31.md."},
	)})[0]
	if c := got.Count; len(c) != 4 || c[3] == 0.0 || c[0] != "Typed" || c[1] != "31" || !strings.Contains(c[2].(string), "not allowed here") {
		t.Errorf("%v", c)
	}
	if b, _ := w.tree.Read("docs/req/f31.md"); !strings.Contains(string(b), "id: F31") || !strings.Contains(string(b), "title: Typed") {
		t.Errorf("the item: %s", b)
	}
	if !strings.Contains(got.Address, "item=docs%2Freq%2Ff31.md") {
		t.Errorf("the address %s does not name the item", got.Address)
	}
	link = w.ask(ShowName, map[string]any{"page": "form-requirement", "item": "docs/req/f31.md"}).Link
	w.pages.serve.Close()
	link = w.ask(ShowName, map[string]any{"page": "form-requirement", "item": "docs/req/f31.md"}).Link
	_, token, _ := strings.Cut(link, "t=")
	got = driveAndStop(t, w, link, file)
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Count[0].(string), "SE does not answer") || strings.Contains(string(b), token) || strings.Contains(string(b), "127.0.0.1") {
		t.Errorf("%v; the token or an address is in the file: %v", got.Count, strings.Contains(string(b), token))
	}
}

// driveAndStop opens the page while SE serves it, and sends once SE is gone.
func driveAndStop(t *testing.T, w *world, link, file string) did {
	t.Helper()
	w.pages.serve.Touch = func() { time.AfterFunc(700*time.Millisecond, w.pages.serve.Close) } // the page is there, and then SE goes
	return drive(t, job{URL: link, Steps: []step{{"fill", at("title") + "textarea", "Later"}, {"wait", "", "1200"}, {"click", "#se-act", ""},
		{"says", "", "SE does not answer"}, {"text", "#se-says", ""}, {"save", "", file}}})[0]
}

func shot(t *testing.T, name string) string {
	if d := os.Getenv("SE_SHOTS"); d != "" {
		return filepath.Join(d, name)
	}
	return filepath.Join(t.TempDir(), name)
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
	if !strings.Contains(got[0].Read, `"title":"the store of the records"`) || len(got[0].Asked) != 1 || got[0].Count[0] != 0.0 || got[0].Count[1] != 2.0 {
		t.Errorf("%+v", got[0])
	}
	if !strings.Contains(got[1].Count[0].(string), "no dictation") {
		t.Errorf("%+v", got[1])
	}
}

// A page needs its token and its own Host, also for a Send; nothing is written without them.
func TestServerRefusesStrangers(t *testing.T) {
	w := newWorld(t, nil)
	link := w.ask(ShowName, map[string]any{"page": "form-requirement"}).Link
	defer w.pages.serve.Close()
	get := func(method, url, host, body string) int {
		r, _ := http.NewRequest(method, url, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if host != "" {
			r.Host = host
		}
		a, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		_ = a.Body.Close()
		return a.StatusCode
	}
	bare, _, _ := strings.Cut(link, "?")
	for name, c := range map[string]struct{ got, want int }{
		"the page":        {get("GET", link, "", ""), 200},
		"no token":        {get("GET", bare, "", ""), 401},
		"a wrong token":   {get("GET", bare+"?t=x", "", ""), 401},
		"another host":    {get("GET", link, "evil.example", ""), 421},
		"no such page":    {get("GET", strings.Replace(link, "form-requirement", "form-x", 1), "", ""), 404},
		"a send, no key":  {get("POST", bare+"/send", "", `{}`), 401},
		"a send, no JSON": {get("POST", strings.Replace(link, "?", "/send?", 1), "", `x`), 400},
	} {
		if c.got != c.want {
			t.Errorf("%s: %d; want %d", name, c.got, c.want)
		}
	}
}
