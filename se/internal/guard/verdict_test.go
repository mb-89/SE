package guard

import (
	"errors"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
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

// strictManifests are the built-in manifests with every rule that only warns at block, so that the tests see what it finds;
// TestTheShippedLevels has the levels as SE ships them.
func strictManifests(t *testing.T) []*resolve.Manifest {
	ms := manifests(t)
	for _, m := range ms {
		for i, r := range m.Sentinel {
			if r.Level == resolve.LevelWarn && r.Name != "git.dev-branch" && r.Name != "tools.replaced" {
				m.Sentinel[i].Level = resolve.LevelBlock
			}
		}
	}
	return ms
}

// registered gives the sentinel rule name of the built-in manifests.
func registered(t *testing.T, name string) resolve.Rule {
	t.Helper()
	for _, m := range manifests(t) {
		for _, r := range m.Sentinel {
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
		guard string
		args  []string
	}{
		{"git.force-push", []string{"push", "--force", "origin", "main"}},
		{"git.force-push", []string{"push", "-f"}},
		{"git.force-push", []string{"push", "--force-with-lease=main", "origin", "main"}},
		{"git.force-push", []string{"push", "origin", "+main"}},
		{"git.hooks-path", []string{"-c", "core.hooksPath=/dev/null", "push"}},
		{"git.hooks-path", []string{"config", "--local", "core.hooksPath", "/tmp/x"}},
		{"git.hooks-path", []string{"config", "set", "core.hooksPath", "/tmp/x"}},
		{"tests.direct", []string{"test", "./..."}},
	} {
		h := served(t, "")
		tool := "git"
		if c.guard == "tests.direct" {
			tool = "go"
		}
		v := verdict(t, h, action("agent", "acp", tool, c.args...))
		g := registered(t, c.guard)
		if v.Allow || v.Guard != c.guard || v.Cause == "" || v.Expectation != g.Expectation || v.Remedy != g.Remedy ||
			v.Reason != g.Help || v.Override != `se cfg set guard.`+c.guard+` off --why "<why>"` {
			t.Errorf("%s %v: %+v; want refused by %s with the texts of its manifest and the override", tool, c.args, v,
				c.guard)
		}
	}
}

// V2: a force push inside a bash line is found.
func TestForcePushInAShellLine(t *testing.T) {
	h := served(t, "")
	v := verdict(t, h, action("agent", "shell", "bash", "cd x && git push -f origin main"))
	if v.Allow || v.Guard != "git.force-push" {
		t.Errorf("the verdict: %+v; want refused by git.force-push", v)
	}
}

// V3: the shell rules come first: a nested shell is refused by shell.nested, not by the list.
func TestShellRulesFirst(t *testing.T) {
	h := served(t, "")
	v := verdict(t, h, action("agent", "hook", "bash", `bash -c "git push --force"`))
	g := registered(t, "shell.nested")
	if v.Allow || v.Guard != "shell.nested" || v.Expectation != g.Expectation ||
		v.Override != `se cfg set guard.shell.nested off --why "<why>"` {
		t.Errorf("the verdict: %+v; want refused by shell.nested", v)
	}
}

// V4: a rule switched off in the session lets its actions through with one override line in the log; the other
// rules still refuse.
func TestSwitchedOffGuardLetsThrough(t *testing.T) {
	h := served(t, "")
	h.GivenMessages(SettingsName, &msg.Settings{Key: "guard.git.force-push", Value: "off", Source: "session",
		By: "person", Why: "a spike"})
	v := verdict(t, h, action("agent", "hook", "git", "push", "--force", "origin", "main"))
	if !v.Allow || v.Guard != "git.force-push" || v.Reason != "sentinel rule git.force-push is off (session, by person)" {
		t.Errorf("the verdict: %+v; want allowed by the switched-off git.force-push", v)
	}
	l := logs(t, h)
	if len(l) != 1 || l[0].Kind != "override" || l[0].Session != session ||
		l[0].Text != "git.force-push git push --force origin main" {
		t.Errorf("the log: %+v; want one override line", l)
	}
	if v := verdict(t, h, action("agent", "hook", "git", "-c", "core.hooksPath=x", "push")); v.Allow ||
		v.Guard != "git.hooks-path" {
		t.Errorf("git -c core.hooksPath=x push: %+v; want refused by git.hooks-path", v)
	}
	h.GivenMessages(SettingsName, &msg.Settings{Key: "guard.git.force-push", Value: "off", Source: "project",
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
sentinel:
  - name: sample.no-delete
    help: The sample never deletes an item.
    level: block
    match:
      - {pattern: rm -r *, cause: rm -r removes a folder}
    expectation: items stay
    remedy: move the folder to the scratch folder
  - name: sample.loud
    help: A loud command disturbs the others.
    level: warn
    match:
      - {pattern: echo --loud, cause: echo --loud is loud}
    expectation: quiet commands
    remedy: leave out --loud
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	h := fakehub.New(t, Instance)
	h.Given(SettingsName, "settings/a-session-setting.yaml")
	e := NewFrom(h.Port(), session, append(manifests(t), m))
	stop, err := e.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	if v := verdict(t, h, action("agent", "shell", "bash", "cd x && rm -r build")); v.Allow ||
		v.Guard != "sample.no-delete" || v.Cause != "rm -r removes a folder" || v.Remedy != "move the folder to the scratch folder" {
		t.Errorf("rm -r build: %+v; want refused by sample.no-delete", v)
	}
	if v := verdict(t, h, action("agent", "hook", "echo", "--loud", "hi")); !v.Allow || v.Guard != "sample.loud" {
		t.Errorf("echo --loud: %+v; want let through with the warning of sample.loud", v)
	}
	if v := verdict(t, h, action("agent", "hook", "git", "push", "-f")); v.Allow || v.Guard != "git.force-push" {
		t.Errorf("git push -f: %+v; want the built-in rules still there", v)
	}
}

// V9: a rule at warn lets the action through and tells the agent why, with one finding line in the log.
// git.no-verify ships at block (PS3.7, the person); a project lowers it to warn, so that a push stays possible.
func TestWarnLetsThroughAndTellsWhy(t *testing.T) {
	h := served(t, "")
	h.GivenMessages(SettingsName, &msg.Settings{Key: "guard.git.no-verify", Value: "warn", Source: "project", By: "person"})
	v := verdict(t, h, action("agent", "hook", "git", "push", "--no-verify", "origin", "work"))
	r := registered(t, "git.no-verify")
	if !v.Allow || v.Guard != "git.no-verify" || v.Cause != "--no-verify skips the hooks of Git that judge a commit and a push" ||
		v.Expectation != r.Expectation || v.Remedy != r.Remedy || !strings.Contains(v.Reason, v.Cause) ||
		!strings.Contains(v.Reason, r.Remedy) || v.Override != `se cfg set guard.git.no-verify off --why "<why>"` {
		t.Errorf("the verdict: %+v; want let through by git.no-verify with its cause, expectation and remedy", v)
	}
	l := logs(t, h)
	if len(l) != 1 || l[0].Kind != "finding" || l[0].Text != "git.no-verify (warn) git push --no-verify origin work" {
		t.Errorf("the log: %+v; want one finding line marked warn", l)
	}
}

// V10: the setting guard.<name> overrides the level of the manifest both ways; a value that is no level blocks.
func TestLevelSettingOverrides(t *testing.T) {
	for _, c := range []struct {
		key, value string
		args       []string
		allow      bool
	}{
		{"guard.git.no-verify", "block", []string{"push", "--no-verify"}, false},
		{"guard.git.force-push", "warn", []string{"push", "-f"}, true},
		{"guard.git.no-verify", "on", []string{"push", "--no-verify"}, false},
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
		if v := verdict(t, h, a); !v.Allow || v.Guard != "" {
			t.Errorf("%s %v: %+v; want allowed with no guard", a.Tool, a.Args, v)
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
	for _, c := range []struct {
		line  string
		allow bool
	}{{"pytest -q", true}, {"go test ./...", false}, {"pytest -q && git push -f origin main", false}, {"pytest -q; go test ./...", false}} {
		e := NewFrom(h.Port(), Instance, strictManifests(t)).Unless(func(rule, match string) string {
			if rule == "tests.direct" && match == "pytest" {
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

// In a place with files, the reader of the line and the scripts that it runs meet the same rules once more: a pattern that
// does not hold refuses there neither, the other rules hold, and the question is asked and logged once for each pattern.
func TestAPatternThatDoesNotHoldInAPlace(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}, Repo: "/w/proj", Temp: "/tmp/se"})
	for p, text := range map[string]string{"py.sh": "pytest -q\n", "both.sh": "pytest -q\ngo test ./...\n"} {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	const direct, push = "tests.direct", "git.force-push"
	for _, c := range []struct{ no, line, guard string }{ // no: the pattern that does not hold; guard: what refuses, "" for a pass
		{"pytest", "pytest -q", ""},
		{"pytest", "pytest -q; pytest -q a_test.py", ""},
		{"pytest", "N=$(pytest -q)", ""},
		{"pytest", "bash py.sh", ""},
		{"pytest", "pytest -q && bash py.sh", ""},
		{"go test", "go test ./...", ""},
		{"pytest", "go test ./...", direct},
		{"pytest", "pytest -q; go test ./...", direct},
		{"pytest", "bash both.sh", direct},
		{"pytest", "pytest -q && git push -f origin main", push},
		{"pytest", "bash py.sh && git push -f origin main", push},
	} {
		h := fakehub.New(t, Instance)
		asked := map[string]int{}
		e := NewFrom(h.Port(), Instance, strictManifests(t)).Unless(func(rule, match string) string {
			asked[rule+" "+match]++
			if rule == direct && match == c.no {
				return "se test cannot run these tests here"
			}
			return ""
		}).In(func(*msg.Action) (Place, func()) {
			return Place{IO: sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Dir: "/w/proj", Env: map[string]string{"HOME": "/home/p"}}}, func() {}
		})
		ms, err := e.Check(action("agent", "hook", "bash", c.line))
		if err != nil {
			t.Fatal(err)
		}
		if v := ms[0].(*msg.Verdict); v.Allow != (c.guard == "") || v.Guard != c.guard {
			t.Errorf("%q: %+v; want the refusal of %q", c.line, v, c.guard)
		}
		for q, n := range asked {
			if n != 1 {
				t.Errorf("%q: %q was asked %d times; want once", c.line, q, n)
			}
		}
		passed := 0
		for _, l := range logs(t, h) {
			if l.Kind == "override" {
				passed++
			}
		}
		if want := asked[direct+" "+c.no]; passed != want {
			t.Errorf("%q: %d log lines of a pattern that does not hold; want %d", c.line, passed, want)
		}
	}
}

// C28 use 6: a hand step that a command of a manifest replaces passes with a warning that names the tool; at block it
// is refused.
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
	h := fakehub.New(t, Instance)
	e := NewFrom(h.Port(), session, append(manifests(t), m))
	stop, err := e.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	for line, warns := range map[string]bool{"go vet ./...": true, "cd se && go vet ./... -v": true, "go vet": false, "go build ./...": false} {
		v := verdict(t, h, action("agent", "hook", "bash", line))
		if told := v.Guard == "tools.replaced" && v.Remedy == "se vet-build"; !v.Allow || told != warns {
			t.Errorf("%s: %+v; want a warning: %t", line, v, warns)
		}
	}
	h.GivenMessages(SettingsName, &msg.Settings{Key: "guard.tools.replaced", Value: "block", Source: "project", By: "person"})
	if v := verdict(t, h, action("agent", "hook", "bash", "go vet ./...")); v.Allow || v.Remedy != "se vet-build" {
		t.Errorf("at block: %+v; want refused with the tool as its remedy", v)
	}
}

// F8.b: each hand step that a command of a built-in manifest replaces is a command that the guard can meet, never prose
// such as "edit se.yaml by hand". A sample manifest shows that the check tells the two apart.
func TestEachHandStepIsReal(t *testing.T) {
	built := manifests(t)
	for _, step := range unreal(t, built, built) {
		t.Errorf("a built-in manifest replaces %q: the guard never meets it; remedy: name the command, or give the step a sentinel rule", step)
	}
	sample := &resolve.Manifest{Element: "sample", Commands: []resolve.Command{{Name: "vet-build",
		Places: map[string]string{resolve.PlaceShell: "vets"}, Replaces: []string{"go vet ./...", "edit se.yaml by hand", "git push by the agent"}}}}
	if got := unreal(t, built, []*resolve.Manifest{sample}); !slices.Equal(got, sample.Commands[0].Replaces[1:]) {
		t.Errorf("the steps that are no command: %q", got)
	}
}

// unreal gives the hand steps of the manifests ms that no command line of an agent meets: the first word is no program
// that a rule of the built-in manifests watches, a word is prose (by hand, by the agent), or the step does not meet
// its own entry.
func unreal(t *testing.T, built, ms []*resolve.Manifest) []string {
	t.Helper()
	programs := map[string]bool{}
	for _, m := range built {
		for _, r := range m.Sentinel {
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
		if _, ok := c.Meets(words, nil); !ok || !programs[words[0]] || slices.Contains(words, "by") {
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
		follow func(h *fakehub.Hub) error
		want   func(v *msg.Verdict, err error) bool
	}{
		{"an edit", func(h *fakehub.Hub) error {
			h.GivenMessages(SettingsName, &msg.Settings{Key: "guard.git.force-push", Value: "off", Source: "project", By: "project", Why: "a spike"})
			return nil
		}, func(v *msg.Verdict, err error) bool { return err == nil && v.Allow }},
		{"files that do not read", func(*fakehub.Hub) error { return errors.New("se.yaml is locked") },
			func(v *msg.Verdict, err error) bool {
				return err == nil && !v.Allow && strings.Contains(v.Cause, "se.yaml is locked") && strings.Contains(v.Cause, SettingsName)
			}},
	} {
		h := fakehub.New(t, Instance)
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
