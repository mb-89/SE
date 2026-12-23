package hub

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/msg"
)

// The builds of the tests: the program file of a later one was written later.
var (
	oldBuild  = Build{Program: "/old/se", Stamp: "100 1000", ID: "a"}
	newBuild  = Build{Program: "/new/se", Stamp: "100 2000", ID: "b"}
	oldCopied = Build{Program: "/copy/se", Stamp: "100 3000", ID: "a"}
)

// of gives the doors of a program of the build b, on a disk where each program file is as its build has it, but for gone.
func of(b Build, gone ...string) Doors {
	return Doors{Runs: b.Stamp, Path: b.Program,
		ID: func(x Build) string {
			for _, k := range []Build{oldBuild, newBuild, oldCopied} {
				if k.Stamp == x.Stamp {
					return k.ID
				}
			}
			return ""
		},
		StampOf: func(path string) string {
			for _, k := range []Build{oldBuild, newBuild, oldCopied} {
				if k.Program == path && (len(gone) == 0 || gone[0] != path) {
					return k.Stamp
				}
			}
			return ""
		}}
}

// HUB1.10: two programs of SE are of one build when their files hold the same. Else the file that was written last counts.
func TestWhichBuildGoesFirst(t *testing.T) {
	bare := func(b Build) Build { b.ID = ""; return b }
	for _, x := range []struct {
		what string
		me   Doors
		hub  Build
		want Meeting
	}{
		{"itself", of(oldBuild), oldBuild, Same},
		{"a copy", of(oldBuild), oldCopied, Same},
		{"the original of a copy, with no ID", of(oldCopied), bare(oldBuild), Same},
		{"an older one", of(newBuild), oldBuild, Older},
		{"an SE that names no build", of(oldBuild), Build{}, Older},
		{"a newer one", of(oldBuild), newBuild, Newer},
		{"a newer one whose file is gone", of(oldBuild, newBuild.Program), newBuild, Leaving},
		{"a program that stands for no build", Doors{}, newBuild, Same},
	} {
		if got := x.me.Meets(x.hub); got != x.want {
			t.Errorf("%s: %v; want %v", x.what, got, x.want)
		}
	}
	a, b := Build{Stamp: "100 1000", ID: "x"}, Build{Stamp: "100 1000", ID: "y"}
	if a.after(b) == b.after(a) {
		t.Error("two builds of one moment have no order")
	}
}

// as is the machine as a program of another build sees it.
type as struct {
	*Fake
	doors Doors
}

func (a as) Mine() Build           { return a.doors.Mine() }
func (a as) Meets(o Build) Meeting { return a.doors.Meets(o) }
func (a as) Spawn() error {
	a.Fake.Doors = a.doors
	return a.Fake.Spawn()
}

// HUB1.10: a hub of an older build never answers: it makes place for the newer one. The older program then gets a refusal,
// and does not end the hub of the newer one, however often the two take turns. A copy of the newer build uses its hub.
func TestAHubAnswersItsOwnBuildOnly(t *testing.T) {
	f, c := fakeMachine()
	older, newer := as{f, of(oldBuild)}, as{f, of(newBuild)}
	start := func(m Machine) error {
		conn, _, err := Start(m, c, "ws-one")
		if err == nil {
			conn.Close()
		}
		return err
	}
	if err := start(older); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := start(newer); err != nil {
			t.Fatalf("the newer build: %v", err)
		}
		if st, _ := f.Standing(); st.Build.Stamp != newBuild.Stamp {
			t.Fatalf("the hub is of %+v; want the newer build", st.Build)
		}
		if err := start(older); !msg.Is(err, errid.HubBuildOther) || !strings.Contains(err.Error(), newBuild.Program) {
			t.Errorf("the older build: %v; want a refusal that names the program of the hub", err)
		}
	}
	if f.Spawns() != 2 {
		t.Errorf("%d hubs; want one of each build", f.Spawns())
	}
}

