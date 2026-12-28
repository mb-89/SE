package real

import (
	"os"
	"path/filepath"
	"testing"
)

// The folders of a test process that is gone go, and its note too. What a running process noted stays, and so does each
// folder that is none of a test.
func TestWhatACutOffRunLeft(t *testing.T) {
	temp := t.TempDir()
	write := func(p, s string) {
		t.Helper()
		p = filepath.Join(temp, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	bin := func(p string) string { return filepath.Join(temp, filepath.FromSlash(p)) + "\n" }
	for _, p := range []string{"TestGone1/001/bin/se", "TestGone1/001/run/x", "TestRuns2/001/bin/se", "work/bin/se"} {
		write(p, "x")
	}
	outside := filepath.Join(t.TempDir(), "mine")
	if err := os.Mkdir(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	write(notesDir+"/11", bin("TestGone1/001/bin")+bin("work/bin")+bin("TestGone1/../work/bin")+outside+"\n"+temp+"\n")
	write(notesDir+"/12", bin("TestRuns2/001/bin"))
	sweep(temp, func(pid int) bool { return pid == 12 })
	for p, want := range map[string]bool{"TestGone1": false, notesDir + "/11": false, "TestRuns2/001/bin/se": true, notesDir + "/12": true, "work/bin/se": true} {
		if _, err := os.Stat(filepath.Join(temp, filepath.FromSlash(p))); (err == nil) != want {
			t.Errorf("%s: %v; want it there: %v", p, err, want)
		}
	}
	if _, err := os.Stat(outside); err != nil {
		t.Error("a folder outside went")
	}
	if !runs(os.Getpid()) {
		t.Error("this process does not run")
	}
}
