package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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
	for name, n := range map[string]int{"rig": 3, "theirs": 4} { // as the tool of the flow writes it
		p := filepath.Join(folder, "home", ".cache", "se-flow", "acme__"+name+".waiting.json")
		cards := strings.TrimSuffix(strings.Repeat(`{"card": "acme/x#1", "state": "wait-output"},`, n), ",")
		text := fmt.Sprintf(`{"read": %q, "waiting": [%s]}`, time.Now().UTC().Format(time.RFC3339), cards)
		if out, err := exec.Command("git", "-C", filepath.Join(folder, name), "remote", "add", "origin", "https://github.com/acme/"+name).CombinedOutput(); err != nil {
			t.Fatalf("git remote add: %v\n%s", err, out)
		}
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	r.post(folder, "SessionStart", "", nil)
	var f statusbar.Feed
	defer func() { t.Logf("the feed: %+v", f) }()
	r.until("the feed has the three projects", 30*time.Second, func() bool {
		b, _ := os.ReadFile(filepath.Join(folder, "home", ".se", statusbar.FoldersFile))
		all := map[string]statusbar.Feed{}
		_ = json.Unmarshal(b, &all)
		f = all[folder]
		return len(f.Projects) == 3 && len(f.Projects[0].Counts) > 5 && f.Counts["Q"] == 7 && len(f.Projects[1].Counts) > 5
	})
	if p := f.Projects; p[0].Name != "proj" || p[1].Name != "rig" || p[2].Name != "theirs" || p[2].Step != statusbar.Flow || f.Counts["I"] != p[0].Counts["I"]+p[1].Counts["I"] {
		t.Error("the feed is not the sum of its projects")
	}
	// The person's name of the folder is not the one that git gives. It is written another way: a link would need a
	// right that a normal user on Windows has not (chk-101), and the unit test of statusbar covers names that differ more.
	other := folder + "/."
	r.post(other, "SessionStart", "", nil)
	r.until("the feed under the other name has the same counts", 30*time.Second, func() bool {
		b, _ := os.ReadFile(filepath.Join(folder, "home", ".se", statusbar.FoldersFile))
		all := map[string]statusbar.Feed{}
		_ = json.Unmarshal(b, &all)
		return all[other].Counts["Q"] == 7 && all[folder].Counts["Q"] == 7
	})
	if _, err := os.Stat(filepath.Join(folder, ".se")); err == nil {
		t.Error("SE wrote in the folder above the projects")
	}
}

// bashName gives the name that Git Bash has for a folder: /c/a for C:\a. On another system it is the same.
func bashName(dir string) string {
	if v := filepath.VolumeName(dir); len(v) == 2 {
		dir = "/" + strings.ToLower(v[:1]) + dir[2:]
	}
	return filepath.ToSlash(dir)
}

