package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"se/internal/module/world"
	"se/internal/testkit/real"
)

// during gives the opens while do runs and until the daemon is quiet: no open for some seconds, longer than Keep waits
// for a pause.
func during(t *testing.T, o *real.Opens, do func()) map[string]int {
	t.Helper()
	o.Take()
	do()
	all := map[string]int{}
	quiet, end := time.Now().Add(6*time.Second), time.Now().Add(time.Minute)
	for ; time.Now().Before(quiet) && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		for p, n := range o.Take() {
			if all[p] += n; p != "se.yaml" {
				quiet = time.Now().Add(6 * time.Second)
			}
		}
	}
	return all
}

// The budget of file opens. A virus scanner can look at each open, and a file then costs a hundred times more: SE opens
// a file of the project when it changed, and else not at all, also after a restart.
func TestRealOpensOfTheProject(t *testing.T) {
	t.Parallel()
	r := newFaultRig(t)
	var made []string
	for i := range 30 {
		for p, text := range map[string]string{
			fmt.Sprintf("docs/d%02d.md", i):  fmt.Sprintf("---\nid: REQ-AAA%02d\n---\n# Doc\n\nSee [the next](d%02d.md).\n", i, (i+1)%30),
			fmt.Sprintf("src/p%02d/x.go", i): fmt.Sprintf("// Package p%02d is small.\npackage p%02d\n", i, i),
		} {
			f := filepath.Join(r.proj, p)
			made = append(made, p)
			if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	// The files and the index of Git are of one second, as after a clone: git opens each file at each diff, until SE stops
	// that. It does not for a few files, so none may be of another second.
	same := func(ps ...string) {
		fi, err := os.Stat(filepath.Join(r.proj, "se.yaml"))
		for _, p := range ps {
			err = errors.Join(err, os.Chtimes(filepath.Join(r.proj, p), fi.ModTime(), fi.ModTime()))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	same(made...)
	r.commit()
	time.Sleep(3 * time.Second)
	same(".git/index")
	// The daemon followed these writes. On a slow machine it read a file between two of them, and what it knows of that
	// file does not hold: the next look opens it again, and rightly. A new daemon reads files that nobody changes.
	real.StopHub(r.pid())
	o := real.NewOpens(t, r.proj)

	// budget checks that the opens of what are at most those of most; a file that most does not name has 0.
	budget := func(what string, got map[string]int, most map[string]int) {
		t.Helper()
		sum := 0
		for p, n := range got {
			if n > most[p] {
				t.Errorf("%s opens %s %d times; the budget is %d", what, p, n, most[p])
			}
			sum += n
		}
		t.Logf("%s: %d opens of %d files", what, sum, len(got))
	}
	command := map[string]int{"se.yaml": 1} // a command is a new process, which reads the wiring of the project
	during(t, o, func() { r.run("check", "--all"); r.run("next") })
	time.Sleep(6 * time.Second) // SE keeps what it knows once it is quiet
	budget("an idle daemon", during(t, o, func() {}), nil)
	budget("a tool call", during(t, o, func() { r.hook() }), nil)
	budget("se status", during(t, o, func() { r.run("status") }), command)
	budget("se check --all of a tree that did not change", during(t, o, func() { r.run("check", "--all") }), command)
	real.StopHub(r.pid())
	budget("a new start of the daemon", during(t, o, func() { r.run("status") }), command)
	budget("se check --all after it", during(t, o, func() { r.run("check", "--all") }), command)
	edit := func(p string) func() {
		return func() {
			f, err := os.OpenFile(filepath.Join(r.proj, p), os.O_APPEND|os.O_WRONLY, 0)
			if err == nil {
				_, err = f.WriteString("\n// More.\n")
				_ = f.Close()
			}
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, p := range []string{"src/p03/x.go", "docs/d03.md"} {
		budget("an edit of "+p, during(t, o, edit(p)), map[string]int{p: 2}) // that of the edit, and one of SE
	}
}

// The kept memory only saves time: while a virus scanner holds it at a start, the guard checks each call, and the stop
// does not wait for it.
func TestRealGuardDoesNotWaitForTheKeptMemory(t *testing.T) {
	r := newFaultRig(t)
	kept := ""
	r.until("SE keeps what it read", 30*time.Second, func() bool {
		_ = filepath.WalkDir(filepath.Dir(r.proj), func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.Name() == "guard-"+world.MemoryFile {
				kept = p
			}
			return nil
		})
		return kept != ""
	})
	real.StopHub(r.pid())
	real.Hold(t, kept)
	r.run("next")
	for range 3 {
		if got := r.hook(); got != "deny" {
			t.Errorf("a forced push while the kept memory is held: %q; want deny", got)
		}
	}
	gone, pid := make(chan struct{}), r.pid()
	go func() { real.StopHub(pid); close(gone) }()
	select {
	case <-gone:
	case <-time.After(3 * time.Second):
		t.Error("the stop waits for the kept memory")
		<-gone
	}
}
