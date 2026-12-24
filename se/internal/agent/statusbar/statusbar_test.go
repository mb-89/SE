package statusbar

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/files/owns"
	"se/internal/io/releases"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// tape is the files port of a test: the rules of the real one (files.Fake) and the writes in their order.
type tape struct {
	*files.Fake
	writes []string
}

func (t *tape) Write(p string, data []byte, by string) error {
	if err := t.Fake.Write(p, data, by); err != nil {
		return err
	}
	t.writes = append(t.writes, p+" "+string(data))
	return nil
}

func newTape() *tape {
	return &tape{Fake: files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})}
}

// feed refreshes once on h and gives the feed that was written.
func feed(t *testing.T, h *hubkit.Hub) (Feed, error) {
	t.Helper()
	fs := newTape()
	_, err := Refresh(h.Hub(), fs, refreshAt, Notes{})
	b, rerr := fs.Read(File)
	if rerr != nil {
		t.Fatalf("%s is not written (refresh: %v): %v", File, err, rerr)
	}
	var f Feed
	if jerr := json.Unmarshal(b, &f); jerr != nil {
		t.Fatalf("%s: %v: %s", File, jerr, b)
	}
	return f, err
}

func state(values map[string]any) *msg.State {
	return &msg.State{Type: "state", V: 1, Kind: "status", Values: values}
}

// T1 (contract work/state, "Reads example 'se status'"): the example gives the counts, the step words and SE's
// version.
func TestFeedFromExample(t *testing.T) {
	h := hubkit.New(t, Instance)
	h.Given("work/state", "state/se-status.yaml") // project brake-test-rig, step 6.3, Q0 N2 S0 I1 W1 E0 C0
	f, err := feed(t, h)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"Q": 0, "N": 2, "S": 0, "I": 1, "W": 1, "E": 0, "C": 0}
	if f.V != 1 || f.Version != releases.This() || !maps.Equal(f.Counts, want) || f.Step != "6.3" {
		t.Errorf("feed %+v; want v 1, version %s, counts %v, step 6.3", f, releases.This(), want)
	}
}

// A critical finding counts when the writer of work/state has not counted it: the finding can be about that writer.
func TestACriticalFindingCountsAtOnce(t *testing.T) {
	h := hubkit.New(t, Instance)
	h.Given("work/state", "state/se-status.yaml") // C 0
	h.GivenMessages("findings/hub", &msg.Finding{ID: "hub-003@modules", Rule: "hub-003", Severity: "critical",
		Cause: "the parts of modules do not answer now", Expectation: "each part of SE serves", Remedy: "wait a minute",
		Link: "se help hub-003"})
	if f, err := feed(t, h); err != nil || f.Counts["C"] != 1 || f.Counts["I"] != 1 {
		t.Errorf("the counts are %v, %v; want C 1, and the others of work/state", f.Counts, err)
	}
}

// T2 (contract work/state, "Reads the default"): no writer answers; every count is not known, so none is in the
// feed (the band shows ??), and nothing fails.
func TestDefaultNotProvided(t *testing.T) {
	f, err := feed(t, hubkit.New(t, Instance))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Counts) != 0 || f.Step != "" || f.Version != releases.This() {
		t.Errorf("the default: %+v; want no counts, no step, version %s", f, releases.This())
	}
}

// T3 (contract work/state, "Refuses a newer major version"): the example with v 2 is refused with cause,
// expectation and remedy (Q5); the band then says that SE is older than the status, and shows no count.
func TestNewerMajorRefused(t *testing.T) {
	s := state(map[string]any{"Q": 3, "N": 2, "S": 4, "I": 2, "W": 1, "E": 0, "C": 0, "step": "3.2"})
	s.V = 2
	f, err := Render(sio.Value{Name: "work/state", Messages: []msg.Message{s}, Provided: true}, sio.Value{Name: "install/record"})
	var r *msg.Refusal
	if !errors.As(err, &r) || r.Cause == "" || r.Expectation == "" || !strings.Contains(r.Remedy, "update se") {
		t.Fatalf("a work/state of v 2: %v; want a refusal with cause, expectation and remedy", err)
	}
	if len(f.Counts) != 0 || !strings.Contains(f.Step, "SE is older than the status") {
		t.Errorf("feed %+v; want no counts and a step that says SE is older", f)
	}
}

