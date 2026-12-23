package main

import (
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

// An idle hub may take a twentieth of one processor. It takes about a two-hundredth; a loop with no wait takes a half and
// more, also on a machine that is busy with other work.
const (
	idleFor  = 4 * time.Second
	idleMost = idleFor / 20
	idleSoon = 15 // so many looks until the work of the start is over
)

// SE_REAL=1: the real hub is quiet when nobody asks it: with an open project, in a folder that is no project, and after
// another build of SE opened the workspace, which takes away the values that it does not know.
func TestRealTheIdleHubIsQuiet(t *testing.T) {
	for _, x := range []struct {
		what           string
		project, other bool
	}{
		{"an open project", true, false},
		{"a folder that is no project", false, false},
		{"an open project that another build opened too", true, true},
		{"a folder that is no project, which another build opened too", false, true},
	} {
		t.Run(x.what, func(t *testing.T) {
			d := startWorld(t)
			if !x.project {
				d.proj = t.TempDir()
			}
			d.run("", d.se, "status")
			m := hub.Real{Dir: filepath.Join(filepath.Dir(d.home), "xdg", "se"), Doors: hub.Doors{Files: files.Private,
				Process: programs.Process{}, Clock: clock.Real{}}} // it names no build, so each hub answers it
			st, err := m.Standing()
			if err != nil {
				t.Fatalf("no hub stands: %v", err)
			}
			if x.other {
				otherBuild(t, m, hub.Workspace(d.proj))
			}
			var took time.Duration // of the hub and of the program that runs the parts: the checks of a project can take far more than the hub
			for range idleSoon {
				before := real.CPUWithStarted(t, st.Pid)
				clock.Real{}.Sleep(idleFor)
				if took = real.CPUWithStarted(t, st.Pid) - before; took <= idleMost {
					return
				}
			}
			t.Errorf("the idle hub takes %v of processor time in %v; want %v at most", took, idleFor, idleMost)
		})
	}
}

// otherBuild does what the open of a build with other defaults does to the values of the workspace ws: it deletes the
// findings, which that build does not know, and writes its seed last.
func otherBuild(t *testing.T, m hub.Real, ws string) {
	t.Helper()
	conn, _, err := hub.Start(m, clock.Real{}, ws)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	bk, err := conn.Bucket(hub.BucketName(ws), hub.Memory)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := bk.Keys()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range keys {
		if strings.HasPrefix(k, "findings/") {
			if err := bk.Delete(k); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := bk.Put("_seed", []byte("other build")); err != nil {
		t.Fatal(err)
	}
}
