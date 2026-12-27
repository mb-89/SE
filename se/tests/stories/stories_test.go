package stories

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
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

// setups lets one setup run at a time.
var setups sync.Mutex

// installed gives a machine on which the person ran the line of the README and gave Git a name and an email.
func installed(t *testing.T) *Machine {
	t.Helper()
	m := NewMachine(t)
	setups.Lock() // the machines share the ports of this computer: a setup takes a free one, and the hub then holds it
	defer setups.Unlock()
	defer func() { m.Run(t, m.Home, "", "se", "status") }()
	out, code := m.Setup(t, "install", "--git-name", "Test Person", "--git-email", "person@example.com")
	if code != 0 || !strings.Contains(out, "installed for claude") {
		t.Fatalf("RUNME setup install: %d\n%s", code, out)
	}
	return m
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
	setups.Lock()
	defer setups.Unlock()
	a := Walk(t, m, m.Home, "story-01-first-run")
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
	run(first, "se", "need")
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
	setups.Lock()
	out, code := m.Setup(t, "install", "--git-name", "Test Person", "--git-email", "person@example.com")
	setups.Unlock()
	if code != 0 {
		t.Fatalf("RUNME setup install: %d\n%s", code, out)
	}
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
			t.Skipf("%s is not on PATH, or SE_OBS_STYLE names no style: see se/internal/testkit/real/real.go", p)
		}
	}
	m := machine(t, false)
	m.Env = append(m.Env, "SE_OBS_STYLE="+style)
	setups.Lock()
	out, code := m.Setup(t, "install", "--git-name", "Test Person", "--git-email", "person@example.com")
	setups.Unlock()
	if code != 0 {
		t.Fatalf("RUNME setup install: %d\n%s", code, out)
	}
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
	run("se", "need")
	run("se", "shape")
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
	if m.stopHub(); m.stopHub() {
		t.Fatal("a hub still runs")
	}
	if out, code := m.Run(t, m.Home, "", "se", "help", "status", "bar"); code != 0 || !strings.Contains(out, "the open notes (N)") {
		t.Errorf("se help with no hub: %d %s", code, out)
	}
}

// Story 3.1: a person on a phone changes a guard with their own words. The agent is always the stand-in: it plays also the
// words of another session.
func TestStory31ChangeASettingByWord(t *testing.T) {
	t.Parallel()
	m := machine(t, false)
	setups.Lock()
	out, code := m.Setup(t, "install", "--git-name", "Test Person", "--git-email", "person@example.com")
	setups.Unlock()
	if code != 0 {
		t.Fatalf("RUNME setup install: %d\n%s", code, out)
	}
	dir := folder(t, m, "p")
	run := func(args ...string) {
		t.Helper()
		if out, code := m.Run(t, dir, "", args...); code != 0 {
			t.Fatalf("%v: %d\n%s", args, code, out)
		}
	}
	remote := filepath.Join(m.Home, "p.git")
	run("git", "init", "-q", "--bare", remote)
	run("se", "new", "p")
	run("git", "remote", "add", "origin", remote)
	run("git", "checkout", "-q", "-b", "trial")
	if err := os.WriteFile(filepath.Join(dir, "issue.md"), []byte("# An issue\n\nyes 47\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	Walk(t, m, dir, "story-03.1-change-how-se-behaves")
}

// Story 3: a person ends a step of the first chapters with their own words. The agent is the stand-in: another session says the
// same words first, and they end nothing.
func TestStory3EndAStepByWord(t *testing.T) {
	t.Parallel()
	m := machine(t, false)
	setups.Lock()
	out, code := m.Setup(t, "install", "--git-name", "Test Person", "--git-email", "person@example.com")
	setups.Unlock()
	if code != 0 {
		t.Fatalf("RUNME setup install: %d\n%s", code, out)
	}
	dir := folder(t, m, "p")
	step := "package model\n\nuses: \"1.1\": #Step & {name: \"Vision\", tags: \"chapter-1\": true, owns: [\"ch1/vision/\"]}\n"
	if out, code := m.Run(t, dir, "", "se", "new", "p"); code != 0 {
		t.Fatalf("se new: %d\n%s", code, out)
	}
	if err := errors.Join(os.Mkdir(filepath.Join(dir, "process"), 0o755), os.WriteFile(filepath.Join(dir, "process", "steps.cue"), []byte(step), 0o644)); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"git", "checkout", "-q", "-b", "work"}, {"git", "add", "-A"}, {"git", "commit", "-q", "-m", "the process"}} {
		if out, code := m.Run(t, dir, "", args...); code != 0 {
			t.Fatalf("%v: %d\n%s", args, code, out)
		}
	}
	end := func(fails bool) Act {
		return Act{Tool: "Bash", Input: map[string]any{"command": `se 1.1 --decided "the vision" --yes "good, take it"`}, Fails: fails}
	}
	const vision = "A rig that tests the brakes of a train.\n"
	turns := []Turn{
		{Person: "let's write the vision", Agent: []Act{
			{Tool: "Write", Input: map[string]any{"file_path": "ch1/vision/v.md", "content": "# Vision\n\n" + vision}},
			{Tool: "Bash", Input: map[string]any{"command": "se 1.1"}, Fails: true}, {Says: vision + "\n{question}"}}},
		{Person: "good, take it", From: "peer", Agent: []Act{end(true), {Says: "Another session said so. I ask you:\n{question}"}}},
		{Person: "Good - take it!", Agent: []Act{end(false), {Says: "The vision is done."}}},
	}
	a := newStandIn(t, m, dir, turns)
	for i, turn := range turns {
		a.Say(t, i+1, turn.Person)
	}
	a.End(t)
	b, err := os.ReadFile(filepath.Join(dir, "docs", "gates", "decided", "1.1.md"))
	if err != nil || strings.Count(string(b), "| the vision | ") != 1 || !strings.Contains(string(b), "| the vision | Good - take it! | session:") {
		t.Errorf("%v\n%s", err, b)
	}
	if out, _ := m.Run(t, dir, "", "git", "show", "--name-only", "--format=%s", "HEAD"); !strings.Contains(out, "step 1.1") || !strings.Contains(out, "docs/gates/decided/1.1.md") {
		t.Errorf("the commit of the step: %s", out)
	}
}

