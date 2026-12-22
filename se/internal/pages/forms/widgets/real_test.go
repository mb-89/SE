package widgets

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"se/internal/io/programs"
	"se/internal/sedoc"
	"se/std"
	"se/tests/pages"
)

// The real suite (SE_REAL=1) opens forms in Chromium through Node and Playwright, with the network off.

type step struct {
	Do   string `json:"do"`
	At   string `json:"at"`
	Text string `json:"text"`
}

type job struct {
	Page  string `json:"page"`
	Width int    `json:"width"`
	Steps []step `json:"steps"`
	Save  string `json:"save,omitempty"`
}

// did is what one job gave: the document after the page opened, after each step, and from the saved copy.
type did struct {
	Read   []string
	Block  string
	Scroll int
	Errors []string
	Seen   []string // what the page says in place of a list with no entry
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

// page writes the page of a document of se-std with the form d in place of its body, and gives its path.
func page(t *testing.T, d Drawn) string {
	t.Helper()
	tp, err := sedoc.Load(std.FS, "pugh")
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := tp.Render(sedoc.Doc{Template: tp.Ref(), ID: "D1", State: sedoc.Draft, Instance: tp.Valid["two-options.json"]})
	if err != nil {
		t.Fatal(err)
	}
	head, rest, _ := strings.Cut(string(b), "<body>")
	_, data, _ := strings.Cut(rest, `<script type="application/json" id="se-instance">`)
	head = strings.Replace(head, "</style>", CSS+"</style>", 1)
	p := filepath.Join(t.TempDir(), "form.html")
	html := head + "<body>\n<h1>A form</h1>\n" + d.HTML + "<script>\n" + Script + "</script>\n" + `<script type="application/json" id="se-instance">` + data
	if err := os.WriteFile(p, []byte(html), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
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
		t.Fatalf("%v: %s", err, got)
	}
	for i, d := range out {
		if len(d.Errors) > 0 || d.Scroll > 0 {
			t.Errorf("job %d: errors %v; %d px too wide", i, d.Errors, d.Scroll)
		}
	}
	return out
}

func same(t *testing.T, what, got string, want any) {
	t.Helper()
	if g := decoded(t, []byte(got)); !reflect.DeepEqual(g, want) {
		b, _ := json.Marshal(want)
		t.Errorf("%s:\ngot  %s\nwant %s", what, got, b)
	}
}

// w is the selector of the widget name.
func w(name string) string { return fmt.Sprintf("[data-n=%q]", name) }

// W-R1 (IF4.c): each valid example comes back as it was, and one edit of each kind with its type. A word where a
// number belongs stays text. The page shows no fault of the page test kit.
func TestRealFormRoundTrip(t *testing.T) {
	needNode(t)
	schema, doc := kinds(t)
	names, docs := []string{"kinds"}, []any{doc}
	var jobs []job
	add := func(s cue.Value, doc any, ps ...Problem) {
		p := page(t, form(t, s, doc, ps...))
		jobs = append(jobs, job{Page: p, Width: 412}, job{Page: p, Width: 1280})
	}
	add(schema, doc)
	for name, e := range shipped(t) {
		for ex, d := range e.docs {
			names, docs = append(names, name+" "+ex), append(docs, d)
			add(e.schema, d)
		}
		names, docs = append(names, name+" new"), append(docs, map[string]any{})
		add(e.schema, map[string]any{})
	}
	edits := []struct {
		step
		name string
		want any
	}{
		{step{"fill", w("title") + " textarea", "\n\n<b>New</b>"}, "title", "\n\n<b>New</b>"},
		{step{"check", w("result") + ` input[value='"failed"']`, ""}, "result", "failed"},
		{step{"check", w("status") + ` input[value='"done"']`, ""}, "status", "done"},
		{step{"check", w("status") + ` input[value='']`, ""}, "status", nil},
		{step{"select", w("site") + " select", `"road"`}, "site", "road"},
		{step{"select", w("site") + " select", ""}, "site", nil},
		{step{"fill", w("runs") + " input", " 12 "}, "runs", 12.0},
		{step{"fill", w("runs") + " input", "ten"}, "runs", "ten"},
		{step{"fill", w("runs") + " input", "12345678901234567890"}, "runs", "12345678901234567890"},
		{step{"fill", w("distance") + " input", "-0.5"}, "distance", -0.5},
		{step{"fill", w("distance") + " input", ""}, "distance", nil},
		{step{"check", w("repeat") + ` input[value='true']`, ""}, "repeat", true},
		{step{"fill", w("people") + " .entry >> nth=2 >> input", "Eva"}, "people", []any{"Ana Lima", "", "Eva"}},
		{step{"fill", w("levels") + " input", "1"}, "levels", []any{1.0, 3.0}},
		{step{"check", w("sky") + ` input[value='"dry"']`, ""}, "weather", map[string]any{"sky": "dry", "temperature": -6.0}},
		{step{"check", w("marks") + ` .item >> nth=1 >> input[value='0']`, ""}, "marks", []any{map[string]any{"grade": 1.0, "note_text": "a </script> in a text"}, map[string]any{"grade": 0.0}}},
	}
	all := job{Page: page(t, form(t, schema, doc)), Width: 412}
	for _, e := range edits {
		all.Steps = append(all.Steps, e.step)
	}
	got := drive(t, append(jobs, all)...)
	for i, name := range names {
		same(t, name+" at 412 px", got[2*i].Read[0], docs[i])
		same(t, name+" at 1280 px", got[2*i+1].Read[0], docs[i])
	}
	last, want := got[len(got)-1], copied(t, doc)
	for i, e := range edits {
		if want[e.name] = e.want; e.want == nil {
			delete(want, e.name)
		}
		same(t, e.At, last.Read[i+1], want)
	}
	same(t, "the block se-answers", last.Block, want)

	kit := pages.Kit{Programs: programs.Real{}, Shots: os.Getenv("SE_SHOTS")}
	pugh := shipped(t)["se-std/pugh"]
	bad := copied(t, pugh.docs["two-options.json"])
	bad["criteria"].([]any)[0].(map[string]any)["weight"] = "ten"
	p := page(t, form(t, pugh.schema, bad, Problem{"/criteria/0/weight", `"ten" is not allowed here. Allowed: a whole number from 1 to 5.`}))
	for _, p := range []string{all.Page, p} {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if r := kit.Check(p, b, func(string) (bool, string) { return true, "" }, nil); len(r.Findings) > 0 {
			t.Error(r)
		}
	}
}

// W-R2: a page that was edited, saved as HTML and opened again gives the same answers, and still the document that it
// was drawn from.
func TestRealSavedCopyKeepsAnswers(t *testing.T) {
	needNode(t)
	schema, doc := kinds(t)
	save := filepath.Join(t.TempDir(), "saved.html")
	got := drive(t, job{Page: page(t, form(t, schema, doc)), Save: save, Steps: []step{
		{"fill", w("plate") + " input", "AB"},
		{"check", w("result") + ` input[value='"stopped"']`, ""},
		{"select", w("site") + " select", `"road"`},
		{"click", w("people") + " > .btn", ""},
		{"fill", w("people") + " .entry:last-child input", "New"},
		{"click", w("marks") + " > .btn", ""},
		{"check", w("marks") + ` .item:last-child input[value='1']`, ""},
		{"fill", w("marks") + " .item:last-child textarea", "\n</textarea></script>"},
	}})[0]
	n := len(got.Read)
	if got.Read[n-1] != got.Read[n-2] || got.Read[n-1] == got.Read[0] {
		t.Errorf("the copy gives\n%s\nthe page gave\n%s", got.Read[n-1], got.Read[n-2])
	}
	same(t, "the block", got.Block, decoded(t, []byte(got.Read[n-1])))
	b, err := os.ReadFile(save)
	if err != nil {
		t.Fatal(err)
	}
	if d, err := sedoc.Pull(b); err != nil || d.ID != "D1" {
		t.Errorf("the saved copy is no page of its document: %v %v", d, err)
	}
}

// W-R3: added and removed entries and items come back in order, and the choices of two added items are apart.
func TestRealAddAndRemove(t *testing.T) {
	needNode(t)
	pugh := shipped(t)["se-std/pugh"]
	doc := copied(t, pugh.docs["two-options.json"])
	doc["candidates"].([]any)[1].(map[string]any)["marks"].(map[string]any)["price"] = map[string]any{"mark": 1}
	add, items := w("candidates")+" > .btn", w("candidates")+" > .list > .item"
	schema, kinds := kinds(t)
	got := drive(t,
		job{Page: page(t, form(t, pugh.schema, doc)), Steps: []step{
			{"click", w("price") + " .btn", ""},
			{"click", add, ""},
			{"click", add, ""},
			{"check", items + " >> nth=2 >> " + w("precision") + " input[value='2']", ""},
			{"check", items + " >> nth=3 >> " + w("precision") + " input[value='-1']", ""},
			{"click", items + ":first-child > .btn", ""},
		}},
		job{Page: page(t, form(t, schema, kinds)), Steps: []step{
			{"click", w("people") + " .entry:first-child .btn", ""},
			{"click", w("levels") + " .entry:first-child .btn", ""},
			{"click", w("levels") + " .entry:first-child .btn", ""},
			{"click", w("levels") + " > .btn", ""},
			{"fill", w("levels") + " .entry input", "2"},
		}})
	want := copied(t, pugh.docs["two-options.json"])
	same(t, "without the price", got[0].Read[1], want)
	mark := func(n float64) map[string]any {
		return map[string]any{"marks": map[string]any{"precision": map[string]any{"mark": n}}}
	}
	want["candidates"] = []any{want["candidates"].([]any)[1], mark(2), mark(-1)}
	same(t, "two added, one removed", got[0].Read[6], want)
	kinds["people"] = []any{"", "Berg, Tom"}
	same(t, "one entry less", got[1].Read[1], kinds)
	kinds["levels"] = []any{2.0}
	same(t, "a new entry", got[1].Read[5], kinds)
}

// A list that the template requires and that may be empty is [] once the person worked on the form, so that a card with
// no input can be finished. One that needs an entry stays missing, and an optional group stays away.
func TestRealEmptyRequiredList(t *testing.T) {
	needNode(t)
	src := `#T: close({
	title!: string
	in!: [...string]
	parts!: [...close({name!: string})]
	where!: [_, ...] & [...string]
	more?: close({
		list!: [...string]
		note?: string
	})
})`
	schema := cuecontext.New().CompileString(src).LookupPath(cue.ParsePath("#T"))
	save := filepath.Join(t.TempDir(), "saved.html")
	got := drive(t, job{Page: page(t, form(t, schema, map[string]any{})), Save: save, Steps: []step{
		{"fill", w("title") + " textarea", "A"},
		{"fill", w("note") + " textarea", "n"},
		{"seen", w("in") + " .list", ""},
		{"click", w("in") + " > .btn", ""},
		{"seen", w("in") + " .list", ""},
		{"fill", w("in") + " .entry input", "WP1"},
		{"click", w("in") + " .entry .btn", ""},
	}})[0]
	if !reflect.DeepEqual(got.Seen, []string{`"No entry"`, "none"}) {
		t.Errorf("an empty list and one with an entry say %q", got.Seen)
	}
	want := map[string]any{"title": "A", "in": []any{}, "parts": []any{}}
	same(t, "untouched", got.Read[0], map[string]any{})
	same(t, "a title", got.Read[1], want)
	want["more"] = map[string]any{"list": []any{}, "note": "n"}
	same(t, "a note in the group", got.Read[2], want)
	same(t, "one entry", got.Read[6], map[string]any{"title": "A", "in": []any{"WP1"}, "parts": []any{}, "more": want["more"]})
	same(t, "its entry is removed", got.Read[7], want)
	same(t, "the saved copy", got.Read[8], want)
}
