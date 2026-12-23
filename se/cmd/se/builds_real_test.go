package main

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/hub/core"
	"se/internal/io/files"
	"se/internal/testkit/real"
)

// anotherBuild builds se and se-hub from changed sources in a folder of their own, and gives its path. Its help,
// which the hub answers, begins with (B).
func (r *faultRig) anotherBuild() string {
	r.t.Helper()
	dir := r.t.TempDir()
	const said = "se help <words> searches"
	src, err := filepath.Abs(filepath.Join("..", "..", "internal", "help", "help.go"))
	if err != nil {
		r.t.Fatal(err)
	}
	b, err := os.ReadFile(src)
	if err != nil || strings.Count(string(b), said) != 1 {
		r.t.Fatalf("%s: %v, or it does not say %q once", src, err, said)
	}
	changed, overlay := filepath.Join(dir, "help.go"), filepath.Join(dir, "overlay.json")
	o, _ := json.Marshal(map[string]any{"Replace": map[string]string{src: changed}})
	if err := os.WriteFile(changed, []byte(strings.Replace(string(b), said, "(B) "+said, 1)), 0o600); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(overlay, o, 0o600); err != nil {
		r.t.Fatal(err)
	}
	se := filepath.Join(dir, filepath.Base(r.se))
	for i, p := range beside(se) {
		if out, err := exec.Command("go", "build", "-overlay", overlay, "-o", p, "se/cmd/"+[]string{"se-hub", "se"}[i]).CombinedOutput(); err != nil {
			r.t.Fatalf("go build: %v\n%s", err, out)
		}
	}
	return se
}

// by runs the program se with args as run does.
func (r *faultRig) by(se string, args ...string) string {
	own := r.se
	defer func() { r.se = own }()
	r.se = se
	return r.run(args...)
}

// changed says whether the help got is the one of the changed build.
func changed(got string) bool { return strings.Contains(got, "(B) se help") }

// guarded fails the test when a force push is not refused, or when the hub of the installed SE is not the process pid.
func (r *faultRig) guarded(what string, pid int) {
	r.t.Helper()
	if h := r.hook(); h != "deny" {
		r.t.Errorf("%s: a force push gets %q; want the guard's answer", what, h[:min(len(h), 300)])
	}
	if p := r.pid(); p != pid {
		r.t.Errorf("%s: the hub is the process %d; want %d, the one of the installed SE", what, p, pid)
	}
}

// owns gives the runtime folders of the programs that are not the installed SE.
func (r *faultRig) owns() []string {
	all, _ := filepath.Glob(filepath.Join(r.hub.Dir, "at", "*"))
	return all
}

// endOwns ends the hubs of the programs that are not the installed SE: Windows deletes no file that they hold.
func (r *faultRig) endOwns() {
	for _, dir := range r.owns() {
		if st, err := (hub.Real{Dir: dir, Doors: r.hub.Doors}).Standing(); err == nil {
			real.StopHub(st.Pid)
		}
	}
}

// HUB1.10: a build in a worktree has a hub of its own, and each of the two programs its own answers. It takes no place of
// the installed SE, also when its file is the newer one, and when it is deleted. The hub of the worktree build then ends.
func TestRealAWorktreeBuildTouchesNoInstalledHub(t *testing.T) {
	r := newFaultRig(t)
	other, installed := r.anotherBuild(), r.pid()
	t.Cleanup(r.endOwns)
	for i := range 2 {
		if got := r.by(other, "help"); !changed(got) {
			t.Errorf("turn %d of the worktree build: %s", i, got[:min(len(got), 300)])
		}
		r.guarded("after a command of the worktree build", installed)
		if got := r.run("help"); changed(got) || !strings.Contains(got, "se help") {
			t.Errorf("turn %d of the installed SE: %s", i, got[:min(len(got), 300)])
		}
	}
	if now := time.Now().Add(time.Hour); os.Chtimes(other, now, now) != nil {
		t.Fatal("the time of the file does not change")
	}
	if got := r.by(other, "help"); !changed(got) {
		t.Errorf("the worktree build after a touch: %s", got[:min(len(got), 300)])
	}
	r.guarded("after a touch of the worktree build", installed)
	if len(r.owns()) != 1 {
		t.Fatalf("the runtime folders of other programs: %q; want one", r.owns())
	}
	if err := os.RemoveAll(filepath.Dir(other)); err != nil && filepath.Ext(other) == "" {
		t.Fatal(err)
	}
	if filepath.Ext(other) == "" { // Windows deletes no program that runs
		r.until("the hub of the deleted build ends", 20*time.Second, func() bool { return len(r.owns()) == 0 })
	}
	r.guarded("after the worktree is deleted", installed)
}

