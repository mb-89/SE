package runme

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"se/internal/io/programs"
)

// RUNME.cmd is the same file in every tool, and its own repository tests it (C14). These tests hold what SE adds: the
// section runme: of se.yaml, and how SE keeps the file.

const scriptName = "RUNME.cmd"

// root is the root of this copy of SE, seen from this package.
var root = filepath.Join("..", "..", "..")

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Git keeps the file as an executable one (door, SE_REAL=1: a sealed run has no git).
func TestGitKeepsTheStartFileExecutable(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	out, err := exec.Command("git", "-C", root, "ls-files", "-s", scriptName).Output()
	if err != nil || !strings.HasPrefix(string(out), "100755 ") {
		t.Errorf("%s in Git: %q %v; want an executable file", scriptName, out, err)
	}
}

// The file keeps its LF line ends on every checkout. The README names no other start file.
func TestTheStartFileIsKept(t *testing.T) {
	if !regexp.MustCompile(`(?m)^/` + regexp.QuoteMeta(scriptName) + `\s.*\beol=lf\b`).MatchString(read(t, ".gitattributes")) {
		t.Errorf(".gitattributes does not keep %s at LF", scriptName)
	}
	for _, m := range regexp.MustCompile(`RUNME\.\w+`).FindAllString(read(t, "README.md"), -1) {
		if m != scriptName {
			t.Errorf("the README names %s", m)
		}
	}
}

// The section runme: on a copy of SE with no build (door, SE_REAL=1): RUNME builds SE and hands over the words of the
// README and of the help. The copy holds only the start file, se.yaml and se/. No word installs anything here.
func TestTheSectionStartsSE(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real build: set SE_REAL=1")
	}
	for _, p := range []string{"sh", "git", "go"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Skipf("no %s on this machine", p)
		}
	}
	top := filepath.Join(t.TempDir(), "a folder", "se")
	if err := os.CopyFS(filepath.Join(top, "se"), os.DirFS(filepath.Join(root, "se"))); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{scriptName, "se.yaml"} {
		if err := os.WriteFile(filepath.Join(top, name), []byte(read(t, name)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cache, err := exec.Command("go", "env", "GOCACHE", "GOMODCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	dirs := strings.Fields(string(cache))
	home := t.TempDir()
	for _, c := range []struct {
		args, want string
		exit       int
	}{
		{"--help", "usage: se ", 0},
		{"setup --help", "usage: RUNME setup <command>", 0},
		{"setup list", "no SE component installed", 0},
		{"setup repair", "SE is not installed; remedy: RUNME setup install", 2},
		{"setup remove", "RUNME setup remove takes one component or --all", 2},
		{"setup remove --all", "removed every SE component", 0},
	} {
		x := exec.Command("sh", append([]string{filepath.Join(top, scriptName)}, strings.Fields(c.args)...)...)
		x.Dir = t.TempDir()
		x.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home, "GOCACHE="+dirs[0], "GOMODCACHE="+dirs[1], "RUNME_NO_CHECK=1")
		out, _ := x.CombinedOutput()
		if x.ProcessState.ExitCode() != c.exit || !strings.Contains(string(out), c.want) {
			t.Errorf("RUNME %s: exit %d, %q; want exit %d and %q", c.args, x.ProcessState.ExitCode(), out, c.exit, c.want)
		}
	}
	for _, p := range []string{"runme", "se", "se-hook"} {
		if _, err := os.Stat(filepath.Join(top, ".build", programs.Real{}.File(p))); err != nil {
			t.Errorf("no build of %s: %v", p, err)
		}
	}
}
