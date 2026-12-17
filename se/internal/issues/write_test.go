package issues_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"se/internal/msg/kit"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/registry"
)

const (
	origin = "acme/app"
	box    = "acme/box"
	cut    = "ch6/i9/packages.yaml"
	iter   = "se:iter-9"
)

var start = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)

// files is a Reader over a map; a test changes it between runs.
type files struct{ fs fstest.MapFS }

func (f files) Read(p string) ([]byte, error) {
	b, err := fs.ReadFile(f.fs, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, sio.ErrNotFound
	}
	return b, err
}

func (f files) List(dir string) ([]string, error) {
	es, err := fs.ReadDir(f.fs, dir)
	if err != nil {
		return nil, sio.ErrNotFound
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out, nil
}

type remotes []sio.Remote

func (r remotes) Remotes() ([]sio.Remote, error) { return r, nil }

// world is a project with the test cut, a fake host and a fake clock.
type world struct {
	t     *testing.T
	clock *clock.Fake
	host  *issues.Fake
	files files
	vc    remotes
	repos []string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	m := fstest.MapFS{}
	err := filepath.WalkDir("testdata", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		m[strings.TrimPrefix(filepath.ToSlash(p), "testdata/")] = &fstest.MapFile{Data: b}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	c := clock.NewFake(start)
	return &world{t: t, clock: c, host: issues.NewFake(c.Now), files: files{m},
		vc: remotes{{Name: "origin", URL: "git@github.com:acme/app.git"}}}
}

func (w *world) deps() issues.Deps {
	return issues.Deps{Files: w.files, VC: w.vc, Clock: w.clock, Host: w.host}
}

// run runs once and fails the test on an error.
func (w *world) run(write bool) issues.Report {
	w.t.Helper()
	r, err := issues.Write(w.deps(), issues.Options{Write: write, Repos: w.repos})
	if err != nil {
		w.t.Fatalf("run: %v", err)
	}
	return r
}

// set writes a file of the project.
func (w *world) set(p, text string) { w.files.fs[p] = &fstest.MapFile{Data: []byte(text)} }

// edit changes the text of the cut.
func (w *world) edit(old, new string) {
	w.t.Helper()
	b := string(w.files.fs[cut].Data)
	if !strings.Contains(b, old) {
		w.t.Fatalf("the cut has no %q", old)
	}
	w.set(cut, strings.Replace(b, old, new, 1))
}

// issue gives the one issue of the package in the repository.
func (w *world) issue(repo, id string) issues.Issue {
	w.t.Helper()
	var got []issues.Issue
	for _, i := range w.host.All(repo) {
		if strings.HasPrefix(i.Title, id+" ") {
			got = append(got, i)
		}
	}
	if len(got) != 1 {
		w.t.Fatalf("%s: %d issues for %s, want 1", repo, len(got), id)
	}
	return got[0]
}

func (w *world) writes() int { return len(w.host.Log) }

func (w *world) plan() issues.Plan {
	w.t.Helper()
	p, err := issues.Load(w.files, cut)
	if err != nil {
		w.t.Fatal(err)
	}
	return p
}

// noted says whether the report lists the issue for the person.
func noted(r issues.Report, ref string) bool {
	return slices.ContainsFunc(r.Notes, func(n issues.Note) bool { return n.Issue == ref })
}

// T1: the cut round-trips: one issue each, with title, labels, marker, versions row, text and links.
func TestCutRoundTrips(t *testing.T) {
	w := newWorld(t)
	r := w.run(true)
	p := w.plan()
	if len(p.Packages) != 8 || r.Created != 8 {
		t.Fatalf("packages %d, created %d, want 8 and 8", len(p.Packages), r.Created)
	}
	ids := map[string]int64{}
	for _, pk := range p.Packages {
		ids[pk.ID] = w.issue(origin, pk.ID).ID
	}
	for _, pk := range p.Packages {
		i := w.issue(origin, pk.ID)
		if i.Title != pk.ID+" "+pk.Title {
			t.Errorf("%s: title %q", pk.ID, i.Title)
		}
		if !i.Has("se:package") || !i.Has(iter) || len(i.Labels) != 2 {
			t.Errorf("%s: labels %v", pk.ID, i.Labels)
		}
		m, ok := issues.MarkerOf(i.Body)
		if !ok || m.ID != pk.ID || m.Iter != "9" || m.V != 1 || m.Cut != issues.Hash(pk.Text) {
			t.Errorf("%s: marker %+v %v", pk.ID, m, ok)
		}
		if !strings.Contains(i.Body, "| v1 | 2026-03-02 | Initial version |") {
			t.Errorf("%s: no versions row in\n%s", pk.ID, i.Body)
		}
		if got := issues.TextOf(i.Body); got != pk.Text {
			t.Errorf("%s: text\n%s\nwant\n%s", pk.ID, got, pk.Text)
		}
		var want []int64
		for _, in := range pk.In {
			want = append(want, ids[in])
		}
		slices.Sort(want)
		if got := w.host.BlockerIDs(origin, i.Number); !slices.Equal(got, want) {
			t.Errorf("%s: blockers %v, want %v", pk.ID, got, want)
		}
	}
	file := string(w.files.fs["ch7/i9/packages/AA1.1.md"].Data)
	if got := issues.TextOf(w.issue(origin, "AA1.1").Body); got != file {
		t.Errorf("AA1.1 is not its package file:\n%s", got)
	}
	card := issues.TextOf(w.issue(origin, "BB1").Body)
	for _, s := range []string{"id: BB1", "# BB1 Clock", "Give the time.", "the fake passes", "records.md: the clock"} {
		if !strings.Contains(card, s) {
			t.Errorf("BB1 card body has no %q:\n%s", s, card)
		}
	}
	// plan order: the issue numbers follow the cut
	for k, pk := range p.Packages {
		if n := w.issue(origin, pk.ID).Number; n != k+1 {
			t.Errorf("%s is #%d, want #%d", pk.ID, n, k+1)
		}
	}
}

// T2: a second run makes no write.
func TestSecondRunWritesNothing(t *testing.T) {
	w := newWorld(t)
	w.run(true)
	n := w.writes()
	r := w.run(true)
	if w.writes() != n || r.Writes != 0 {
		t.Fatalf("the second run wrote:\n%s", strings.Join(w.host.Writes()[n:], "\n"))
	}
}

// T3: an issue is found by its marker: a title changed by hand is set back; a hand-edited text is not touched.
func TestFoundByMarkerNotTitle(t *testing.T) {
	w := newWorld(t)
	w.run(true)
	i := w.issue(origin, "BB1")
	w.host.Edit(origin, i.Number, func(x *issues.Issue) { x.Title = "A new name" })
	n := w.writes()
	r := w.run(true)
	if r.Created != 0 || w.host.Now(origin, i.Number).Title != "BB1 Clock" || w.writes() != n+1 {
		t.Fatalf("created %d, title %q, writes %v", r.Created, w.host.Now(origin, i.Number).Title, w.host.Writes()[n:])
	}
	w.host.Edit(origin, i.Number, func(x *issues.Issue) { x.Body += "\nA line by the worker.\n" })
	edited := w.host.Now(origin, i.Number).Body
	n = w.writes()
	w.run(true)
	if w.writes() != n || w.host.Now(origin, i.Number).Body != edited {
		t.Fatalf("a hand-edited text was touched: %v", w.host.Writes()[n:])
	}
}

// scriptIssues fills the host as the one-off script left mb-89/SE: cards as bodies, no marker.
func scriptIssues(w *world, repo string, ids map[string][]string) map[string]issues.Issue {
	out := map[string]issues.Issue{}
	p := w.plan()
	for _, pk := range p.Packages {
		for k, extra := range ids[pk.ID] {
			state, labels := "open", []string{"se:package", iter}
			switch extra {
			case "closed":
				state, labels = "closed", append(labels, "se:output-blessed")
			case "", "twice":
			default:
				labels = append(labels, extra)
			}
			i := w.host.Add(issues.Issue{Repo: repo, Title: pk.ID + " " + pk.Title, Body: "card of " + pk.ID,
				State: state, Labels: labels})
			out[fmt.Sprintf("%s/%d", pk.ID, k)] = i
		}
	}
	return out
}

// T4: the issues of the one-off script are adopted: one body write for each open one with no state, none for the
// others, no second issue; two issues for one ID are both listed and not touched.
func TestAdoptsScriptIssues(t *testing.T) {
	w := newWorld(t)
	old := scriptIssues(w, origin, map[string][]string{
		"AA1.1": {""}, "AA1.2": {"se:wait-input"}, "BB1": {"closed"}, "CC1.1": {"twice", "twice"}, "CC1.3": {"se:design"},
	})
	r := w.run(true)
	if r.Created != 3 { // CC1.2, CC1.4, CC1.5
		t.Errorf("created %d, want 3", r.Created)
	}
	updates := map[int]int{}
	for _, e := range w.host.Log {
		if e.Op == "update" {
			updates[e.Number]++
		}
	}
	for k, want := range map[string]int{"AA1.1/0": 1, "AA1.2/0": 0, "BB1/0": 0, "CC1.1/0": 0, "CC1.1/1": 0, "CC1.3/0": 1} {
		if got := updates[old[k].Number]; got != want {
			t.Errorf("%s: %d updates, want %d", k, got, want)
		}
	}
	if m, ok := issues.MarkerOf(w.host.Now(origin, old["AA1.1/0"].Number).Body); !ok || m.ID != "AA1.1" {
		t.Errorf("AA1.1 was not adopted: %+v", m)
	}
	if w.host.Now(origin, old["AA1.2/0"].Number).Body != "card of AA1.2" {
		t.Error("the body of an issue that waits for the person changed")
	}
	for _, k := range []string{"CC1.1/0", "CC1.1/1"} {
		if !noted(r, old[k].Ref()) {
			t.Errorf("%s is not listed: %+v", k, r.Notes)
		}
	}
	n := w.writes()
	if w.run(true); w.writes() != n {
		t.Errorf("a rerun after adoption wrote: %v", w.host.Writes()[n:])
	}
}

// T4b: a package with an issue in a second listed repository is not made again; the link to it is set on the
// origin issue; nothing is written in the second repository; its missing links are listed.
func TestMatchAcrossRepositories(t *testing.T) {
	w := newWorld(t)
	w.repos = []string{origin, box}
	theirs := scriptIssues(w, box, map[string][]string{"CC1.1": {""}})["CC1.1/0"]
	r := w.run(true)
	if r.Created != 7 {
		t.Errorf("created %d, want 7", r.Created)
	}
	for _, e := range w.host.Log {
		if e.Repo == box {
			t.Errorf("a write in the second repository: %s", e)
		}
	}
	cc2 := w.issue(origin, "CC1.2")
	if !slices.Contains(w.host.BlockerIDs(origin, cc2.Number), theirs.ID) {
		t.Errorf("CC1.2 is not blocked by %s", theirs.Ref())
	}
	if !noted(r, theirs.Ref()) {
		t.Errorf("the missing link of %s is not listed: %+v", theirs.Ref(), r.Notes)
	}
}

// T5: a dropped package: unstarted, it is unlinked, labelled, commented and closed as not planned; started, it gets
// no write and is listed.
func TestDroppedPackage(t *testing.T) {
	w := newWorld(t)
	w.run(true)
	cc4, cc5 := w.issue(origin, "CC1.4"), w.issue(origin, "CC1.5")
	w.host.Edit(origin, cc4.Number, func(x *issues.Issue) { x.Labels = append(x.Labels, "se:build") })
	w.edit("      CC1.4:", "      #CC1.4:")
	w.edit("      CC1.5:", "      #CC1.5:")
	n := w.writes()
	r := w.run(true)
	got := w.host.Now(origin, cc5.Number)
	if got.State != "closed" || got.StateReason != "not_planned" || !got.Has("se:dropped") || got.Comments != 1 ||
		len(w.host.BlockerIDs(origin, cc5.Number)) != 0 {
		t.Errorf("CC1.5: %+v, blockers %v", got, w.host.BlockerIDs(origin, cc5.Number))
	}
	for _, e := range w.host.Log[n:] {
		if e.Number == cc4.Number {
			t.Errorf("a write to the started CC1.4: %s", e)
		}
	}
	if !noted(r, cc4.Ref()) || r.Closed != 1 {
		t.Errorf("closed %d, notes %+v", r.Closed, r.Notes)
	}
}

// T6: a changed package file updates the text with no state and with se:design; with a later state, closed, or a
// worker's text, it gets no write and is listed.
func TestBodyUpdateRule(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*issues.Issue)
		writes int
	}{
		{"no state", func(*issues.Issue) {}, 1},
		{"design", func(x *issues.Issue) { x.Labels = append(x.Labels, "se:design") }, 1},
		{"wait-input", func(x *issues.Issue) { x.Labels = append(x.Labels, "se:wait-input") }, 0},
		{"input-blessed", func(x *issues.Issue) { x.Labels = append(x.Labels, "se:input-blessed") }, 0},
		{"closed", func(x *issues.Issue) { x.State = "closed" }, 0},
		{"worker's text", func(x *issues.Issue) { x.Body += "\n## Output\n\nBuilt.\n" }, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			w.run(true)
			i := w.issue(origin, "AA1.1")
			w.host.Edit(origin, i.Number, c.change)
			w.set("ch7/i9/packages/AA1.1.md", "# AA1.1 Read the cut\n\nOutcome: changed.\n")
			n := w.writes()
			r := w.run(true)
			if got := w.writes() - n; got != c.writes {
				t.Fatalf("%d writes, want %d: %v", got, c.writes, w.host.Writes()[n:])
			}
			if c.writes == 0 && !noted(r, i.Ref()) {
				t.Errorf("not listed: %+v", r.Notes)
			}
			if c.writes == 1 && issues.TextOf(w.host.Now(origin, i.Number).Body) != "# AA1.1 Read the cut\n\nOutcome: changed.\n" {
				t.Errorf("text not updated:\n%s", w.host.Now(origin, i.Number).Body)
			}
		})
	}
}