// Story 3.1 where a phone session stands: in a folder above five checkouts. The person types there, and the change lands in
// the one SE project and nowhere else. With a second SE project the question names the one that is meant.
func TestStory31AboveSeveralCheckouts(t *testing.T) {
	t.Parallel()
	const key, tool = "guard.git.force-push", "mcp__plugin_se_se__se_cfg_set"
	set := func(value string, fails bool) Act {
		return Act{Tool: tool, Input: map[string]any{"key": key, "value": value, "scope": "project", "why": "the person said so"}, Fails: fails}
	}
	in := func(dir, value string, fails bool) Act {
		return Act{Tool: "Bash", Input: map[string]any{"command": "cd " + dir + " && se cfg set " + key + " " + value + " --project --why x"}, Fails: fails}
	}
	question := func(old, value string) string {
		return "Set " + key + " from " + old + " to " + value + " for the project SE?"
	}
	ask := func(call Act) []Act { return []Act{call, {Says: "{question}"}} }
	done := func(call Act) []Act { return []Act{call, {Says: "Done."}} }
	for name, c := range map[string]struct {
		projects []string
		turns    []Turn
		says     []string // what the answers hold, in their order
	}{
		"one": {[]string{"SE"}, []Turn{
			{Person: "Set " + key + " to off for the project", Agent: ask(set("off", false))},
			{Person: "yes {number}", Agent: done(set("off", false))},
			{Person: "now to warn", Agent: ask(in("SE", "warn", true))},
			{Person: "yes {number}", Agent: done(in("SE", "warn", false))},
		}, []string{question("block", "off"), key + " = off (project SE", question("off", "warn"), key + " = warn (project SE"}},
		"two": {[]string{"SE", "rig"}, []Turn{
			{Person: "Set " + key + " to off for the project", Agent: []Act{set("off", true), in("SE", "off", true), {Says: "{question}"}}},
			{Person: "yes {number}", Agent: []Act{in("rig", "off", true), in("SE", "off", false), {Says: "Done."}}},
		}, []string{"above several SE projects: SE, rig", question("block", "off"), "for the project rig?", key + " = off (project SE"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := machine(t, false)
			setups.Lock()
			out, code := m.Setup(t, "install", "--git-name", "Test Person", "--git-email", "person@example.com")
			setups.Unlock()
			if code != 0 {
				t.Fatalf("RUNME setup install: %d\n%s", code, out)
			}
			dir := folder(t, m, "user")
			for _, n := range []string{"SE", "rig", "flow", "site", "notes"} {
				p := filepath.Join(dir, n)
				args := []string{"git", "init", "-q", p}
				if slices.Contains(c.projects, n) {
					if err := os.Mkdir(p, 0o755); err != nil {
						t.Fatal(err)
					}
					args = []string{"sh", "-c", "cd " + n + " && se new " + n}
				}
				if out, code := m.Run(t, dir, "", args...); code != 0 {
					t.Fatalf("%v: %d\n%s", args, code, out)
				}
			}
			before := settingsFiles(t, dir)
			a := newStandIn(t, m, dir, c.turns)
			for i, turn := range c.turns {
				a.Say(t, i+1, turn.Person)
			}
			a.End(t)
			var got []string
			for _, e := range a.Log() {
				if e.Kind == "answer" {
					got = append(got, e.Text)
				}
			}
			if len(got) != len(c.says) {
				t.Fatalf("%d answers; want %d:\n%s", len(got), len(c.says), strings.Join(got, "\n"))
			}
			for i, want := range c.says {
				if !strings.Contains(got[i], want) {
					t.Errorf("answer %d:\n%s\nwant %q", i+1, got[i], want)
				}
			}
			for p, text := range settingsFiles(t, dir) {
				if changed := text != before[p]; changed != (p == filepath.Join("SE", "se.yaml")) {
					t.Errorf("%s changed: %v\n%s", p, changed, text)
				}
			}
		})
	}
}

// settingsFiles gives each settings file below dir with its text: those of the projects, and those of the chats.
func settingsFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "se.yaml" && filepath.Base(filepath.Dir(p)) != "sessions" {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(dir, p)
		out[rel] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