// HUB1.10: a program of `go run` can be deleted when its command ends, or stay in the cache of Go. It touches no guard of the
// installed SE, and its own hub ends.
func TestRealAGoRunTouchesNoInstalledHub(t *testing.T) {
	r := newFaultRig(t)
	installed := r.pid()
	t.Cleanup(r.endOwns)
	src, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	c := exec.Command("go", "run", "./cmd/se", "help")
	c.Dir, c.Env = filepath.Join(src, "..", ".."), append(append(r.env, core.IdleEnv+"=5s"), goPlaces(t)...)
	if out, err := c.CombinedOutput(); !strings.Contains(string(out), "se help") { // on Windows go run fails to delete a program whose hub runs
		t.Fatalf("go run: %v %s", err, out[:min(len(out), 500)])
	}
	for range 5 {
		r.guarded("after a go run", installed)
		time.Sleep(time.Second)
	}
	r.until("the hub of the go run ends", 40*time.Second, func() bool {
		up, _ := filepath.Glob(filepath.Join(r.hub.Dir, "at", "*", "hub.json"))
		return len(up) == 0
	})
}

// goPlaces gives the folders of Go as this process has them, for a run with another home.
func goPlaces(t *testing.T) []string {
	t.Helper()
	var env []string
	for _, k := range []string{"GOPATH", "GOCACHE", "GOMODCACHE"} {
		out, err := exec.Command("go", "env", k).Output()
		if err != nil {
			t.Fatal(err)
		}
		env = append(env, k+"="+strings.TrimSpace(string(out)))
	}
	return env
}

// HUB1.10: after an install in the place of se, its first command gets the answer of the new build: it does not wait until
// the hub sees the new file. No hook of the change passes unchecked.
func TestRealTheFirstCommandAfterAnInstall(t *testing.T) {
	r := newFaultRig(t)
	r.take(r.built(r.anotherBuild()))
	said := make(chan string, 1)
	go func() { said <- r.run("help") }()
	for got := ""; got == ""; {
		if h := r.hook(); h != "deny" {
			t.Errorf("a hook of the change: %q; want the guard's answer", h)
		}
		select {
		case got = <-said:
			if !changed(got) {
				t.Errorf("%s; want the answer of the new build", got[:min(len(got), 300)])
			}
		default:
		}
	}
	r.guarded("after the install", r.pid())
}

