package comments_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	sfiles "se/internal/io/files"
	"se/internal/io/programs"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/pages/data"
	"se/internal/pages/frame"
	"se/internal/pages/review"
	"se/internal/pages/review/comments"
)

// The real suite (SE_REAL=1) meets obs, obs-html, Node and Chromium. It needs obs-html of the branch
// claude/se-ui-provisional with obs's programs on the PATH and SE_OBS_STYLE, as PG1.1's real suite says, and Node
// with the pre-installed Playwright and its Chromium (PG3.2 C9). browser.cjs drives the page; Go makes the snapshot
// before and reads the saved files after.

const install = `uv tool install "git+https://github.com/mb-89/obs-html@claude/se-ui-provisional" --with-executables-from obs; ` +
	`check out obs-html-style-generic on claude/se-ui-provisional and set SE_OBS_STYLE to it; Node with Playwright`

func needReal(t *testing.T) string {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	for _, p := range []string{"obs-document", "obs-html", "node"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Fatalf("%s is not installed; remedy: %s", p, install)
		}
	}
	style := os.Getenv("SE_OBS_STYLE")
	if style == "" {
		t.Fatalf("SE_OBS_STYLE is not set; remedy: %s", install)
	}
	return style
}

type noGit struct{}

func (noGit) Exclude(string) error { return nil }

// queue is an app page with an item chapter, as PG3.1's real suite has.
func queue() frame.Page {
	return frame.Page{Title: "Queue", Views: []frame.View{{
		Note: frame.Note{Slug: "queue", Title: "Queue", Body: "Press Bless to bless a package.\n\nThe review copy keeps the reader's view.\n"},
		Items: []frame.Note{
			{Slug: "pg3-1", Title: "PG3.1", Body: "Review copy, shown paged."},
		},
	}}}
}

// snapshot makes the snapshot of the queue with Ana's stored comments through PG1.2's mechanism and gives its path.
func snapshot(t *testing.T, style string) string {
	t.Helper()
	in := &review.Intake{Store: memStore{}, Notes: noNotes{}}
	b, err := os.ReadFile(filepath.Join("..", "testdata", "ana-one.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.Take(review.Page{Name: "queue"}, b); err != nil {
		t.Fatal(err)
	}
	files, err := review.Feed(in.Store)
	if err != nil {
		t.Fatal(err)
	}
	f := frame.Frame{ // the doors as a main builds them (AT1.5 B9)
		Programs: func(env []string) frame.Runner { return programs.Real{Env: append(os.Environ(), env...)} },
		Files:    sfiles.Real{Rules: sfiles.Rules{Temp: os.TempDir()}},
		Style:    style,
	}
	f.Clock = clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	f.Temp = t.TempDir()
	var l data.List
	if err := l.Register(data.Page{Name: "queue", Kind: data.Vault, Document: true, Rule: data.HoldsAll{},
		Content: func(data.Ask) (frame.Page, error) { p := queue(); p.Files = files; return p, nil }}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	d := data.Doors{
		Build: func(p frame.Page) ([]byte, error) {
			out := filepath.Join(t.TempDir(), "page.html")
			if err := f.Build(p, out); err != nil {
				return nil, err
			}
			return os.ReadFile(out)
		},
		Read:  os.ReadFile,
		Write: func(p string, b []byte) error { return os.WriteFile(filepath.Join(dir, filepath.Base(p)), b, 0o644) },
		VCS:   noGit{},
		Clock: f.Clock,
	}
	res, err := data.Snapshot(&l, d, data.Ask{}, "queue", nil)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, filepath.Base(res.Path))
}

type memStore map[string][]byte

func (m memStore) Read(name string) ([]byte, error) {
	b, ok := m[name]
	if !ok {
		return nil, os.ErrNotExist
	}
	return b, nil
}
func (m memStore) Write(name string, b []byte) error { m[name] = b; return nil }
func (m memStore) List() ([]string, error) {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out, nil
}

type noNotes struct{}

func (noNotes) Add(string) error { return nil }

// scene is one browser run: the page to open, the reader, what they do, how the page saves, and where.
type scene struct {
	Page   string `json:"page"`
	Out    string `json:"out"`
	Width  int    `json:"width"`
	Save   string `json:"save"` // "download": no picker, as Firefox and Safari; "handle": the picker's handle
	Reader string `json:"reader"`
	Quote  string `json:"quote,omitempty"`
	Text   string `json:"text,omitempty"`
	Reply  string `json:"reply,omitempty"` // a reply to the comment with this text
	Answer string `json:"answer,omitempty"`
}

// seen is what the browser saw: the comments the saved copy shows when it is opened again offline.
type seen struct {
	Saved   string   `json:"saved"`
	Shown   []string `json:"shown"`
	Message string   `json:"message"`
}

// run drives the browser through one scene and gives what it saw.
func run(t *testing.T, s scene) seen {
	t.Helper()
	b, _ := json.Marshal(s)
	cmd := exec.Command("node", "browser.cjs", string(b))
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("browser.cjs: %v\n%s\n%s", err, errb.String(), out.String())
	}
	var got seen
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("browser.cjs gave %q: %v", out.String(), err)
	}
	return got
}

