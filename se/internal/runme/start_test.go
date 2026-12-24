package runme

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/testkit/real"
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
// serves: C14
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

// The README stays as short as the owner wrote it (Q4.a): its headings, an install line that runs as it stands, and the
// further reading, one link a point.
// serves: Q4.a
func TestTheReadmeIsTheOwners(t *testing.T) {
	const remedy = "the README is the owner's; put it into the documentation, and at most one link here"
	text := read(t, "README.md")
	want := []string{"# SE", "## Install", "## Run the showcase", "## Who it is for", "## Further reading"}
	if got := regexp.MustCompile("(?m)^#+ .*$").FindAllString(text, -1); !slices.Equal(got, want) {
		t.Errorf("the headings are %q, want %q: %s", got, want, remedy)
	}
	_, install, _ := strings.Cut(text, "## Install\n")
	install, _, _ = strings.Cut(install, "\n## ")
	if !regexp.MustCompile("^\n```sh\n[^\n<>]+\n```\n$").MatchString(install) {
		t.Errorf("the chapter Install is %q, want one line that runs as it stands, with no < or >: %s", install, remedy)
	}
	_, reading, _ := strings.Cut(text, "## Further reading\n")
	for l := range strings.Lines(strings.TrimSpace(reading)) {
		if !regexp.MustCompile(`^- \[[^\]]+\]\([^)\s]+\)$`).MatchString(strings.TrimSpace(l)) {
			t.Errorf("Further reading has %q, want one link and no words: %s", l, remedy)
		}
	}
}

// The section runme: on a copy of SE with no build (door, SE_REAL=1): RUNME builds SE and hands over the words of the
// README and of the help. The copy holds only the start file, se.yaml and se/. No word installs anything here.
// serves: C14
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
	run := func(args string) (string, int) {
		x := exec.Command("sh", append([]string{filepath.Join(top, scriptName)}, strings.Fields(args)...)...)
		x.Dir = t.TempDir()
		x.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home, "GOCACHE="+dirs[0], "GOMODCACHE="+dirs[1], "RUNME_NO_CHECK=1")
		x.Env = append(x.Env, real.NoNetwork()...)
		out, _ := x.CombinedOutput()
		return string(out), x.ProcessState.ExitCode()
	}
	// The installs below get no obs, for this machine has no network: SE is installed all the same (DEC-U92).
	const first = "takes some minutes the first time" // a person who sees nothing for minutes stops it
	for i, want := range []int{1, 0} {
		if out, exit := run("--help"); exit != 0 || strings.Count(out, first) != want {
			t.Errorf("start %d: exit %d, %q; want the line that SE is built %d times", i+1, exit, out, want)
		}
	}
	for _, c := range []struct {
		args, want string
		exit       int
	}{
		{"--help", "usage: se ", 0},
		{"setup --help", "usage: RUNME setup <command>", 0},
		{"setup list", "no SE component installed", 0},
		{"setup repair", "SE is not installed; remedy: RUNME setup install", 2},
		{"setup remove", "SE is not installed; nothing of it is left", 0},
		{"update --dry-run", "", 0}, // this copy is no clone
	} {
		if out, exit := run(c.args); exit != c.exit || !strings.Contains(out, c.want) {
			t.Errorf("RUNME %s: exit %d, %q; want exit %d and %q", c.args, exit, out, c.exit, c.want)
		}
	}
	// RUNME's install, with which its update ends, installs the SE that it built, over another build too. A start of SE
	// installs nothing. A lockfile that does not read stops the install: an update then goes back.
	lock := filepath.Join(home, ".se", "apm.lock")
	if err := os.MkdirAll(filepath.Dir(lock), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		lock, want string
		exit       int
	}{
		{`{"format": "apm-lock/1", "se": "` + releases.This() + `", "components": {}, "files": {}}`, "another build; replaced ", 0},
		{`{`, "RUNME setup repair", 2},
	} {
		if err := os.WriteFile(lock, []byte(c.lock), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, _ := run("--help"); !strings.HasPrefix(out, "usage: se ") {
			t.Errorf("a start of SE with the lockfile %s: %q", c.lock, out)
		}
		if out, exit := run("install"); exit != c.exit || !strings.Contains(out, c.want) {
			t.Errorf("RUNME install with the lockfile %s: exit %d, %q; want exit %d and %q", c.lock, exit, out, c.exit, c.want)
		}
	}
	for _, p := range []string{"runme", "se", "se-hub", "se-hook"} {
		if _, err := os.Stat(filepath.Join(top, ".build", programs.Real{}.File(p))); err != nil {
			t.Errorf("no build of %s: %v", p, err)
		}
	}
}

// Each address in the code that installs SE is one of an official source: SE's own repositories, or the release channel of
// uv or of Node, which the install of obs needs (DEC-U92). All else comes from the package manager of the system, by the names of its packages.
// serves: Q7
func TestInstallSourcesAreOfficial(t *testing.T) {
	address := regexp.MustCompile(`https?://[^\s"'\x60)<>|;]+`)
	official := func(u string) bool {
		return strings.HasPrefix(u, "https://github.com/mb-89/") || u == "https://astral.sh/uv/install.sh" || strings.HasPrefix(u, "https://astral.sh/uv/0.") || strings.HasPrefix(u, "https://nodejs.org/dist/v")
	}
	texts := map[string]string{scriptName: read(t, scriptName)}
	for _, dir := range []string{"install", "runme", "tools"} {
		files, err := filepath.Glob(filepath.Join("..", dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no code in %s: %v", dir, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			texts[f] = string(b)
		}
	}
	found := 0
	for name, text := range texts {
		for _, u := range address.FindAllString(text, -1) {
			if found++; !official(u) {
				t.Errorf("%s takes something from %s, which is no official source", name, u)
			}
		}
	}
	if found == 0 {
		t.Error("no address found: the start file names its own source")
	}
	for _, l := range regexp.MustCompile(`winget install [^\n]*`).FindAllString(texts[scriptName], -1) {
		if !strings.Contains(l, "--source winget") {
			t.Errorf("%q takes any source of winget", l)
		}
	}
}
