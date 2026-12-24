package checks

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/testkit/itemindex"
)

// restart gives the owner of a new hub on the files of w as they are now, which begins with what is kept in k, after its first look,
// and the files that it checked. The owner has ended.
func (w *owned) restart(k Keep) (*owned, []string) {
	w.t.Helper()
	x := w.x
	x.Hub = kvHub(w.t)
	itemindex.Serve(w.t, daemonOf(x.Hub), w.reads.Files, w.git.VersionControl)
	n := &owned{t: w.t, x: x, reads: w.reads, git: w.git, told: make(chan []string, 4096)}
	p, err := daemonOf(x.Hub).Port(Instance)
	if err != nil {
		w.t.Fatal(err)
	}
	n.o = &Owner{x: x, keep: k, told: func(ps []string) { n.told <- ps }}
	stop, err := own(n.o, p)
	if err != nil {
		w.t.Fatal(err)
	}
	got := n.wait()
	stop() // it waits for the write of what is kept
	return n, got
}

// says gives all that the owner tells: the open findings whole, the trace, and what it knows of each file.
func (w *owned) says() string {
	w.t.Helper()
	open, err := Open(w.x)
	if err != nil || !open.Known {
		w.t.Fatal(open.Known, err)
	}
	fs := append(open.Findings, open.Left...)
	slices.SortFunc(fs, func(a, b Finding) int {
		return strings.Compare(fmt.Sprintf("%s %s %d %s", a.Path, a.Rule, a.Line, a.Cause), fmt.Sprintf("%s %s %d %s", b.Path, b.Rule, b.Line, b.Cause))
	})
	p, err := w.x.Hub.Port(Instance)
	if err != nil {
		w.t.Fatal(err)
	}
	trace, err := p.Read(TraceName)
	if err != nil {
		w.t.Fatal(err)
	}
	known := map[string]any{}
	for p, f := range w.o.files {
		known[p] = []any{f.Res, f.Nodes, f.Serves}
	}
	var out strings.Builder
	for _, v := range []any{fs, trace.Messages, known, w.o.open} {
		b, err := json.Marshal(v)
		if err != nil {
			w.t.Fatal(err)
		}
		out.Write(append(b, '\n'))
	}
	return strings.ReplaceAll(out.String(), "null", "[]")
}

// aProject is a project with files that rest on one another in each way that the owner knows, and with enough files to be kept.
func aProject() map[string]string {
	fs := map[string]string{
		"docs/a.md":      "---\nid: REQ-AAAAA\nkind: requirement\ntraces: [B]\n---\n",
		"docs/b.md":      "---\nid: B\nkind: story\n---\n",
		"docs/index.md":  "[picture](img/p.png) [folder](sub/) [b](b.md) [far](far.md)\n",
		"docs/need.md":   "Why.\n", // the process looks into these two for what the code serves
		"docs/shape.md":  "How.\n",
		"docs/reqs.md":   "- R1: a day costs at most 15 euros\n",
		"docs/sub/c.md":  "C.\n",
		"docs/img/p.png": "png",
		"src/f.go":       "// traces: REQ-AAAAA\n// serves: C1.u1\npackage src\n",
		"src/no.go":      "package src\n",
		"door/d.go":      "// traces: B2\npackage door\n",
		"test_fee.py":    "# serves: R1\ndef test_max():\n    pass\n",
		"modules.yaml":   "format: modules/1\nmodule:\n  - {name: door, folder: door, io: true, suite: s}\n",
		"contracts.json": `{"contracts": {"C1": {"users": ["x"], "uses": ["a"], "errors": []}}}`,
	}
	for i := range 2 * passBatch {
		fs[fmt.Sprintf("many/%d.md", i)] = fmt.Sprintf("Page %d. [next](%d.md)\n", i, i+1)
	}
	return fs
}

// A start with nothing new checks no file but those that rest on what nobody follows, and says the same as one that checks each.
func TestAStartChecksWhatChanged(t *testing.T) {
	w := unowned(t, aProject(), nil)
	k := Keep{Store: statedir.NewFake(), Program: "se 1"}
	first, all := w.restart(k)
	if len(all) < 2*passBatch {
		t.Fatalf("the first start checked %d files", len(all))
	}
	again, got := w.restart(k)
	// The link to no file, the suite of an I/O module, and the link past the last page.
	if want := []string{"docs/index.md", "door/d.go", "many/63.md"}; !slices.Equal(got, want) {
		t.Errorf("the second start checked %v; want %v", got, want)
	}
	if a, b := first.says(), again.says(); a != b {
		t.Errorf("the second start says\n%s\nthe first one\n%s", b, a)
	}
	w.put("many/7.md", "Other. [gone](gone.md)\n")
	if _, got = w.restart(k); !slices.Contains(got, "many/7.md") || len(got) != 4 {
		t.Errorf("after a change of one file the start checked %v", got)
	}
}

