package checks

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/io/watch"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/testkit/hubkit"
	"se/internal/testkit/itemindex"
)

// owned is an SE project in memory with an owner of its findings on a hub, and an item index that follows its files.
type owned struct {
	t     *testing.T
	x     sio.IO
	reads *countingFiles // what the owner and the commands read; the index has files of its own
	src   *watch.Fake
	told  chan []string
	o     *Owner
	git   *comparing
	slow  atomic.Bool // each batch takes as long as an ask for every file may take
}

// newOwned gives the owner of a project with the files fs, after its first check of the tree.
func newOwned(t *testing.T, fs map[string]string) *owned {
	t.Helper()
	return ownedOn(t, fs, watch.NewFake())
}

// ownedOn is newOwned with an index that follows the files through src; nil: the index follows none.
func ownedOn(t *testing.T, fs map[string]string, src *watch.Fake) *owned {
	t.Helper()
	w := unowned(t, fs, src)
	w.start(w.x)
	w.wait()
	return w
}

// unowned is ownedOn before its owner starts.
func unowned(t *testing.T, fs map[string]string, src *watch.Fake) *owned {
	t.Helper()
	x := ruleWorld(t, fs)
	cf := &countingFiles{Files: x.Files, reads: map[string]int{}}
	w := &owned{t: t, reads: cf, src: src, told: make(chan []string, 4096), git: &comparing{VersionControl: x.VCS}}
	x.Hub = kvHub(t)
	if src != nil {
		itemindex.Follow(t, daemonOf(x.Hub), x.Files, x.VCS, x.Clock, src)
	} else {
		itemindex.Serve(t, daemonOf(x.Hub), x.Files, x.VCS)
	}
	x.Files, x.VCS = cf, w.git
	w.x = x
	return w
}

// comparing counts the compares of the files with an older commit: each starts programs.
type comparing struct {
	sio.VersionControl
	n atomic.Int32
}

func (g *comparing) Changed(base string) ([]string, error) {
	if base != "HEAD" {
		g.n.Add(1)
	}
	return g.VersionControl.Changed(base)
}

// start starts an owner on x.
func (w *owned) start(x sio.IO) {
	w.t.Helper()
	p, err := daemonOf(x.Hub).Port(Instance)
	if err != nil {
		w.t.Fatal(err)
	}
	w.o = &Owner{x: x, told: func(ps []string) {
		if w.slow.Load() {
			x.Clock.(*clock.Fake).Advance(allWait)
		}
		w.told <- ps
	}}
	stop, err := own(w.o, p)
	if err != nil {
		w.t.Fatal(err)
	}
	w.t.Cleanup(stop)
}

// wait moves the clock until the owner has nothing more to check, and gives the files that it checked. The wait is a hang guard.
func (w *owned) wait() []string {
	w.t.Helper()
	var got []string
	for range 5000 {
		select {
		case ps := <-w.told:
			if ps == nil {
				slices.Sort(got)
				return got
			}
			got = append(got, ps...)
		case <-time.After(time.Millisecond):
			w.x.Clock.(*clock.Fake).Advance(items.Window)
		}
	}
	w.t.Fatal("the owner did nothing")
	return nil
}

func (w *owned) disk() *files.Fake { return w.reads.Files.(*files.Fake) }

// edit writes the file p, or removes it when text is "", and gives the files the owner checked for it.
func (w *owned) edit(p, text string) []string {
	w.t.Helper()
	if text == "" {
		w.disk().Delete(p)
	} else if err := w.disk().Seed(p, []byte(text)); err != nil {
		w.t.Fatal(err)
	}
	clear(w.reads.reads)
	w.src.Emit(p)
	return w.wait()
}

func words(fs []Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule+" "+f.Path)
	}
	slices.Sort(out)
	return out
}

// open gives the open findings on the hub as "rule path", sorted.
func (w *owned) open() []string {
	w.t.Helper()
	o, err := Open(w.x)
	if err != nil {
		w.t.Fatal(err)
	}
	return words(o.Findings)
}