func read(t *testing.T, path string) comments.Island {
	t.Helper()
	c, err := comments.New()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	is, err := c.Read(b)
	if err != nil {
		t.Fatalf("SE cannot read the saved copy: %v", err)
	}
	return is
}

func byText(is comments.Island, text string) (comments.Comment, bool) {
	for _, c := range is.Comments {
		if c.Text == text {
			return c, true
		}
	}
	return comments.Comment{}, false
}

const benText = "Which view does a cockpit snapshot keep?"

// colleague comments on the snapshot and saves it with the given save path and width; it checks what SE reads.
func colleague(t *testing.T, save string, width int) (string, comments.Island) {
	style := needReal(t)
	page := snapshot(t, style)
	out := filepath.Join(t.TempDir(), "saved.html")
	got := run(t, scene{Page: page, Out: out, Width: width, Save: save, Reader: "Ben Ortiz",
		Quote: "keeps the reader's view", Text: benText})
	t.Logf("the page said: %s", got.Message)
	is := read(t, out)
	c, ok := byText(is, benText)
	if !ok {
		t.Fatalf("the saved copy lacks Ben's comment; it has %+v", is.Comments)
	}
	if c.Author != "Ben Ortiz" || !strings.Contains(string(c.Target), `"quote":"keeps the reader's view"`) {
		t.Errorf("Ben's comment is %+v; want by Ben Ortiz on the quote", c)
	}
	if _, ok := byText(is, "The Bless button does nothing."); !ok {
		t.Error("the saved copy lost Ana's stored comment")
	}
	if strings.Join(got.Shown, "|") == "" || !strings.Contains(strings.Join(got.Shown, "|"), benText) {
		t.Errorf("the saved copy, opened again offline, shows %q; want Ben's comment", got.Shown)
	}
	return out, is
}

// B-1 (the card's test): a comment survives a save as a download, the path of Firefox and Safari.
func TestRealCommentSurvivesDownload(t *testing.T) { colleague(t, "download", 1280) }

// B-2: a comment survives a save in place through the picker's handle, the path of Chrome and Edge.
func TestRealCommentSurvivesSaveInPlace(t *testing.T) { colleague(t, "handle", 1280) }

// B-4: the same at phone width (DEC-U45).
func TestRealPhoneWidth(t *testing.T) { colleague(t, "download", 412) }

// B-3: a second reader opens the first one's saved copy, replies, and saves; both readers' entries are kept.
func TestRealSecondColleague(t *testing.T) {
	first, _ := colleague(t, "download", 1280)
	out := filepath.Join(t.TempDir(), "second.html")
	run(t, scene{Page: first, Out: out, Width: 1280, Save: "download", Reader: "Cleo Park",
		Reply: benText, Answer: "A cockpit snapshot holds no data."})
	is := read(t, out)
	ben, ok := byText(is, benText)
	if !ok || ben.Author != "Ben Ortiz" {
		t.Fatalf("Ben's comment after Cleo's save: %+v, %v", ben, ok)
	}
	cleo, ok := byText(is, "A cockpit snapshot holds no data.")
	if !ok || cleo.Author != "Cleo Park" || cleo.InReplyTo != ben.ID {
		t.Errorf("Cleo's reply is %+v; want by Cleo Park, answering %s", cleo, ben.ID)
	}
	if _, ok := byText(is, "The Bless button does nothing."); !ok {
		t.Error("Cleo's save lost Ana's stored comment")
	}
	if strings.Join(is.Names, ",") != "Cleo Park" {
		t.Errorf("the island's names are %q; want the reader, Cleo Park", is.Names)
	}
}