// What is kept counts for its program and its settings alone, and a file that is broken, cut or gone counts as none: each start checks
// all files then, and keeps them anew.
func TestAStartTrustsNoOldKnowledge(t *testing.T) {
	w := unowned(t, aProject(), nil)
	disk := statedir.NewFake()
	k := Keep{Store: disk, Program: "se 1"}
	w.restart(k)
	good, err := disk.Read(keptName)
	if err != nil {
		t.Fatal(err)
	}
	flipped := slices.Clone(good)
	flipped[len(flipped)/2] ^= 1
	for name, before := range map[string]func(){
		"another program": func() { k.Program = "se 2" },
		"a broken file":   func() { _ = disk.Write(keptName, flipped) },
		"half a file":     func() { _ = disk.Write(keptName, good[:len(good)/2]) },
		"an empty file":   func() { _ = disk.Write(keptName, nil) },
		"no file":         func() { _ = disk.Delete(keptName) },
		"other settings":  func() { w.put("se.yaml", "rule.chk-030.level: \"off\"\n") },
	} {
		t.Run(name, func(t *testing.T) {
			k.Program = "se 1"
			_ = disk.Write(keptName, good)
			w.put("se.yaml", "{}\n")
			before()
			if _, got := w.restart(k); len(got) < 2*passBatch {
				t.Errorf("the start checked only %v", got)
			}
			if _, got := w.restart(k); len(got) > passBatch {
				t.Errorf("the start after it checked %d files again", len(got))
			}
		})
	}
}

func (w *owned) put(p, text string) {
	w.t.Helper()
	if err := w.disk().Seed(p, []byte(text)); err != nil {
		w.t.Fatal(err)
	}
}

// A start checks the files, too, whose own bytes are the same and that rest on what changed since the end of the one before.
func TestAStartChecksWhatRestsOnAChange(t *testing.T) {
	const story, taken = "---\nid: %s\nkind: story\n---\n", "docs/new.md"
	const soft = "rule.chk-028.level: \"info\"\nrule.chk-035.level: \"info\"\n" // for a finding that stops a push SE looks at the last push, too
	for _, c := range []struct {
		name         string
		before, then map[string]string // the texts of files; "" for none
		commit       bool
		checked      string
	}{
		{"an ID goes", nil, map[string]string{"docs/b.md": "B.\n"}, false, "docs/a.md"},
		{"an ID comes", nil, map[string]string{"docs/b2.md": fmt.Sprintf(story, "B2")}, false, "door/d.go"},
		{"the first of a kind of ID comes", map[string]string{"src/f.go": "// serves: R1, UC-7\npackage src\n"}, map[string]string{"docs/u.md": fmt.Sprintf(story, "UC-1")}, false, "src/f.go"},
		{"a second file has the ID", nil, map[string]string{"docs/0.md": strings.ToLower(aProject()["docs/a.md"])}, false, "docs/a.md"},
		{"a document names the code", nil, map[string]string{"docs/shape.md": "- R1: `src/no.go` counts the days\n"}, false, "src/no.go"},
		{"a linked file comes", nil, map[string]string{"docs/far.md": "Far.\n"}, false, "docs/index.md"},
		{"a linked folder goes", nil, map[string]string{"docs/sub/c.md": ""}, false, "docs/index.md"},
		{"new code serves a use", map[string]string{"se.yaml": soft, "src/f.go": "package src\n"}, map[string]string{"src/g.go": "// serves: C1.u1\npackage src\n"}, false, "contracts.json"},
		{"code that served a use goes", nil, map[string]string{"src/f.go": ""}, false, "contracts.json"},
		{"a commit ends a change", map[string]string{".se/ids.local": "# taken\n", taken: fmt.Sprintf(story, "REQ-7K3MQ")}, nil, true, taken},
		{"the first item comes", map[string]string{"docs/a.md": "A.\n", "docs/b.md": "B.\n", "docs/reqs.md": "Nothing.\n", "docs/need.md": "", "docs/shape.md": "", "modules.yaml": "format: modules/1\nmodule: []\n"},
			map[string]string{"docs/b.md": fmt.Sprintf(story, "B")}, false, "src/no.go"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := unowned(t, aProject(), nil)
			put := func(fs map[string]string) {
				for p, s := range fs {
					if w.put(p, s); s == "" {
						w.disk().Delete(p)
					}
				}
			}
			commit := func() {
				if _, err := w.git.VersionControl.(*vcs.Fake).CommitAll("a", true); err != nil {
					t.Fatal(err)
				}
			}
			if put(c.before); !c.commit { // a start checks each file with an open change
				commit()
			}
			k := Keep{Store: statedir.NewFake(), Program: "se"}
			w.restart(k)
			put(c.then)
			if c.commit {
				commit()
			}
			kept, checked := w.restart(k)
			if !slices.Contains(checked, c.checked) || len(checked) > passBatch {
				t.Errorf("the start checked %v; want %s among a few", checked, c.checked)
			}
			bare, _ := w.restart(Keep{})
			if a, b := kept.says(), bare.says(); a != b {
				t.Errorf("the start says\n%s\none from nothing says\n%s", a, b)
			}
		})
	}
}