// IT1.6: one edit of one file in a project of 300 files makes its finding appear, and the repair makes it go. The owner
// reads the file once, and no other file.
func TestOwnerFollowsAFile(t *testing.T) {
	x, _, _, _ := sample(t, 200)
	fs := map[string]string{}
	for p, b := range x.Files.(*countingFiles).Files.(*files.Fake).Snapshot() {
		if p != "se.yaml" && p != "contracts.json" { // the contracts of the sample have findings
			fs[p] = string(b)
		}
	}
	w := newOwned(t, fs)
	if got := w.open(); len(got) != 0 {
		t.Fatalf("a clean project has the findings %v", got)
	}
	for _, c := range []struct{ text, want string }{
		{fs["reqs/R7.md"] + "\n[gone](gone.md)\n", "chk-030 reqs/R7.md"}, {fs["reqs/R7.md"], ""}} {
		w.edit("reqs/R7.md", c.text)
		if got := strings.Join(w.open(), ", "); got != c.want {
			t.Errorf("the open findings are %q; want %q", got, c.want)
		}
		delete(w.reads.reads, "reqs/gone.md")  // the target of the link: it is not there
		delete(w.reads.reads, ".se/ids.local") // the IDs that this machine took
		delete(w.reads.reads, lineFile)        // from where the looks begin
		if got := w.reads.reads; len(got) != 1 || got["reqs/R7.md"] != 1 {
			t.Errorf("the owner read %v; want the changed file, once", got)
		}
	}
}

// IT1.6: the start wakes the owner twice, by itself and by the first mark of the index. The second wake brings nothing, so
// it does not say that the work on the next edit is done.
func TestOwnerWokenForNothing(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/a.md": "A.\n"})
	w.o.nudge()
	time.Sleep(50 * time.Millisecond) // the owner takes the wake
	if got := w.edit("docs/a.md", "B.\n"); !slices.Equal(got, []string{"docs/a.md"}) {
		t.Errorf("the edit checked %v; want docs/a.md", got)
	}
}

// A prompt does not wait for the first check of the project: until the owner ended it, nobody tells of the open looks. After it
// each prompt does. Before, the first prompt of a session waited until every file was checked.
func TestAPromptDoesNotWaitForTheFirstCheck(t *testing.T) {
	const text, test = "- R1: a day costs at most 15 euros\n", "# serves: R1\ndef test_max():\n    assert fee(24) == 15\n"
	w := unowned(t, map[string]string{"docs/requirements.md": text, "tests/test_fee.py": test}, watch.NewFake())
	if err := w.disk().Seed("docs/requirements.md", []byte("- R1: a day costs at most 20 euros\n")); err != nil {
		t.Fatal(err)
	}
	w.start(w.x)
	w.o.mu.Lock() // the first check runs
	w.o.begun.Store(false)
	told := make(chan string, 1)
	go func() { told <- LookText(w.x) }()
	select {
	case got := <-told:
		if got != "" {
			t.Errorf("before the end of the first check: %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Error("the prompt waits for the first check")
	}
	w.o.mu.Unlock()
	w.o.nudge()
	for end := time.Now().Add(5 * time.Second); LookText(w.x) == ""; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no prompt after the first check tells of the open look")
		}
	}
}

// chk-027: while each text is what it was, no look can be open, so an edit of a test compares nothing with Git. A change
// of a text does, and so does each edit until the text is settled.
func TestOwnerComparesForAChangedText(t *testing.T) {
	const test = "# serves: R1\ndef test_max():\n    assert fee(24) == "
	w := newOwned(t, map[string]string{"docs/requirements.md": "- R1: a day costs at most 15 euros\n", "tests/test_fee.py": test + "15\n"})
	for _, c := range []struct {
		file, text string
		compares   bool
		look       string
	}{
		{"tests/test_fee.py", test + "15\n", false, ""},
		{"docs/requirements.md", "- R1: a day costs at most 20 euros\n", true, "tests/test_fee.py"},
		{"tests/test_fee.py", test + "20\n", true, ""},
		{"docs/requirements.md", "- R1: a day costs at most 15 euros\n", true, ""},
		{"tests/test_fee.py", test + "15\n", false, ""},
	} {
		was := w.git.n.Load()
		w.edit(c.file, c.text)
		if got := w.git.n.Load() != was; got != c.compares {
			t.Errorf("%s with %q: it compares the files: %v; want %v", c.file, c.text, got, c.compares)
		}
		if got := LookText(w.x); strings.Contains(got, c.look) != true || (got == "") != (c.look == "") {
			t.Errorf("%s with %q: the open looks are %q; want %q", c.file, c.text, got, c.look)
		}
	}
}

// chk-027: while a se push has its merge checked out, the owner compares nothing with Git: the push looks itself. At the
// end the owner looks at the tree that is there then. The record of the push can come with a file that all rests on.
func TestOwnerWaitsForTheEndOfAPush(t *testing.T) {
	for _, with := range []string{"", "se.yaml"} {
		t.Run(with, func(t *testing.T) { waitsForAPush(t, with) })
	}
}

