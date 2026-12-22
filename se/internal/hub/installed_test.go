package hub

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"se/internal/msg"
)

// newBin is the program of a new version of echo, newV.
const (
	newV   = "2.0.0+dddddddd"
	newBin = "/se/modules/echo/new"
)

func echoOf(version, program string, names ...string) Component {
	return Component{Name: "echo", Version: version, Program: program, Names: names}
}

// says are the words that the supervisor of a rig told.
type says struct {
	mu   sync.Mutex
	list []string
}

func (s *says) add(l string) { s.mu.Lock(); s.list = append(s.list, l); s.mu.Unlock() }
func (s *says) all() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.list)
}

// shelfRig is a rig with nothing that always runs, whose supervisor tells into the says.
func shelfRig(t *testing.T) (*rig, *says) {
	r, s := newRig(t, nil, nil), &says{}
	r.procs.Program(newBin, r.echoMain([]string{"echo/ask"}, nil))
	r.sup.c.Down = func(name, text string, broken bool) { s.add("down " + name) }
	r.sup.c.Kept = func(name, text string) { s.add("kept " + name) }
	r.sup.c.Missing = func(names []string) { s.add("missing " + strings.Join(names, " ")) }
	return r, s
}

// uses registers workspace ws, whose project names the modules, and connects to it.
func (r *rig) uses(ws string, names ...string) Conn {
	r.t.Helper()
	conn, _, err := startAt(r.f, r.c, registerAsk{Workspace: ws, Names: append([]string{}, names...)})
	if err != nil {
		r.t.Fatalf("start %s: %v", ws, err)
	}
	r.t.Cleanup(conn.Close)
	return conn
}

// A module starts when the first project names it, once for all projects, and stays; no ask starts anything.
func TestAModuleStartsOnceAndStays(t *testing.T) {
	r, s := shelfRig(t)
	r.sup.Installed(testRecord())
	if n := r.procs.Started(""); n != 0 {
		t.Fatalf("%d programs started before a project names a module", n)
	}
	a := r.uses("ws-a", "echo")
	first := pid(answered(t, a, "ws-a", "echo/ask", `"hi"`))
	b := r.uses("ws-b", "echo", "gone")
	for range 20 {
		if got := pid(answered(t, a, "ws-a", "echo/ask", `"hi"`)); got != first {
			t.Fatalf("process %s answers; want %s", got, first)
		}
		if got := pid(answered(t, b, "ws-b", "echo/ask", `"hi"`)); got != first {
			t.Fatalf("process %s answers the second project; want %s", got, first)
		}
	}
	a.Close()
	r.c.Advance(time.Hour)
	r.sup.Tick()
	if r.procs.Started("") != 1 || r.procs.Live(echoBin) != 1 {
		t.Errorf("%d started, %d live; want one echo that stays, and no twin", r.procs.Started(""), r.procs.Live(echoBin))
	}
	if l := s.all(); l[len(l)-1] != "missing gone" {
		t.Errorf("told %q; want the module gone as missing", l)
	}
	subject, _ := Subject("ws-b", "twin/ask")
	if _, err := b.Request(subject, []byte(`"x"`), time.Second); err == nil {
		t.Error("twin answers a project that does not name it")
	}
}

// A register that does not say which modules the project names changes nothing; one that names fewer ends the rest.
func TestTheListOfAProjectChanges(t *testing.T) {
	r, _ := shelfRig(t)
	r.sup.Installed(testRecord())
	c := r.uses("ws-a", "echo", "twin")
	answered(t, c, "ws-a", "twin/ask", `"x"`)
	r.client("ws-a", "")
	answered(t, c, "ws-a", "twin/ask", `"x"`)
	r.uses("ws-a", "echo")
	if n := r.procs.Live(twinBin); n != 0 {
		t.Errorf("%d twin live; want none: nobody names it", n)
	}
	answered(t, c, "ws-a", "echo/ask", `"x"`)
	if r.procs.Started(echoBin) != 1 {
		t.Error("echo started again for a change of twin")
	}
}

