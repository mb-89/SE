package main

import (
	"os"
	"path/filepath"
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
	real.StopHub(r.pid())
	copyTo := func(se string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(se), 0o700); err != nil {
			t.Fatal(err)
		}
		for from, to := range map[string]string{r.se: se, programs.HubBeside(r.se): programs.HubBeside(se)} {
			b, err := os.ReadFile(from)
			if err != nil {
				t.Fatal(err)
			}
			r.put(to, b)
		}
	}
	tmp := filepath.Dir(r.proj)
	build, installed := filepath.Join(tmp, "worktree", filepath.Base(r.se)), filepath.Join(tmp, "home", ".se", "bin", filepath.Base(r.se))
	copyTo(installed)
	copyTo(build) // the newer one
	by := func(se string, args ...string) string {
		r.se = se
		return r.run(args...)
	}
	by(installed, "status")
	r.until("the guard of the installed SE", 10*time.Second, func() bool { return r.hook() == "deny" })
	pid := r.pid()
	homes := func() []string {
		all, _ := filepath.Glob(filepath.Join(r.hub.Dir, "at", "*"))
		return all
	}
	t.Cleanup(func() {
		for _, d := range homes() {
			if st, err := (hub.Real{Dir: d, Doors: r.hub.Doors}).Standing(); err == nil {
				real.StopHub(st.Pid)
			}
		}
	})
	for i := range 3 {
		if out := by(build, "status"); strings.Contains(out, "refused") {
			t.Errorf("the build beside it: %s", out)
		}
		if h := r.hook(); h != "deny" || r.pid() != pid {
			t.Errorf("turn %d: a force push gets %q from the hub %d; want the guard of the installed SE, %d", i, h, r.pid(), pid)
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
