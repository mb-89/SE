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

// T10: the bar shows only where I9 says.
func TestWhenTheBarShows(t *testing.T) {
	other := `{"statusLine":{"type":"command","command":"~/bin/my-line.sh"}}`
	for _, c := range []struct {
		what     string
		dialect  string
		entry    string
		settings map[string]string
		env      map[string]string
		want     bool
	}{
		{"terminal with SE's status line", "claude", "cli", map[string]string{user: seLine}, nil, true},
		{"se.exe on Windows", "claude", "cli", map[string]string{user: `{"statusLine":{"type":"command","command":"C:\\Users\\p\\.se\\bin\\se.exe status --bar"}}`}, nil, true},
		{"cloud session in the app", "claude", "remote", map[string]string{user: seLine}, nil, false},
		{"headless", "claude", "sdk-cli", map[string]string{user: seLine}, nil, false},
		{"VS Code", "claude", "claude-vscode", map[string]string{user: seLine}, nil, false},
		{"desktop app", "claude", "claude-desktop", map[string]string{user: seLine}, nil, false},
		{"no entry point", "claude", "", map[string]string{user: seLine}, nil, false},
		{"no status line", "claude", "cli", map[string]string{user: `{"hooks":{}}`}, nil, false},
		{"no settings at all", "claude", "cli", nil, nil, false},
		{"another program's status line", "claude", "cli", map[string]string{user: other}, nil, false},
		{"a program named like se", "claude", "cli", map[string]string{user: `{"statusLine":{"type":"command","command":"/bin/sed -n 1p x"}}`}, nil, false},
		{"project line over the user's", "claude", "cli", map[string]string{user: seLine, ".claude/settings.json": other}, nil, false},
		{"project SE line over another user line", "claude", "cli", map[string]string{user: other, ".claude/settings.json": seLine}, nil, true},
		{"local over project", "claude", "cli", map[string]string{".claude/settings.json": seLine, ".claude/settings.local.json": other}, nil, false},
		{"a broken settings file counts as none", "claude", "cli", map[string]string{".claude/settings.local.json": `{"statusLine":`, user: seLine}, nil, true},
		{"a broken file with the only line", "claude", "cli", map[string]string{user: `{"statusLine":{`}, nil, false},
		{"CLAUDE_CONFIG_DIR", "claude", "cli", map[string]string{home + "/cfg/settings.json": seLine}, map[string]string{"CLAUDE_CONFIG_DIR": home + "/cfg"}, true},
		{"CLAUDE_CONFIG_DIR hides ~/.claude", "claude", "cli", map[string]string{user: seLine}, map[string]string{"CLAUDE_CONFIG_DIR": home + "/cfg"}, false},
	} {
		env := term()
		env["CLAUDE_CODE_ENTRYPOINT"] = c.entry
		for k, v := range c.env {
			env[k] = v
		}
		if got := BarShows(c.dialect, env, world(t, true, c.settings)); got != c.want {
			t.Errorf("%s: BarShows = %v; want %v", c.what, got, c.want)
		}
	}
}

// T6: Copilot has no status row SE can fill, whatever its settings say.
func TestCopilotHasNoBar(t *testing.T) {
	if BarShows("copilot", term(), world(t, true, map[string]string{user: seLine})) {
		t.Error("BarShows(copilot) = true; want false: Copilot has no status row")
	}
}

// T5: with no README in the installed folder, the line names /se:help and no path.
func TestNoReadmeNoPath(t *testing.T) {
	with := Identify("7.2.0", install, world(t, true, nil))
	if !strings.Contains(with.Line, readme) || !strings.Contains(with.Line, "/se:help") || !strings.Contains(with.Line, "SE 7.2.0") {
		t.Errorf("with a README: line %q; want SE 7.2.0, /se:help and %s", with.Line, readme)
	}
	without := Identify("7.2.0", install, world(t, false, nil))
	if strings.Contains(without.Line, "README") || strings.Contains(without.Line, "Documentation") ||
		!strings.Contains(without.Line, "/se:help") || !strings.Contains(without.Line, "SE 7.2.0") {
		t.Errorf("with no README: line %q; want SE 7.2.0 and /se:help, no path", without.Line)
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
	id := Identify("7.2.0", long, f)
	n := id.Notice
	if n == "" || strings.ContainsAny(n, "\r\n") || len([]rune(n)) > 120 {
		t.Errorf("notice %q (%d characters); want one line of 1 to 120 characters", n, len([]rune(n)))
	}
	if !strings.HasPrefix(n, "SE 7.2.0") || !strings.HasSuffix(n, "/.se/README.md") || !strings.Contains(n, "…") {
		t.Errorf("notice %q; want SE 7.2.0 first, the path cut in the middle with …, README.md last", n)
	}
	if !strings.Contains(id.Context, long+"/README.md") {
		t.Errorf("context %q; want the whole path for the agent", id.Context)
	}
	short := Identify("7.2.0", install, world(t, true, nil))
	if short.Notice != short.Line {
		t.Errorf("short notice %q; want the line %q as it is", short.Notice, short.Line)
	}
}

// T8: the bar check and the identity together run within 1 ms on the reference machine (I8).
func TestIdentifyCost(t *testing.T) {
	f := world(t, true, map[string]string{user: seLine})
	env := term()
	cost.AtMost(t, "bar check and identity", time.Millisecond, func() {
		if !BarShows("claude", env, f) {
			_ = Identify("7.2.0", install, f)
		}
		_ = Identify("7.2.0", install, f)
	})
}

// T11: the agent file asks for the identity only when the session start asks for it (I7).
func TestAgentFileAsksOnlyWhenTold(t *testing.T) {
	b, err := os.ReadFile("../../install/release/agents/se.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.Contains(l, "first answer, say that you are SE") {
			t.Errorf("agent file line %q; want the identity only when the session start asks for it", l)
		}
	}
	if !strings.Contains(string(b), "when the session start asks") {
		t.Error("agent file has no line that says the identity when the session start asks for it")
	}
}