func waitsForAPush(t *testing.T, with string) {
	t.Helper()
	const req = "docs/requirements.md"
	w := newOwned(t, map[string]string{req: "- R1: a day costs at most 15 euros\n", "tests/test_fee.py": "# serves: R1\ndef test_max():\n    pass\n"})
	g := w.git.VersionControl.(*vcs.Fake)
	on, err := g.Branch()
	if err != nil {
		t.Fatal(err)
	}
	at, _ := g.Head("HEAD")
	if err := g.Checkout(at.ID); err != nil {
		t.Fatal(err)
	}
	was := w.git.n.Load()
	if with != "" {
		_ = w.disk().Seed(with, []byte("rule.doc-003.level: \"error\"\n"))
		w.src.Emit(with)
	}
	w.edit(state.UnderWayPath, "branch: "+on+"\n")
	w.edit(req, "- R1: a day costs at most 20 euros\n")
	if n := w.git.n.Load() - was; n != 0 {
		t.Errorf("during the push the owner compares the files %d times; want 0", n)
	}
	if got := w.open(); len(got) != 0 {
		t.Errorf("during the push: %v; want no look of a tree that goes again", got)
	}
	_ = g.Checkout(on)
	w.edit(state.UnderWayPath, "")
	if got := w.open(); !slices.Equal(got, []string{"chk-027 tests/test_fee.py"}) {
		t.Errorf("after the push: %v; want the look that the change of R1 opens", got)
	}
}

// IT1.6: a change of one file can alter the findings of others. After each edit the open findings are those that a
// check of the whole tree gives, and only the files that the edit alters are checked.
func TestOwnerChecksWhatAChangeAlters(t *testing.T) {
	stale := false
	w := newOwned(t, map[string]string{
		"docs/a.md":      "---\nid: REQ-AAAAA\nkind: requirement\ntraces: [B]\n---\n",
		"docs/b.md":      "---\nid: B\nkind: story\n---\n",
		"docs/index.md":  "[picture](img/p.png) [folder](sub/) [b](b.md)\n",
		"docs/other.md":  "Other.\n",
		"docs/sub/c.md":  "C.\n",
		"docs/img/p.png": "png",
		"src/f.go":       "// traces: REQ-AAAAA\n// serves: C1.u1\npackage src\n",
		"src/no.go":      "package src\n",
		"door/d.go":      "// traces: B2\npackage door\n",
		"door/e.go":      "// traces: B2\npackage door\n",
		"modules.yaml":   "format: modules/1\nmodule:\n  - {name: door, folder: door, io: true, suite: s}\n",
		"contracts.json": `{"contracts": {"C1": {"users": ["x"], "uses": ["a"], "errors": []}}}`,
	})
	w.x.Calls["E7.io_stale"] = func(sio.IO, json.RawMessage) (any, error) { return stale, nil }
	const a = "---\nid: REQ-AAAAA\nkind: requirement\ntraces: [B]\n---\n"
	for _, c := range []struct{ name, path, text, checked string }{
		{"an ID goes, another comes", "docs/b.md", "---\nid: B2\nkind: story\n---\n", "docs/a.md docs/b.md door/d.go door/e.go"},
		{"and back", "docs/b.md", "---\nid: B\nkind: story\n---\n", "docs/a.md docs/b.md door/d.go door/e.go"},
		{"a second file has the ID", "docs/z.md", strings.ToLower(a), "docs/a.md docs/z.md"},
		{"the second file goes", "docs/z.md", "", "docs/a.md docs/z.md"},
		{"the linked file goes", "docs/b.md", "", "docs/a.md docs/b.md docs/index.md"},
		{"the linked file comes back", "docs/b.md", "---\nid: B\nkind: story\n---\n", "docs/a.md docs/b.md docs/index.md"},
		{"the linked picture goes", "docs/img/p.png", "", "docs/index.md"},
		{"the linked folder empties", "docs/sub/c.md", "", "docs/index.md docs/sub/c.md"},
		{"a use is not served", "src/f.go", "// traces: REQ-AAAAA\npackage src\n", "contracts.json src/f.go"},
		{"a new file serves it", "src/g.go", "// traces: REQ-AAAAA\n// Serves: C1.u1\npackage src\n", "contracts.json src/g.go"},
		{"a mention of an ID", "docs/other.md", "REQ-BBBBB and B2.\n", "docs/other.md"},
		{"the same bytes", "docs/other.md", "REQ-BBBBB and B2.\n", ""},
		{"the same bytes of code", "src/no.go", "package src\n", ""},
		{"what an ignored folder ignores", ".se/results/.gitignore", "*\n", ""},
		{"a file that SE keeps local", ".se/op.log", "x\n", ""},
		{"the suite of a module is stale", "door/d.go", "// traces: B2\npackage door // now\n", "door/d.go door/e.go"},
	} {
		stale = c.path == "door/d.go"
		if c.checked == "" { // the owner can hear nothing of it, so another edit ends the wait
			_ = w.disk().Seed(c.path, []byte(c.text))
			w.src.Emit(c.path)
			c.path, c.text, c.checked = "docs/end.md", c.name+"\n", "docs/end.md"
		}
		if got := strings.Join(slices.Compact(w.edit(c.path, c.text)), " "); got != c.checked {
			t.Errorf("%s: checked %q; want %q", c.name, got, c.checked)
		}
		if got, want := w.open(), w.tree(); !slices.Equal(got, want) {
			t.Errorf("%s: the open findings are %v; a check of the tree gives %v", c.name, got, want)
		}
	}
}

