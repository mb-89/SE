package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/testkit/real"
	"se/internal/testkit/shipped"
)

// Q3.a, IT35 (SE_REAL=1): the built se on a clean machine, in a project,
// through a check, the state, the next step, a note, a refused setting and a push to the remote. Outside the project and the hub's folder no file is new or changed,
// but the empty lock files of the files door in the temp folder and the person's own logs and notes, which stay
// out of the repository (LOG1 D1, LOG1.3 N1); in the project only .se/ is, and Git sees no change.
func TestRealCommandsChangeNothingOutside(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the built se and its daemon: SE_REAL=1")
	}
	if os.Getenv("SE_HUB_OFF") == "1" {
		t.Skip("a real hub: not with the hub off (SE_HUB_OFF=1)")
	}
	tmp := t.TempDir()
	home, proj, run := filepath.Join(tmp, "home"), filepath.Join(tmp, "work", "proj"), filepath.Join(tmp, "run")
	se := filepath.Join(tmp, "bin", programs.Real{}.File("se"))
	for _, d := range []string{home, proj, run, filepath.Join(tmp, "temp")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("go", "build", "-o", se, "se/cmd/se").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return strings.HasPrefix(k, "XDG_") || strings.HasPrefix(k, "GIT_") || strings.HasPrefix(k, "SE_")
	})
	env = append(env, shipped.Env(t), "HOME="+home, "USERPROFILE="+home, "LOCALAPPDATA="+filepath.Join(home, "local"), "TMPDIR="+filepath.Join(tmp, "temp"),
		"TMP="+filepath.Join(tmp, "temp"), "TEMP="+filepath.Join(tmp, "temp"), hub.DirEnv+"="+run)
	t.Cleanup(func() { // the daemon of this test only
		r := hub.Real{Dir: run, Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
		if st, err := r.Standing(); err == nil {
			real.StopHub(st.Pid)
		}
	})
	sh := func(name string, args ...string) (string, int) {
		c := exec.Command(name, args...)
		c.Dir, c.Env = proj, env
		out, _ := c.CombinedOutput()
		return string(out), c.ProcessState.ExitCode()
	}
	for p, s := range map[string]string{filepath.Join(proj, "se.yaml"): "{}\n", filepath.Join(proj, "a.md"): "# A\n\nA line.\n",
		filepath.Join(proj, ".gitignore"): "/.se/\n", filepath.Join(home, ".gitconfig"): "[user]\n\tname = t\n\temail = t@example.com\n",
		filepath.Join(home, "notes.txt"): "mine\n", filepath.Join(tmp, "work", "beside.txt"): "mine too\n"} {
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	far := filepath.Join(tmp, "far.git")
	for _, args := range [][]string{{"init", "-q", "--bare", "-b", "main", far}, {"init", "-q", "-b", "main"}, {"add", "-A"}, {"commit", "-qm", "start"},
		{"remote", "add", "origin", far}, {"push", "-q", "-u", "origin", "main"}, {"checkout", "-qb", "work"},
		{"commit", "-q", "--allow-empty", "-m", "the work"}} {
		if out, code := sh("git", args...); code != 0 {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	tree := func() map[string]string { // every file but Git's own, the hub's and the program
		out := map[string]string{}
		err := filepath.WalkDir(tmp, func(p string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && (p == run || p == far || d.Name() == ".git" || p == filepath.Dir(se)):
				return filepath.SkipDir
			case d.IsDir():
				return nil
			}
			b, err := os.ReadFile(p)
			rel, _ := filepath.Rel(tmp, p)
			out[filepath.ToSlash(rel)] = string(b)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := tree()
	for _, c := range []struct {
		args string
		exit int
		says string
	}{
		{"check --all", 0, "0 findings"},
		{"next", 0, "next: "},
		{"status", 0, "E 0"},
		{"note the build is slow", 0, "note"},
		{"cfg set finding.no-example warn", 2, "the shell has no chat"},
		{"cfg get finding.no-example", 0, "finding.no-example = error (default, se)"},
		{"push", 0, "to main: checks 0 error"},
	} {
		if out, code := sh(se, strings.Fields(c.args)...); code != c.exit || !strings.Contains(out, c.says) {
			t.Errorf("se %s: exit %d, %q; want exit %d and %q", c.args, code, out, c.exit, c.says)
		}
	}
	after := tree()
	for p, s := range after {
		lock := s == "" && strings.HasPrefix(p, "temp/se-oslock-")
		state := strings.HasPrefix(p, "home/.local/state/se/") || strings.HasPrefix(p, "home/local/se/") // Linux and Mac; Windows
		persons := state && (strings.Contains(p, "/sessions/") && strings.HasSuffix(p, ".log") || strings.Contains(p, "/notes/n-"))
		if old, was := before[p]; (!was || old != s) && !strings.HasPrefix(p, "work/proj/.se/") && !lock && !persons {
			t.Errorf("se wrote %s", p)
		}
	}
	for p := range before {
		if _, there := after[p]; !there {
			t.Errorf("se removed %s", p)
		}
	}
	if _, kept := after["work/proj/.se/status.json"]; !kept {
		t.Error("se kept no state in the project: the commands did not run there")
	}
	if out, _ := sh("git", "--git-dir", far, "log", "--format=%s", "main"); !strings.HasPrefix(out, "push work to dev\n") || !strings.Contains(out, "the work\n") {
		t.Errorf("the remote's main holds %q; want the push of the work", out)
	}
	if log := after["work/proj/.se/op.log"]; !strings.Contains(log, "se check --all\tok") || !strings.Contains(log, "se push\tok") {
		t.Errorf("the log of the project: %q; want the check and the push", log)
	}
	if out, _ := sh("git", "status", "--porcelain"); out != "" {
		t.Errorf("git status: %s", out)
	}
}