// A new version of one module takes over alone: the old one answers until the new one serves, no ask is refused, the
// ask in work is answered, and no other module hears of it.
func TestANewVersionTakesOverAlone(t *testing.T) {
	r, s := shelfRig(t)
	twin := testRecord()[1]
	r.sup.Installed(testRecord())
	c := r.uses("ws-a", "echo", "twin")
	answered(t, c, "ws-a", "echo/ask", `"x"`)
	other := pid(answered(t, c, "ws-a", "twin/ask", `"x"`))
	gate, held := make(chan struct{}), make(chan struct{})
	main := r.echoMain([]string{"echo/ask"}, nil)
	r.procs.Program(newBin, func(p *FakeProc) int { close(held); <-gate; return main(p) })
	r.sup.Installed([]Component{echoOf(newV, newBin, "echo/ask"), twin})
	<-held
	if a := answered(t, c, "ws-a", "echo/ask", `"x"`); !strings.HasPrefix(a, "echo "+echoV) {
		t.Errorf("%q answers while the new version starts; want %s", a, echoV)
	}
	old := r.procs.Last(echoBin)
	close(gate)
	for !strings.HasPrefix(answered(t, c, "ws-a", "echo/ask", `"x"`), "echo "+newV) { // each answer on the way is a good one
	}
	<-old.Dead()
	if r.procs.Live(echoBin) != 0 || r.procs.Live(newBin) != 1 || pid(answered(t, c, "ws-a", "twin/ask", `"x"`)) != other {
		t.Errorf("old %d, new %d; want only the new version, and the same twin", r.procs.Live(echoBin), r.procs.Live(newBin))
	}
	r.sup.Installed([]Component{twin})
	subject, _ := Subject("ws-a", "echo/ask")
	if _, err := c.Request(subject, []byte(`"x"`), time.Second); err == nil || r.procs.Live(newBin) != 0 {
		t.Errorf("%d live after the module is gone; want none, and no answer", r.procs.Live(newBin))
	}
	if l := s.all(); l[len(l)-1] != "missing echo" || slices.Contains(l, "down echo") {
		t.Errorf("told %q; want echo missing, and never down", l)
	}
}

// A new version that does not serve leaves the old one in place, and that is told.
func TestABadVersionLeavesTheOldOne(t *testing.T) {
	r, s := shelfRig(t)
	r.sup.Installed(testRecord())
	c := r.uses("ws-a", "echo")
	first := pid(answered(t, c, "ws-a", "echo/ask", `"x"`))
	r.procs.Program(newBin, r.echoMain([]string{"echo/other"}, nil))
	r.sup.Installed([]Component{echoOf(newV, newBin, "echo/ask")})
	if err := waitFor(func() bool { return slices.Contains(s.all(), "kept echo") }); err != nil {
		t.Fatalf("told %q; want echo kept", s.all())
	}
	if got := pid(answered(t, c, "ws-a", "echo/ask", `"x"`)); got != first || slices.Contains(s.all(), "down echo") {
		t.Errorf("process %s answers, told %q; want %s, and echo not down", got, s.all(), first)
	}
	r.procs.Program(echoBin, r.echoMain([]string{"echo/ask"}, nil))
	r.sup.Installed(testRecord()) // back to the old version: the same process goes on
	if got := pid(answered(t, c, "ws-a", "echo/ask", `"x"`)); got != first || r.procs.Live(newBin) != 0 {
		t.Errorf("process %s, %d bad ones live; want %s and none", got, r.procs.Live(newBin), first)
	}
}

// An ask in work is answered by the version that took it.
func TestTheAskInWorkIsAnswered(t *testing.T) {
	r, _ := shelfRig(t)
	slow, took := make(chan struct{}), make(chan struct{})
	r.procs.Program(echoBin, r.slowEcho(slow, took))
	r.sup.Installed(testRecord())
	c := r.uses("ws-a", "echo")
	answered(t, c, "ws-a", "echo/ask", `"x"`)
	got := make(chan string, 1)
	go func() { a, _ := ask(t, c, "ws-a", "echo/ask", `"slow"`); got <- a }()
	<-took
	r.sup.Installed([]Component{echoOf(newV, newBin, "echo/ask")})
	for !strings.HasPrefix(answered(t, c, "ws-a", "echo/ask", `"x"`), "echo "+newV) {
	}
	if r.procs.Live(echoBin) != 1 {
		t.Error("the old version ended with an ask in work")
	}
	close(slow)
	if a := <-got; !strings.HasPrefix(a, "echo "+echoV) {
		t.Errorf("the ask in work got %q", a)
	}
	<-r.procs.Last(echoBin).Dead()
}

// moduleFiles is a folder of installed modules in memory, with a stamp per file that counts its writes.
type moduleFiles struct {
	fsys  fstest.MapFS
	times map[string]string
	reads int
}

