package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/testkit/real"
)

// SE_REAL=1: the built se and its daemon follow the files of a project. Each check comes right after the edit, with no
// wait: a new item, an item that goes, a second item with the same ID, and a folder that moves.
func TestRealIndexFollowsTheFiles(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real daemon and the built programs: SE_REAL=1")
	}
	tmp := t.TempDir()
	run, proj := filepath.Join(tmp, "run"), filepath.Join(tmp, "proj")
	for _, d := range []string{run, proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	se := real.BuildSE(t, tmp)
	stop := func() { // the daemon of this test only
		r := hub.Real{Dir: run, Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
		if st, err := r.Standing(); err == nil {
			real.StopHub(st.Pid)
		}
	}
	t.Cleanup(stop)
	do := func(name string, args ...string) string {
		t.Helper()
		c := exec.Command(name, args...)
		c.Dir, c.Env = proj, append(os.Environ(), hub.DirEnv+"="+run)
		out, _ := c.CombinedOutput()
		return string(out)
	}
	write := func(p, text string) {
		t.Helper()
		f := filepath.Join(proj, p)
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(p, want string) {
		t.Helper()
		if out := do(se, "check", p); !strings.Contains(out, want) || want != "chk-025" && strings.Contains(out, "chk-025") {
			t.Errorf("se check %s: %s\nwant %q", p, out, want)
		}
	}
	item := func(id, traces string) string {
		return "---\nid: " + id + "\nkind: requirement\ntraces: " + traces + "\n---\n"
	}
	do("git", "init", "-q", "-b", "main")
	write("se.yaml", "{}\n")
	write("modules.yaml", "format: modules/1\nmodule: []\n")
	write("docs/a.md", item("REQ-AAAAA", "REQ-BBBBB"))
	check("docs/a.md", "REQ-AAAAA traces to nothing (no item REQ-BBBBB)") // also before the first commit
	do("git", "add", "-A")
	do("git", "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "start")
	for i := range 5 {
		dir := fmt.Sprintf("docs/n%d/deep", i)
		write(dir+"/b.md", item("REQ-BBBBB", "REQ-AAAAA"))
		check("docs/a.md", "0 findings")
		write(dir+"/c.md", item("REQ-AAAAA", "REQ-BBBBB"))
		check(dir+"/c.md", "chk-025")
		if err := os.Rename(filepath.Join(proj, fmt.Sprintf("docs/n%d", i)), filepath.Join(proj, "moved")); err != nil {
			t.Fatal(err)
		}
		write("moved/deep/b.md", item("REQ-CCCCC", "REQ-AAAAA")) // an edit in the moved folder
		check("docs/a.md", "no item REQ-BBBBB")
		check("moved/deep/c.md", "chk-025")
		if err := os.RemoveAll(filepath.Join(proj, "moved")); err != nil {
			t.Fatal(err)
		}
		check("docs/a.md", "no item REQ-BBBBB")
	}
	// The owner of the findings checks what changed by itself: no command asks for the new file, and the finding is there.
	write("docs/z.md", item("REQ-DDDDD", "REQ-EEEEE"))
	open := ""
	for range 100 {
		if open = do(se, "findings", "--open"); strings.Contains(open, "no item REQ-EEEEE") {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !strings.Contains(open, "no item REQ-EEEEE") || !strings.Contains(open, "2 open") {
		t.Errorf("se findings --open: %s\nwant the findings of docs/a.md and docs/z.md", open)
	}
	if out := do(se, "check", "--all"); !strings.HasPrefix(out, "checked 4 files: 2 findings") {
		t.Errorf("se check --all: %s", out)
	}
	// A saved item that its template does not allow is found with no ask too, by its field (F44.d).
	write("docs/bad.md", "---\nid: R1\ntemplate: requirement\ncolour: red\n---\n")
	for range 100 {
		if open = do(se, "status", "E"); strings.Contains(open, "has no field colour") {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !strings.Contains(open, "has no field colour") {
		t.Errorf("se status E: %s\nwant the field of docs/bad.md that its template does not have", open)
	}
	if out := do(se, "id", "REQ", "3"); strings.Count(out, "REQ-") != 3 {
		t.Errorf("se id REQ 3: %s", out)
	}
	// What the owner knows of many files stays for the next daemon, which finds what changed while none ran.
	for i := range 40 {
		write(fmt.Sprintf("many/%d.md", i), "A page.\n")
	}
	for range 100 {
		if kept, _ := filepath.Glob(filepath.Join(run, "items", "*", "checks.gob")); len(kept) == 1 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if kept, _ := filepath.Glob(filepath.Join(run, "items", "*", "checks.gob")); len(kept) != 1 {
		t.Errorf("nothing is kept of the files: %v", kept)
	}
	stop()
	write("many/7.md", "[gone](gone.md)\n")
	if out := do(se, "check", "--all"); !strings.Contains(out, "no item REQ-EEEEE") || !strings.Contains(out, "gone.md does not resolve") {
		t.Errorf("se check --all of the next daemon: %s", out)
	}
	// The daemon watches the project and has read its Git, and still the person can rename the folder: Windows refuses
	// that while a program works in it, and the kept git of the daemon goes once it is idle.
	var err error
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		if err = os.Rename(proj, filepath.Join(tmp, "renamed")); err == nil {
			break
		}
	}
	if err != nil {
		t.Errorf("the project folder cannot be renamed while the daemon runs: %v", err)
	}
}