// tree gives the findings of a run of its own over the whole tree, as "rule path", sorted.
func (w *owned) tree() []string {
	w.t.Helper()
	y := w.x
	y.Hub = nil
	y = withIndex(w.t, y)
	tree, err := Tree(y.VCS)
	if err != nil {
		w.t.Fatal(err)
	}
	all, err := Whole(y, "", tree)
	if err != nil || len(all.Missed) > 0 {
		w.t.Fatal(err, all.Missed)
	}
	return words(all.Found)
}

// IT1.6: a change of the settings, the modules or what Git ignores makes the owner check the whole tree again; a write of
// the same bytes does not. After lost events it finds what changed.
func TestOwnerReadsTheTreeAgain(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/a.md": "[gone](gone.md)\n", "src/f.go": "// serves: Q9\npackage src\n", "docs/b.md": "B.\n"})
	if got := w.open(); !slices.Equal(got, []string{"chk-028 src/f.go", "chk-030 docs/a.md"}) {
		t.Fatalf("at the start: %v", got)
	}
	w.edit("se.yaml", "rule.chk-030.level: \"off\"\n")
	if got := w.open(); !slices.Equal(got, []string{"chk-028 src/f.go"}) {
		t.Errorf("with chk-030 off: %v", got)
	}
	if got := w.edit("se.yaml", "rule.chk-030.level: \"off\"\n"); got != nil {
		t.Errorf("the settings with the same bytes: checked %v", got)
	}
	w.edit("modules.yaml", "format: modules/1\nmodule:\n  - {name: src, folder: src}\n")
	if got := w.open(); len(got) != 0 {
		t.Errorf("with a module that holds the code: %v", got)
	}
	_ = w.disk().Seed("docs/new.md", []byte("---\nid: N\nkind: note\n---\n"))
	w.src.Lose(nil)
	if got := w.wait(); !slices.Contains(got, "docs/new.md") || slices.Contains(got, "docs/b.md") {
		t.Errorf("after lost events the owner checked %v; want the new file, and not a file with its old bytes", got)
	}
	if got := w.open(); !slices.Equal(got, []string{"chk-028 docs/new.md"}) {
		t.Errorf("after lost events: %v", got)
	}
}

// Of a manifest all findings rest on the folders of its module and on the errors that it names. An edit of any other line, such as a help
// text, checks no other file; before, it checked the whole project.
func TestOwnerAsksWhatAManifestSays(t *testing.T) {
	const manifest = "template: manifest/1\nelement: Fees\n"
	w := newOwned(t, map[string]string{"modules.yaml": "format: modules/1\nmodule: []\n", "src/module.yaml": manifest, "src/f.go": "package src\n", "more/g.go": "package more\n", "docs/a.md": "A.\n"})
	if got := w.open(); !slices.Equal(got, []string{"chk-028 more/g.go"}) {
		t.Fatalf("at the start: %v", got)
	}
	for _, c := range []struct {
		name, text string
		all        bool
		open       []string
	}{
		{"a help text", manifest + "help: What a stay costs.\n", false, []string{"chk-028 more/g.go"}},
		{"another help text", manifest + "help: What a day costs.\n", false, []string{"chk-028 more/g.go"}},
		{"a folder", manifest + "help: What a day costs.\ncode: [src, more]\n", true, []string{}},
		{"an error", manifest + "code: [src, more]\nrules:\n  - name: fee.none\n", true, []string{}},
		{"no folder", manifest, true, []string{"chk-028 more/g.go"}},
		{"no manifest", "", true, []string{"chk-028 the code"}},
	} {
		_ = w.disk().Seed("docs/a.md", []byte(c.name+"\n")) // the owner tells of one file at least
		w.src.Emit("docs/a.md")
		got := w.edit("src/module.yaml", c.text)
		if all := slices.Contains(got, "src/f.go"); all != c.all {
			t.Errorf("%s: checked %v; want the whole project: %v", c.name, got, c.all)
		}
		if got, want := w.open(), w.tree(); !slices.Equal(got, want) || !slices.Equal(got, c.open) && len(got)+len(c.open) > 0 {
			t.Errorf("%s: the open findings are %v; a check of the tree gives %v; want %v", c.name, got, want, c.open)
		}
	}
}

