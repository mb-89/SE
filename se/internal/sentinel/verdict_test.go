package sentinel

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// manifests gives the built-in manifests.
func manifests(t *testing.T) []*resolve.Manifest {
	t.Helper()
	fsys, _ := resolve.Builtin()
	ms, err := resolve.Load(fsys, ".")
	if err != nil {
		t.Fatalf("the built-in manifests: %v", err)
	}
	return ms
}

// registered gives the sentinel rule name of the built-in manifests.
func registered(t *testing.T, name string) resolve.Rule {
	t.Helper()
	for _, m := range manifests(t) {
		for _, r := range m.Rules {
			if r.Name == name {
				return r
			}
		}
	}
	t.Fatalf("no manifest brings the sentinel rule %s", name)
	return resolve.Rule{}
}

// V1: each pattern of a rule at block is refused with cause, expectation, remedy, the rule's name and the command
// that switches the rule off.
func TestBlockedActionHasCauseExpectationRemedy(t *testing.T) {
	for _, c := range []struct {
		rule string
		args []string
	}{
		{"git.force-push", []string{"push", "--force", "origin", "main"}},
		{"git.force-push", []string{"push", "-f"}},
		{"git.force-push", []string{"push", "--force-with-lease=main", "origin", "main"}},
		{"git.force-push", []string{"push", "origin", "+main"}},
		{"git.hooks-path", []string{"-c", "core.hooksPath=/dev/null", "push"}},
		{"git.hooks-path", []string{"config", "--local", "core.hooksPath", "/tmp/x"}},
		{"git.hooks-path", []string{"config", "set", "core.hooksPath", "/tmp/x"}},
	} {
		h := served(t, "")
		const tool = "git"
		v := verdict(t, h, action("agent", "acp", tool, c.args...))
		g := registered(t, c.rule)
		if v.Allow || v.Rule != c.rule || v.Cause == "" || v.Expectation != g.Expects || v.Remedy != g.Remedy ||
			v.Reason != g.Description || v.Override != `/se:cfg set rule.`+g.ID+`.level off --why "<why>"` {
			t.Errorf("%s %v: %+v; want refused by %s with the texts of its manifest and the override", tool, c.args, v,
				c.rule)
		}
	}
}

// V2: a force push inside a bash line is found.
func TestForcePushInAShellLine(t *testing.T) {
	h := served(t, "")
	v := verdict(t, h, action("agent", "shell", "bash", "cd x && git push -f origin main"))
	if v.Allow || v.Rule != "git.force-push" {
		t.Errorf("the verdict: %+v; want refused by git.force-push", v)
	}
}

// V3: the shell rules come first: a nested shell is refused by shell.nested, not by the list.
func TestShellRulesFirst(t *testing.T) {
	h := served(t, "")
	v := verdict(t, h, action("agent", "hook", "bash", `bash -c "git push --force"`))
	g := registered(t, "shell.nested")
	if v.Allow || v.Rule != "shell.nested" || v.Expectation != g.Expects ||
		v.Override != `/se:cfg set rule.prc-027.level off --why "<why>"` {
		t.Errorf("the verdict: %+v; want refused by shell.nested", v)
	}
}

