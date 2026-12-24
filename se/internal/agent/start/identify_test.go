package start

import (
	"os"
	"strings"
	"testing"
	"time"

	"se/internal/io/files"
	"se/internal/testkit/cost"
)

const (
	home    = "/h"
	install = "/h/.se"
	repo    = "/work/proj"
	readme  = install + "/README.md"
	user    = home + "/.claude/settings.json"
	seLine  = `{"statusLine":{"type":"command","command":"/h/.se/bin/se status --bar"}}`
)

// band gives the files of SE's plugin with the band's module in the config folder cfg (MS1.3 B2), as AB1.1's
// install writes them. Each change is applied over them: a path with "" removes that file.
func band(cfg string, change map[string]string) map[string]string {
	dir := cfg + "/skills/se/"
	out := map[string]string{
		dir + ".claude-plugin/plugin.json": `{"name":"se","version":"1.2.3","types":"./types/index.d.ts"}`,
		dir + "hooks/hooks.json":           `{"hooks":{"SessionStart":[]},"modules":["./register.tsx"]}`,
		dir + "hooks/register.tsx":         "export default function register() {}\n",
	}
	for p, s := range change {
		if s == "" {
			delete(out, dir+p)
			continue
		}
		out[dir+p] = s
	}
	return out
}

// world gives a fake files port with the README of the installed SE and the settings files given (path: text).
func world(t *testing.T, withReadme bool, settings map[string]string) *files.Fake {
	t.Helper()
	f := files.NewFake(files.Rules{Home: home, Install: install, Repo: repo})
	if withReadme {
		if err := f.Seed(readme, []byte("# SE\n")); err != nil {
			t.Fatal(err)
		}
	}
	for p, s := range settings {
		if err := f.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// term is the environment of Claude Code's terminal interface.
func term() map[string]string {
	return map[string]string{"HOME": home, "CLAUDE_CODE_ENTRYPOINT": "cli"}
}

// T10 (MS1.3 B1 to B3): the bar shows where the plugin se with the band's module loads, on a surface that draws it.
func TestWhenTheBarShows(t *testing.T) {
	cfg := home + "/.claude"
	on := band(cfg, nil)
	for _, c := range []struct {
		what    string
		dialect string
		entry   string
		files   map[string]string
		env     map[string]string
		want    bool
	}{
		{"terminal with the band", "claude", "cli", on, nil, true},
		{"cloud session in the app", "claude", "remote", on, nil, true},
		{"VS Code", "claude", "claude-vscode", on, nil, true},
		{"desktop app", "claude", "claude-desktop", on, nil, true},
		{"headless", "claude", "sdk-cli", on, nil, false},
		{"headless from TypeScript", "claude", "sdk-ts", on, nil, false},
		{"no entry point", "claude", "", on, nil, false},
		{"a cloud session in the desktop app", "claude", "remote_desktop", on, nil, true},
		{"a surface SE does not know yet", "claude", "claude-watch", on, nil, true},
		{"no plugin", "claude", "cli", nil, nil, false},
		{"the old status line only", "claude", "cli", map[string]string{user: seLine}, nil, false},
		{"the plugin with no module", "claude", "cli", band(cfg, map[string]string{"hooks/hooks.json": `{"hooks":{}}`}), nil, false},
		{"the module named but missing", "claude", "cli", band(cfg, map[string]string{"hooks/register.tsx": ""}), nil, false},
		{"a broken hooks.json", "claude", "cli", band(cfg, map[string]string{"hooks/hooks.json": `{"modules":`}), nil, false},
		{"no plugin.json", "claude", "cli", band(cfg, map[string]string{".claude-plugin/plugin.json": ""}), nil, false},
		{"another plugin in the folder", "claude", "cli", band(cfg, map[string]string{".claude-plugin/plugin.json": `{"name":"se-try"}`}), nil, false},
		{"a project copy only", "claude", "cli", band(".claude", nil), nil, false},
		{"CLAUDE_CONFIG_DIR", "claude", "cli", band(home+"/cfg", nil), map[string]string{"CLAUDE_CONFIG_DIR": home + "/cfg/"}, true},
		{"CLAUDE_CONFIG_DIR hides ~/.claude", "claude", "cli", on, map[string]string{"CLAUDE_CONFIG_DIR": home + "/cfg"}, false},
	} {
		env := term()
		env["CLAUDE_CODE_ENTRYPOINT"] = c.entry
		for k, v := range c.env {
			env[k] = v
		}
		if got := BarShows(c.dialect, env, world(t, true, c.files)); got != c.want {
			t.Errorf("%s: BarShows = %v; want %v", c.what, got, c.want)
		}
	}
}

// T6: Copilot has no status row SE can fill, whatever its settings say.
func TestCopilotHasNoBar(t *testing.T) {
	if BarShows("copilot", term(), world(t, true, band(home+"/.claude", nil))) {
		t.Error("BarShows(copilot) = true; want false: Copilot has no status band")
	}
}

// T5: with no README in the installed folder, the line names /se:help and no path.
func TestNoReadmeNoPath(t *testing.T) {
	with := Identify("1.2.3", install, world(t, true, nil))
	if !strings.Contains(with.Line, readme) || !strings.Contains(with.Line, "/se:help") || !strings.Contains(with.Line, "SE 1.2.3") {
		t.Errorf("with a README: line %q; want SE 1.2.3, /se:help and %s", with.Line, readme)
	}
	without := Identify("1.2.3", install, world(t, false, nil))
	if strings.Contains(without.Line, "README") || strings.Contains(without.Line, "Documentation") ||
		!strings.Contains(without.Line, "/se:help") || !strings.Contains(without.Line, "SE 1.2.3") {
		t.Errorf("with no README: line %q; want SE 1.2.3 and /se:help, no path", without.Line)
	}
	if !strings.Contains(with.Context, with.Line) || !strings.Contains(with.Context, "first answer") {
		t.Errorf("context %q; want the line and the ask to say it in the first answer", with.Context)
	}
}

// T7: the notice is one line of at most 120 characters; a long install path is cut in the middle.
func TestNoticeIsOneLine(t *testing.T) {
	long := "/h/" + strings.Repeat("deep-folder/", 12) + ".se"
	f := files.NewFake(files.Rules{Home: home, Install: long, Repo: repo})
	if err := f.Seed(long+"/README.md", []byte("# SE\n")); err != nil {
		t.Fatal(err)
	}
	id := Identify("1.2.3", long, f)
	n := id.Notice
	if n == "" || strings.ContainsAny(n, "\r\n") || len([]rune(n)) > 120 {
		t.Errorf("notice %q (%d characters); want one line of 1 to 120 characters", n, len([]rune(n)))
	}
	if !strings.HasPrefix(n, "SE 1.2.3") || !strings.HasSuffix(n, "/.se/README.md") || !strings.Contains(n, "…") {
		t.Errorf("notice %q; want SE 1.2.3 first, the path cut in the middle with …, README.md last", n)
	}
	if !strings.Contains(id.Context, long+"/README.md") {
		t.Errorf("context %q; want the whole path for the agent", id.Context)
	}
	short := Identify("1.2.3", install, world(t, true, nil))
	if short.Notice != short.Line {
		t.Errorf("short notice %q; want the line %q as it is", short.Notice, short.Line)
	}
}

// T8: the bar check and the identity together run within 1 ms on the reference machine (I8).
func TestIdentifyCost(t *testing.T) {
	f := world(t, true, band(home+"/.claude", nil))
	env := term()
	cost.AtMost(t, "bar check and identity", time.Millisecond, func() {
		if !BarShows("claude", env, f) {
			_ = Identify("1.2.3", install, f)
		}
		_ = Identify("1.2.3", install, f)
	})
}

// Story 3: a file outside the steps, such as a glossary, is committed on a work branch: main moves only through se push.
func TestTheAgentCommitsOnAWorkBranch(t *testing.T) {
	b, err := os.ReadFile("../agents/se.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(strings.Fields(string(b)), " "), "Commit on a work branch, never on the default branch") {
		t.Error("the agent file does not name the branch of a commit by hand")
	}
}

// Story 4: in a project that SE does not manage, that project's rules and its habit count. So each rule of the agent file that
// rests on SE's process, its files or its push stands below a heading that names the projects it is for.
func TestARuleOfSEsProjectsIsForThemAlone(t *testing.T) {
	b, err := os.ReadFile("../agents/se.md")
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(b), "You are SE")
	its := []string{"se push", "se test", "se trace", "se check", "se fits", "se note", "se step", "se <step>", "corrections.yaml", "serves:",
		"work branch", "walk SE's process", "next step", "docs/manifest.md", "A requirement "}
	heading := ""
	for _, part := range strings.Split(body, "\n- ") {
		text, next, _ := strings.Cut(part, "\n\n") // the heading of the next section follows the last rule of this one
		text = strings.Join(strings.Fields(text), " ")
		if named := strings.Contains(heading, "SE project") || strings.Contains(heading, "se-flow manages"); !named && !strings.HasPrefix(text, "In an SE project") {
			for _, w := range its {
				if heading != "" && strings.Contains(text, w) {
					t.Errorf("below %q a rule names %q: %s", heading, w, text)
				}
			}
		}
		if next != "" {
			heading = next
		}
	}
	if !strings.Contains(strings.Join(strings.Fields(body), " "), "commit on the branch that is checked out, also when it is the default branch") {
		t.Error("the agent file does not say where a commit stands in a project that is not SE's")
	}
}

// T11: story 1 makes the status bar the sign that SE is there. The agent file asks for an introduction only when the session
// start asks for it, which is where no bar shows (I7).
func TestTheBarIsTheSignOfSEAsStory1Says(t *testing.T) {
	story, err := os.ReadFile("../../../../stories/story-01-first-run.md")
	if err != nil {
		t.Fatal(err)
	}
	if s := string(story); !strings.Contains(s, "The status bar shows that SE is there") || strings.Contains(s, "identifies itself") {
		t.Error("story 1 names another sign than the status bar: compare it with the agent file again")
	}
	b, err := os.ReadFile("../agents/se.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(strings.Fields(string(b)), " "), "Only when the session start asks for it (no status bar there), introduce yourself") {
		t.Error("the agent file has the agent introduce itself where the bar shows")
	}
}

// Q4.b: the first session opens in the folder where the person typed the install line, mostly the home folder. It is no
// repository and it is not empty: the walk of the newcomer got a loose script there, and no project.
func TestTheHomeFolderIsAPlaceForANewProject(t *testing.T) {
	b, err := os.ReadFile("../agents/se.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(strings.Fields(string(b)), " "), "A folder in no Git repository, such as the home folder, counts as an empty folder, also with files in it") {
		t.Error("the agent file does not say what a task in the home folder is")
	}
}

// F8.c, F8.h, story 3: SE gets to the point, explains nothing nobody asked for, and asks only what is the person's to say, last.
func TestTheAgentLeadsWithThePoint(t *testing.T) {
	b, err := os.ReadFile("../agents/se.md")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(string(b)), " ")
	for _, want := range []string{
		"The first sentence of each answer is its point: the answer to the question, the result or the verdict",
		"Explain nothing that the person did not ask for",
		"Short is the answer, not the check",
		"What does not fit, such as a file that differs from what is there, say in one line, always",
		"What you did not check goes there where it changes what the person does now",
		"Where you pass on something that you did not check, always say so",
		"Ask nothing that the person has said, also earlier or in other words, that a file, a record or a look of your own answers, or that you can decide and take back",
		"ask for an example of it: a sample, a sketch or a thing they like",
		"A question stands at the very end",
		"gets its meaning in half a sentence, or goes",
		"Give a link once, and again only when they ask for it",
		"When you need nothing, stop: no word about it",
		"with `--project --why \"<why>\"` after it for the whole project",
	} {
		if n := strings.Count(text, want); n != 1 {
			t.Errorf("the agent file says %q %d times; want once", want, n)
		}
	}
}