// A program that joins with the token it inherited meets the hub as each other one does.
func TestAJoinMeetsTheBuildToo(t *testing.T) {
	f, c := fakeMachine()
	conn, token, err := Start(as{f, of(oldBuild)}, c, "ws-one")
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	env := map[string]string{TokenEnv: token}
	conn, err = Join(as{f, of(newBuild)}, c, env, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if st, _ := f.Standing(); st.Build.Stamp != newBuild.Stamp {
		t.Errorf("the hub is of %+v; want the newer build", st.Build)
	}
	if _, err = Join(as{f, of(oldBuild)}, c, env, time.Time{}); !msg.Is(err, errid.HubBuildOther) {
		t.Errorf("the older build: %v; want a refusal", err)
	}
}

// The hub of an SE from before does not know the ask. A new install ends it by its program file, and the program waits for
// that. One that stays gives a refusal that names its process, and no answer.
func TestAHubThatKnowsNoBuild(t *testing.T) {
	for _, ends := range []bool{true, false} {
		f, c := fakeMachine()
		if err := f.Spawn(); err != nil {
			t.Fatal(err)
		}
		delete(f.hubs[0].subs, adminAccount+" "+placeSubject)
		begin := c.Now()
		f.Other = func(f *Fake) {
			if ends && c.Now().Sub(begin) > 2*time.Second {
				f.Other = nil
				f.Kill()
			}
		}
		conn, _, err := Start(as{f, of(newBuild)}, c, "ws-one")
		if ends {
			if err != nil {
				t.Fatal(err)
			}
			conn.Close()
			continue
		}
		if !msg.Is(err, errid.HubBuildOther) || !strings.Contains(err.Error(), "1001") {
			t.Errorf("%v; want a refusal that names the process 1001", err)
		}
		if took := c.Now().Sub(begin); took > placeWait+time.Second {
			t.Errorf("it waited %v; want %v", took, placeWait)
		}
	}
}

// The hub refuses the register of a program of another build, also of an SE from before, which looks at no build.
func TestTheRegisterOfAnotherBuildIsRefused(t *testing.T) {
	d := of(newBuild)
	for _, x := range []struct {
		what string
		ask  any
		ok   bool
	}{
		{"its own", map[string]any{"build": Build{Stamp: newBuild.Stamp}}, true},
		{"a copy", map[string]any{"build": Build{Stamp: "9 9", ID: newBuild.ID}}, true},
		{"an older one", map[string]any{"build": oldBuild}, false},
		{"none", map[string]any{"workspace": "ws-one"}, false},
	} {
		var r msg.Reply
		b := d.foreign(mustJSON(x.ask))
		if _ = json.Unmarshal(b, &r); (b == nil) != x.ok || !x.ok && r.Refused == nil {
			t.Errorf("%s: %s", x.what, b)
		}
	}
}

// The values that a hub leaves are of its rules, so the hub of another build makes its own.
func TestTheValuesOfAnotherBuildDoNotComeOver(t *testing.T) {
	for _, x := range []struct {
		mine Build
		want bool
	}{{oldBuild, true}, {oldCopied, true}, {newBuild, false}} {
		opened := false
		Left{Build: oldBuild, Values: map[string]map[string][]byte{"a": {}}}.take(x.mine, func(string) (Conn, error) {
			opened = true
			return nil, errors.New("not needed")
		})
		if opened != x.want {
			t.Errorf("%s takes the values: %v; want %v", x.mine.Program, opened, x.want)
		}
	}
}

// The MCP server of a session knows by its guard which build must answer, and asks nobody while the hub stands. After a hub
// that left, it waits for the next one.
func TestTheGuardKnowsTheBuildOfTheHub(t *testing.T) {
	f, c := fakeMachine()
	older, newer := as{f, of(oldBuild)}, as{f, of(newBuild)}
	guard := func(m Machine) *Guard {
		g := &Guard{Machine: m, Clock: c, Program: func() string { return "100 1" }, Again: func(string) (Machine, bool) { return m, true }}
		t.Cleanup(g.close)
		return g
	}
	g := guard(older)
	if b := g.Now(); b != (Build{}) {
		t.Errorf("with no hub: %+v", b)
	}
	if err := older.Spawn(); err != nil {
		t.Fatal(err)
	}
	if b := g.Now(); b.Stamp != oldBuild.Stamp {
		t.Errorf("a hub of its build: %+v", b)
	}
	reads := 0
	f.Other = func(*Fake) { reads++ }
	if g.Now(); reads != 0 {
		t.Errorf("%d reads of the standing file while the hub stands; want none", reads)
	}
	f.Other = nil
	n := guard(newer)
	n.Now() // a session of the newer build begins: the hub makes place
	if f.Running() {
		t.Fatal("the hub of the older build stays")
	}
	if err := newer.Spawn(); err != nil {
		t.Fatal(err)
	}
	if b := g.Now(); b.Program != newBuild.Program {
		t.Errorf("after the change: %+v; want the newer build", b)
	}
}