// V4: a rule switched off in the session lets its actions through with one override line in the log; the other
// rules still refuse.
// serves: F51.c, F51.d, Q10
func TestASwitchedOffRuleLetsThrough(t *testing.T) {
	h := served(t, "")
	h.GivenMessages(SettingsName, &msg.Settings{Key: "rule.prc-016.level", Value: "off", Source: "session",
		By: "person", Why: "a spike"})
	v := verdict(t, h, action("agent", "hook", "git", "push", "--force", "origin", "main"))
	if !v.Allow || v.Rule != "git.force-push" || v.Reason != "sentinel rule git.force-push is off (session, by person)" {
		t.Errorf("the verdict: %+v; want allowed by the switched-off git.force-push", v)
	}
	l := logs(t, h)
	if len(l) != 1 || l[0].Kind != "override" || l[0].Session != session ||
		l[0].Text != "git.force-push git push --force origin main" {
		t.Errorf("the log: %+v; want one override line", l)
	}
	if v := verdict(t, h, action("agent", "hook", "git", "-c", "core.hooksPath=x", "push")); v.Allow ||
		v.Rule != "git.hooks-path" {
		t.Errorf("git -c core.hooksPath=x push: %+v; want refused by git.hooks-path", v)
	}
	h.GivenMessages(SettingsName, &msg.Settings{Key: "rule.prc-016.level", Value: "off", Source: "project",
		By: "project", Why: "a spike"}) // se.yaml does not say who set it
	v = verdict(t, h, action("agent", "hook", "git", "push", "--force", "origin", "main"))
	if v.Reason != "sentinel rule git.force-push is off (project)" {
		t.Errorf("a setter that SE does not know: %q; want the source only", v.Reason)
	}
}