// chk-028: all code with no serves line is one finding while the project has no item, and one for each file from the first
// item on.
func TestOwnerFollowsTheFirstItem(t *testing.T) {
	w := newOwned(t, map[string]string{"app.py": "x = 1\n", "docs/a.md": "A.\n", "modules.yaml": "format: modules/1\nmodule: []\n"})
	if got := w.open(); !slices.Equal(got, []string{"chk-028 the code"}) || !slices.Equal(got, w.tree()) {
		t.Fatalf("a project with no item: %v, and a check of the tree gives %v", got, w.tree())
	}
	w.edit("docs/a.md", "---\nid: S1\nkind: story\n---\n")
	if got := w.open(); !slices.Equal(got, []string{"chk-028 app.py"}) {
		t.Errorf("with the first item: %v", got)
	}
	w.edit("docs/a.md", "A.\n")
	if got := w.open(); !slices.Equal(got, []string{"chk-028 the code"}) {
		t.Errorf("without it again: %v", got)
	}
}

// IT1.6: a commit ends the finding of an ID that this machine did not take: the file is no change any more.
func TestOwnerFollowsTheHistory(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/a.md": "A.\n", "docs/b.md": "---\nid: B\nkind: story\n---\n"})
	_ = w.disk().Seed(".se/ids.local", []byte("# taken\n"))
	w.edit("docs/a.md", "---\nid: REQ-7K3MQ\nkind: requirement\ntraces: [B]\n---\n")
	if got := w.open(); !slices.Equal(got, []string{"chk-026 docs/a.md"}) {
		t.Fatalf("an ID that was not taken: %v", got)
	}
	if _, err := w.x.VCS.(*comparing).VersionControl.(*vcs.Fake).CommitAll("a", false); err != nil {
		t.Fatal(err)
	}
	if a := Check(w.x, []string{"--all"}); !strings.HasSuffix(a.Result, "0 findings") {
		t.Errorf("after the commit: %+v", a)
	}
}

// IT1.6: se check and the hook after an edit get the findings from the owner. They read no file, and a change that the
// watcher just told counts. se check --all checks only what changed.
func TestCommandsAskTheOwner(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/a.md": "---\nid: A\nkind: note\ntraces: [B]\n---\n", "docs/b.md": "B.\n", "docs/c.md": "C.\n"})
	_ = w.disk().Seed("docs/b.md", []byte("---\nid: B\nkind: story\n---\n"))
	w.src.Emit("docs/b.md")
	if a := Check(w.x, []string{"docs/a.md"}); a.Kind != cli.Done || a.Result != "0 findings" {
		t.Errorf("se check: %+v; want no finding, for B is an item now", a)
	}
	_ = w.disk().Seed("docs/a.md", []byte("---\nid: A\nkind: note\ntraces: [X]\n---\n"))
	w.src.Emit("docs/a.md")
	clear(w.reads.reads)
	a := After(w.x, sio.Event{Name: "Edit", Args: `{"file_path": "docs/a.md"}`}, nil, nil)
	if !strings.Contains(a.Result, "chk-028") {
		t.Errorf("the hook gives %+v; want the finding of the trace rule", a)
	}
	if a := Check(w.x, []string{"--all"}); !strings.HasPrefix(a.Result, "checked 4 files: 1 finding\ndocs/a.md") {
		t.Errorf("se check --all: %+v", a)
	}
	if r := w.reads.reads; r["docs/a.md"] != 1 || r["docs/b.md"] > 1 || r["docs/c.md"] != 0 { // the edit of docs/b.md can still be due
		t.Errorf("read %v; want docs/a.md once, and not docs/c.md", r)
	}
	if got := w.open(); !slices.Equal(got, []string{"chk-028 docs/a.md"}) {
		t.Errorf("the open findings are %v", got)
	}
}