// CP1.7: a blessed output has one state with two names; the old name se:accepted is read as se:output-blessed.
func TestOutputBlessedTwoNames(t *testing.T) {
	for _, c := range [][]string{{"se:output-blessed"}, {"se:accepted"}, {"se:accepted", "se:output-blessed"}} {
		t.Run(strings.Join(c, "+"), func(t *testing.T) {
			w := newWorld(t)
			w.run(true)
			i := w.issue(origin, "AA1.1")
			w.host.Edit(origin, i.Number, func(x *issues.Issue) { x.Labels = append(x.Labels, c...) })
			w.set("ch7/i9/packages/AA1.1.md", "# AA1.1 Read the cut\n\nOutcome: changed.\n")
			n := w.writes()
			r := w.run(true)
			if got := w.writes() - n; got != 0 {
				t.Fatalf("%d writes, want 0: %v", got, w.host.Writes()[n:])
			}
			want := "the plan changed its text after se:output-blessed; SE did not write it"
			if !slices.ContainsFunc(r.Notes, func(x issues.Note) bool { return x.Issue == i.Ref() && x.Why == want }) {
				t.Errorf("want the note %q, got %+v", want, r.Notes)
			}
		})
	}
}

// T7: in the write log, every create comes before the first link.
func TestCreatesBeforeLinks(t *testing.T) {
	w := newWorld(t)
	w.host.Lag = 2
	w.run(true)
	lastCreate, firstLink := -1, len(w.host.Log)
	for k, e := range w.host.Log {
		if e.Op == "create" {
			lastCreate = k
		}
		if e.Op == "link" && k < firstLink {
			firstLink = k
		}
	}
	if lastCreate < 0 || firstLink == len(w.host.Log) || lastCreate > firstLink {
		t.Fatalf("last create %d, first link %d:\n%s", lastCreate, firstLink, strings.Join(w.host.Writes(), "\n"))
	}
}