// B-5: the saved copy keeps the snapshot's marker and opens offline (PG1.1's check).
func TestRealSavedCopyKeepsMarker(t *testing.T) {
	out, _ := colleague(t, "download", 1280)
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(`<meta name="se-snapshot" content="page=queue; rule=holds-all;`)) {
		t.Error("the saved copy lost the snapshot's marker")
	}
	if loads := frame.Offline(b); len(loads) > 0 {
		t.Errorf("the saved copy loads from outside its file: %q", loads)
	}
}

// B-6: the embedded schema is obs's, byte for byte (C8).
func TestRealSchemaCopyIsObs(t *testing.T) {
	needReal(t)
	dir, err := exec.Command("uv", "tool", "dir").Output()
	if err != nil {
		t.Fatalf("uv tool dir: %v; remedy: %s", err, install)
	}
	found, _ := filepath.Glob(filepath.Join(strings.TrimSpace(string(dir)), "obs-html", "lib", "python*", "site-packages", "obs", "comments.schema.json"))
	if len(found) != 1 {
		t.Fatalf("obs's comments.schema.json is not found in the obs-html tool (%d found); remedy: %s", len(found), install)
	}
	theirs, err := os.ReadFile(found[0])
	if err != nil {
		t.Fatal(err)
	}
	ours, err := os.ReadFile("obs.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(theirs, ours) {
		t.Errorf("obs.schema.json differs from obs's %s; remedy: copy obs's file and name its commit in comments.go", found[0])
	}
}

// B-7 (PG3.3, F59.c, F59.d): two colleagues save their own copy of one snapshot in Chromium; the import takes both
// at their places. The nodes of a copy come from the elements with an id that obs-html wrote. Then today's page has
// lost the node of one comment: it is kept as "place gone" at the nearest node left.
func TestRealTwoSavedCopiesImport(t *testing.T) {
	style := needReal(t)
	page := snapshot(t, style)
	dir := t.TempDir()
	cleoText := "Is the snapshot offline?"
	run(t, scene{Page: page, Out: filepath.Join(dir, "ben.html"), Width: 1280, Save: "download", Reader: "Ben Ortiz",
		Quote: "keeps the reader's view", Text: benText})
	run(t, scene{Page: page, Out: filepath.Join(dir, "cleo.html"), Width: 1280, Save: "download", Reader: "Cleo Park",
		Quote: "Press Bless to bless a package.", Text: cleoText})
	ben, _ := os.ReadFile(filepath.Join(dir, "ben.html"))
	cleo, _ := os.ReadFile(filepath.Join(dir, "cleo.html"))

	nodes := review.TodayNodes(ben)
	if len(nodes) < 2 {
		t.Fatalf("the reader finds %d nodes in a copy that obs-html wrote; want the page's blocks: %+v", len(nodes), nodes)
	}
	store := memStore{}
	in := &review.Intake{Store: store, Notes: noNotes{}}
	rep, err := in.Import(review.Page{Name: "queue", Nodes: nodes}, [][]byte{ben, cleo})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Added != 3 || len(rep.Moved) != 0 || len(rep.Gone) != 0 {
		t.Fatalf("report %+v; want 3 added (Ana's once, Ben's, Cleo's), none moved, none gone", rep)
	}
	for _, f := range []string{"comments.ana-lima.json", "comments.ben-ortiz.json", "comments.cleo-park.json"} {
		if _, ok := store[f]; !ok {
			t.Errorf("no %s in the store %v", f, mapKeys(store))
		}
	}

	// Today's page lacks the node of Ben's comment and its text: the comment stays, as "place gone".
	var benNode string
	var ev struct {
		Comments []struct {
			Text   string `json:"text"`
			Body   struct{ Text string }
			Target struct{ Node string }
		}
	}
	if err := json.Unmarshal(store["comments.ben-ortiz.json"], &ev); err != nil || len(ev.Comments) != 1 {
		t.Fatalf("Ben's stored set: %v, %s", err, store["comments.ben-ortiz.json"])
	}
	benNode = ev.Comments[0].Target.Node
	var left []review.Node
	for _, n := range nodes {
		if n.ID != benNode {
			left = append(left, n)
		}
	}
	store2 := memStore{}
	in2 := &review.Intake{Store: store2, Notes: noNotes{}}
	rep, err = in2.Import(review.Page{Name: "queue", Nodes: left}, [][]byte{ben})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Gone) != 1 || !strings.Contains(rep.Gone[0].Quote, "keeps the reader") || rep.Gone[0].From != benNode {
		t.Errorf("report %+v; want Ben's comment gone from %s", rep, benNode)
	}
}

func mapKeys(m memStore) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
