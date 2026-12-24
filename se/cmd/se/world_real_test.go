package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A hub that takes the place of a crashed one may find a machine on which it cannot stand: a full disk, a folder that it may not write.
// Nobody would start another one. It waits, each call hears that nobody checked it, and it comes back once the machine lets it.
func TestRealAHubThatCannotStandNowComesBackLater(t *testing.T) {
	r := newFaultRig(t)
	old, file := r.pid(), filepath.Join(r.hub.Dir, "hub.json")
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(file, "x"), 0o700); err != nil { // no file goes there, on each system
		t.Fatal(err)
	}
	kill(t, old)
	r.until("a call hears that nobody checks it", 20*time.Second, func() bool { return strings.Contains(r.forced(r.proj), "not checked") })
	time.Sleep(3 * time.Second) // past the quick tries
	for range 3 {
		if got := r.forced(r.proj); !strings.Contains(got, "not checked") {
			t.Errorf("a call with no hub: %q; want a word that nobody checked it", got)
		}
	}
	if err := os.RemoveAll(file); err != nil {
		t.Fatal(err)
	}
	r.until("the hub is back", 75*time.Second, func() bool { return r.hook() == "deny" && r.pid() != 0 })
}

// The system can take the runtime folder away while the hub runs, as at the end of a login. A client then finds no hub and starts one:
// two hubs would write the same records, and the second one gets another port than the open sessions ask. So the hub moves into the new
// folder, on its port.
func TestRealAHubWhoseFolderGoesStaysTheOneHub(t *testing.T) {
	r := newFaultRig(t)
	for range 2 {
		old := r.pid()
		if err := os.RemoveAll(r.hub.Dir); err != nil {
			t.Skip("this system removes no open file: ", err)
		}
		r.until("a hub stands again", 20*time.Second, func() bool { p := r.pid(); return p != 0 && p != old })
		r.until("the old hub ends", 10*time.Second, func() bool {
			p, err := os.FindProcess(old)
			return err != nil || p.Signal(syscall.Signal(0)) != nil
		})
		r.until("a hook is checked on the same port", 5*time.Second, func() bool { return r.hook() == "deny" })
	}
}

// A client that comes at once after the runtime folder went starts a second hub. The first one gives it the port that the open sessions ask, and
// ends: each call is checked again, and the port in hook.json is the one of before.
func TestRealTheSecondHubGetsThePortOfTheFirst(t *testing.T) {
	r := newFaultRig(t)
	conf := filepath.Join(filepath.Dir(r.proj), "cfg", "se", "hook.json")
	was, err := os.ReadFile(conf)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		old := r.pid()
		if err := os.RemoveAll(r.hub.Dir); err != nil {
			t.Skip("this system removes no open file: ", err)
		}
		r.run("status")
		r.until("one other hub stands", 20*time.Second, func() bool { p := r.pid(); return p != 0 && p != old })
		r.until("a hook is checked on the same port", 15*time.Second, func() bool { return r.hook() == "deny" })
		if now, err := os.ReadFile(conf); err != nil || string(now) != string(was) {
			t.Errorf("hook.json was %s and is %s, %v", was, now, err)
		}
	}
}

// A project whose folder goes is closed, so that a machine with many worktrees in its time keeps none of them. When the folder is back,
// the project works as before, with its notes.
func TestRealAProjectThatGoesAndComesBack(t *testing.T) {
	r := newFaultRig(t)
	top := r.projects(2)[1]
	in := func(args ...string) string {
		c := exec.Command(r.se, args...)
		c.Dir, c.Env = top, r.env
		out, _ := c.CombinedOutput()
		return string(out)
	}
	if out := in("note", "the first"); !strings.Contains(out, "noted") {
		t.Fatal(out)
	}
	for _, away := range []time.Duration{3 * time.Second, 35 * time.Second} { // the parts stop, and the project is closed
		if err := os.Rename(top, top+"-away"); err != nil {
			t.Fatal(err)
		}
		time.Sleep(away)
		if err := os.Rename(top+"-away", top); err != nil {
			t.Fatal(err)
		}
		r.until("a call in it is checked", 5*time.Second, func() bool { return r.force(top) }) // first: a command would open the project again
		if out := in("status"); !strings.Contains(out, "N 1") {
			t.Errorf("status of the project that is back: %s; want its note", out)
		}
	}
	if out := in("note", "the second"); !strings.Contains(out, "noted") || !strings.Contains(in("status"), "N 2") {
		t.Errorf("a note in the project that is back: %s", out)
	}
}
