package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/programs"
	"se/internal/testkit/real"
)

// HUB1.10: a build beside the installed SE has a home of its own. It takes no place of the hub that judges the calls, also when its
// files are the newer ones, and it takes no note of the person. The home goes with its program.
func TestRealABuildBesideTheInstalledSE(t *testing.T) {
	r := newFaultRig(t)
	tmp := filepath.Dir(r.proj)
	build, installed := filepath.Join(tmp, "worktree", filepath.Base(r.se)), r.se
	r.copyTo(build) // the newer one
	by := func(se string, args ...string) string {
		r.se = se
		return r.run(args...)
	}
	by(installed, "status")
	r.until("the sentinel of the installed SE", 10*time.Second, func() bool { return r.hook() == "deny" })
	pid := r.pid()
	homes := r.homes()
	for i := range 3 {
		if out := by(build, "status"); strings.Contains(out, "refused") {
			t.Errorf("the build beside it: %s", out)
		}
		if h := r.hook(); h != "deny" || r.pid() != pid {
			t.Errorf("turn %d: a force push gets %q from the hub %d; want the sentinel of the installed SE, %d", i, h, r.pid(), pid)
		}
		time.Sleep(time.Second)
	}
	if n := len(homes()); n != 1 {
		t.Fatalf("%d homes; want one", n)
	}
	if out := by(build, "note", "a thought"); !strings.Contains(out, "refused") || !strings.Contains(out, filepath.Join("home", ".se", "bin", filepath.Base(r.se))) { // Windows has a short form (RUNNER~1) of the folders above
		t.Errorf("a note through the build: %s; want a refusal that names %s", out, installed)
	}
	if out := by(installed, "note", "a thought"); strings.Contains(out, "refused") {
		t.Errorf("a note through the installed SE: %s", out)
	}
	if filepath.Ext(build) != "" {
		return // Windows deletes no program that runs
	}
	if err := os.RemoveAll(filepath.Dir(build)); err != nil {
		t.Fatal(err)
	}
	r.until("the hub of the deleted build ends", 20*time.Second, func() bool {
		st, err := (hub.Real{Dir: homes()[0], Doors: r.hub.Doors}).Standing()
		return err != nil || st.Pid == 0
	})
	if h := r.hook(); h != "deny" || r.pid() != pid {
		t.Errorf("after the build is gone: %q from the hub %d; want %d", h, r.pid(), pid)
	}
}

// copyTo puts the programs of SE beside the path se.
func (r *faultRig) copyTo(se string) {
	r.t.Helper()
	if err := os.MkdirAll(filepath.Dir(se), 0o700); err != nil {
		r.t.Fatal(err)
	}
	for from, to := range map[string]string{r.se: se, programs.HubBeside(r.se): programs.HubBeside(se)} {
		b, err := os.ReadFile(from)
		if err != nil {
			r.t.Fatal(err)
		}
		r.put(to, b)
	}
}

// homes gives the function that lists the homes of the builds. The end of the test stops their hubs.
func (r *faultRig) homes() func() []string {
	list := func() []string {
		all, _ := filepath.Glob(filepath.Join(r.hub.Dir, "at", "*"))
		return all
	}
	r.t.Cleanup(func() {
		for _, d := range list() {
			real.StopHub(r.standing(d))
		}
	})
	return list
}

// standing gives the process of the hub in the folder dir, 0 for none.
func (r *faultRig) standing(dir string) int {
	st, err := (hub.Real{Dir: dir, Doors: r.hub.Doors}).Standing()
	if err != nil {
		return 0
	}
	return st.Pid
}

// HUB1.10: the hub of a build that stood before SE was installed never holds the place, the port or the notes of the installed SE: not when
// its module host ends and starts again, and not when the build is made anew.
func TestRealAnInstallAfterABuild(t *testing.T) {
	r := newFaultRig(t)
	real.StopHub(r.pid())
	r.until("no hub", 10*time.Second, func() bool { return r.pid() == 0 })
	installed, build := r.se, filepath.Join(filepath.Dir(r.proj), "worktree", filepath.Base(r.se))
	r.copyTo(build)
	away := filepath.Dir(installed) + ".off"
	if err := os.Rename(filepath.Dir(installed), away); err != nil {
		t.Fatal(err)
	}
	homes := r.homes()
	r.se = build
	if out := r.run("note", "a thought"); !strings.Contains(out, "refused") || !strings.Contains(out, "RUNME.cmd install") {
		t.Errorf("a note with no SE installed: %s", out)
	}
	if n := len(homes()); n != 1 || r.pid() != 0 {
		t.Fatalf("%d homes, and the hub %d in the place of the machine; want one home, and nobody there", n, r.pid())
	}
	if err := os.Rename(away, filepath.Dir(installed)); err != nil {
		t.Fatal(err)
	}
	r.se = installed
	r.run("status")
	r.until("the sentinel of the installed SE", 10*time.Second, func() bool { return r.hook() == "deny" })
	pid := r.pid()
	holds := func(after string) {
		t.Helper()
		for range 20 {
			if h := r.hook(); h != "deny" || r.pid() != pid {
				t.Fatalf("%s: a force push gets %q from the hub %d; want deny from %d", after, h, r.pid(), pid)
			}
			time.Sleep(100 * time.Millisecond)
		}
		if out := r.run("note", "a thought"); strings.Contains(out, "refused") {
			t.Errorf("%s: a note through the installed SE: %s", after, out)
		}
	}
	holds("the install")
	out, _ := exec.Command("pgrep", "-P", strconv.Itoa(r.standing(homes()[0]))).Output() // none on Windows
	for _, id := range strings.Fields(string(out)) {
		if n, err := strconv.Atoi(id); err == nil {
			if p, err := os.FindProcess(n); err == nil {
				_ = p.Kill()
			}
		}
	}
	holds("a new module host of the build")
	r.copyTo(build)
	r.se = build
	r.run("status")
	r.se = installed
	holds("a new build")
}