// IT1.6: an ask for every file ends after a while and says that files are due. The command asks again, until it has the
// findings of all.
func TestCheckAllAsksUntilNothingIsDue(t *testing.T) {
	fs := map[string]string{}
	for i := range 3 * passBatch {
		fs[fmt.Sprintf("docs/%d.md", i)] = "[gone](gone.md)\n"
	}
	w := newOwned(t, fs)
	w.slow.Store(true)
	_ = w.disk().Seed("se.yaml", []byte("rule.chk-030.level: error\n"))
	w.src.Emit("se.yaml")
	if a := Check(w.x, []string{"docs/1.md"}); !strings.Contains(a.Result, "chk-030 error") { // at the new level at once
		t.Errorf("se check of one file: %+v; want the finding at the level of the new settings", a)
	}
	want := fmt.Sprintf("checked %d files: %d findings", len(fs)+1, len(fs)) // se.yaml is one more
	if a := Check(w.x, []string{"--all"}); !strings.HasPrefix(a.Result, want) {
		t.Errorf("se check --all: %.100s; want %s", a.Result, want)
	}
}

// IT1.6: a chat with a rule level of its own gets the findings at that level, and the owner keeps those of the project.
func TestOwnerAnswersAtTheLevelsOfTheChat(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/a.md": "[gone](gone.md)\n"})
	_ = w.disk().Seed(settings.ChatFile("c1"), []byte("format: settings/1\nrule.chk-030.level: error\n"))
	for chat, want := range map[string]string{"c1": "error", "c2": "warning"} {
		if res, ok := asked(w.x, chat, []string{"docs/a.md"}, false); !ok || len(res.Found) != 1 || res.Found[0].Severity != want {
			t.Errorf("in the chat %s: %+v %v; want one finding, %s", chat, res, ok, want)
		}
		if o, err := Open(w.x); err != nil || len(o.Findings) != 1 || o.Findings[0].Severity != "warning" {
			t.Errorf("after the ask of the chat %s: %+v %v; want the finding at the level of the project", chat, o.Findings, err)
		}
	}
}

// F5: a check of some files does not make the open findings known; the owner's check of the whole tree does, also when
// it finds nothing. A rule with no input says so in the answer of the owner too.
func TestOwnerKnowsTheTree(t *testing.T) {
	w := newOwned(t, map[string]string{"src/f.go": "// traces: B\npackage src\n", "docs/b.md": "---\nid: B\nkind: story\n---\n"})
	if o, err := Open(w.x); err != nil || !o.Known || len(o.Findings) != 0 {
		t.Errorf("after the first check: %+v %v; want it known, with no finding", o, err)
	}
	a := Check(w.x, []string{"--all"})
	if len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "chk-033, chk-036 not checked: modules.yaml is missing") {
		t.Errorf("se check --all: %+v; want the rules that have no modules.yaml", a)
	}
	open := func() string {
		head, _, _ := strings.Cut(Findings(w.x, []string{"--open"}).Result+"\n", "\n")
		return head
	}
	if got := open(); got != "0 open, 2 rules not checked" {
		t.Errorf("se findings --open: %q", got)
	}
	if got := Findings(w.x, []string{"--open"}).Result; !strings.Contains(got, "\nchk-033 not checked: modules.yaml is missing; remedy: ") {
		t.Errorf("se findings --open names no rule: %q", got)
	}
}

// The rules that did not run follow the files: they come with the first code file and go with the last one, both in the
// background and with the answer of se check --all.
func TestOwnerFollowsTheRulesItLeftOut(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/a.md": "# A\n"})
	left := func(what string, want int) {
		t.Helper()
		if o, err := Open(w.x); err != nil || !o.Known || len(o.Left) != want {
			t.Errorf("%s: %+v %v; want %d rules left out", what, o, err, want)
		}
	}
	left("no code", 0)
	w.edit("src/a.go", "// traces: B\npackage src\n")
	left("a code file came", 2)
	w.edit("src/a.go", "")
	left("the code file went", 0)
	for _, want := range []int{2, 0} { // the answer of the command, before the owner hears of the change
		if w.disk().Delete("src/a.go"); want > 0 {
			_ = w.disk().Seed("src/a.go", []byte("// traces: B\npackage src\n"))
		}
		w.src.Emit("src/a.go")
		if a := Check(w.x, []string{"--all"}); a.Kind != cli.Done || strings.Contains(a.Result, "2 rules not checked") != (want > 0) {
			t.Errorf("se check --all: %+v; want %d rules left out", a, want)
		}
		left("after se check --all", want)
	}
}

