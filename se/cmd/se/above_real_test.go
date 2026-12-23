package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"se/internal/agent/statusbar"
)

// aboveRig is a rig with a folder above proj, rig (both of SE), theirs (of the flow alone) and other (of nobody here).
func aboveRig(t *testing.T) (r *faultRig, folder string) {
	t.Helper()
	r = newFaultRig(t)
	folder = filepath.Dir(r.proj)
	for p, text := range map[string]string{"rig/se.yaml": "project:\n  name: rig\n", "theirs/.flow/flow.html": "x", "other/a.md": "x"} {
		p = filepath.Join(folder, filepath.FromSlash(p))
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []string{"rig", "theirs", "other"} {
		if out, err := exec.Command("git", "init", "-q", filepath.Join(folder, n)).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
	}
	return r, folder
}

// SE_REAL=1: a session starts in the folder above its checkouts, as in the cloud with several repositories. The feed of
// that folder has the projects below it, and SE writes nothing in the folder.
func TestRealTheBandAboveProjects(t *testing.T) {
	r, folder := aboveRig(t)
	r.post(folder, "SessionStart", "", nil)
	var f statusbar.Feed
	r.until("the feed has both projects", 30*time.Second, func() bool {
		b, _ := os.ReadFile(filepath.Join(folder, "home", ".se", statusbar.FoldersFile))
		all := map[string]statusbar.Feed{}
		_ = json.Unmarshal(b, &all)
		f = all[folder]
		return len(f.Projects) == 3 && len(f.Projects[0].Counts) > 5 && len(f.Projects[2].Counts) == 0 && len(f.Projects[1].Counts) > 5
	})
	if p := f.Projects; p[0].Name != "proj" || p[1].Name != "rig" || p[2].Name != "theirs" || p[2].Step != statusbar.Flow || f.Counts["I"] != p[0].Counts["I"]+p[1].Counts["I"] {
		t.Errorf("the feed: %+v", f)
	}
	if _, err := os.Stat(filepath.Join(folder, ".se")); err == nil {
		t.Error("SE wrote in the folder above the projects")
	}
}