func (m *moduleFiles) shelf() *shelf {
	return &shelf{dir: "/m", open: func(string) fs.FS { m.reads++; return m.fsys },
		stamp: func(p string) string { return m.times[filepath.ToSlash(p)] }, taken: map[string]string{"help/get": "help"}}
}

func (m *moduleFiles) put(p, text, stamp string) {
	m.fsys[p] = &fstest.MapFile{Data: []byte(text)}
	m.times["/m/"+p], m.times["/m"] = stamp, stamp
}

func yamlOf(element, names string) string {
	return "template: manifest/1\nelement: " + element + "\nprogram: {file: run, args: [a], version: 1.0.0, names: [" + names + "]}\n"
}

// The shelf reads the folders once, sees a change by the stamps and only when two looks agree, and leaves out what is
// broken.
func TestTheShelfReadsOnceAndSeesAChange(t *testing.T) {
	m := &moduleFiles{fsys: fstest.MapFS{}, times: map[string]string{}}
	m.put("echo/module.yaml", yamlOf("echo", "echo/ask"), "1")
	m.put("echo/run", "program", "1")
	m.put("thief/module.yaml", yamlOf("thief", "help/get"), "1")
	m.put("other/module.yaml", yamlOf("wrong", "x/y"), "1")
	m.put("hollow/module.yaml", yamlOf("hollow", "hollow/ask"), "1")
	m.put("wiring/module.yaml", "template: manifest/1\nelement: wiring\n", "1")
	m.put("notes/readme.txt", "no module", "1")
	s := m.shelf()
	comps, bad := s.load()
	if len(comps) != 1 || comps[0].Name != "echo" || comps[0].Version != VersionOf("1.0.0", "1") ||
		filepath.ToSlash(comps[0].Program) != "/m/echo/run" || !slices.Equal(comps[0].Args, []string{"a"}) {
		t.Fatalf("components %+v", comps)
	}
	var causes []string
	for _, r := range bad {
		causes = append(causes, r.Cause)
	}
	all := strings.Join(causes, "\n")
	for _, want := range []string{"help/get has an answer already, from help", `/m/other: the element is "wrong"`, "/m/hollow has no program run"} {
		if !strings.Contains(all, want) {
			t.Errorf("told %q; want %q", all, want)
		}
	}
	for range 5 {
		if s.changed() {
			t.Fatal("a change with no change")
		}
	}
	if m.reads != 1 {
		t.Errorf("%d reads; want 1", m.reads)
	}
	m.put("echo/run", "program 2", "2")
	if s.changed() {
		t.Error("a change at the first look: the file may still be written")
	}
	m.put("echo/run", "program 2, whole", "3")
	if s.changed() || !s.changed() {
		t.Error("want the change at the second look that finds the same")
	}
	if comps, _ = s.load(); comps[0].Version != VersionOf("1.0.0", "3") {
		t.Errorf("version %s after the change", comps[0].Version)
	}
	if s.changed() {
		t.Error("a change after the read of it")
	}
}

// With no folder of modules there is nothing, and a folder that comes later is seen.
func TestTheShelfWithNoFolder(t *testing.T) {
	m := &moduleFiles{fsys: fstest.MapFS{}, times: map[string]string{}}
	s := m.shelf()
	if comps, bad := s.load(); len(comps)+len(bad) > 0 {
		t.Fatalf("%v %v", comps, bad)
	}
	m.put("echo/run", "program", "1")
	m.put("echo/module.yaml", yamlOf("echo", "echo/ask"), "1")
	if s.changed() || !s.changed() {
		t.Fatal("the new folder is not seen")
	}
	if comps, _ := s.load(); len(comps) != 1 {
		t.Errorf("%v; want echo", comps)
	}
}

// The names of the findings about module folders come and go with their cause.
func TestShelfFindings(t *testing.T) {
	ph := &partHost{buses: map[string]*Bus{}}
	f := shelfFindings{told: map[string]bool{}, host: ph}
	f.missing([]string{"echo"})
	f.broken([]*msg.Refusal{refused("the folder x", "a", "b")})
	if len(ph.machine.list) != 2 || ph.machine.list["hub.module.missing@echo"].Severity != "warning" {
		t.Fatalf("%+v", ph.machine.list)
	}
	f.missing(nil)
	f.broken(nil)
	if len(ph.machine.list) != 0 {
		t.Errorf("%+v; want none", ph.machine.list)
	}
}