// SE_REAL=1: in a session above the projects each call is of the project whose folder it works in or writes to: that
// project's sentinel judges it, and its checks answer an edit. A call that touches none of them has no rule of SE.
func TestRealACallAboveProjectsIsOfItsProject(t *testing.T) {
	r, folder := aboveRig(t)
	rig := filepath.Join(folder, "rig")
	bash := func(cwd, line string) string {
		return r.post(cwd, "PreToolUse", "Bash", map[string]any{"command": line})
	}
	for _, c := range []struct {
		cwd, line string
		denied    bool
	}{
		{folder, "cd proj && git push --force origin main", true},
		{folder, "git -C proj push --force origin main", true},
		{folder, `cd "` + rig + `"; git push --force origin main`, true}, // with the slashes of the system
		{folder, "cd '" + rig + "' && git push --force origin main", true},
		{folder, `cd "` + filepath.ToSlash(rig) + `"; git push --force origin main`, true},
		{folder, `cd "` + bashName(rig) + `"; git push --force origin main`, true},
		{folder, `git -C "` + rig + `" push --force origin main`, true},
		{folder, `pushd "` + bashName(rig) + `" && git push --force origin main`, true},
		{r.proj, "cd ../rig && git push --force origin main", true},
		{folder, "cd theirs && git push --force origin main", false},
		{folder, "git push --force origin main", false},
		{folder, "ls proj", false},
	} {
		if got := bash(c.cwd, c.line); strings.HasPrefix(got, noAnswer) || strings.Contains(got, "deny") != c.denied {
			t.Errorf("in %s, %s: %s; want denied %v", c.cwd, c.line, got, c.denied)
		}
	}
	for _, cwd := range []string{folder, r.proj} {
		p := filepath.Join(folder, "rig", "b.md")
		if err := os.WriteFile(p, []byte("---\nid: REQ-BBBBB\nkind: requirement\ntraces: REQ-CCCCC\n---\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := r.post(cwd, "PostToolUse", "Write", map[string]any{"file_path": p, "content": "x"}); !strings.Contains(got, "REQ-CCCCC") {
			t.Errorf("a session in %s writes a file of rig with an error: %s; want its finding", cwd, got)
		}
	}
}

// SE_REAL=1: in the folder above the projects se status, se check and se findings answer for each of them, with its name on
// each line. One project of its own answers as before.
func TestRealTheStatusAboveProjects(t *testing.T) {
	r, folder := aboveRig(t)
	in := func(dir string, args ...string) string {
		c := exec.Command(r.se, args...)
		c.Dir, c.Env = dir, r.env
		out, _ := c.CombinedOutput()
		return string(out)
	}
	if err := os.WriteFile(filepath.Join(folder, "rig", "b.md"), []byte("---\nid: REQ-BBBBB\nkind: requirement\ntraces: REQ-CCCCC\n---\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"status"}, {"--chat", "s-1", "status"}, {"status", "E"}, {"check", "--all"}, {"findings", "--open"}} {
		got := in(folder, args...)
		if !strings.Contains(got, "rig: ") || args[0] != "findings" && !strings.Contains(got, "proj: ") {
			t.Errorf("se %v: %s; want the lines of proj and rig", args, got)
		}
		for _, l := range strings.Split(strings.TrimSpace(got), "\n") {
			flow := strings.HasPrefix(l, "theirs: ") && slices.Contains(args, "status") // the one that only se-flow manages
			if !strings.HasPrefix(l, "rig: ") && !strings.HasPrefix(l, "proj: ") && !flow {
				t.Errorf("se %v: the line %q names no project", args, l)
			}
		}
	}
	if got := in(r.proj, "status"); strings.HasPrefix(got, "proj: proj") || !strings.HasPrefix(got, "proj") {
		t.Errorf("in the project: %s", got)
	}
}

// SE_REAL=1: from the folder above, an agent switches no guard of a project off, whatever the words of the call name: the hook
// refuses the call, or se does nothing and names the projects.
func TestRealNoGuardGoesOffFromAbove(t *testing.T) {
	r, folder := aboveRig(t)
	for _, words := range []string{"config set guard.git.force-push off --project --reason proj", "config set guard.git.force-push off --project --reason proj/x",
		"cfg set guard.git.force-push off --project --why proj"} {
		if r.post(folder, "PreToolUse", "Bash", map[string]any{"command": "se " + words}) == "deny" {
			continue
		}
		c := exec.Command(r.se, strings.Fields(words)...)
		c.Dir, c.Env = folder, r.env
		if out, err := c.CombinedOutput(); err == nil || !strings.Contains(string(out), "proj, rig, theirs") {
			t.Errorf("se %s: %v %s; want a refusal that names the projects", words, err, out)
		}
	}
	for _, n := range []string{"proj", "rig"} {
		if b, _ := os.ReadFile(filepath.Join(folder, n, "se.yaml")); strings.Contains(string(b), "force-push") {
			t.Errorf("a guard of %s is off: %s", n, b)
		}
	}
}