// T8: a body above 65,536 characters refuses the run before any write; 65,536 pass; characters, not bytes.
func TestTooBigRefusesTheRun(t *testing.T) {
	w := newWorld(t)
	p := w.plan()
	var bb issues.Package
	for _, pk := range p.Packages {
		if pk.ID == "AA1.1" {
			bb = pk
		}
	}
	bb.Text = "x"
	over := len([]rune(issues.BodyOf(bb, "9", start))) - 1 // the body around the text
	text := func(n int) string { return "# AA1.1\n" + strings.Repeat("é", n-len("# AA1.1\n")) }

	w.set("ch7/i9/packages/AA1.1.md", text(issues.Limit-over+1))
	_, err := issues.Write(w.deps(), issues.Options{Write: true})
	var ref *msg.Refusal
	if !errors.As(err, &ref) || !strings.Contains(ref.Cause, "AA1.1") || w.writes() != 0 {
		t.Fatalf("err %v, writes %d", err, w.writes())
	}
	w.set("ch7/i9/packages/AA1.1.md", text(issues.Limit-over))
	w.run(true)
	if got := len([]rune(w.issue(origin, "AA1.1").Body)); got != issues.Limit {
		t.Fatalf("body of %d characters, want %d", got, issues.Limit)
	}
}

// T9: an added `in` gives a link, a removed one removes it, a link outside the plan stays.
func TestLinksFollowTheCut(t *testing.T) {
	w := newWorld(t)
	w.run(true)
	other := w.host.Add(issues.Issue{Repo: origin, Title: "A bug", Labels: []string{"bug"}})
	cc3 := w.issue(origin, "CC1.3")
	w.host.SetLink(origin, cc3.Number, other.ID)
	w.edit("BB1: {title: Clock, kind: enabler, serves: [F2], in: [AA1.1]", "BB1: {title: Clock, kind: enabler, serves: [F2], in: [AA1.1, AA1.2]")
	w.edit("in: [CC1.1, AA1.2]", "in: [AA1.2]")
	r := w.run(true)
	if r.Linked != 1 || r.Unlinked != 1 {
		t.Errorf("linked %d, unlinked %d, want 1 and 1", r.Linked, r.Unlinked)
	}
	if !slices.Contains(w.host.BlockerIDs(origin, w.issue(origin, "BB1").Number), w.issue(origin, "AA1.2").ID) {
		t.Error("BB1 is not blocked by AA1.2")
	}
	if slices.Contains(w.host.BlockerIDs(origin, w.issue(origin, "CC1.2").Number), w.issue(origin, "CC1.1").ID) {
		t.Error("CC1.2 is still blocked by CC1.1")
	}
	if !slices.Contains(w.host.BlockerIDs(origin, cc3.Number), other.ID) {
		t.Error("the link to an issue outside the plan was removed")
	}
	// on a started issue, a link the card has not stays and is listed
	cc4 := w.issue(origin, "CC1.4")
	w.host.Edit(origin, cc4.Number, func(x *issues.Issue) { x.Labels = append(x.Labels, "se:wait-input") })
	w.host.SetLink(origin, cc4.Number, w.issue(origin, "BB1").ID)
	n := w.writes()
	r = w.run(true)
	if w.writes() != n || !noted(r, cc4.Ref()) {
		t.Errorf("a started issue lost a link or was not listed: %v, %+v", w.host.Writes()[n:], r.Notes)
	}
}

