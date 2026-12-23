package runme

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The cloud setup script (MS1.5) on a real Git and a RUNME.cmd that only writes down its words: no install, no network
// (door, SE_REAL=1). It runs in a Linux container only.

// environmentLine is the setup script of the cloud environment, one line (CS.c). It fetches without --depth: that would
// cut the history of main in the session's clone, and the session's branch would have no common commit with it.
const environmentLine = `git -C SE fetch -q origin main && git -C SE show FETCH_HEAD:tools/cloud-setup.sh | sh -s -- SE || true`

// cloud is a container before the start: the folder of the checkouts with the clone SE, a home and a temp folder.
type cloud struct {
	t               *testing.T
	dir, home, temp string
}

// newCloud makes a remote whose main holds the start file runme ("" for none) and is ahead of the clone's branch.
func newCloud(t *testing.T, runme string) *cloud {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	if strings.HasSuffix(os.Args[0], ".exe") {
		t.Skip("the cloud setup script runs on Linux")
	}
	for _, p := range []string{"sh", "git"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Skipf("no %s on this machine", p)
		}
	}
	top := filepath.Join(t.TempDir(), "a folder")
	c := &cloud{t: t, dir: filepath.Join(top, "checkouts"), home: filepath.Join(top, "home"), temp: filepath.Join(top, "temp")}
	src := filepath.Join(top, "src")
	c.write(filepath.Join(c.home, ".claude", "skills", "se-band", "SKILL.md"), "old")
	c.write(filepath.Join(c.home, ".gitconfig"), "[user]\n\tname = t\n\temail = t@example.com\n")
	c.write(filepath.Join(src, "a.txt"), "1")
	for _, d := range []string{c.dir, c.temp} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	c.git(src, "init", "-q", "-b", "main")
	commit := func(m string) {
		c.git(src, "add", ".")
		c.git(src, "commit", "-q", "-m", m)
	}
	commit("one")
	c.git(src, "branch", "work")
	c.write(filepath.Join(src, "tools", "cloud-setup.sh"), read(t, "tools/cloud-setup.sh"))
	if runme != "" {
		c.write(filepath.Join(src, scriptName), runme)
	}
	commit("two")
	c.write(filepath.Join(src, "a.txt"), "3")
	commit("three")
	c.git(top, "clone", "-q", "--bare", src, "origin.git")
	c.git(c.dir, "clone", "-q", "--depth", "5", "-b", "work", "file://"+filepath.ToSlash(filepath.Join(top, "origin.git")), "SE")
	return c
}

func (c *cloud) write(path, text string) {
	c.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		c.t.Fatal(err)
	}
}

// run runs a program in dir as the container does.
func (c *cloud) run(dir, name string, args ...string) (string, error) {
	x := exec.Command(name, args...)
	x.Dir, x.Env = dir, append(os.Environ(), "HOME="+c.home, "TMPDIR="+c.temp, "GIT_CONFIG_NOSYSTEM=1")
	out, err := x.CombinedOutput()
	return string(out), err
}

