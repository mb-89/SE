package items

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/watch"
	"se/internal/msg"
)

func named(id, more string) string { return "---\nid: " + id + "\n---\n" + more }

// items/ids says which IDs the project holds: of items, of table rows and of sections; and which two items name.
func TestIDsOfTheProject(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", named("REQ-7K3MQ", ""))
	w.seed("docs/b.md", named("req-7k3mq", ""))
	w.seed("docs/REQ-0000X.png", "a picture")
	w.seed("docs/REQ-0000Y.md", "no front matter\n")
	w.seed("docs/table.md", "# Needs\n\n| ID | Text |\n|---|---|\n| F31 | trace |\n\n### DEC-U81 Doors\n")
	w.seed("docs/bad.md", "---\nid: RSK-00001\ntitle: [unclosed\n---\n")
	w.seed("x/testdata/c.md", named("REQ-7K3MQ", "| F77 | planted |\n"))
	w.commit()
	x, _ := w.start()
	s := NewServer(x, w.tree)
	ask := func(args map[string]any) (got IDs) {
		t.Helper()
		ms, err := s.Ask(&msg.Request{Kind: IDsName, Args: args, Actor: "agent", Session: "s"})
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(ms[0].(*msg.Item).Fields)
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	got := ask(map[string]any{"ids": []any{"REQ-7K3MQ", "F31", "DEC-U81", "RSK-00001", "F77", "F99"}})
	if want := []string{"DEC-U81", "F31", "REQ-7K3MQ", "RSK-00001"}; !reflect.DeepEqual(got.Known, want) {
		t.Errorf("known %v; want %v", got.Known, want)
	}
	if want := map[string][]string{"REQ-7K3MQ": {"docs/a.md", "docs/b.md"}}; !reflect.DeepEqual(got.Twice, want) {
		t.Errorf("twice %v; want %v", got.Twice, want)
	}
	got = ask(map[string]any{"prefix": "REQ", "ids": []any{"REQ-7K3MQ", "REQ-0000X", "REQ-0000Y", "REQ-99999"}})
	want := []string{"REQ-7K3MQ", "REQ-0000X", "REQ-0000Y"} // of an item, and in the names of two files
	if used, n := got.Used, got.Count; !reflect.DeepEqual(used, want) || n != len(want) {
		t.Errorf("the prefix REQ: %v in use, %v in all; want %v", used, n, want)
	}
	if _, err := s.Ask(&msg.Request{Kind: IDsName, Args: map[string]any{}, Actor: "agent", Session: "s"}); err == nil {
		t.Error("an ask with no ids and no prefix is answered")
	}
}

// A change of files one by one leaves the lookups of a fresh index: random edits, removals and changes of ids.
func TestChangesEqualAFreshIndex(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	x := newIndex()
	files := map[string]string{}
	for step := range 400 {
		p := fmt.Sprintf("d%d/n%d.md", r.Intn(3), r.Intn(12))
		if r.Intn(4) == 0 {
			delete(files, p)
			x.apply(nil, []string{p})
		} else {
			files[p] = named(fmt.Sprintf("R-%d", r.Intn(9)), fmt.Sprintf("| ID | Text |\n|---|---|\n| F%d | x |\n\n[[n%d]] [[R-%d#v]]\n", r.Intn(5), r.Intn(12), r.Intn(9)))
			x.apply([]Entry{parse(p, []byte(files[p]))}, nil)
		}
		var es []Entry
		for p, t := range files {
			es = append(es, parse(p, []byte(t)))
		}
		fresh := fromEntries(es)
		for _, l := range [][2]any{{x.byID, fresh.byID}, {x.byName, fresh.byName}, {x.ids, fresh.ids}, {x.items, fresh.items}, {x.valued, fresh.valued}} {
			if !reflect.DeepEqual(l[0], l[1]) {
				t.Fatalf("step %d, %s: %v; a fresh index has %v", step, p, l[0], l[1])
			}
		}
		for p := range files {
			if !slices.Equal(x.Backlinks(p), fresh.Backlinks(p)) {
				t.Fatalf("step %d: the links to %s: %v; a fresh index has %v", step, p, x.Backlinks(p), fresh.Backlinks(p))
			}
		}
		if got, want := x.Search("f3"), fresh.Search("f3"); !slices.Equal(got, want) {
			t.Fatalf("step %d: a search gives %v; a fresh index %v", step, got, want)
		}
	}
}

// One changed file costs that file: the index allocates no more for it with 5,000 items than with 50.
func TestAChangeCostsItsFile(t *testing.T) {
	cost := func(n int) float64 {
		es := make([]Entry, n)
		for i := range es {
			es[i] = parse(fmt.Sprintf("docs/n%d.md", i), []byte(named(fmt.Sprintf("R-%d", i), fmt.Sprintf("[[R-%d]]\n", i/2))))
		}
		x := fromEntries(es)
		return testing.AllocsPerRun(50, func() {
			x.apply([]Entry{parse("docs/n7.md", []byte(named("R-7", "[[R-1]]\n")))}, nil)
			x.views()
			x.Known([]string{"R-7", "R-8"})
		})
	}
	if small, large := cost(50), cost(5000); large > small+5 {
		t.Errorf("a change allocates %.0f times with 50 items and %.0f with 5,000", small, large)
	}
}

// Fresh: an ask after a write sees it, with no wait for the window of a burst; without a watcher too.
func TestFreshSeesTheLastWrite(t *testing.T) {
	for _, watched := range []bool{true, false} {
		w := newWorld(t)
		w.seed("docs/a.md", named("A", ""))
		w.commit()
		x, _ := w.start()
		o := WatchOptions{Port: w.port, Tree: w.tree, Clock: clockAt()}
		src := watch.NewFake()
		if watched {
			o.Source = src
		}
		wt, err := Watch(x, o)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(wt.Close)
		for i := range 5 {
			p := fmt.Sprintf("docs/new%d.md", i)
			w.seed(p, named(fmt.Sprintf("N%d", i), ""))
			src.Write(p)
			w.tree.Delete("docs/a.md")
			src.Remove("docs/a.md")
			if err := wt.Fresh(); err != nil {
				t.Fatalf("watched %v: Fresh: %v", watched, err)
			}
			if known, _ := x.Known([]string{"A", fmt.Sprintf("N%d", i)}); !slices.Equal(known, []string{fmt.Sprintf("N%d", i)}) {
				t.Errorf("watched %v: after the write of %s the index knows %v", watched, p, known)
			}
			w.seed("docs/a.md", named("A", ""))
			src.Write("docs/a.md")
		}
	}
}

// A repository with no commit yet: its files are items.
func TestNoCommitYet(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", named("A", ""))
	x, _ := w.start()
	wt, err := Watch(x, WatchOptions{Port: w.port, Tree: w.tree, Clock: clockAt()})
	if err != nil {
		t.Fatal(err)
	}
	defer wt.Close()
	w.seed("docs/b.md", named("B", ""))
	if err := wt.Fresh(); err != nil {
		t.Fatal(err)
	}
	if known, _ := x.Known([]string{"A", "B"}); len(known) != 2 {
		t.Errorf("the index knows %v; want A and B", known)
	}
}

// Keep answers with an index that starts at the first ask, follows the files, and names a changed file of Also.
func TestKeepAnswers(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", named("A", ""))
	w.commit()
	src, opened := watch.NewFake(), atomic.Int32{}
	stop, err := Keep(KeepOptions{Options: w.opts(), Clock: clockAt(), Also: func(p string) bool { return strings.HasSuffix(p, ".cue") },
		Source: func() (sio.Watcher, error) { opened.Add(1); return src, nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if len(w.ops()) != 0 || opened.Load() != 0 {
		t.Errorf("the index started before the first ask: %v", w.ops())
	}
	reader, err := w.bus.Port("sentinel")
	if err != nil {
		t.Fatal(err)
	}
	known := func() []any {
		t.Helper()
		ms, err := reader.Call(IDsName, &msg.Request{Kind: IDsName, Args: map[string]any{"ids": []string{"A", "B"}}, Actor: "agent", Session: "s"})
		if err != nil {
			t.Fatal(err)
		}
		l, _ := ms[0].(*msg.Item).Fields[FieldKnown].([]any)
		return l
	}
	if got := known(); !reflect.DeepEqual(got, []any{"A"}) {
		t.Errorf("known %v; want A", got)
	}
	w.seed("docs/b.md", named("B", ""))
	src.Write("docs/b.md")
	w.seed("process/model.cue", "package model\n")
	src.Write("process/model.cue")
	if got := known(); !reflect.DeepEqual(got, []any{"A", "B"}) {
		t.Errorf("after the write of docs/b.md known is %v; want A and B", got)
	}
	v, err := reader.Read(ChangedName)
	if err != nil {
		t.Fatal(err)
	}
	if got := itemPaths(v); !slices.Contains(got, "process/model.cue") {
		t.Errorf("items/changed names %v; want process/model.cue too", got)
	}
	if opened.Load() != 1 {
		t.Errorf("the watcher was opened %d times", opened.Load())
	}
}

// findingIDs gives the IDs of the findings in v, sorted.
func findingIDs(v sio.Value) []string {
	var out []string
	for _, m := range v.Messages {
		if f, ok := m.(*msg.Finding); ok {
			out = append(out, f.ID)
		}
	}
	slices.Sort(out)
	return out
}

// The daemon's index tells its findings by itself: those of the files at its start, those of an edit, and those that come
// with another version of a module of the project.
func TestKeepTellsItsFindings(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", "---\nid: A\n---\n[[gone]]\n")
	w.seed("docs/r.md", "---\nse:\n  template: acme/risk@1.0.0\n  id: r\n---\n")
	w.seed("se.yaml", "components: {acme: {version: v1.0.0}}\n")
	w.commit()
	src := watch.NewFake()
	stop, err := Keep(KeepOptions{Options: w.opts(), Clock: clock.Real{}, Now: true, Source: func() (sio.Watcher, error) { return src, nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	reader, err := w.bus.Port("pages") // a reader of findings/items in the wiring
	if err != nil {
		t.Fatal(err)
	}
	wait := func(what string, want ...string) {
		t.Helper()
		var v sio.Value
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if v, err = reader.Read(FindingsName); err != nil {
				t.Fatal(err)
			}
			if slices.Equal(findingIDs(v), want) {
				return
			}
		}
		t.Fatalf("%s: the findings are %v (unknown: %v); want %v", what, findingIDs(v), v.Unknown, want)
	}
	gone := "itm-001@docs/a.md#gone"
	wait("the start", gone)
	w.seed("se.yaml", "components: {acme: {version: v2.0.0}}\n")
	src.Write("se.yaml")
	wait("another version of acme", gone, "itm-009@docs/r.md")
	w.seed("docs/a.md", named("A", ""))
	src.Write("docs/a.md")
	wait("an edit", "itm-009@docs/r.md")
}

// The folder of the project went and another one came at its path, as after a new clone. The index is of the old one: it
// starts anew, and tells each reader that nothing it knew holds. No ask is needed when the watcher heard of it.
func TestKeepFollowsAnotherFolder(t *testing.T) {
	for name, told := range map[string]bool{"the watcher heard of it": true, "it heard nothing": false} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.seed("docs/a.md", named("A", ""))
			w.commit()
			var doors []*watch.Fake
			var mu sync.Mutex
			stop, err := Keep(KeepOptions{Options: w.opts(), Clock: clockAt(), Now: true, Source: func() (sio.Watcher, error) {
				mu.Lock()
				defer mu.Unlock()
				doors = append(doors, watch.NewFake())
				return doors[len(doors)-1], nil
			}})
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			reader, _ := w.bus.Port("sentinel")
			known := func() []string {
				t.Helper()
				f, err := AskRecord[IDs](w.bus, "sentinel", "s", IDsName, map[string]any{"ids": []string{"A", "B"}})
				if err != nil {
					t.Fatal(err)
				}
				return f.Known
			}
			start := func() string {
				v, _ := reader.Read(FilesName)
				at := ""
				for _, m := range v.Messages {
					if s, ok := m.(*msg.State); ok {
						at, _, _ = strings.Cut(fmt.Sprint(s.Values[FieldMark]), ".")
					}
				}
				return at
			}
			if got := known(); !slices.Equal(got, []string{"A"}) {
				t.Fatalf("known %v; want A", got)
			}
			was := start()
			w.seed("docs/b.md", named("B", ""))
			doors[0].Replace(told)
			if !told {
				if got := known(); !slices.Equal(got, []string{"A", "B"}) {
					t.Errorf("known %v; want A and B", got)
				}
			}
			for end := time.Now().Add(5 * time.Second); start() == was && time.Now().Before(end); {
				time.Sleep(time.Millisecond)
			}
			if start() == was {
				t.Fatal("files/changed holds the mark of the old index: a reader takes what it knew for true")
			}
			w.seed("docs/a.md", named("C", ""))
			mu.Lock()
			doors[len(doors)-1].Write("docs/a.md")
			mu.Unlock()
			if got := known(); !slices.Equal(got, []string{"B"}) {
				t.Errorf("after an edit in the new folder known is %v; want B", got)
			}
		})
	}
}

// A start that failed is told, and the next ask starts again.
func TestKeepStartsAgain(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", named("A", ""))
	w.commit()
	o := w.opts()
	failing := &failingTree{Files: w.tree, err: errors.New("the disk is gone")}
	o.Tree = failing
	stop, err := Keep(KeepOptions{Options: o, Clock: clockAt()})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	reader, _ := w.bus.Port("sentinel")
	ask := func() error {
		_, err := reader.Call(IDsName, &msg.Request{Kind: IDsName, Args: map[string]any{"prefix": "A"}, Actor: "agent", Session: "s"})
		return err
	}
	if err := ask(); err == nil || !strings.Contains(err.Error(), "the disk is gone") {
		t.Errorf("the ask of a failed start: %v; want its cause", err)
	}
	failing.err = nil
	if err := ask(); err != nil {
		t.Errorf("the ask after the cause is gone: %v", err)
	}
}

// The part that asks Git can start after the index: on a busy machine it did, and the index of a clean clone was empty for
// good. The index waits for the answer, and tells its findings with no ask.
func TestTheIndexWaitsForGit(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", "---\nid: A\n---\n[[gone]]\n")
	w.commit()
	git := func(err error) {
		w.mu.Lock()
		defer w.mu.Unlock()
		w.fail = err
	}
	git(msg.Refuse(errid.HubUnanswered, "no responder answers vc/read", "vc answers vc/read", "run the command again"))
	stop, err := Keep(KeepOptions{Options: w.opts(), Clock: clock.Real{}, Now: true, Source: func() (sio.Watcher, error) { return watch.NewFake(), nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	until := func(what string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal(what)
			}
		}
	}
	reader, err := w.bus.Port("pages")
	if err != nil {
		t.Fatal(err)
	}
	found := func(want ...string) func() bool {
		return func() bool {
			v, err := reader.Read(FindingsName)
			return err == nil && slices.Equal(findingIDs(v), want)
		}
	}
	until("the index does not ask Git again", func() bool { return len(w.ops()) >= 2 })
	if v, err := reader.Read(FindingsName); err != nil || !v.Unknown {
		t.Errorf("Git does not answer, and the findings are %v (%v); want unknown", findingIDs(v), err)
	}
	git(nil)
	until("the findings do not come once Git answers", found("itm-001@docs/a.md#gone"))
}

// An ask that comes before the part that asks Git waits for it too.
func TestAnAskWaitsForGit(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", named("REQ-AAAAA", ""))
	w.commit()
	w.fail = msg.Refuse(errid.HubUnanswered, "no responder answers vc/read", "vc answers vc/read", "run the command again")
	stop, err := Keep(KeepOptions{Options: w.opts(), Clock: clock.Real{}})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	time.AfterFunc(200*time.Millisecond, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		w.fail = nil
	})
	reader, _ := w.bus.Port("sentinel")
	if _, err := reader.Call(IDsName, &msg.Request{Kind: IDsName, Args: map[string]any{"prefix": "REQ"}, Actor: "agent", Session: "s"}); err != nil {
		t.Errorf("an ask before Git answers: %v; want the answer once it does", err)
	}
}

// Findings that cannot be written cost no index, and the next change writes them, also a change of a file that is no item.
func TestFindingsThatWereNotWrittenComeWithTheNextChange(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", "---\nid: A\n---\n[[gone]]\n")
	w.commit()
	x, _ := w.start()
	port := &fullPort{HubPort: w.port, full: true}
	r := watchWith(t, w, x, NewReporter(port))
	if v, _ := r.findings(); len(v) != 0 || x.Len() != 1 {
		t.Fatalf("a write that failed gives %v, with %d items", ids(v), x.Len())
	}
	port.full = false
	r.edit("main.go", "package main\n")
	r.burst()
	if v, _ := r.findings(); !slices.Equal(ids(v), []string{"itm-001@docs/a.md#gone"}) {
		t.Errorf("after the next change: %v; want the finding", ids(v))
	}
}

// fullPort refuses each write of the findings while it is full.
type fullPort struct {
	sio.HubPort
	full bool
}

func (p *fullPort) Write(name string, ms ...msg.Message) error {
	if p.full && name == FindingsName {
		return errors.New("the message is too large")
	}
	return p.HubPort.Write(name, ms...)
}

// More findings than one message of the hub takes: the index is there, the first ones are shown, and one says that there are more.
func TestTooManyFindingsCostNoIndex(t *testing.T) {
	w := newWorld(t)
	var links strings.Builder
	for i := range 400 {
		fmt.Fprintf(&links, "[[nowhere-%d]] ", i)
	}
	for i := range 60 {
		w.seed(fmt.Sprintf("docs/a%d.md", i), named(fmt.Sprintf("A-%d", i), links.String()))
	}
	w.commit()
	x, _ := w.start()
	r := watchWith(t, w, x, NewReporter(w.port))
	v, _ := r.findings()
	more := v[RuleTooMany+"@"]
	if x.Len() != 60 || len(v) < 1000 || more == nil || more.Severity != "warning" || !strings.Contains(more.Cause, "24000 findings, and SE shows the first "+strconv.Itoa(len(v)-1)) {
		t.Errorf("%d items, %d findings, and %+v", x.Len(), len(v), more)
	}
}

// Git that fails is no repository without a commit: the start says it, in place of an index with no item.
func TestAStartWithNoAnswerOfGitFails(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", named("A", ""))
	w.commit()
	w.fail = msg.Refuse(errid.VcAsk, "git hangs", "git answers", "look at git")
	if x, _, err := Start(w.opts()); err == nil || !strings.Contains(err.Error(), "git hangs") {
		t.Errorf("the start gives %v, %v; want the cause", x, err)
	}
}

// failingTree fails each read with err.
type failingTree struct {
	sio.Files
	err error
}

func (f *failingTree) Read(p string) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.Files.Read(p)
}

func clockAt() sio.Clock { return clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)) }