// HUB1.10: an installed build whose hub or whose guard does not start does not get the place. The hub of before goes on and judges,
// and tries that build no second time in this test. The guard of before starts again after a crash, though its file is another one.
func TestRealABuildThatDoesNotStart(t *testing.T) {
	for i, what := range []string{"the guard", "the hub"} {
		r := newFaultRig(t)
		if filepath.Ext(r.se) != "" {
			t.Skip("the build of this test is a shell script")
		}
		installed, tries := r.pid(), filepath.Join(t.TempDir(), "tries")
		other := r.anotherBuild()
		b := r.built(other)
		b[1-i] = []byte("#!/bin/sh\necho a start >> '" + tries + "'\nexit 1\n")
		if i == 0 { // the rest of the build works
			b[1] = []byte("#!/bin/sh\n[ \"$2\" != sentinel ] && exec '" + other + "' \"$@\"\necho a start >> '" + tries + "'\nexit 1\n")
		}
		r.take(b)
		if i == 0 {
			time.Sleep(3 * time.Second) // the try has begun
			kill(t, real.ChildWith(r.pid(), "se", "sentinel"))
			r.until("the sentinel of before stands again", 5*time.Second, func() bool { return r.hook() == "deny" })
		}
		for range 8 {
			r.guarded(what+" does not start", installed)
			time.Sleep(time.Second)
		}
		if b, _ := os.ReadFile(tries); i == 1 && string(b) != "a start\n" || len(b) == 0 {
			t.Errorf("the starts of %s of the new build: %q; want one try", what, b)
		}
	}
}

// An installed se that is a link to a build elsewhere is the installed one: the hooks run it.
func TestRealALinkIsTheInstalledSE(t *testing.T) {
	r := newFaultRig(t)
	if filepath.Ext(r.se) != "" {
		t.Skip("a link needs a right that few have on Windows")
	}
	other, installed := beside(r.anotherBuild()), r.pid()
	for i, p := range beside(r.se) {
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(other[i], p); err != nil {
			t.Fatal(err)
		}
	}
	if got := r.run("help"); !changed(got) {
		t.Errorf("%s; want the answer of the build that the link names", got[:min(len(got), 300)])
	}
	r.until("the hub of the linked build judges", 10*time.Second, func() bool { p := r.pid(); return p != 0 && p != installed && r.hook() == "deny" })
	if len(r.owns()) != 0 {
		t.Errorf("the linked build has a hub of its own: %q", r.owns())
	}
}

// touch gives the file p the time of now.
func touch(p string) { _ = os.Chtimes(p, time.Now(), time.Now()) }

// Random turns of what happens to the programs of SE on a machine: in each step a force push is refused.
func TestRealTheGuardOutlastsEachTurn(t *testing.T) {
	r := newFaultRig(t)
	seed := uint64(time.Now().UnixNano())
	if s, err := strconv.ParseUint(os.Getenv("SE_TURNS_SEED"), 10, 64); err == nil {
		seed = s
	}
	t.Logf("SE_TURNS_SEED=%d", seed)
	dice := rand.New(rand.NewPCG(seed, seed))
	first := r.built(r.se)
	t.Cleanup(r.endOwns)
	r.env = append(r.env, core.IdleEnv+"=1s") // only the hub of the worktree build hears it: few hubs run at once
	other := r.anotherBuild()
	second := r.built(other)
	windows := filepath.Ext(r.se) != ""
	turns := []struct {
		what string
		do   func()
	}{
		{"install the first build", func() { r.take(first) }},
		{"install the second build", func() { r.take(second) }},
		{"a command of the installed SE", func() { r.run("help") }},
		{"a command of a worktree build", func() {
			for i, p := range beside(other) {
				_ = files.Replace(p, second[i], 0o700)
			}
			r.by(other, "help")
		}},
		{"a touch of the worktree build", func() { touch(other); r.by(other, "status") }},
		{"the worktree build is deleted", func() { _ = os.Remove(other) }},
		{"a touch of the installed SE", func() { touch(r.se) }},
		{"the installed file is deleted", func() {
			if !windows {
				_ = os.Remove(r.se)
			}
		}},
		{"a file that is no program is installed", func() { n := []byte("no program"); r.take(build{n, n}) }},
	}
	for i := range 25 {
		x := turns[dice.IntN(len(turns))]
		x.do()
		for range 1 + dice.IntN(8) {
			if h := r.hook(); h != "deny" {
				t.Fatalf("turn %d, %s: a force push gets %q; want the guard's answer", i, x.what, h)
			}
			time.Sleep(time.Duration(dice.IntN(400)) * time.Millisecond)
		}
	}
}