// T10: writes are at least 1 s apart; a short Retry-After waits; a long one stops, and a rerun finishes.
func TestPaceAndLimit(t *testing.T) {
	w := newWorld(t)
	w.host.Refuse(0, 30*time.Second)
	r := w.run(true)
	for k := 1; k < len(w.host.Log); k++ {
		if d := w.host.Log[k].At.Sub(w.host.Log[k-1].At); d < time.Second {
			t.Fatalf("writes %d and %d are %s apart", k-1, k, d)
		}
	}
	if r.Waited < 30*time.Second || r.Stopped != "" || r.Created != 8 {
		t.Fatalf("waited %s, stopped %q, created %d", r.Waited, r.Stopped, r.Created)
	}

	w = newWorld(t)
	w.run(true)
	w.edit("      CC1.5:", "      #CC1.5:")
	w.set("ch6/i9/packages.yaml", string(w.files.fs[cut].Data)+"      DD1: {title: New, kind: tool, serves: [F1], in: [CC1.3], do: \"New.\", out: new, where: [se/n/], test: \"new\"}\n")
	w.host.Refuse(20 * time.Minute)
	r = w.run(true)
	if r.Stopped == "" || !strings.Contains(r.Text(), r.Stopped) {
		t.Fatalf("a long wait did not stop the run: %+v", r)
	}
	r = w.run(true)
	if r.Stopped != "" {
		t.Fatalf("the rerun stopped: %q", r.Stopped)
	}
	w.issue(origin, "DD1")
	if got := w.host.Now(origin, w.issue(origin, "CC1.5").Number); got.State != "closed" {
		t.Error("the rerun did not finish the dropped CC1.5")
	}
	n := w.writes()
	if w.run(true); w.writes() != n {
		t.Errorf("a third run wrote: %v", w.host.Writes()[n:])
	}
}