// With no owner the command checks the tree itself, and leaves the same notes. A tree that every rule checks has none.
func TestWholeCheckNotesTheRulesItLeftOut(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/a.md": "# A\n", "a/a.go": "package a // traces: s\n"})
	left := func() int {
		t.Helper()
		if a := Check(x, []string{"--all"}); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		o, err := Open(x)
		if err != nil {
			t.Fatal(err)
		}
		return len(o.Left)
	}
	if n := left(); n != 2 {
		t.Errorf("no modules.yaml: %d rules left out; want 2", n)
	}
	_ = x.Files.(*files.Fake).Seed("modules.yaml", []byte("format: modules/1\nmodule: []\n"))
	if n := left(); n != 0 {
		t.Errorf("with modules.yaml: %d rules left out; want none", n)
	}
}

// IT1.6: an index that cannot follow the files reads the changed ones at each ask, and gives a new mark each time. The
// owner does not ask again for its own mark: else it would never rest. A command gets the findings as the files are.
func TestOwnerWithAnIndexThatFollowsNoFile(t *testing.T) {
	w := ownedOn(t, map[string]string{"docs/a.md": "A.\n", "src/f.go": "package src\n"}, nil)
	_ = w.disk().Seed("src/f.go", []byte("package src // now\n"))
	_ = w.disk().Seed("docs/a.md", []byte("[gone](gone.md)\n"))
	if a := Check(w.x, []string{"--all"}); !strings.Contains(a.Result, "chk-030") {
		t.Errorf("se check --all: %+v; want the finding of the changed file", a)
	}
	time.Sleep(200 * time.Millisecond) // the wake that the ask made
	asks := 0
	for len(w.told) > 0 {
		if <-w.told == nil {
			asks++
		}
	}
	if asks > 5 {
		t.Errorf("the owner asked the index %d times after one ask of a command", asks)
	}
}

// IT1.6: while no owner answers, a command checks the file itself.
func TestNoOwner(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/a.md": "[gone](gone.md)\n"})
	if a := Check(x, []string{"docs/a.md"}); !strings.Contains(a.Result, "chk-030") {
		t.Errorf("se check: %+v; want the finding from the command's own run", a)
	}
}

// midway calls do before the call number at of its files, from a run of the checks.
type midway struct {
	sio.Files
	n, at int
	do    func()
}

func (m *midway) step() {
	if m.n++; m.n == m.at {
		m.do()
	}
}

func (m *midway) Read(p string) ([]byte, error) {
	m.step()
	return m.Files.Read(p)
}

func (m *midway) Update(p, owner string, fn func([]byte) ([]byte, error)) error {
	m.step()
	return m.Files.Update(p, owner, fn)
}

// A command checks by itself while no owner answers, as at the start of the hub. The owner comes, and a file is repaired,
// before each of the steps of that run in turn: the run knows the old text, and still its finding does not stay.
func TestARunBesideTheOwnerLeavesNoOldFinding(t *testing.T) {
	for what, run := range map[string]func(x sio.IO){
		"se check":         func(x sio.IO) { Check(x, []string{"docs/a.md"}) },
		"the check of all": func(x sio.IO) { _ = First(x, 0) },
	} {
		t.Run(what, func(t *testing.T) {
			for at := 1; ; at++ {
				w := unowned(t, map[string]string{"docs/a.md": "[gone](gone.md)\n", "docs/b.md": "B.\n"}, watch.NewFake())
				own := w.x
				m := &midway{Files: w.x.Files, at: at}
				m.do = func() {
					w.start(own)
					w.wait()
					w.edit("docs/a.md", "A.\n")
				}
				w.x.Files = m
				run(w.x)
				if m.n < at {
					break
				}
				var open []string
				for range 200 {
					if open = w.open(); len(open) == 0 {
						break
					}
					time.Sleep(time.Millisecond)
				}
				if len(open) > 0 {
					t.Errorf("the owner came before step %d of the run: %v is open; the file is repaired", at, open)
				}
			}
		})
	}
}

// failing gives the cause of the owner's own finding, "" for none.
func (w *owned) failing() string {
	w.t.Helper()
	o, err := Open(w.x)
	if err != nil {
		w.t.Fatal(err)
	}
	for _, f := range o.Findings {
		if f.Rule == FailRule {
			return f.Cause
		}
	}
	return ""
}