// T4: the step words of work/state are the band's state text, unchanged.
func TestStepWordsVerbatim(t *testing.T) {
	const words = "3.2 done, next 3.3; after it: 2 files"
	f, err := Render(sio.Value{Messages: []msg.Message{state(map[string]any{"Q": 1, "step": words})}, Provided: true}, sio.Value{})
	if err != nil || f.Step != words || f.Counts["Q"] != 1 {
		t.Errorf("feed %+v, %v; want step %q and Q 1", f, err, words)
	}
}

// T5: a foreign project: the state text says that there is no marker, and no count shows, since SE keeps no state there.
func TestForeignProject(t *testing.T) {
	f, err := Render(sio.Value{Messages: []msg.Message{state(map[string]any{"Q": "?", "foreign": "their-app"})}, Provided: true}, sio.Value{})
	if err != nil || f.Step != msg.NoMarker || len(f.Counts) != 0 {
		t.Errorf("feed %+v, %v", f, err)
	}
}

// T6: out-of-date steps follow the step words.
func TestOutOfDateSteps(t *testing.T) {
	f, err := Render(sio.Value{Messages: []msg.Message{state(map[string]any{"step": "3.2", "out_of_date": []any{"2.4", "3.1"}})}, Provided: true}, sio.Value{})
	if err != nil || f.Step != "3.2; out of date: 2.4, 3.1" {
		t.Errorf("feed %+v, %v", f, err)
	}
}

// With every step green there is no step in work: the band says so, and shows no unknown state.
func TestEveryStepGreen(t *testing.T) {
	for _, steps := range []any{map[string]any{"need": "green", "shape": "green"}, map[string]string{"need": "green", "shape": "green"}} {
		f, err := Render(sio.Value{Messages: []msg.Message{state(map[string]any{"steps": steps})}, Provided: true}, sio.Value{})
		if err != nil || f.Step != "every step is green" {
			t.Errorf("feed %+v, %v", f, err)
		}
	}
	f, err := Render(sio.Value{Messages: []msg.Message{state(map[string]any{"steps": map[string]any{"need": "green", "shape": "unknown"}})}, Provided: true}, sio.Value{})
	if err != nil || f.Step != "" {
		t.Errorf("a step is not known: feed %+v, %v", f, err)
	}
}

// T7: the version comes from install/record; "?" counts stay out of the feed.
func TestInstallRecord(t *testing.T) {
	rec := &msg.Item{Type: "item", V: 1, Path: "install/record", Template: "install-record/1",
		Fields: map[string]any{"version": "7.3.1", "components": map[string]any{}}}
	f, err := Render(sio.Value{Messages: []msg.Message{state(map[string]any{"Q": 2, "N": "?"})}, Provided: true},
		sio.Value{Name: "install/record", Messages: []msg.Message{rec}, Provided: true})
	if err != nil || f.Version != "7.3.1" || !maps.Equal(f.Counts, map[string]int{"Q": 2}) {
		t.Errorf("feed %+v, %v; want version 7.3.1, Q 2 only", f, err)
	}
}

// T8 (T9 of the design): two writes of work/state, each followed by a refresh, give two writes of the feed, in
// order, each with its counts. No clock.
func TestWriterFollowsState(t *testing.T) {
	h := hubkit.New(t, Instance)
	fs := newTape()
	for _, q := range []int{1, 2} {
		h.GivenMessages("work/state", state(map[string]any{"Q": q}))
		if _, err := Refresh(h.Hub(), fs, refreshAt, Notes{}); err != nil {
			t.Fatal(err)
		}
	}
	if len(fs.writes) != 2 || !strings.Contains(fs.writes[0], `"Q":1`) || !strings.Contains(fs.writes[1], `"Q":2`) ||
		!strings.HasPrefix(fs.writes[0], File+" ") {
		t.Errorf("writes %q; want two writes of %s, Q 1 then Q 2", fs.writes, File)
	}
}

