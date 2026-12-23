package hub

import (
	"errors"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// as is the machine as a program of the build doors sees it. file is the stamp of the file at the path of the hub.
type as struct {
	*Fake
	doors Doors
}

func (a as) Mine() Build       { return a.doors.Mine() }
func (a as) Ours(o Build) bool { return a.doors.Ours(o) }
func (a as) Stop(pid int) bool { return a.doors.Stop(pid) }
func (a as) Spawn() error {
	a.Fake.Doors = a.doors
	return a.Fake.Spawn()
}

// of gives the doors of a program with the stamp and the ID, on a machine whose installed file has the stamp in file.
func of(stamp, id string, file *string) Doors {
	return Doors{Runs: stamp, ID: func() string { return id }, Program: func() string { return *file }}
}

func startOne(m Machine, c sio.Clock) error {
	conn, _, err := Start(m, c, "ws-one")
	if err == nil {
		conn.Close()
	}
	return err
}

// HUB1.10: a hub answers its own build only. After an install the first command of the new build gets the hub of that build;
// a program of another build that is not the installed file gets a refusal, and the hub stays.
func TestAHubAnswersItsOwnBuildOnly(t *testing.T) {
	f, c := fakeMachine()
	file := "1"
	first, second, stranger := as{f, of("1", "a", &file)}, as{f, of("2", "b", &file)}, as{f, of("3", "c", &file)}
	stands := func(want string) {
		t.Helper()
		if st, err := f.Standing(); err != nil || st.Build.Stamp != want {
			t.Fatalf("the hub is of %+v %v; want %s", st.Build, err, want)
		}
	}
	if err := startOne(first, c); err != nil {
		t.Fatal(err)
	}
	if err := startOne(stranger, c); !msg.Is(err, errid.HubBuildOther) {
		t.Errorf("a program that is not installed: %v; want a refusal", err)
	}
	stands("1")
	file = "2"
	if err := startOne(second, c); err != nil {
		t.Fatalf("the first command after the install: %v", err)
	}
	stands("2")
	if err := startOne(first, c); !msg.Is(err, errid.HubBuildOther) {
		t.Errorf("a program of the build before: %v; want a refusal", err)
	}
	stands("2")
	if err := startOne(as{f, of("4", "b", &file)}, c); err != nil {
		t.Errorf("another install of the same bytes: %v; want an answer", err)
	}
	if f.Spawns() != 2 {
		t.Errorf("%d hubs; want one of each installed build", f.Spawns())
	}
}

// A program that joins with the token it inherited meets the hub as each other one does.
func TestAJoinMeetsTheBuildToo(t *testing.T) {
	f, c := fakeMachine()
	file := "1"
	conn, token, err := Start(as{f, of("1", "a", &file)}, c, "ws-one")
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	env := map[string]string{TokenEnv: token}
	if _, err := Join(as{f, of("3", "c", &file)}, c, env, time.Time{}); !msg.Is(err, errid.HubBuildOther) {
		t.Errorf("a program that is not installed: %v; want a refusal", err)
	}
	file = "2"
	if conn, err = Join(as{f, of("2", "b", &file)}, c, env, time.Time{}); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if st, _ := f.Standing(); st.Build.Stamp != "2" {
		t.Errorf("the hub is of %+v; want the installed build", st.Build)
	}
}

// The hub of an SE from before this rule names no build and does not know the ask. One that sees the new file leaves by
// itself. One that stays is of a program at another path: the installed SE ends it. A hub with SE_HUB_DIR is used as before.
func TestAHubThatNamesNoBuild(t *testing.T) {
	for _, x := range []struct {
		what         string
		leaves, ends bool
		stopped      int
		refused      bool
	}{{"it sees the new file", true, true, 0, false}, {"it stays", false, true, 1, false}, {"it cannot be ended", false, false, 1, true}} {
		f, c := fakeMachine()
		if err := f.Spawn(); err != nil {
			t.Fatal(err)
		}
		delete(f.hubs[0].subs, adminAccount+" "+placeSubject)
		begin, stopped, file := c.Now(), 0, "2"
		f.Other = func(f *Fake) {
			if x.leaves && c.Now().Sub(begin) > 2*time.Second {
				f.Other = nil
				f.Kill()
			}
		}
		if err := startOne(f, c); err != nil {
			t.Errorf("with SE_HUB_DIR: %v; want an answer", err)
		}
		d := of("2", "b", &file)
		d.Stops = func(pid int) bool {
			stopped++
			if x.ends {
				f.Kill()
			}
			return x.ends
		}
		err := startOne(as{f, d}, c)
		if stopped != x.stopped || msg.Is(err, errid.HubBuildOther) != x.refused || !x.refused && err != nil {
			t.Errorf("%s: ended %d times, %v", x.what, stopped, err)
		}
		if x.refused && !strings.Contains(err.Error(), "1001") {
			t.Errorf("%s: %v; want the number of the process", x.what, err)
		}
		if took := c.Now().Sub(begin); took > placeWait+2*time.Second {
			t.Errorf("%s: it took %v", x.what, took)
		}
	}
}

// The values that a hub leaves are of its rules, so the hub of another build makes its own.
func TestTheValuesOfAnotherBuildDoNotComeOver(t *testing.T) {
	left := Build{Stamp: "1", ID: "a"}
	for _, x := range []struct {
		mine Build
		want bool
	}{{left, true}, {Build{Stamp: "2", ID: "a"}, true}, {Build{Stamp: "2", ID: "b"}, false}, {Build{Stamp: "2"}, false}} {
		opened := false
		Left{Build: left, Values: map[string]map[string][]byte{"a": {}}}.take(x.mine, func(string) (Conn, error) {
			opened = true
			return nil, errors.New("not needed")
		})
		if opened != x.want {
			t.Errorf("%+v takes the values: %v; want %v", x.mine, opened, x.want)
		}
	}
}