// F53.a, F53.e: the line of a bless that sends an item into the work is the word of the person, and it needs no second issue.
func TestTheAgentTakesAForwardedItemOutOfTheBacklog(t *testing.T) {
	b, err := os.ReadFile("../agents/se.md")
	if err != nil {
		t.Fatal(err)
	}
	const want = "The line \"forward to #12: work on F12\" in a bless is the word of the person: take F12 out on the branch of issue 12, with no issue of its own"
	if n := strings.Count(strings.Join(strings.Fields(string(b)), " "), want); n != 1 {
		t.Errorf("the agent file says %q %d times; want once", want, n)
	}
}

// Story 3: SE asks where it lacks something. An example that the agent makes up is no example of the person.
func TestTheAgentAsksForAnExample(t *testing.T) {
	b, err := os.ReadFile("../agents/se.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(strings.Fields(string(b)), " "), "Never make up an example of your own and go on") {
		t.Error("the agent file does not make the agent ask for the example of a requirement")
	}
}

// F8.b, F8.c, F8.e, F8.h, F13.c: SE does its own work and owns its output. Each rule stands once, and the section names no
// agent program, so that another program can take it as it is (Q13).
func TestTheAgentOwnsItsWork(t *testing.T) {
	b, err := os.ReadFile("../agents/se.md")
	if err != nil {
		t.Fatal(err)
	}
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	for _, want := range []string{
		"What you can do with a tool, you do",
		"When work was interrupted, go on with it",
		"Start no session, no worker and no other work that the person did not ask for",
		"say in one or two sentences what happened and why, and not each finding. Repair the cause, and say what you changed",
		"or two rules of the project differ, ask the person before you act on it",
		// These stood there before.
		"`se push` checks the committed work and pushes it to the remote",
		"write nothing that depends on it until the person answers",
		"When the person corrects you, follow it for the rest of the session",
		"Keep a correction of the person at once with `se note",
		"name exactly one thing",
	} {
		if n := strings.Count(flat(string(b)), want); n != 1 {
			t.Errorf("the agent file says %q %d times; want once", want, n)
		}
	}
	for _, heading := range []string{"When you ask, in every project:", "What you say, in every project:"} {
		_, section, _ := strings.Cut(string(b), "\n"+heading+"\n")
		section, _, _ = strings.Cut(section, "\n\n")
		if section == "" {
			t.Fatalf("the agent file has no section %q", heading)
		}
		for _, name := range []string{"Claude", "CLAUDE.md", "Copilot", "AGENTS.md", "Agent tool", "Bash"} {
			if strings.Contains(section, name) {
				t.Errorf("the section %q names %q, which is of one agent program", heading, name)
			}
		}
	}
}
