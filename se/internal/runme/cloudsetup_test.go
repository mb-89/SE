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
	for _, p := range []string{"sh", "git", "tar"} {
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
const noted = "cat >/dev/null; echo \"$*\" >\"$HOME/ran\"\n"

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
	if b, s, h := c.git(clone, "branch", "--show-current"), c.git(clone, "status", "--porcelain"), c.git(clone, "rev-parse", "HEAD"); b != "work" || s != "" || h != head {
		t.Errorf("the clone is on %s at %s with %q", b, h, s)
	}
	if base, err := c.run(clone, "git", "merge-base", "HEAD", c.main()); err != nil || strings.TrimSpace(base) != head {
		t.Errorf("the clone's branch and main have no common commit: %q %v", base, err)
	}
}

// main is the newest commit of main in the repository that the clone comes from.
func (c *cloud) main() string {
	return c.git(filepath.Join(filepath.Dir(c.dir), "origin.git"), "rev-parse", "main")
}

// push puts a commit with this file on main.
func (c *cloud) push(path, text string) {
	src := filepath.Join(filepath.Dir(c.dir), "src")
	c.write(filepath.Join(src, path), text)
	c.git(src, "add", ".")
	c.git(src, "commit", "-q", "-m", path)
	c.git(src, "push", "-q", filepath.Join(filepath.Dir(c.dir), "origin.git"), "main")
}

// CS.d: the disk of the container is kept for days, so the setup leaves what a later session needs to take a newer
// main: the renewal asks for the newest commit, installs only another program, and says what it does in the file renew.
func TestCloudSetupRenews(t *testing.T) {
	c := newCloud(t, noted)
	clone, kept := filepath.Join(c.dir, "SE"), filepath.Join(c.home, ".se", "cloud")
	c.setup("sh", script(t), "SE")
	from := func() string {
		b, _ := os.ReadFile(filepath.Join(kept, "from"))
		return string(b)
	}
	if want := c.main() + "\nmain\n" + clone + "\n"; from() != want {
		t.Fatalf("the setup left %q; want %q", from(), want)
	}
	fetched := c.git(clone, "rev-parse", "HEAD") // the session's own fetch: the renewal does not touch it
	c.write(filepath.Join(clone, ".git", "FETCH_HEAD"), fetched+"\t\tbranch\n")
	ran := func(when, want, state string) {
		t.Helper()
		_ = os.Remove(filepath.Join(c.home, "ran"))
		if out := c.setup("sh", filepath.Join(kept, "setup.sh"), "--renew"); out != "" {
			t.Errorf("%s: the renewal said %q", when, out)
		}
		if b, _ := os.ReadFile(filepath.Join(kept, "renew")); c.ran() != want || strings.TrimSpace(string(b)) != state {
			t.Errorf("%s: RUNME.cmd got %q and the state is %q; want %q, %q", when, c.ran(), b, want, state)
		}
		if got := c.git(clone, "rev-parse", "FETCH_HEAD"); got != fetched {
			t.Errorf("%s: the session's FETCH_HEAD is %s; want %s", when, got, fetched)
		}
	}
	ran("the same main", "", "")
	c.push("notes.md", "a text")
	ran("a main with the same program", "", "")
	c.push("se/a.go", "package a")
	ran("a main with another program", "setup install", "")
	if !strings.HasPrefix(from(), c.main()) {
		t.Errorf("after the renewal: %q; want %s", from(), c.main())
	}
	at := from()
	c.push(scriptName, "cat \"$HOME/.se/cloud/renew\" >\"$HOME/seen\"; exit 1\n")
	ran("a program that does not install", "", "failed")
	if b, _ := os.ReadFile(filepath.Join(c.home, "seen")); !strings.HasPrefix(string(b), "runs ") || from() != at {
		t.Errorf("while it ran the state was %q; the record is %q, want %q", b, from(), at)
	}
	c.push(scriptName, noted)
	ran("the installed program again", "", "")
	c.push("se/b.go", "package a")
	ran("the next program", "setup install", "")
	c.push("se/c.go", "package a")
	if err := os.Rename(filepath.Join(filepath.Dir(c.dir), "origin.git"), filepath.Join(filepath.Dir(c.dir), "away")); err != nil {
		t.Fatal(err)
	}
	ran("no network", "", "")
}

// CS.b: every failure is one line and exit 0, so the session starts.
func TestCloudSetupNeverFails(t *testing.T) {
	for name, k := range map[string]struct{ runme, checkout, branch, want string }{
		"no clone":            {noted, "other", "main", "no clone of SE in other"},
		"no branch":           {noted, "SE", "gone", "cannot fetch gone"},
		"no start file":       {"", "SE", "main", "cannot unpack main"},
		"the install refuses": {"exit 1\n", "SE", "main", "the install of SE from main failed"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCloud(t, k.runme)
			t.Setenv("SE_BRANCH", k.branch)
			if out := c.setup("sh", script(t), k.checkout); strings.Count(out, "se cloud setup: ") != 1 || !strings.Contains(out, k.want) || c.ran() != "" {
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
}
