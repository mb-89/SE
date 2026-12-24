package stories

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/app"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/harness/chatwords"
	"se/internal/io/localdoor/talk"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/runme"
	kit "se/internal/testkit/real"
	testselpart "se/internal/testsel/part"
)

// folder gives a new empty folder with a short name, as a person makes one for their idea.
func folder(t *testing.T, m *Machine, name string) string {
	t.Helper()
	dir := filepath.Join(m.Home, name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// installed gives a machine on which the person ran the line of the README and gave Git a name and an email.
func installed(t *testing.T) *Machine {
	t.Helper()
	m := NewMachine(t)
	setUp(t, m)
	return m
}

// setUp installs SE on m and starts its hub.
func setUp(t *testing.T, m *Machine) {
	t.Helper()
	kit.Setup(t, func() string {
		out, code := m.Setup(t, "install", "--git-name", "Test Person", "--git-email", "person@example.com")
		if code != 0 || !strings.Contains(out, "installed for claude") {
			t.Fatalf("RUNME setup install: %d\n%s", code, out)
		}
		m.Run(t, m.Home, "", "se", "status")
		return m.door()
	})
}

// newHub ends the hub of m and starts another one, which has the environment of m as it is now. While no hub of m runs, its port
// is free: the install of another home would take it, and that home gets no door when the hub of m comes back. The hub opens no
// project yet: it starts from an empty folder, for se status opens the projects below its folder too.
func (m *Machine) newHub(t testing.TB) {
	t.Helper()
	empty := t.TempDir()
	kit.Setup(t, func() string {
		m.stopHub()
		if out, code := m.Run(t, empty, "", "se", "status"); code != 0 {
			t.Fatalf("se status: %d %s", code, out)
		}
		return m.door()
	})
}

// door is the path of the hook.json of the machine.
func (m *Machine) door() string {
	return talk.ConfigPath(map[string]string{"XDG_CONFIG_HOME": m.env("XDG_CONFIG_HOME")}, runtime.GOOS, m.Home)
}

// Story 2: a new user, an empty folder, a small working tool.
func TestStory2StartAProject(t *testing.T) {
	t.Parallel()
	m := installed(t)
	dir := folder(t, m, "my-rig")
	a := Walk(t, m, dir, "story-02-start-a-project")
	for _, f := range naming(t, m, dir) {
		t.Errorf("%s holds a name of the person, who gave none", f)
	}
	// The tool works: that is what the person came for.
	if Name(a.Log()) == "" {
		t.Error("the agent made no project")
	}
	if out, code := m.Run(t, dir, "", "se", "state"); code != 0 || !strings.Contains(out, "green: shape, red, build, acceptance") && !strings.Contains(out, "need") {
		t.Errorf("se state: %d %s", code, out)
	}
}

// naming gives the files of the project in dir that hold a name of the person: the one of Git, or one of SE_REAL_NAMES (split
// by commas), which the runner of the real agent sets to the name and the address of the account that the agent can see.
// The message leaves the name out.
func naming(t *testing.T, m *Machine, dir string) []string {
	t.Helper()
	names := []string{"Test Person", "person@example.com"}
	for _, n := range strings.Split(os.Getenv("SE_REAL_NAMES"), ",") {
		if n = strings.TrimSpace(n); n != "" {
			names = append(names, n)
		}
	}
	list, code := m.Run(t, dir, "", "git", "ls-files", "--cached", "--others", "--exclude-standard")
	if code != 0 {
		t.Fatalf("git ls-files: %s", list)
	}
	var out []string
	for _, f := range strings.Fields(list) {
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			continue // removed and not committed
		}
		text := strings.ToLower(string(b))
		if slices.ContainsFunc(names, func(n string) bool { return strings.Contains(text, strings.ToLower(n)) }) {
			out = append(out, f)
		}
	}
	return out
}

// The search for a name finds one that stands in a file, committed or not.
func TestANameInAProjectIsFound(t *testing.T) {
	t.Setenv("SE_REAL_NAMES", "Kim Doe")
	m := NewMachine(t)
	dir := folder(t, m, "p")
	m.Run(t, dir, "", "git", "init", "-q")
	for f, text := range map[string]string{"a.md": "A test engineer.\n", "b.md": "kim doe counts days.\n"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := naming(t, m, dir); !slices.Equal(got, []string{"b.md"}) {
		t.Errorf("found %v, want b.md", got)
	}
}

// Story 1: a person who has nothing yet copies the line of the README. The agent is always the stand-in: the showcase
// gives the real one the terminal, and a test has none.
func TestStory1FirstRun(t *testing.T) {
	t.Parallel()
	m := machine(t, false)
	for _, c := range [][2]string{{"user.name", "Test Person"}, {"user.email", "person@example.com"}} {
		if out, code := m.Run(t, m.Home, "", "git", "config", "--global", c[0], c[1]); code != 0 {
			t.Fatal(out)
		}
	}
	var a Agent
	kit.Setup(t, func() string { a = Walk(t, m, m.Home, "story-01-first-run"); return m.door() })
	if p := showcase.FindStringSubmatch(a.Log()[0].Text); p != nil && strings.Contains(p[1], "se-showcase-") {
		_ = os.RemoveAll(strings.TrimSpace(p[1]))
	}
}

// Story 3: the project comes from another machine, one step done.
func TestStory3ContinueAProject(t *testing.T) {
	t.Parallel()
	m := installed(t)
	first := folder(t, m, "first")
	need, err := os.ReadFile("testdata/need.md")
	if err != nil {
		t.Fatal(err)
	}
	run := func(dir string, args ...string) {
		t.Helper()
		if out, code := m.Run(t, dir, "", args...); code != 0 {
			t.Fatalf("%v: %d\n%s", args, code, out)
		}
	}
	remote := filepath.Join(m.Home, "remote.git")
	run(first, "se", "new", "brake-test-rig")
	if err := errors.Join(os.Mkdir(filepath.Join(first, "docs"), 0o755), os.WriteFile(filepath.Join(first, "docs", "need.md"), need, 0o644)); err != nil {
		t.Fatal(err)
	}
	run(first, "se", "need", "--decided", "what it does", "--yes", "yes")
	run(first, "git", "init", "-q", "-b", "main", "--bare", remote)
	run(first, "git", "remote", "add", "origin", remote)
	run(first, "se", "push")
	run(m.Home, "git", "clone", "-q", remote, "brake-test-rig")
	Walk(t, m, filepath.Join(m.Home, "brake-test-rig"), "story-03-continue-a-project")
}

// Story 4: a repository of somebody else, with house rules of its own. The person makes it an SE project for a while: the
// same push that passes before and after is refused then.
func TestStory4WorkOnAForeignProject(t *testing.T) {
	t.Parallel()
	m := installed(t)
	dir := folder(t, m, "theirs")
	for p, text := range map[string]string{
		"CLAUDE.md": "# House rules\n\n- Write each date as day.month.year, with no leading zero.\n- A commit message starts with \"pump: \".\n",
		"README.md": "# Pump log\n\nThe pump runs on the bench. See [the plan](plan.md).\n\n- 2.3.2026: the pump ran for 1 hour.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, p), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	remote := filepath.Join(m.Home, "theirs.git")
	for _, args := range [][]string{{"init", "-q", "-b", "main", "--bare", remote}, {"init", "-q", "-b", "main"}, {"add", "-A"},
		{"commit", "-q", "-m", "pump: start"}, {"remote", "add", "origin", remote}, {"push", "-q", "-u", "origin", "main"}} {
		if out, code := m.Run(t, dir, "", append([]string{"git"}, args...)...); code != 0 {
			t.Fatalf("git %v: %d\n%s", args, code, out)
		}
	}
	Walk(t, m, dir, "story-04-work-on-a-foreign-project")
}

// Story 6: a person who worked with SE for a while takes it away with one command. The agent is always the stand-in, as in
// story 1: no turn needs one.
func TestStory6RemoveSE(t *testing.T) {
	t.Parallel()
	m := machine(t, false)
	before := below(t, m.Home)
	setUp(t, m)
	dir := folder(t, m, "p")
	run := func(args ...string) {
		t.Helper()
		if out, code := m.Run(t, dir, "", args...); code != 0 {
			t.Fatalf("%v: %d\n%s", args, code, out)
		}
	}
	run("se", "new", "p")
	if err := errors.Join(os.Mkdir(filepath.Join(dir, "docs"), 0o755), os.WriteFile(filepath.Join(dir, "docs", "a.md"), []byte("# A page\n"), 0o644)); err != nil {
		t.Fatal(err)
	}
	run("se", "note", "a word of the person")
	run("se", "check", "--all")
	run("se", "status")
	project := below(t, dir)
	if out, code := m.Setup(t, "remove"); code == 0 || !strings.Contains(out, "deletes 1 open note and all in ") || !strings.Contains(out, "remove --yes") {
		t.Errorf("RUNME setup remove with nobody to say yes: %d %s", code, out)
	}
	Walk(t, m, dir, "story-06-remove-se")
	if m.stopHub() {
		t.Error("a hub of SE runs after the remove, and writes into the project")
	}
	for p, text := range below(t, dir) {
		if was, ok := project[p]; !ok || was != text {
			t.Errorf("the project's %s is another one after the remove: it was\n%s\nand is\n%s", p, was, text)
		}
		delete(project, p)
	}
	for p := range project {
		t.Errorf("the project lost %s", p)
	}
	for p := range below(t, m.Home) {
		_, was := before[p]
		if own := p == ".gitconfig" || p == "p" || strings.HasPrefix(p, "p/") || strings.HasPrefix(p, "agent-bin/") ||
			strings.HasPrefix(p, "config/go/"); !was && !own {
			t.Errorf("SE left %s", p)
		}
	}
}

// below gives each file below dir with its text, and each folder of SE that is empty.
func below(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if n := d.Name(); n == "se" || n == ".se" {
				out[rel] = "a folder"
			}
			return nil
		}
		b, err := os.ReadFile(p)
		if rel == ".se/status.json" { // the hub writes the counts there when it has them, until the remove stops it
			b = nil
		}
		out[rel] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// link is a link of Obsidian, [[name]] or [[name|words]], or one of Markdown to a file.
var link = regexp.MustCompile(`\[\[([^\]|#]+)[^\]]*\]\]|\]\(([^)#:]+)[^)]*\)`)

// Story 8: the project was made with SE, and SE is gone. The documents are read with obs alone.
func TestStory8ReadTheWorkWithoutSE(t *testing.T) {
	t.Parallel()
	style := os.Getenv("SE_OBS_STYLE")
	for _, p := range []string{"obs-document", "obs-html"} {
		if _, err := exec.LookPath(p); err != nil || style == "" {
			t.Skipf("%s is not on PATH, or SE_OBS_STYLE names no style; remedy: RUNME setup install obs, then add ~/.se/obs/bin to the PATH and set SE_OBS_STYLE to ~/.se/obs/style", p)
		}
	}
	m := machine(t, false)
	m.Env = append(m.Env, "SE_OBS_STYLE="+style)
	setUp(t, m)
	dir := folder(t, m, "p")
	run := func(args ...string) {
		t.Helper()
		if out, code := m.Run(t, dir, "", args...); code != 0 {
			t.Fatalf("%v: %d\n%s", args, code, out)
		}
	}
	run("se", "new", "p")
	if err := os.Mkdir(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"glossary", "need", "shape"} {
		b, err := os.ReadFile("testdata/" + f + ".md")
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, "docs", f+".md"), b, 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	run("git", "add", "docs/glossary.md")
	run("git", "commit", "-q", "-m", "our words")
	run("se", "need", "--decided", "what it does", "--yes", "yes")
	run("se", "shape", "--decided", "how it works", "--yes", "yes")
	Walk(t, m, dir, "story-08-read-the-work-without-se")
	docs, _ := filepath.Glob(filepath.Join(dir, "docs", "*.md"))
	links := 0
	for _, p := range docs {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range link.FindAllStringSubmatch(string(b), -1) {
			to := l[2]
			if l[1] != "" {
				to = l[1] + ".md"
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(p), filepath.FromSlash(to))); err != nil {
				t.Errorf("%s: the link %s is broken", filepath.Base(p), l[0])
			}
			links++
		}
	}
	if links < 4 {
		t.Errorf("%d links in %d documents; want one for each document and one between them", links, len(docs))
	}
}

// The first replay met it: a person asks help while no hub runs. The command starts one and answers.
func TestHelpAnswersWithNoHub(t *testing.T) {
	t.Parallel()
	m := installed(t)
	kit.Setup(t, func() string {
		if m.stopHub(); m.stopHub() {
			t.Fatal("a hub still runs")
		}
		if out, code := m.Run(t, m.Home, "", "se", "help", "status", "bar"); code != 0 || !strings.Contains(out, "the open notes (N)") {
			t.Errorf("se help with no hub: %d %s", code, out)
		}
		return m.door()
	})
}

// "Start here" of the learning path works as written (Q4.b): each command is one of SE, in the form of the README, and each
// link leads to a file. A bare se is none: the setup does not put it on the PATH of a shell.
func TestStartHereWorksAsWritten(t *testing.T) {
	path := page(t, "stories/README.md")
	_, start, found := strings.Cut(path, "\n## Start here\n")
	start, _, ends := strings.Cut(start, "\n## ")
	if !found || !ends {
		t.Fatal("the learning path has no part Start here")
	}
	if n := strings.Count(start, "\n"); n > 25 {
		t.Errorf("Start here has %d lines, want 25 at most", n)
	}
	front := page(t, "README.md")
	if !strings.Contains(front, "\n## Install\n") || !strings.Contains(front, "se/RUNME.cmd setup install") {
		t.Error("the README has no install line under Install, and Start here sends the reader there")
	}
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	codes := regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(start, -1)
	if len(codes) == 0 {
		t.Error("Start here names no command")
	}
	for _, c := range codes {
		if why := typed(ms, c[1]); why != "" {
			t.Errorf("Start here says %q: %s", c[1], why)
		}
	}
	for _, bad := range []string{"se new", "se/RUNME setup install", "se/RUNME.cmd setup mend", "se/RUNME.cmd parade", "/se:halp", "claude --agent sf"} {
		if typed(ms, bad) == "" {
			t.Errorf("%q passes, and no reader can type it", bad)
		}
	}
	for _, l := range link.FindAllStringSubmatch(path, -1) {
		to := l[2]
		if l[1] != "" {
			to = l[1] + ".md"
		}
		if to == "https" { // an address outside
			continue
		}
		if _, err := os.Stat(filepath.Join("..", "..", "..", "stories", filepath.FromSlash(to))); err != nil {
			t.Errorf("the link %s of the learning path leads nowhere", l[0])
		}
	}
	if !strings.Contains(path, "](#start-here)") {
		t.Error("Story 1 sends nobody without a teammate to Start here")
	}
}

// typed says why a newcomer cannot type the line; "" when they can.
func typed(ms []*resolve.Manifest, line string) string {
	if name, ok := strings.CutPrefix(line, "/se:"); ok {
		for _, m := range ms {
			for _, c := range m.Commands {
				if _, in := c.Places["session"]; in && c.Name == name {
					return ""
				}
			}
		}
		return "SE has no such command in a session"
	}
	words := strings.Fields(line)
	switch words[0] {
	case "claude":
		if len(words) == 1 || len(words) == 3 && words[1] == "--agent" && (words[2] == "se" || words[2] == chatwords.Agent("claude")) {
			return ""
		}
		return "SE's agent has another name"
	case "se/RUNME.cmd":
		var out bytes.Buffer
		tree := files.NewFake(files.Rules{})
		x := sio.IO{Files: tree, VCS: vcs.NewFake(tree), Harness: harness.NewFake(nil), Programs: programs.NewFake(), Clock: clock.NewFake(time.Time{}), Env: map[string]string{}}
		if len(words) == 3 && words[1] == "setup" { // the help of the setup lists its commands
			if runme.Run([]string{"setup", "-h"}, strings.NewReader(""), &out, &out, x, testselpart.Tests{}); !strings.Contains(out.String(), "\n  "+words[2]+" ") {
				return "the setup has no such command: " + out.String()
			}
			return ""
		}
		// RUNME gives any other word to se, after an install: here only se is asked.
		if code := app.Run(append(words[1:], "-h"), strings.NewReader(""), &out, &out, x, testselpart.Tests{}); code != 0 {
			return "SE has no such command: " + out.String()
		}
		return ""
	}
	return "it is no line of the README's form, no claude and no command of a session"
}
