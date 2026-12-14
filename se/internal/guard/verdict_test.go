package guard

import (
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/registry"
)

// manifests gives the built-in manifests.
func manifests(t *testing.T) []*registry.Manifest {
	t.Helper()
	fsys, _ := registry.Builtin()
	ms, err := registry.Load(fsys, ".")
	if err != nil {
		t.Fatalf("the built-in manifests: %v", err)
	}
	return ms
}

// registered gives the guard name of the built-in manifests.
func registered(t *testing.T, name string) registry.Guard {
	t.Helper()
	for _, m := range manifests(t) {
		for _, g := range m.Guards {
			if g.Name == name {
				return g
			}
		}
	}
	t.Fatalf("no manifest registers the guard %s", name)
	return registry.Guard{}
}

// V1: each entry of the block list is refused with cause, expectation, remedy, the guard's name and the command that
// switches the guard off.
func TestBlockedActionHasCauseExpectationRemedy(t *testing.T) {
	for _, c := range []struct {
		guard string
		args  []string
	}{
		{"git.force-push", []string{"push", "--force", "origin", "main"}},
		{"git.force-push", []string{"push", "-f"}},
		{"git.force-push", []string{"push", "--force-with-lease=main", "origin", "main"}},
		{"git.force-push", []string{"push", "origin", "+main"}},
		{"git.no-verify", []string{"push", "--no-verify", "origin", "work"}},
		{"git.hooks-path", []string{"-c", "core.hooksPath=/dev/null", "push"}},
		{"git.hooks-path", []string{"config", "--local", "core.hooksPath", "/tmp/x"}},
		{"git.hooks-path", []string{"config", "set", "core.hooksPath", "/tmp/x"}},
	} {
		h := served(t, "")
		v := verdict(t, h, action("agent", "acp", "git", c.args...))
		g := registered(t, c.guard)
		if v.Allow || v.Guard != c.guard || v.Cause == "" || v.Expectation != g.Expectation || v.Remedy != g.Remedy ||
			v.Reason != g.Help || v.Override != `se cfg set guard.`+c.guard+` off --why "<why>"` {
			t.Errorf("git %v: %+v; want refused by %s with the texts of its manifest and the override", c.args, v,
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

// V4: a guard switched off in the session lets its actions through with one override line in the log; the other
// guards still refuse.
func TestSwitchedOffGuardLetsThrough(t *testing.T) {
	h := served(t, "")
	h.GivenMessages(SettingsName, &msg.Settings{Key: "guard.git.force-push", Value: "off", Origin: "session",
		By: "person", Why: "a spike"})
	v := verdict(t, h, action("agent", "hook", "git", "push", "--force", "origin", "main"))
	if !v.Allow || v.Guard != "git.force-push" || v.Reason != "guard git.force-push is off (session, by person)" {
		t.Errorf("the verdict: %+v; want allowed by the switched-off git.force-push", v)
	}
	l := logs(t, h)
	if len(l) != 1 || l[0].Kind != "override" || l[0].Session != session ||
		l[0].Text != "git.force-push git push --force origin main" {
		t.Errorf("the log: %+v; want one override line", l)
	}
	if v := verdict(t, h, action("agent", "hook", "git", "push", "--no-verify")); v.Allow ||
		v.Guard != "git.no-verify" {
		t.Errorf("git push --no-verify: %+v; want refused by git.no-verify", v)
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

// V6: a list entry with an unregistered guard, or a list of another format, is refused at load with Q5.
func TestListNamesUnknownGuard(t *testing.T) {
	ms := manifests(t)
	for name, text := range map[string]string{
		"an unknown guard": "format: blocklist/2\nmodule: git\nentries:\n  - guard: git.nonsense\n    match: git push\n    cause: x\n",
		"another format":   "format: blocklist/1\nmodule: git\nentries: []\n",
		"no match":         "format: blocklist/2\nmodule: git\nentries:\n  - guard: git.force-push\n    cause: x\n",
	} {
		_, _, err := Load(fstest.MapFS{"git.yaml": {Data: []byte(text)}}, ms)
		if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "git.yaml") {
			t.Errorf("%s: %+v; want the refusal to name the list", name, r)
		}
	}
	if _, _, err := Load(fstest.MapFS{"git.yaml": {Data: []byte("format: blocklist/2\nmodule: git\nentries:\n  - guard: git.force-push\n    match: git push -f\n    cause: x\n")}}, ms); err != nil {
		t.Errorf("a good list: %v", err)
	}
}

// V7: an action no guard refuses is allowed and makes no log call.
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
