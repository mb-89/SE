package settings

import (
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
	_, probs := placeOf(t, "rule.itm-013.level: warning\n")
	if len(probs) != 1 || probs[0].ID != errid.SettingsKeyUnknown || !strings.Contains(probs[0].Cause, "a rule that SE does not have") || probs[0].Remedy != "remove rule.itm-013.level from se.yaml" {
		t.Errorf("%v; want that the rule is gone, and no other one", probs)
	}
}

// T3 (MOD1.13): a module's key at the top of se.yaml is refused with settings.key.moved, which names the new place;
// a key of the core stays at the top.
func TestOldPlaceRefused(t *testing.T) {
	ss, probs := placeOf(t, "tests.exit: \"on\"\nproject.name: demo\n")
	if len(probs) != 1 || probs[0].ID != errid.SettingsKeyMoved || !strings.Contains(probs[0].Remedy, "write tests.exit: <value> under components.se.config.sentinel") {
		t.Fatalf("problems %v; want one %s naming components.se.config.sentinel", probs, errid.SettingsKeyMoved)
	}
	if s := find(t, ss, "tests.exit"); s.Source != "default" {
		t.Errorf("the moved value applies: %+v", s)
	}
	if s := find(t, ss, "project.name"); s.Value != "demo" {
		t.Errorf("project.name: %+v; want demo", s)
	}
}

// An update leaves se.yaml as the person wrote it, and a warning names each key of an older SE that no longer counts. So a rule that
// the project made stricter does not fall back in silence.
func TestAnOldKeyIsNamed(t *testing.T) {
	x := owner(t, map[string]string{ProjectFile: "project:\n  name: a\nguard.git.dev-branch: block\nrule.chk-009.level: block\n"})
	x.h.Given("registry/manifests", "item/manifests-built-into-se.yaml")
	if err := x.s.Follow(); err != nil {
		t.Fatal(err)
	}
	fs := x.h.Read(FindingsName).Messages
	if len(fs) != 1 {
		t.Fatalf("%d findings; want one, on the old key", len(fs))
	}
	if f := fs[0].(*msg.Finding); f.Severity != "warning" || !strings.Contains(f.Cause, "se.yaml sets guard.git.dev-branch, which no element registers") {
		t.Errorf("%+v; want a warning that names the old key", f)
	}
}