// T11: a copy made after a lost reply: untouched, it is closed as a duplicate; touched, it is listed.
func TestDuplicateAfterLag(t *testing.T) {
	for _, touched := range []bool{false, true} {
		w := newWorld(t)
		w.run(true)
		bb := w.issue(origin, "BB1")
		cp := w.host.Add(issues.Issue{Repo: origin, Title: bb.Title, Body: bb.Body, Labels: bb.Labels})
		if touched {
			w.host.Edit(origin, cp.Number, func(x *issues.Issue) { x.Comments = 1 })
		}
		r := w.run(true)
		got := w.host.Now(origin, cp.Number)
		switch {
		case !touched && (got.State != "closed" || got.StateReason != "duplicate"):
			t.Errorf("untouched copy: %s %s", got.State, got.StateReason)
		case touched && (got.State != "open" || !noted(r, cp.Ref())):
			t.Errorf("touched copy: %s, notes %+v", got.State, r.Notes)
		}
		if w.host.Now(origin, bb.Number).State != "open" {
			t.Error("the first issue was closed")
		}
	}
}

// T12: missing labels are made with a colour; an existing one is not changed.
func TestLabelsEnsured(t *testing.T) {
	w := newWorld(t)
	w.host.AddLabel(origin, issues.Label{Name: "se:package", Color: "000000"})
	r := w.run(true)
	ls, _ := w.host.Labels(origin)
	names := map[string]issues.Label{}
	for _, l := range ls {
		names[l.Name] = l
	}
	for _, want := range []string{"se:package", iter, "se:dropped", "se:design", "se:wait-input", "se:output-blessed"} {
		if names[want].Name == "" || names[want].Color == "" {
			t.Errorf("label %s: %+v", want, names[want])
		}
	}
	if _, ok := names["se:accepted"]; ok {
		t.Errorf("the old name se:accepted was made (CP1.7)")
	}
	if names["se:package"].Color != "000000" || r.Made != len(ls)-1 {
		t.Errorf("se:package %+v, made %d of %d", names["se:package"], r.Made, len(ls))
	}
}