func (c *cloud) git(dir string, args ...string) string {
	c.t.Helper()
	out, err := c.run(dir, "git", args...)
	if err != nil {
		c.t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(out)
}

// setup runs the script with these words before it, and checks what holds after every run: exit 0, no old band, and
// nothing left in the temp folder. It gives the script's words.
func (c *cloud) setup(name string, args ...string) string {
	c.t.Helper()
	out, err := c.run(c.dir, name, args...)
	if err != nil {
		c.t.Errorf("%v: %v\n%s", args, err, out)
	}
	if _, err := os.Stat(filepath.Join(c.home, ".claude", "skills", "se-band")); !os.IsNotExist(err) {
		c.t.Errorf("the old band is still there (%v)\n%s", err, out)
	}
	if left, err := os.ReadDir(c.temp); err != nil || len(left) > 0 {
		c.t.Errorf("the temp folder holds %v, %v", left, err)
	}
	return out
}

func script(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join(root, "tools", "cloud-setup.sh"))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// noted is a start file that writes down its words. It reads its input too, as a program that asks does.
const noted = "cat >/dev/null; echo \"$*\" >\"$HOME/ran\"; pwd >\"$HOME/in\"\n"

func (c *cloud) ran() string {
	b, _ := os.ReadFile(filepath.Join(c.home, "ran"))
	return strings.TrimSpace(string(b))
}

// CS.a: the script installs SE from main, removes the old band, and leaves the session's clone as it was.
func TestCloudSetupInstallsFromBranch(t *testing.T) {
	c := newCloud(t, noted)
	clone := filepath.Join(c.dir, "SE")
	head := c.git(clone, "rev-parse", "HEAD")
	if out := c.setup("sh", script(t), "SE"); c.ran() != "setup install" || !strings.Contains(out, "is installed") {
		t.Errorf("RUNME.cmd got %q\n%s", c.ran(), out)
	}
	// The session's clone is new each time and stands on a work branch, so SE keeps its own: se update takes main there.
	src := filepath.Join(c.home, ".se", "src")
	if have, want := c.git(src, "rev-parse", "HEAD"), c.main(); have != want {
		t.Errorf("SE's own clone is at %s; want main at %s", have, want)
	}
	if up := c.git(src, "rev-parse", "--abbrev-ref", "@{upstream}"); up != "origin/main" {
		t.Errorf("SE's own clone follows %q", up)
	}
	if in, _ := os.ReadFile(filepath.Join(c.home, "in")); strings.TrimSpace(string(in)) != src {
		t.Errorf("the install ran in %q; want %q", in, src)
	}
	if b, s, h := c.git(clone, "branch", "--show-current"), c.git(clone, "status", "--porcelain"), c.git(clone, "rev-parse", "HEAD"); b != "work" || s != "" || h != head {
		t.Errorf("the clone is on %s at %s with %q", b, h, s)
	}
}

// The cloud setup fetches the Go modules that the tests with no network read, so a full test run of a fresh session has
// them. A fetch that fails is one line more, and SE stays installed.
func TestCloudSetupFetchesTheModules(t *testing.T) {
	for exit, says := range map[string]string{"0": "", "1": "the Go modules for the tests are not fetched"} {
		c := newCloud(t, noted)
		origin := filepath.Join(filepath.Dir(c.dir), "src")
		c.write(filepath.Join(origin, "se", "go.mod"), "module se\n")
		c.git(origin, "add", ".")
		c.git(origin, "commit", "-q", "-m", "a module")
		c.git(origin, "push", "-q", filepath.Join(filepath.Dir(c.dir), "origin.git"), "main")
		bin := filepath.Join(c.home, "bin")
		c.write(filepath.Join(bin, "go"), "#!/bin/sh\necho \"$*\" >\"$HOME/went\"\npwd >>\"$HOME/went\"\nexit "+exit+"\n")
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		out := c.setup("sh", script(t), "SE")
		went, _ := os.ReadFile(filepath.Join(c.home, "went"))
		if want := "mod tidy -diff\n" + filepath.Join(c.home, ".se", "src", "se") + "\n"; string(went) != want {
			t.Errorf("go got %q; want %q", went, want)
		}
		if !strings.Contains(out, "is installed") || !strings.Contains(out, says) || strings.Count(out, "se cloud setup: ") != 1+min(1, len(says)) {
			t.Errorf("go ends with %s: %q; want SE installed and %q", exit, out, says)
		}
	}
}

// main is the newest commit of main in the repository that the clone comes from.
func (c *cloud) main() string {
	return c.git(filepath.Join(filepath.Dir(c.dir), "origin.git"), "rev-parse", "main")
}

// CS.b: every failure is one line and exit 0, so the session starts.
func TestCloudSetupNeverFails(t *testing.T) {
	for name, k := range map[string]struct{ runme, checkout, branch, want string }{
		"no clone":            {noted, "other", "main", "no clone of SE in other"},
		"no branch":           {noted, "SE", "gone", "cannot fetch gone"},
		"no start file":       {"", "SE", "main", "no RUNME.cmd in main"},
		"the install refuses": {"exit 1\n", "SE", "main", "the install of SE from main failed"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCloud(t, k.runme)
			t.Setenv("SE_BRANCH", k.branch)
			out := c.setup("sh", script(t), k.checkout)
			if _, err := os.Stat(filepath.Join(c.home, ".se", "src")); err == nil {
				t.Error("a clone of SE is left, and no SE")
			}
			if strings.Count(out, "se cloud setup: ") != 1 || !strings.Contains(out, k.want) || c.ran() != "" {
				t.Errorf("%q, RUNME.cmd got %q; want one line with %q", out, c.ran(), k.want)
			}
		})
	}
}

// CS.c: the one line of the environment fetches the script and runs it.
func TestCloudSetupEnvironmentLine(t *testing.T) {
	c := newCloud(t, noted)
	if !strings.Contains(read(t, "tools/cloud-setup.sh"), "#   "+environmentLine+"\n") {
		t.Errorf("the head of the script does not give the line %s", environmentLine)
	}
	if out := c.setup("sh", "-c", environmentLine); c.ran() != "setup install" {
		t.Errorf("RUNME.cmd got %q\n%s", c.ran(), out)
	}
	clone := filepath.Join(c.dir, "SE")
	head := c.git(clone, "rev-parse", "HEAD")
	if base, err := c.run(clone, "git", "merge-base", "HEAD", "FETCH_HEAD"); err != nil || strings.TrimSpace(base) != head {
		t.Errorf("the clone's branch and main have no common commit: %q %v", base, err)
	}
}
