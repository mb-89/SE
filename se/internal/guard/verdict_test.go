package guard

import (
	"strings"
	"testing"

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
}

// V5: the match syntax of blocklist/1 (git's own options, abbreviations, `*`, order) and `+*`; cases ported from
// TestRead of se/internal/checks/guard_test.go.
func TestMatchSyntax(t *testing.T) {
	for _, c := range []struct {
		match, line string
		want        bool
	}{
		{"git push --no-verify", "git push --no-verify", true},
		{"git push --no-verify", "git push origin HEAD --no-verify", true},
		{"git push --no-verify", "git push --no-verif origin work", true},
		{"git push --no-verify", "git push --no-veri", true},
		{"git push --no-verify", "git push --no-verbose origin work", false},
		{"git push --no-verify", "git push origin work", false},
		{"git push --no-verify", "git -C sub push --no-verify", true},
		{"git push --no-verify", "/usr/bin/git push --no-verify", true},
		{"git push --force", "git push --force-with-lease", false},
		{"git push --force-with-lease", "git push --force-with-lease=main:abc origin main", true},
		{"git push -f", "git push -F", true},
		{"git push +*", "git push origin +main:main", true},
		{"git push +*", "git push origin main", false},
		{"git -c core.hooksPath", "git -c core.hooksPath=/dev/null push origin work", true},
		{"git -c core.hooksPath", "git -c core.hookspath=x commit -m x", true},
		{"git -c core.hooksPath", "git --config-env=core.hooksPath=X push", true},
		{"git -c core.hooksPath", "git -c user.name=x push", false},
		{"git config core.hooksPath *", "git config core.hooksPath /dev/null", true},
		{"git config core.hooksPath *", "git config --local core.hooksPath /dev/null", true},
		{"git config core.hooksPath *", "git config core.hooksPath", false},
		{"git config core.hooksPath *", "git config --get core.hooksPath", false},
		{"git config core.hooksPath *", "git config --unset core.hooksPath", false},
		{"git push --force", "gitk push --force", false},
	} {
		if got := Match(c.match, strings.Fields(c.line)); got != c.want {
			t.Errorf("Match(%q, %q) = %v; want %v", c.match, c.line, got, c.want)
		}
	}
}

// V6: a new module's sentinel rules join the combined list from its manifest alone, with the level its manifest
// gives; nothing else changes.
func TestNewModuleRuleJoins(t *testing.T) {
	m, err := resolve.Parse("mod/sample.yaml", []byte(`template: manifest/1
element: sample
sentinel:
  - name: sample.no-delete
    help: The sample never deletes an item.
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
	if !v.Allow || v.Guard != "git.no-verify" || v.Cause != "--no-verify skips the pre-push checks" ||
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

// V8: an act with the proof of a person passes here; the rung is PS3.5's.
func TestActWithProofAllowed(t *testing.T) {
	h := served(t, "")
	a := action("person", "page", "se", "work", "bless")
	a.Act, a.Proof = "bless", "page button"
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
		e := NewFrom(h.Port(), Instance, manifests(t)).Unless(func(rule, match string) string {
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
