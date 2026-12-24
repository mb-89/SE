package hub

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
)

// nilHub is a hub that a starter only passes on.
type nilHub struct{ name string }

func (nilHub) Port(string) (sio.HubPort, error) { return nil, nil }
func (nilHub) Close()                           {}

// T1 (PS3.7): a part's starter runs once for each workspace the daemon opens, for one open before the part asked
// and one opened after; each stop runs when the daemon ends.
func TestEachRunsForEveryWorkspace(t *testing.T) {
	var s starts
	s.opened("/w/a", nilHub{"a"}, nil)
	var started, stopped []string
	s.each(func(top string, h sio.Hub) func() {
		started = append(started, top+"="+h.(nilHub).name)
		return func() { stopped = append(stopped, top) }
	})
	s.opened("/w/b", nilHub{"b"}, nil)
	if want := []string{"/w/a=a", "/w/b=b"}; !slices.Equal(started, want) {
		t.Fatalf("started %v; want %v", started, want)
	}
	if len(stopped) != 0 {
		t.Fatalf("stopped %v before the end", stopped)
	}
	s.stop()
	slices.Sort(stopped)
	if want := []string{"/w/a", "/w/b"}; !slices.Equal(stopped, want) {
		t.Errorf("stopped %v; want %v", stopped, want)
	}
}

// T1 (HUB1.11): an open session holds the hub up; its end, or SessionLimit with no event of it, lets it go.
func TestOpenSessionHoldsTheHub(t *testing.T) {
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	var s sessions
	if s.live(now) {
		t.Fatal("no session is live")
	}
	s.seen("s-1", true, now)
	s.seen("s-2", true, now)
	if !s.live(now.Add(31 * time.Minute)) {
		t.Error("two open sessions after 31 quiet minutes: not live")
	}
	s.seen("s-1", false, now.Add(time.Minute))
	if !s.live(now.Add(time.Hour)) {
		t.Error("s-2 is still open")
	}
	s.seen("s-2", true, now.Add(2*time.Hour)) // an event of s-2 renews it
	if !s.live(now.Add(2*time.Hour + SessionLimit - time.Minute)) {
		t.Error("s-2 within SessionLimit of its last event: not live")
	}
	if s.live(now.Add(2*time.Hour + SessionLimit)) {
		t.Error("s-2 with no event for SessionLimit: still live (a session that ended with no SessionEnd)")
	}
	s.seen("s-3", true, now)
	s.seen("s-3", false, now)
	if s.live(now) {
		t.Error("an ended session is live")
	}
}

// The module host hears of the open sessions when they change, and once in each hour that has events: the hub after a
// crash counts SessionLimit from there.
func TestASessionIsToldAgainEachHour(t *testing.T) {
	at := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	var p partHost
	var told []time.Time
	p.setTell(func(l Left) { told = append(told, l.Sessions["s-1"]) })
	for _, after := range []time.Duration{0, time.Minute, time.Hour, time.Hour + time.Minute} {
		p.session("s-1", true, at.Add(after))
	}
	p.session("s-1", false, at.Add(2*time.Hour))
	p.session("s-1", false, at.Add(2*time.Hour))
	if want := []time.Time{{}, at, at.Add(time.Hour), {}}; !slices.Equal(told, want) {
		t.Errorf("told %v; want %v", told, want)
	}
}

// machineRig is a part host (HUB1.9) whose workspace buses are those of one machine, and each register goes into its
// book as the daemon's does.
type machineRig struct {
	ph      *partHost
	mu      sync.Mutex     // the workspaces start at the same time
	started map[string]int // the starts of a part's starter, by top folder
}

// starts gives how often the starter ran for the workspace of top.
func (r *machineRig) starts(top string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.started[top]
}

func newMachineRig(t *testing.T) *machineRig {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	contracts, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	a, m := &auth{accounts: newAccounts(book{})}, newLocal(t, c)
	if err := m.Spawn(); err != nil { // the hub runs: two workspaces that open at once do not both start one on the clock of a test
		t.Fatal(err)
	}
	r := &machineRig{started: map[string]int{}}
	r.ph = &partHost{a: a, buses: map[string]*Bus{}, c: contracts,
		register: func(ask []byte) []byte {
			a.mu.Lock()
			defer a.mu.Unlock()
			reply, _ := a.book.register(ask, newToken)
			return reply
		},
		open: func(ws string) (*Bus, error) {
			return Open(m, c, ws, contracts, Options{Wait: time.Second})
		}}
	r.ph.once.Do(func() {})
	r.ph.starts.each(r.ph.machine.starter)
	r.ph.starts.each(func(top string, _ sio.Hub) func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.started[top]++
		return nil
	})
	t.Cleanup(r.ph.close)
	return r
}