// T13: a dry run writes nothing and gives the counts of the real run.
func TestDryRunWritesNothing(t *testing.T) {
	setup := func(w *world) {
		scriptIssues(w, origin, map[string][]string{"AA1.1": {""}, "AA1.2": {"se:wait-input"}, "BB1": {"closed"}})
	}
	dry, real := newWorld(t), newWorld(t)
	setup(dry)
	setup(real)
	d := dry.run(false)
	if dry.writes() != 0 {
		t.Fatalf("the dry run wrote: %v", dry.host.Writes())
	}
	r := real.run(true)
	type counts struct{ c, u, l, ul, cl, m, co, w int }
	cd := counts{d.Created, d.Updated, d.Linked, d.Unlinked, d.Closed, d.Made, d.Comments, d.Writes}
	cr := counts{r.Created, r.Updated, r.Linked, r.Unlinked, r.Closed, r.Made, r.Comments, r.Writes}
	if cd != cr || cr.w != real.writes() {
		t.Fatalf("dry %+v, real %+v, real log %d", cd, cr, real.writes())
	}
	if !strings.Contains(d.Text(), "Dry run") {
		t.Errorf("the dry run does not say so:\n%s", d.Text())
	}
}

// synthetic gives a cut of n packages with the link ratios of the cut of iteration 2: 226 of 238 packages have
// an `in`, 370 links in all. It gives the counts of links and of packages with links.
func synthetic(n int) (cut string, links, linked int) {
	linked, links = n*226/238, n*370/238
	extra := links - linked
	var b strings.Builder
	b.WriteString("groups:\n  ZZ:\n    title: Synthetic\n    packages:\n")
	for k := 1; k <= n; k++ {
		var in []string
		if k > n-linked {
			in = append(in, fmt.Sprintf("Z%d", k-1))
			if extra > 0 && k > 2 {
				in = append(in, fmt.Sprintf("Z%d", k-2))
				extra--
			}
		}
		fmt.Fprintf(&b, "      Z%d: {title: Package %d, kind: tool, in: [%s], do: \"Do %d.\", out: o, where: [se/z/], test: \"t\"}\n",
			k, k, strings.Join(in, ", "), k)
	}
	return b.String(), links, linked
}