// Whatever happened between two starts, the start with the kept knowledge says the same as one from nothing: made-up histories of
// edits, files that come and go, commits, and changes of what other files rest on.
func TestAStartSaysTheSameAsOneFromNothing(t *testing.T) {
	texts := map[string][]string{
		"docs/a.md":           {"---\nid: REQ-AAAAA\nkind: requirement\ntraces: [B2]\n---\n", "A.\n", ""},
		"docs/b.md":           {"---\nid: B2\nkind: story\n---\n", ""},
		"docs/z.md":           {"---\nid: req-aaaaa\nkind: requirement\ntraces: [B]\n---\n", "[a](a.md) [new](new/n.md)\n", ""},
		"docs/reqs.md":        {"- R1: a day costs at most 20 euros\n- R2: a night is free\n", "Nothing.\n", ""},
		"docs/far.md":         {"Far.\n", ""},
		"docs/new/n.md":       {"---\nid: N1\nkind: note\n---\n", ""},
		"docs/sub/c.md":       {"[up](../b.md)\n", ""},
		"docs/img/p.png":      {"", "other"},
		"src/f.go":            {"// traces: REQ-AAAAA\npackage src\n", "// serves: R2, R9\npackage src\n", ""},
		"src/g.go":            {"// Serves: C1.u1\npackage src\n", ""},
		"door/d.go":           {"// traces: B\npackage door\n", ""},
		"test_fee.py":         {"# serves: R1\ndef test_max():\n    assert fee(24) == 20\n", "# serves: R2\ndef test_max():\n    pass\n", ""},
		"contracts.json":      {`{"contracts": {"C1": {"users": ["x"], "uses": ["a", "b"], "errors": []}}}`, ""},
		"docs/shape.md":       {"src/no.go serves R1.\n", "UC-7 is a use.\n", ""},
		"many/3.md":           {"", "Page 3.\n"},
		".se/ids.local":       {"# taken\nREQ-AAAAA\n", ""},
		".gitignore":          {"docs/sub/\n", "src/g.go\n", ""},
		"modules.yaml":        {"format: modules/1\nmodule: []\n", ""},
		"se.yaml":             {"rule.chk-030.level: \"error\"\n", "{}\n"},
		"docs/words/plain.md": {"You must utilize the thing in order to leverage it.\n", ""},
	}
	names := make([]string, 0, len(texts))
	for p := range texts {
		names = append(names, p)
	}
	slices.Sort(names)
	for seed := range uint64(8) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			r := rand.New(rand.NewPCG(seed, 18))
			start := aProject()
			w := unowned(t, start, nil)
			stale := false
			w.x.Calls["E7.io_stale"] = func(sio.IO, json.RawMessage) (any, error) { return stale, nil }
			g := w.git.VersionControl.(*vcs.Fake)
			k := Keep{Store: statedir.NewFake(), Program: "se"}
			w.restart(k)
			var done []string
			for range 4 {
				for range r.IntN(4) {
					switch p := names[r.IntN(len(names))]; r.IntN(8) {
					case 0:
						_, _ = g.CommitAll("a commit", true)
						done = append(done, "commit")
					case 1:
						stale = !stale
						done = append(done, "suite")
					case 2:
						if s, ok := start[p]; ok {
							w.put(p, s)
							done = append(done, p+" as at the start")
						}
					default:
						i := r.IntN(len(texts[p]))
						if s := texts[p][i]; s != "" {
							w.put(p, s)
						} else {
							w.disk().Delete(p)
						}
						done = append(done, fmt.Sprintf("%s %d", p, i))
					}
				}
				kept, checked := w.restart(k)
				bare, _ := w.restart(Keep{})
				if a, b := kept.says(), bare.says(); a != b {
					t.Fatalf("after %v the start checked %v and says\n%s\none from nothing says\n%s", done, checked, a, b)
				}
			}
		})
	}
}

// An edit of a document that the process looks into checks the code that no line of its own traces, also while the owner runs.
func TestOwnerFollowsADocumentOfTheProcess(t *testing.T) {
	w := newOwned(t, aProject())
	if got := w.edit("docs/shape.md", "- R1: `src/no.go` counts the days\n"); !slices.Equal(got, []string{"docs/shape.md", "door/d.go", "src/no.go"}) {
		t.Errorf("the owner checked %v; want the document, and the code of which no item tells", got)
	}
	if got, want := w.open(), w.tree(); !slices.Equal(got, want) {
		t.Errorf("the open findings are %v; a check of the tree gives %v", got, want)
	}
}
