package hub

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"se/internal/io/files"
	"se/internal/io/programs"
)

// The daemon leads a session of its own, so the end of its starter's group leaves it standing (ported from
// quackitect's detach contract test). Windows: skipped; the starter there detaches the daemon (open).
func TestRealDaemonLeadsItsOwnSession(t *testing.T) {
	x := realMachine(t)
	conn, _, err := Start(x.m, x.c, "ws-one")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer conn.Close()
	pid, _ := strconv.Atoi(pidOf(t, x.m))
	leads, err := programs.LeadsSession(pid)
	if err == programs.ErrSessionsUnknown {
		t.Skip(err)
	}
	if err != nil || !leads {
		t.Fatalf("the daemon %d leads no session of its own: %v", pid, err)
	}
}

// Only the user reads the hub's files: the standing file holds the admin token, the book the workspace tokens.
func TestRealFilesArePrivate(t *testing.T) {
	x := realMachine(t)
	if !files.ModesHold {
		t.Skip("SE sets no access list on Windows: the hub's folder is private as a part of the user's own %LOCALAPPDATA%")
	}
	conn, _, err := Start(x.m, x.c, "ws-one")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer conn.Close()
	dir := x.m.(Real).Dir
	for name, want := range map[string]os.FileMode{".": 0o700, "hub.json": 0o600, "workspaces.json": 0o600} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got := st.Mode().Perm(); got != want {
			t.Errorf("%s: mode %o, want %o", name, got, want)
		}
	}
}