// IT1.6: an input that every check needs and that does not read is a failure of the owner. It is a finding, which a good
// se check of one file does not close; the repair does.
func TestOwnerTellsItsFailure(t *testing.T) {
	w := newOwned(t, map[string]string{"src/f.go": "// traces: B\npackage src\n", "docs/b.md": "---\nid: B\nkind: story\n---\n"})
	_ = w.disk().Seed("modules.yaml", []byte("module: [\n"))
	w.src.Emit("modules.yaml")
	for range 5000 {
		if w.failing() != "" {
			break
		}
		w.x.Clock.(*clock.Fake).Advance(items.Window)
		time.Sleep(time.Millisecond)
	}
	if err := Resolve(w.x, FailRule, "se check"); err != nil { // what the command does at its good end
		t.Fatal(err)
	}
	if got := w.failing(); !strings.Contains(got, "modules.yaml") {
		t.Fatalf("the owner's finding is %q; want the file that does not read", got)
	}
	w.edit("modules.yaml", "format: modules/1\nmodule: []\n")
	if got := w.open(); len(got) != 0 {
		t.Errorf("after the repair: %v", got)
	}
}

// IT1.6: a file that cannot be read does not stop the checks of the others, and it does not let the tree be known. The
// finding that says so stays until the file can be read.
func TestOwnerSaysWhatItCannotRead(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/a.md": "A.\n", "docs/b.md": "B.\n", "docs/c.md": "C.\n"})
	w.reads.broken = "docs/a.md"
	_ = w.disk().Seed("docs/b.md", []byte("[gone](gone.md)\n"))
	w.src.Emit("docs/b.md")
	w.edit("docs/a.md", "A2.\n")
	if got := w.failing(); !strings.Contains(got, "1 not checked: docs/a.md: access denied") {
		t.Errorf("the owner's finding is %q; want the file it cannot read", got)
	}
	if got := w.open(); !slices.Contains(got, "chk-030 docs/b.md") {
		t.Errorf("the open findings are %v; want the one of docs/b.md too", got)
	}
	if a := Check(w.x, []string{"--all"}); a.Kind == cli.Done {
		t.Errorf("se check --all: %+v; want what it cannot read", a)
	}
	w.wait() // the owner checks again what the command kept
	w.reads.broken = ""
	w.edit("docs/a.md", "A3.\n")
	if got := w.failing(); got != "" {
		t.Errorf("the owner's finding is still %q", got)
	}
}

// IT1.6: a file that goes and comes back is followed again: Git not having it for a while does not make it ignored.
func TestOwnerFollowsAFileThatComesBack(t *testing.T) {
	w := newOwned(t, map[string]string{"src/a.go": "package src\n"})
	w.edit("src/b.go", "")
	if got := w.edit("src/b.go", "package src // b\n"); !slices.Equal(got, []string{"src/b.go"}) {
		t.Errorf("checked %v; want src/b.go", got)
	}
}

const runFixture = "request/a-link-to-a-file-that-is-not-there.yaml"

// checks/run, answers example "a link to a file that is not there"; refuses a newer major version and a bad ask.
func TestContractRun(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/plan.md": "See [the budget](budget.md).\n"})
	res, ok := asked(w.x, "s-41", []string{"docs/plan.md"}, false)
	if !ok || res.Read != 1 || len(res.Found) != 1 {
		t.Fatalf("%+v %v; want one finding", res, ok)
	}
	if f := res.Found[0]; f.Rule != "chk-030" || f.Path != "docs/plan.md" || f.Line != 1 || !strings.Contains(f.Cause, "docs/budget.md") {
		t.Errorf("the finding: %+v", f)
	}
	_, err := (&Owner{}).answer(&msg.Answer{Type: "answer", V: 1, Text: "x"})
	kit.Refused(t, err)
	_, err = (&Owner{}).answer(&msg.Request{Type: "request", V: 1, Kind: RunName, Args: map[string]any{}})
	kit.Refused(t, err)
}

// checks/run, refuses error case "the item index does not answer": the caller then checks the files itself.
func TestContractRunRefuses(t *testing.T) {
	h := hubkit.New(t, Instance)
	refused := hubkit.Call{Name: items.SinceName, Reply: json.RawMessage(
		`{"refused": {"cause": "the index starts", "expectation": "an index that runs", "remedy": "ask again"}}`)}
	h.Script(refused, refused) // to the owner at its start, and for the ask
	x := ruleWorld(t, nil)
	x.Hub = h.Hub()
	stop, err := own(&Owner{x: x}, h.Port())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	_, err = h.Ask(RunName, kit.Load(t, runFixture)[0])
	kit.Refused(t, err)
	_, err = h.AskRaw(RunName, kit.Newer(t, runFixture))
	kit.Refused(t, err)
}