// T14: synthetic cuts of 238 and 500 packages stay within the rate table of the design: the first run writes the
// issues, the links and at most 12 labels; a repeat run writes nothing and reads one list, the labels and the links
// of each package with an `in`.
func TestRateCost(t *testing.T) {
	for _, c := range []struct{ n, writes, reads int }{{238, 620, 230}, {500, 1292, 480}} {
		w := newWorld(t)
		text, links, linked := synthetic(c.n)
		w.set(cut, text)
		r := w.run(true)
		if r.Writes > c.writes || r.Writes > c.n+links+12 {
			t.Errorf("%d packages: first run %d writes, want at most %d", c.n, r.Writes, c.writes)
		}
		if took := w.clock.Now().Sub(start); took > time.Duration(r.Writes+60)*time.Second {
			t.Errorf("%d packages: the first run took %s for %d writes", c.n, took, r.Writes)
		}
		reads := w.host.Reads
		r = w.run(true)
		if got := w.host.Reads - reads; r.Writes != 0 || got > c.reads || got > linked+2 {
			t.Errorf("%d packages: repeat run %d writes, %d reads, want 0 and at most %d", c.n, r.Writes, got, c.reads)
		}
	}
}

// T15: the SSH and HTTPS forms of origin give owner/name; a project with no GitHub remote is refused.
func TestRepositoryFromRemote(t *testing.T) {
	for url, want := range map[string]string{
		"git@github.com:mb-89/SE.git":       "mb-89/SE",
		"https://github.com/mb-89/SE":       "mb-89/SE",
		"https://github.com/mb-89/SE.git":   "mb-89/SE",
		"ssh://git@github.com/mb-89/SE.git": "mb-89/SE",
		"https://x@github.com/mb-89/SE/":    "mb-89/SE",
		"https://gitlab.com/mb-89/SE.git":   "",
		"/srv/git/SE.git":                   "",
	} {
		got, ok := issues.RepoOf(url)
		if got != want || ok != (want != "") {
			t.Errorf("%s: %q %v, want %q", url, got, ok, want)
		}
	}
	w := newWorld(t)
	w.vc = remotes{{Name: "origin", URL: "/srv/git/app.git"}}
	_, err := issues.Write(w.deps(), issues.Options{})
	var ref *msg.Refusal
	if !errors.As(err, &ref) || !strings.Contains(ref.Cause, "GitHub") {
		t.Fatalf("err %v", err)
	}
}

// T16: plan publish has no shell command: the Work queue manifest declares it as an agent tool only, with the
// request plan/publish. se mcp answers it (se/internal/app/work.go).
func TestToolInManifest(t *testing.T) {
	fsys, root := registry.Builtin()
	ms, err := registry.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		for _, c := range m.Commands {
			if c.Name != "plan publish" && c.Request != "plan/publish" {
				continue
			}
			if m.Element != "work" || len(c.Places) != 1 || c.Places["tool"] == "" || c.Request != "plan/publish" {
				t.Errorf("%s: %s has the places %v and the request %q", m.Element, c.Name, c.Places, c.Request)
			}
		}
	}
}

// T17: the tool answers with the counts; a dry run is the default; a refusal comes back as a refusal.
func TestPublishAnswers(t *testing.T) {
	w := newWorld(t)
	a, err := issues.Publish(w.deps(), map[string]any{"cut": cut}, nil)
	if err != nil || w.writes() != 0 || !strings.Contains(a.Text, "Dry run") || !strings.Contains(a.Text, "8 to create") {
		t.Fatalf("dry: %v, %d writes, %+v", err, w.writes(), a)
	}
	a, err = issues.Publish(w.deps(), map[string]any{"cut": cut, "write": true}, nil)
	if err != nil || !strings.Contains(a.Text, "8 created") || kit.Check(t, a) != nil {
		t.Fatalf("write: %v, %+v", err, a)
	}
	_, err = issues.Publish(w.deps(), map[string]any{"cut": "ch6/i9/none.yaml"}, nil)
	var ref *msg.Refusal
	if !errors.As(err, &ref) {
		t.Fatalf("a missing cut: %v", err)
	}
}
