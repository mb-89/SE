package settings

import (
	"slices"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/msg"
)

// placeOf resolves the se.yaml text with SE's own manifests and gives the settings and the
// problems.
func placeOf(t *testing.T, yaml string) ([]*msg.Settings, []*msg.Refusal) {
	t.Helper()
	x := owner(t, map[string]string{ProjectFile: yaml})
	x.h.Given("registry/manifests", "item/manifests-built-into-se.yaml")
	l, err := x.s.layers(x.s.files())
	if err != nil {
		t.Fatalf("layers: %v", err)
	}
	return l.effective()
}

// T1 (card, MOD1.13): a module's key under components.se.config.<module> is read; its source is the project.
func TestCfgGetFromNewPlace(t *testing.T) {
	ss, probs := placeOf(t, "components:\n  se:\n    config:\n      sentinel:\n        tests.exit: \"on\"\n")
	if len(probs) > 0 {
		t.Fatalf("problems %v", probs)
	}
	if s := find(t, ss, "tests.exit"); s.Value != "on" || s.Source != "project" {
		t.Errorf("got %v (%s); want on (project)", s.Value, s.Source)
	}
}

// T2 (card, MOD1.13): a key under a module that is no candidate is refused with settings.module.unknown.
func TestKeyOfNoCandidate(t *testing.T) {
	ss, probs := placeOf(t, "components:\n  se:\n    config:\n      ghost:\n        tests.exit: \"on\"\n")
	if len(probs) != 1 || probs[0].ID != errid.SettingsModuleUnknown || !strings.Contains(probs[0].Cause, "no module of the project") {
		t.Fatalf("problems %v; want one %s", probs, errid.SettingsModuleUnknown)
	}
	if s := find(t, ss, "tests.exit"); s.Source != "default" {
		t.Errorf("the refused value applies: %+v", s)
	}
}

// The level of a rule that is gone names no other rule: none is what it meant.
func TestTheLevelOfARuleThatIsGone(t *testing.T) {
	_, probs := placeOf(t, "rule.chk-086.level: warning\n")
	if len(probs) != 1 || probs[0].ID != errid.SettingsKeyUnknown || !strings.Contains(probs[0].Cause, "a rule that SE does not have") || probs[0].Remedy != "remove rule.chk-086.level from se.yaml" {
		t.Errorf("%v; want that the rule is gone, and no other one", probs)
	}
}

// T3 (MOD1.13): a module's key at the top of se.yaml is refused with settings.key.moved, which names the new place;
// a key of the core stays at the top.
func TestOldPlaceRefused(t *testing.T) {
	ss, probs := placeOf(t, "tests.exit: \"on\"\nproject.name: demo\n")
	if len(probs) != 1 || probs[0].ID != errid.SettingsKeyMoved || !strings.Contains(probs[0].Expectation, "components.se.config.sentinel") || !strings.Contains(probs[0].Remedy, "/se:cfg renew") {
		t.Fatalf("problems %v; want one %s naming components.se.config.sentinel", probs, errid.SettingsKeyMoved)
	}
	if s := find(t, ss, "tests.exit"); s.Source != "default" {
		t.Errorf("the moved value applies: %+v", s)
	}
	if s := find(t, ss, "project.name"); s.Value != "demo" {
		t.Errorf("project.name: %+v; want demo", s)
	}
}

// An update leaves se.yaml as the person wrote it. So a rule that the project or a chat made stricter must not fall back in silence: an
// error names the old key and gives the line that repairs it, and that line takes the old key out.
func TestAnOldKeyIsNamed(t *testing.T) {
	x := owner(t, map[string]string{ProjectFile: "project:\n  name: a\nrule.chk-009.level: block\ncomponents:\n  se:\n    config:\n" +
		"      process:\n        guard.git.dev-branch: {value: warn, why: a test}\n      checks:\n        tests.command: make check\n",
		ChatFile("c1"): "guard.git.many-binaries: {value: block, why: a test}\n"})
	x.h.Given("registry/manifests", "item/manifests-built-into-se.yaml")
	if err := x.s.Follow(); err != nil {
		t.Fatal(err)
	}
	open := func() (out []*msg.Finding) {
		for _, m := range x.h.Read(FindingsName).Messages {
			out = append(out, m.(*msg.Finding))
		}
		return out
	}
	for old, want := range map[string]string{"guard.git.dev-branch": UseRenew, "tests.command": UseRenew, "guard.git.many-binaries": `/se:cfg set rule.prc-038.level block --why "<why>"`} {
		if !slices.ContainsFunc(open(), func(f *msg.Finding) bool {
			return f.Severity == "error" && f.Rule == errid.SettingsOldName.String() && strings.Contains(f.Cause, old) && strings.Contains(f.Remedy, want)
		}) {
			t.Errorf("no error on %s says %s: %+v", old, want, open())
		}
	}
	set := func(key, value, scope string) {
		t.Helper()
		if _, err := x.s.set(&msg.Request{Kind: "cfg/set", Actor: "person", Proof: "typed command", Session: "c1",
			Args: map[string]any{"key": key, "value": value, "scope": scope, "why": "moved"}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := x.s.renew(&msg.Request{Kind: RenewName, Actor: "person", Proof: "typed command", Args: map[string]any{"scope": "project"}}); err != nil {
		t.Fatal(err)
	}
	const now = "project:\n  name: a\nrule.chk-009.level: block\ncomponents:\n  se:\n    config:\n      sentinel:\n        tests.command: make check\nrule.prc-019.level: {value: warning, why: a test}\n"
	if got := x.file(ProjectFile); got != now {
		t.Errorf("se.yaml:\n%s\nwant\n%s", got, now)
	}
	set("rule.prc-038.level", "block", "session")
	if fs := open(); len(fs) > 0 {
		t.Errorf("after the lines: %+v", fs[0])
	}
}

// A key one level too high, beside the modules, applies to nothing. It is told, with its place: else a test command never runs, and nobody
// knows.
func TestAKeyBesideTheModulesIsTold(t *testing.T) {
	for _, text := range []string{"tests.exit: \"on\"", "tests.exit: {value: \"on\", why: a test}"} {
		_, probs := placeOf(t, "components: {se: {config: {"+text+", sentinel: }}}\n")
		if len(probs) != 1 || !strings.Contains(probs[0].Cause, "sets tests.exit under config, which is no module") || !strings.Contains(probs[0].Expectation, "under components.se.config.sentinel") || !strings.Contains(probs[0].Remedy, "/se:cfg renew") {
			t.Errorf("%s: %v; want one problem with the right place", text, probs)
		}
		x := owner(t, map[string]string{ProjectFile: "components:\n  se:\n    config:\n      " + text + "\n"})
		x.h.Given("registry/manifests", "item/manifests-built-into-se.yaml")
		if _, err := x.s.renew(&msg.Request{Kind: RenewName, Actor: "person", Proof: "typed command", Args: map[string]any{"scope": "project"}}); err != nil {
			t.Fatal(err)
		}
		if got := x.file(ProjectFile); !strings.Contains(got, "sentinel:\n        tests.exit: ") { // what the remedy promises
			t.Errorf("%s: after the renewal:\n%s", text, got)
		}
	}
}