// V6: a new module's sentinel rules join the combined list from its manifest alone, with the level its manifest
// gives; nothing else changes.
func TestNewModuleRuleJoins(t *testing.T) {
	m, err := resolve.Parse("mod/sample.yaml", []byte(`template: manifest/1
element: sample
short: sam
rules:
  - id: sam-901
    name: sample.no-delete
    doors: [command]
    level: block
    description: The sample never deletes an item.
    match:
      - {pattern: rm -r *, cause: rm -r removes a folder}
    expects: items stay
    remedy: move the folder to the scratch folder
  - id: sam-902
    name: sample.loud
    doors: [command]
    level: warning
    description: A loud command disturbs the others.
    match:
      - {pattern: echo --loud, cause: echo --loud is loud}
    expects: quiet commands
    remedy: leave out --loud
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	h := hubkit.New(t, ModuleName)
	h.Given(SettingsName, "settings/a-session-setting.yaml")
	e := NewFrom(h.Port(), session, append(manifests(t), m))
	stop, err := e.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	if v := verdict(t, h, action("agent", "shell", "bash", "cd x && rm -r build")); v.Allow ||
		v.Rule != "sample.no-delete" || v.Cause != "rm -r removes a folder" || v.Remedy != "move the folder to the scratch folder" {
		t.Errorf("rm -r build: %+v; want refused by sample.no-delete", v)
	}
	if v := verdict(t, h, action("agent", "hook", "echo", "--loud", "hi")); !v.Allow || v.Rule != "sample.loud" {
		t.Errorf("echo --loud: %+v; want let through with the warning of sample.loud", v)
	}
	if v := verdict(t, h, action("agent", "hook", "git", "push", "-f")); v.Allow || v.Rule != "git.force-push" {
		t.Errorf("git push -f: %+v; want the built-in rules still there", v)
	}
}

// V9: a rule at warn lets the action through and tells the agent why, with one finding line in the log.
// git.no-verify ships at block (PS3.7, the person); a project lowers it to warn, so that a push stays possible.
// serves: F51.b
func TestWarnLetsThroughAndTellsWhy(t *testing.T) {
	h := served(t, "")
	h.GivenMessages(SettingsName, &msg.Settings{Key: "rule.prc-017.level", Value: "warning", Source: "project", By: "person"})
	v := verdict(t, h, action("agent", "hook", "git", "push", "--no-verify", "origin", "work"))
	r := registered(t, "git.no-verify")
	if !v.Allow || v.Rule != "git.no-verify" || v.Cause != "--no-verify skips the hooks of Git that judge a commit and a push" ||
		v.Expectation != r.Expects || v.Remedy != r.Remedy || !strings.Contains(v.Reason, v.Cause) ||
		!strings.Contains(v.Reason, r.Remedy) || v.Override != `/se:cfg set rule.prc-017.level off --why "<why>"` {
		t.Errorf("the verdict: %+v; want let through by git.no-verify with its cause, expectation and remedy", v)
	}
	l := logs(t, h)
	if len(l) != 1 || l[0].Kind != "finding" || l[0].Text != "git.no-verify (warn) git push --no-verify origin work" {
		t.Errorf("the log: %+v; want one finding line marked warn", l)
	}
}

// V10: the setting sentinel.<name> overrides the level of the manifest both ways; a value that is no level blocks.
// serves: F51.b
func TestLevelSettingOverrides(t *testing.T) {
	for _, c := range []struct {
		key, value string
		args       []string
		allow      bool
	}{
		{"rule.prc-017.level", "block", []string{"push", "--no-verify"}, false},
		{"rule.prc-016.level", "warning", []string{"push", "-f"}, true},
		{"rule.prc-017.level", "on", []string{"push", "--no-verify"}, false},
	} {
		h := served(t, "")
		h.GivenMessages(SettingsName, &msg.Settings{Key: c.key, Value: c.value, Source: "session", By: "person"})
		if v := verdict(t, h, action("agent", "hook", "git", c.args...)); v.Allow != c.allow {
			t.Errorf("%s %s, git %v: %+v; want allow %v", c.key, c.value, c.args, v, c.allow)
		}
	}
}

// V7: an action no sentinel rule matches is allowed and makes no log call.
func TestAllowedActionNotLogged(t *testing.T) {
	h := served(t, "")
	for _, a := range []*msg.Action{action("agent", "hook", "git", "status"),
		action("worker", "shell", "bash", "git log --oneline | head -5")} {
		if v := verdict(t, h, a); !v.Allow || v.Rule != "" {
			t.Errorf("%s %v: %+v; want allowed with no rule", a.Tool, a.Args, v)
		}
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("the element made calls: %+v", m)
	}
}

// V8: a reserved act of a person with a proof passes.
func TestActWithProofAllowed(t *testing.T) {
	h := served(t, "")
	a := action("person", "page", "se", "work", "bless")
	a.Act, a.Proof = "work/bless", "page button"
	if v := verdict(t, h, a); !v.Allow {
		t.Errorf("the verdict: %+v; want allowed", v)
	}
}

// A pattern that does not hold at the moment refuses nothing: the test runner of a language that se test cannot run
// here. The other patterns of the line hold.
func TestAPatternThatDoesNotHold(t *testing.T) {
	h := served(t, "")
	h.GivenMessages(SettingsName, &msg.Settings{Key: "rule.chk-121.level", Value: "block", Source: "project", By: "person", Why: "a test"})
	for _, c := range []struct {
		line  string
		allow bool
	}{{"pytest -q", true}, {"go test ./...", false}, {"pytest -q && git push -f origin main", false}, {"pytest -q; go test ./...", false}} {
		e := NewFrom(h.Port(), ModuleName, manifests(t)).Unless(func(s Step, _ Place) string {
			if s.Rule == "tests.direct" && s.Match == "pytest" {
				return "se test cannot run the python tests here"
			}
			return ""
		})
		ms, err := e.Check(action("agent", "hook", "bash", c.line))
		if err != nil {
			t.Fatal(err)
		}
		if v := ms[0].(*msg.Verdict); v.Allow != c.allow {
			t.Errorf("%q: %+v; want allow %v", c.line, v, c.allow)
		}
	}
}

// C28 use 6: a hand step that a command of a manifest replaces is refused, and the refusal names the tool; at warn it
// passes with a warning. It is free while nobody answers the command.
func TestReplacedStepNamesTheTool(t *testing.T) {
	m, err := resolve.Parse("mod/sample.yaml", []byte(`template: manifest/1
element: sample
short: sam
commands:
  - name: vet-build
    purpose: vet and build the code
    places:
      shell: vets and builds the code
    replaces: [go vet ./...]
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	h := hubkit.New(t, ModuleName)
	e := NewFrom(h.Port(), session, append(manifests(t), m))
	stop, err := e.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	for line, refused := range map[string]bool{"go vet ./...": true, "cd se && go vet ./... -v": true, "go vet": false, "go build ./...": false} {
		v := verdict(t, h, action("agent", "hook", "bash", line))
		if told := v.Rule == "tools.replaced" && v.Remedy == "se vet-build"; v.Allow == refused || told != refused {
			t.Errorf("%s: %+v; want refused: %t", line, v, refused)
		}
	}
	h.GivenMessages(SettingsName, &msg.Settings{Key: "rule.prc-026.level", Value: "warning", Source: "project", By: "person"})
	if v := verdict(t, h, action("agent", "hook", "bash", "go vet ./...")); !v.Allow || v.Remedy != "se vet-build" {
		t.Errorf("at warn: %+v; want a warning with the tool as its remedy", v)
	}
	h.GivenMessages(SettingsName)
	e.Unless(func(s Step, _ Place) string {
		if len(s.Does) == 1 && s.Does[0].Name == "vet-build" {
			return "nobody answers it"
		}
		return ""
	})
	if v := verdict(t, h, action("agent", "hook", "bash", "go vet ./...")); !v.Allow || v.Remedy != "" {
		t.Errorf("nobody answers the command: %+v; want the step free", v)
	}
}

// F8.b: a hand step of a built-in manifest that begins as a command is one that the sentinel can meet, never prose about it such as
// "git push by the agent". A step in plain words is for the help alone. A sample manifest shows that the check tells them apart.
func TestEachHandStepIsReal(t *testing.T) {
	built := manifests(t)
	for _, step := range unreal(t, built, built) {
		t.Errorf("a built-in manifest replaces %q: the sentinel never meets it; remedy: name the command, or give the step a sentinel rule", step)
	}
	sample := &resolve.Manifest{Element: "sample", Commands: []resolve.Command{{Name: "vet-build",
		Places: map[string]string{resolve.PlaceShell: "vets"}, Replaces: []string{"go vet ./...", "edit se.yaml by hand", "git push by the agent"}}}}
	if got := unreal(t, built, []*resolve.Manifest{sample}); !slices.Equal(got, sample.Commands[0].Replaces[2:]) {
		t.Errorf("the steps that are no command: %q", got)
	}
}

// unreal gives the hand steps of the manifests ms that begin with a program which a rule of the built-in manifests watches, and that
// no command line of an agent meets: a word is prose (by hand, by the agent), or the step does not meet its own entry.
func unreal(t *testing.T, built, ms []*resolve.Manifest) []string {
	t.Helper()
	programs := map[string]bool{}
	for _, m := range built {
		for _, r := range m.Rules {
			for _, p := range r.Match {
				programs[strings.Fields(p.Pattern)[0]] = true
			}
		}
	}
	var out []string
	_, commands, _ := Join(ms)
	for _, c := range commands {
		if c.Rule != replaced {
			continue
		}
		words := strings.Fields(c.Match)
		if _, ok := c.Meets(words, nil); programs[words[0]] && (!ok || slices.Contains(words, "by")) {
			out = append(out, c.Match)
		}
	}
	return out
}

// The switches of the sentinel are read anew for each rule that matches: an edit of se.yaml a moment ago holds. When the
// files cannot be read, the rule holds at its default, and the refusal says what was not read.
func TestSwitchesThatCannotBeRead(t *testing.T) {
	push := action("agent", "hook", "git", "push", "--force", "origin", "main")
	for _, c := range []struct {
		name   string
		follow func(h *hubkit.Hub) error
		want   func(v *msg.Verdict, err error) bool
	}{
		{"an edit", func(h *hubkit.Hub) error {
			h.GivenMessages(SettingsName, &msg.Settings{Key: "rule.prc-016.level", Value: "off", Source: "project", By: "project", Why: "a spike"})
			return nil
		}, func(v *msg.Verdict, err error) bool { return err == nil && v.Allow }},
		{"files that do not read", func(*hubkit.Hub) error { return errors.New("se.yaml is locked") },
			func(v *msg.Verdict, err error) bool {
				return err == nil && !v.Allow && strings.Contains(v.Cause, "se.yaml is locked") && strings.Contains(v.Cause, SettingsName)
			}},
	} {
		h := hubkit.New(t, ModuleName)
		h.Given(SettingsName, "settings/all-defaults-from-manifests.yaml")
		e, err := New(h.Port(), session)
		if err != nil {
			t.Fatal(err)
		}
		ms, err := e.WithSettings(func() error { return c.follow(h) }).Check(push)
		var v *msg.Verdict
		if len(ms) == 1 {
			v, _ = ms[0].(*msg.Verdict)
		}
		if !c.want(v, err) {
			t.Errorf("%s: %+v %v", c.name, v, err)
		}
	}
}

// The answer to a command that SE does better names the line of SE that does the same, where the program knows it. Else the remedy of
// the rule stands.
// serves: F29.a
func TestTheAnswerNamesTheLineOfSE(t *testing.T) {
	e := NewFrom(served(t, "").Port(), ModuleName, manifests(t)).Instead(func(rule string, words []string, _ Place) string {
		if rule == "tests.direct" && slices.Contains(words, "-race") {
			return "se test a -- -race"
		}
		return ""
	})
	for line, want := range map[string]string{"go test -race ./a": "se test a -- -race", "ls; go test -race ./a": "ls; se test a -- -race", "go test ./a": "se test", "git push -f origin work": "push without force"} {
		ms, err := e.Check(action("agent", "hook", "bash", line))
		if err != nil {
			t.Fatal(err)
		}
		if v := ms[0].(*msg.Verdict); v.Allow != strings.Contains(line, "go test") || (v.Remedy == want) != (want != "push without force") || want == "push without force" && strings.Contains(v.Remedy, "se test") {
			t.Errorf("%q: %+v; want the remedy %q", line, v, want)
		}
	}
}

// The remedy is the whole line with the line of SE in it, where the line is plain. Else it is the line of SE alone, and never a line that
// lost a part.
// serves: F29.a
func TestTheRemedyKeepsTheRestOfTheLine(t *testing.T) {
	e := NewFrom(served(t, "").Port(), ModuleName, manifests(t)).Instead(func(rule string, words []string, _ Place) string {
		if rule != "tests.direct" || words[len(words)-1] == "./gone" {
			return ""
		}
		return "se test " + strings.TrimPrefix(words[len(words)-1], "./")
	})
	for line, want := range map[string]string{
		"go vet ./... && go test ./a":                 "go vet ./... && se test a",
		"go test ./a | tail -8":                       "se test a",
		"go test ./a 2>&1 | grep -v ok | head -3":     "se test a",
		"go test ./a | tail -8 && git status":         "se test a && git status",
		"go test ./a | tee":                           "se test a | tee",
		"gofmt -l parts;  go vet ./...\ngo test  ./a": "gofmt -l parts; go vet ./...; se test a",
		"go test ./a && go test ./b;":                 "se test a && se test b",
		"go test ./a || true":                         "se test a || true",
		"cd se && go test ./a":                        "cd se && se test a",
		"go test ./a && echo 'a && b'":                "se test a",
		"X=1; go test ./a; echo $X":                   "se test a",
		"go test ./a & ls":                            "se test a",
		"(go test ./a); ls":                           "se test a",
		"go test ./a && go test ./gone":               "se test a",
	} {
		ms, err := e.Check(action("agent", "hook", "bash", line))
		if err != nil {
			t.Fatal(err)
		}
		if v := ms[0].(*msg.Verdict); !v.Allow || v.Rule != "tests.direct" || v.Remedy != want {
			t.Errorf("%q: %+v; want the remedy %q", line, v, want)
		}
	}
}