// T9: with no hub, the feed still names SE's version, so the band shows from the session start.
func TestNoHub(t *testing.T) {
	fs := newTape()
	_, err := Refresh(nil, fs, refreshAt, Notes{})
	b, rerr := fs.Read(File)
	if err == nil || rerr != nil || !strings.Contains(string(b), `"version":"`+releases.This()+`"`) || !strings.Contains(string(b), `"counts":{}`) {
		t.Errorf("no hub: %v; feed %s (%v)", err, b, rerr)
	}
}

// T10: the feed is SE's own machine-local file: the agent binding owns it, and Git never holds it.
func TestFeedIsLocal(t *testing.T) {
	if o := files.Owners(resolve.BuiltinTable().Owners).Owner(File); o != Owner {
		t.Errorf("owner of %s: %q; want %q", File, o, Owner)
	}
	if !owns.IsLocal(resolve.BuiltinTable().Local, File) {
		t.Errorf("%s is not machine-local", File)
	}
}

// T11 (T12 of the design): the mod is embedded: the hooks module and its types, and it reads File.
func TestModEmbedded(t *testing.T) {
	m := Mod()
	if m == nil {
		t.Fatal("no mod")
	}
	var got []string
	_ = fs.WalkDir(m, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			got = append(got, p)
		}
		return nil
	})
	if strings.Join(got, " ") != "hooks/register.tsx types/index.d.ts" {
		t.Errorf("mod files %v; want hooks/register.tsx types/index.d.ts", got)
	}
	b, _ := fs.ReadFile(m, "hooks/register.tsx")
	for _, want := range []string{"'" + File + "'", "plugin: 'se'", "AbovePrompt", "const UPDATES = ''", "const VERSION = ''", "const NO_MARKER = ''", "'/se:help'", "no project here yet"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("register.tsx has no %q", want)
		}
	}
}

// refreshAt is the time of the tests' refreshes.
var refreshAt = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

// AB5.4: the feed names the local door, and it is written when it is another one than the file holds: not while time
// goes by, and again when somebody took it away.
func TestRefreshWritesOnlyAChange(t *testing.T) {
	h := hubkit.New(t, Instance)
	h.GivenMessages("work/state", state(map[string]any{"Q": 1}))
	fs, at, n := newTape(), refreshAt, Notes{Door: 27190}
	for _, c := range []struct {
		what   string
		do     func()
		writes int
	}{
		{"the first", func() {}, 1},
		{"an hour later", func() { at = at.Add(time.Hour) }, 1},
		{"another door", func() { n.Door = 27191 }, 2},
		{"a feed that went", func() { fs.Delete(File) }, 3},
	} {
		c.do()
		if _, err := Refresh(h.Hub(), fs, at, n); err != nil {
			t.Fatal(err)
		}
		if len(fs.writes) != c.writes {
			t.Errorf("%s: %d writes; want %d", c.what, len(fs.writes), c.writes)
		}
	}
	if len(fs.writes) == 0 || !strings.Contains(fs.writes[0], `"door":27190`) {
		t.Errorf("the feed %q names no door", fs.writes)
	}
}

// WQ1.8: the band names no iteration. A work/state that still carries one, and no step, gives no state text.
func TestNoIteration(t *testing.T) {
	st := &msg.State{Type: "state", V: msg.Version("state"), Kind: "status",
		Values: map[string]any{"Q": "?", "N": "?", "S": "?", "I": "?", "W": "?", "E": "?", "C": "?", "iteration": 2}}
	f, err := Render(sio.Value{Name: StateName, Messages: []msg.Message{st}, Provided: true}, sio.Value{Name: RecordName})
	if err != nil || strings.Contains(f.Step, "iteration") {
		t.Errorf("feed step %q, %v; want no iteration", f.Step, err)
	}
}

