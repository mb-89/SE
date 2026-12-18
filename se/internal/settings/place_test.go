package settings

import (
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/msg"
)

// placeOf writes settings/effective from the se.yaml text with SE's own manifests and gives the settings and the
// problems.
func placeOf(t *testing.T, yaml string) ([]*msg.Settings, []*msg.Refusal) {
	t.Helper()
	x := fakeWriter(t, fstest.MapFS{ProjectFile: {Data: []byte(yaml)}}, nil)
	x.h.Given("registry/manifests", "item/manifests-built-into-se.yaml")
	probs, err := x.w.Write()
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	var out []*msg.Settings
	for _, m := range x.h.Read(Name).Messages {
		out = append(out, m.(*msg.Settings))
	}
	return out, probs
}

// T1 (card, MOD1.13): a module's key under components.se.config.<module> is read; its source is the project.
func TestCfgGetFromNewPlace(t *testing.T) {
	ss, probs := placeOf(t, "components:\n  se:\n    config:\n      checks:\n        finding.no-example: warn\n")
	if len(probs) > 0 {
		t.Fatalf("problems %v", probs)
	}
	if s := find(t, ss, "finding.no-example"); s.Value != "warn" || s.Source != "project" {
		t.Errorf("got %v (%s); want warn (project)", s.Value, s.Source)
	}
}

// T2 (card, MOD1.13): a key under a module that is no candidate is refused with settings.module.unknown.
func TestKeyOfNoCandidate(t *testing.T) {
	ss, probs := placeOf(t, "components:\n  se:\n    config:\n      ghost:\n        finding.no-example: warn\n")
	if len(probs) != 1 || probs[0].ID != IDModuleUnknown || !strings.Contains(probs[0].Cause, "no module of the project") {
		t.Fatalf("problems %v; want one %s", probs, IDModuleUnknown)
	}
	if s := find(t, ss, "finding.no-example"); s.Source != "default" {
		t.Errorf("the refused value applies: %+v", s)
	}
}

// T3 (MOD1.13): a module's key at the top of se.yaml is refused with settings.key.moved, which names the new place;
// a key of the core stays at the top.
func TestOldPlaceRefused(t *testing.T) {
	ss, probs := placeOf(t, "finding.no-example: warn\nproject.name: demo\n")
	if len(probs) != 1 || probs[0].ID != IDKeyMoved || !strings.Contains(probs[0].Remedy, "components.se.config.checks") {
		t.Fatalf("problems %v; want one %s naming components.se.config.checks", probs, IDKeyMoved)
	}
	if s := find(t, ss, "finding.no-example"); s.Source != "default" {
		t.Errorf("the moved value applies: %+v", s)
	}
	if s := find(t, ss, "project.name"); s.Value != "demo" {
		t.Errorf("project.name: %+v; want demo", s)
	}
}