// findings reads findings/* in the workspace of top as a reader of the family does, and gives the IDs with
// their severity.
func (r *machineRig) findings(t *testing.T, top string) []string {
	t.Helper()
	h, ok := r.ph.workspace(top)
	if !ok {
		t.Fatalf("workspace %s does not open", top)
	}
	p, err := h.Port("work")
	if err != nil {
		t.Fatal(err)
	}
	v, err := p.Read("findings/*")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range v.Messages {
		f := m.(*msg.Finding)
		out = append(out, f.ID+" "+f.Severity+" "+f.Remedy)
	}
	return out
}

var portTaken = msg.Finding{ID: "hub-048", Rule: "hub-048", Severity: "critical",
	Cause: "the port 27190 of SE's local door is taken", Expectation: "SE's daemon listens on the port of hook.json",
	Remedy: "RUNME setup install --new-port", Link: "se help hub.port.taken"}

// A build with other defaults resets the values of the workspace (HUB1.5 V6). A writer writes once and then only a
// change, so the daemon starts the writers of that workspace again; the build with the same defaults starts none.
func TestAResetStartsTheWritersAgain(t *testing.T) {
	r := newMachineRig(t)
	f := newLocal(t, clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)))
	opens := func(ws string, c Contracts) *Bus {
		b, err := Open(f, f.Clock, ws, c, Options{Wait: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(b.Close)
		return b
	}
	r.ph.open = func(ws string) (*Bus, error) { return opens(ws, r.ph.c), nil }
	r.ph.finding(portTaken)
	r.findings(t, "/w/a")
	r.findings(t, "/w/b")
	for _, c := range []struct {
		what  string
		build Contracts
		want  int // the starts of a writer in /w/a so far
	}{{"the same build", embedded(t), 1}, {"other defaults", otherDefaults(t), 2}, {"the first defaults again", embedded(t), 3}} {
		opens(Workspace("/w/a"), c.build)
		if err := waitFor(func() bool { return r.starts("/w/a") == c.want }); err != nil || r.starts("/w/b") != 1 {
			t.Errorf("%s: the starts are %v; want %d for /w/a and 1 for /w/b", c.what, r.started, c.want)
		}
		if got := r.findings(t, "/w/a"); len(got) != 1 {
			t.Errorf("%s: the machine findings are %v; want the taken port", c.what, got)
		}
	}
}

// A project whose folder stays away is closed: a machine has many worktrees in its time. The next ask opens it again.
func TestAProjectThatStaysAwayIsClosed(t *testing.T) {
	r := newMachineRig(t)
	stamp, gone := "project", 0
	r.ph.starts.folder = func(string) string { return stamp }
	r.ph.starts.gone = func(top string) {
		gone++
		r.ph.buses, r.ph.begun = map[string]*Bus{}, map[string]chan struct{}{}
	}
	r.findings(t, "/w/a")
	stamp = ""
	for range awayLooks - 1 {
		r.ph.starts.renew("/w/a")
	}
	if n := len(r.ph.starts.tops()); gone != 0 || n != 1 {
		t.Errorf("a folder that went a moment ago: closed %d times, %d open; want it open", gone, n)
	}
	r.ph.starts.renew("/w/a")
	if n := len(r.ph.starts.tops()); gone != 1 || n != 0 {
		t.Errorf("a folder that stays away: closed %d times, %d open; want it closed once", gone, n)
	}
	stamp = "project"
	if r.findings(t, "/w/a"); r.starts("/w/a") != 2 {
		t.Errorf("the project is back: its parts started %d times; want 2", r.starts("/w/a"))
	}
}

// A part looks at the folder of its workspace when it starts. So the parts start again when the folder is another one
// or becomes an SE project, and none runs while it is gone.
func TestAnotherFolderStartsThePartsAgain(t *testing.T) {
	r := newMachineRig(t)
	stamp, stops := "foreign", 0
	r.ph.starts.folder = func(string) string { return stamp }
	r.ph.starts.each(func(string, sio.Hub) func() { return func() { stops++ } })
	for _, c := range []struct {
		stamp         string
		starts, stops int
	}{{"foreign", 1, 0}, {"foreign", 1, 0}, {"project", 2, 1}, {"", 2, 2}, {"", 2, 2}, {"project", 3, 2}} {
		stamp = c.stamp
		if _, ok := r.ph.workspace("/w/a"); !ok {
			t.Fatal("the workspace does not open")
		}
		if r.started["/w/a"] != c.starts || stops != c.stops {
			t.Errorf("folder %q: %d starts, %d stops; want %d, %d", c.stamp, r.started["/w/a"], stops, c.starts, c.stops)
		}
	}
}

// T1 (HUB1.9): a machine finding reaches the workspace opened before it and the one opened after it, as a member
// of findings/*; the same ID replaces the kept finding.
func TestPortTakenIsAFinding(t *testing.T) {
	r := newMachineRig(t)
	if got := r.findings(t, "/w/before"); len(got) != 0 {
		t.Fatalf("findings before any: %v", got)
	}
	r.ph.finding(portTaken)
	again := portTaken
	again.Cause = "the port 27190 of SE's local door is taken: address in use"
	r.ph.finding(again)
	want := []string{"hub-048 critical RUNME setup install --new-port"}
	for _, top := range []string{"/w/before", "/w/after"} {
		if got := r.findings(t, top); !slices.Equal(got, want) {
			t.Errorf("%s: findings/* %v; want %v", top, got, want)
		}
	}
}

// T2 (HUB1.9 F4): a client's register opens its workspace: the starters run once, also at a second register. A
// register that names no top folder, or a top folder of another workspace, opens nothing.
func TestRegisterOpensTheWorkspace(t *testing.T) {
	r := newMachineRig(t)
	ask := func(ws, top string) []byte {
		b, _ := json.Marshal(map[string]string{"workspace": ws, "top": top})
		return b
	}
	for range 2 {
		a := ask(Workspace("/w/proj"), "/w/proj")
		opens(a, r.ph.register(a), r.ph.workspace)
	}
	if r.started["/w/proj"] != 1 {
		t.Errorf("starters ran %d times for /w/proj; want 1", r.started["/w/proj"])
	}
	for _, a := range [][]byte{ask(Workspace("/w/other"), ""), ask(Workspace("/w/other"), "/w/third")} {
		opens(a, r.ph.register(a), r.ph.workspace)
	}
	if r.started["/w/other"]+r.started["/w/third"] != 0 {
		t.Errorf("opened with no or a wrong top folder: %v", r.started)
	}
	r.ph.finding(portTaken)
	if got := r.findings(t, "/w/proj"); len(got) != 1 {
		t.Errorf("the registered workspace holds %v; want the port finding", got)
	}
}

// T3 (HUB1.9): Clear removes the finding from every open workspace; an empty list says the machine has none.
func TestClearRemoves(t *testing.T) {
	r := newMachineRig(t)
	r.ph.finding(portTaken)
	r.findings(t, "/w/a")
	r.findings(t, "/w/b")
	r.ph.clear(portTaken.ID)
	for _, top := range []string{"/w/a", "/w/b"} {
		h, _ := r.ph.workspace(top)
		p, _ := h.Port("work")
		v, err := p.Read(MachineFindings)
		if err != nil {
			t.Fatal(err)
		}
		if len(v.Messages) != 0 || !v.Provided {
			t.Errorf("%s: %s %+v; want provided and empty", top, MachineFindings, v)
		}
	}
}

// The machine's findings have the level that the person set in each project (ER1.7), also when it is set after them.
func TestMachineFindingsFollowTheLevel(t *testing.T) {
	r := newMachineRig(t)
	r.ph.finding(portTaken)
	h, _ := r.ph.workspace("/w/a")
	p, _ := h.Port("settings")
	reader, _ := h.Port("work")
	for _, c := range []struct{ level, want string }{{"", portTaken.Severity}, {"info", "info"}, {"off", ""}, {"error", "error"}} {
		var ms []msg.Message
		if c.level != "" {
			ms = append(ms, &msg.Settings{Key: "rule." + portTaken.Rule + ".level", Value: c.level, Source: "project", By: "person"})
		}
		if err := p.Write(settingsName, ms...); err != nil {
			t.Fatal(err)
		}
		got := "none"
		for range 200 {
			got = ""
			v, _ := reader.Read(MachineFindings)
			for _, m := range v.Messages {
				got += m.(*msg.Finding).Severity
			}
			if got == c.want {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if got != c.want {
			t.Errorf("level %q: the finding is %q; want %q", c.level, got, c.want)
		}
	}
	if got := r.findings(t, "/w/b"); len(got) != 1 {
		t.Errorf("another project holds %v; want the finding", got)
	}
}

// A starter or a stop of a part that panics when the parts of a workspace start again ends no hub, and holds no later start: it is
// told, and the other parts of the workspace start.
func TestAPanicOfAStarterEndsNoHub(t *testing.T) {
	r := newMachineRig(t)
	stamp := "one"
	r.ph.starts.folder = func(string) string { return stamp }
	bad := func(string, sio.Hub) func() { return func() { panic("planted stop") } }
	r.ph.starts.each(func(top string, h sio.Hub) func() {
		if stamp == "two" {
			panic("planted start")
		}
		return bad(top, h)
	})
	last := 0
	r.ph.starts.each(func(string, sio.Hub) func() { last++; return nil })
	for i, s := range []string{"one", "two", "three"} {
		stamp = s
		if _, ok := r.ph.workspace("/w/a"); !ok || last != i+1 {
			t.Fatalf("folder %s: opens %v, and the part behind the broken one started %d times; want %d", s, ok, last, i+1)
		}
	}
	if got := r.findings(t, "/w/a"); len(got) != 1 || !strings.HasPrefix(got[0], "hub-001@the project /w/a") {
		t.Errorf("the machine findings are %q; want the panic of the project's part", got)
	}
}