// Only a definition makes an ID known: a removed item that a page still mentions is no item of the project.
func TestAMentionIsNoDefinition(t *testing.T) {
	for name, c := range map[string]struct {
		text string
		want []string
	}{
		"a register":                    {"| ID | Requirement |\n|---|---|\n| F31 | trace |\n| F32 | link |\n", []string{"F31", "F32"}},
		"a register in bold":            {"| **ID** | Requirement |\n|---|---|\n| F31 | trace |\n", []string{"F31"}},
		"a record":                      {"# Records\n\n### DEC-U81 Every error has an ID\n", []string{"DEC-U81"}},
		"the parts of a record":         {"## DEC-U81 Doors\n\n### Removed words\n\n### DEC-U82 Keys\n", []string{"DEC-U81", "DEC-U82"}},
		"a bug list":                    {"# Bugs\n\n| Item | Bug |\n|---|---|\n| F31 | the trace is lost |\n", nil},
		"a bug list with an ID column":  {"## Known bugs\n\n| ID | Text |\n|---|---|\n| F31 | the trace is lost |\n", nil},
		"a removal record":              {"| ID | Removed in | Why |\n|---|---|---|\n| F31 | CR-4 | not needed |\n", nil},
		"a list under a removal":        {"## Removed requirements\n\n| ID | Requirement |\n|---|---|\n| F31 | trace |\n", nil},
		"a heading under a removal":     {"## Removed requirements\n\n### DEC-U1 Doors\n\n## Records\n\n### DEC-U2 Keys\n", []string{"DEC-U2"}},
		"a heading that says removed":   {"### DEC-U1 Doors (removed)\n", nil},
		"a heading of one part":         {"### F31 crashes at start\n", nil},
		"the facets of a row":           {"| ID | Text |\n|---|---|\n| F31 | SE traces:<br>a. Design.<br>b. Tests, see `c. x`. |\n", []string{"F31", "F31.a", "F31.b"}},
		"the facets of a section":       {"### DEC-U1 Doors\n\na. One.\n\n## Other\n\nb. Two.\n", []string{"DEC-U1", "DEC-U1.a"}},
		"a quarter of a year":           {"## Q4 2025 results\n", nil},
		"a row with no table head":      {"| F31 | trace |\n", nil},
		"decisions counted from 1":      {"| # | Decision |\n|---|---|\n| D1 | doors |\n", nil},
		"a table in a code block":       {"```\n| ID | Text |\n|---|---|\n| F31 | trace |\n### F32 Link\n```\n", nil},
		"a register with Windows lines": {"| ID | Text |\r\n|---|---|\r\n| F31 | trace |\r\n### DEC-U1 Link\r\n", []string{"DEC-U1", "F31"}},
	} {
		if got := partsOf("docs/a.md", "", []byte(c.text)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v; want %v", name, got, c.want)
		}
	}
}