// AB5.7 T2: the band's notes. A due retro adds
// "; retro due" to the state text, and nothing in a foreign project.
func TestRetroDueOnTheBand(t *testing.T) {
	h := hubkit.New(t, Instance)
	fs := newTape()
	h.GivenMessages("work/state", state(map[string]any{"Q": 1, "step": "3.2"}))
	if err := (&Writer{Files: fs, Clock: fixed{refreshAt}, Notes: func() Notes { return Notes{RetroDue: true} }}).Refresh(h.Hub()); err != nil {
		t.Fatal(err)
	}
	if len(fs.writes) != 1 || !strings.Contains(fs.writes[0], `"step":"3.2; retro due"`) {
		t.Errorf("feed %q; want \"3.2; retro due\"", fs.writes)
	}
	f, _ := Render(sio.Value{Messages: []msg.Message{state(map[string]any{"foreign": "their-app"})}, Provided: true}, sio.Value{})
	Notes{RetroDue: true}.apply(&f)
	if strings.Contains(f.Step, "retro") {
		t.Errorf("a foreign project shows %q", f.Step)
	}
	f = Feed{}
	Notes{RetroDue: true}.apply(&f)
	if f.Step != "retro due" {
		t.Errorf("no state words: %q; want retro due", f.Step)
	}
	f = Feed{Step: "3.2"}
	Notes{RetroDue: true, ReleaseDue: true}.apply(&f)
	if f.Step != "3.2; release due; retro due" {
		t.Errorf("both due: %q", f.Step)
	}
}

type fixed struct{ t time.Time }

func (f fixed) Now() time.Time { return f.t }

// The band shows one sign when the counts of the findings are not whole.
func TestPartOnTheBand(t *testing.T) {
	for want, vs := range map[bool]map[string]any{true: {"W": 3, "part": "2 rules not checked"}, false: {"W": 3}} {
		h := hubkit.New(t, Instance)
		h.GivenMessages("work/state", &msg.State{Kind: "status", Values: vs})
		if f, err := feed(t, h); err != nil || f.Part != want {
			t.Errorf("%v: part %v %v; want %v", vs, f.Part, err, want)
		}
	}
}

// The band says how old Q is from one hour on.
func TestAnOldQueueOnTheBand(t *testing.T) {
	for age, want := range map[time.Duration]string{50 * time.Minute: "3.2", 3 * time.Hour: "3.2; Q is 3 h old"} {
		h := hubkit.New(t, Instance)
		h.GivenMessages("work/state", state(map[string]any{"Q": 2, "step": "3.2", "queued": refreshAt.Add(-age).UTC().Format(time.RFC3339)}))
		if f, err := feed(t, h); err != nil || f.Step != want {
			t.Errorf("%s old: %q, %v; want %q", age, f.Step, err, want)
		}
	}
}

// In a project that se-flow manages the band names no step of SE: the flow has the next one.
func TestTheFlowOnTheBand(t *testing.T) {
	f, err := Render(sio.Value{Provided: true, Messages: []msg.Message{&msg.State{Type: "state", V: 1, Kind: "status",
		Values: map[string]any{"flow": true, "steps": map[string]string{"6.1": "green"}}}}}, sio.Value{})
	if err != nil || f.Step != "the flow has the next step" {
		t.Errorf("the band says %q, %v; want that the flow has the next step", f.Step, err)
	}
}

// The last state counts when the value holds several, and a state that is no JSON is an error, not a project with nothing in it.
func TestWhichStateTheBandReads(t *testing.T) {
	two := sio.Value{Provided: true, Messages: []msg.Message{state(map[string]any{"step": "1.1", "Q": 1}), state(map[string]any{"step": "2.2", "Q": 2})}}
	if f, err := Render(two, sio.Value{}); err != nil || f.Step != "2.2" || f.Counts["Q"] != 2 {
		t.Errorf("two states: %+v, %v; want the last", f, err)
	}
	if _, err := Render(sio.Value{Provided: true, Messages: []msg.Message{state(map[string]any{"step": func() {}})}}, sio.Value{}); err == nil {
		t.Error("a state that is no JSON: no error")
	}
}
