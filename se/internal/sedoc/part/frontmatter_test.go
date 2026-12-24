package part

import (
	"bytes"
	"strings"
	"testing"

	"se/internal/sedoc"
	"se/std"
)

// The front-matter home and the card template (SET1.4). The cards below are the examples of se-std/item/card.

func card(t *testing.T) *sedoc.Template {
	t.Helper()
	tp, err := sedoc.Load(std.FS, "item/card")
	if err != nil {
		t.Fatal(err)
	}
	return tp
}

func okCard(t *testing.T) map[string]any {
	t.Helper()
	m, ok := card(t).Valid["package-card.json"].(map[string]any)
	if !ok {
		t.Fatal("se-std/item/card has no valid example package-card.json")
	}
	return m
}

// T1 (SET1.4, card): a card with no estimate_min is refused with its path and a remedy; a right card is written as
// front matter, and reads back as the same instance.
func TestCardThroughTheGate(t *testing.T) {
	s, fsys := service(t)
	bad := okCard(t)
	delete(bad, "estimate_min")
	_, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "se-std/item/card@2.0.0", "path": "cards/PS2.6.md",
		"state": sedoc.Complete, "instance": bad}))
	if err == nil || !strings.Contains(err.Error(), "/estimate_min") || !strings.Contains(err.Error(), "is missing") || !strings.Contains(err.Error(), "Remedy: add /estimate_min") {
		t.Fatalf("a card without estimate_min: want a refusal at /estimate_min, got %v", err)
	}
	if _, rerr := fsys.Read("cards/PS2.6.md"); rerr == nil {
		t.Error("the refused card was written")
	}
	a, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "se-std/item/card@2.0.0", "path": "cards/PS2.6.md",
		"state": sedoc.Complete, "instance": okCard(t)}))
	if err != nil {
		t.Fatalf("a right card: %v", err)
	}
	home, _ := fsys.Read("cards/PS2.6.md")
	if !bytes.HasPrefix(home, []byte("---\nid: PS2.6\n")) || bytes.Contains(home, []byte("```")) {
		t.Errorf("the home is no front matter home:\n%s", home)
	}
	g, err := s.Get(req(sedoc.GetName, map[string]any{"path": "cards/PS2.6.md"}))
	if err != nil {
		t.Fatalf("a read of the card: %v", err)
	}
	if hashOf(t, g) != hashOf(t, a) {
		t.Error("the card read back is another instance")
	}
	patch := []any{map[string]any{"op": "replace", "path": "/estimate_min", "value": -1}}
	if _, err := s.Patch(req(sedoc.PatchName, map[string]any{"path": "cards/PS2.6.md", "patch": patch})); err == nil {
		t.Error("a patch with a negative estimate_min passed")
	}
}

// T5 (SET1.4): CheckItem gives the gate's errors for a template and an instance without writing; a card of the
// kind a person wrote by hand is checked the same.
func TestCheckWithoutWriting(t *testing.T) {
	s, _ := service(t)
	bad := okCard(t)
	bad["kind"] = "story"
	check := func(ref string, inst map[string]any) ([]sedoc.Error, error) {
		t, err := s.ItemTemplate(ref)
		if err != nil {
			return nil, err
		}
		return s.CheckItem(t, inst, ""), nil
	}
	errs, err := check("se-std/item/card@2.0.0", bad)
	if err != nil || len(errs) != 1 || errs[0].Path != "/kind" || errs[0].Rule != sedoc.RuleValue {
		t.Fatalf("a wrong kind: %+v %v", errs, err)
	}
	if errs, err := check("se-std/item/card@2.0.0", okCard(t)); err != nil || len(errs) != 0 {
		t.Errorf("a right card: %+v %v", errs, err)
	}
	if _, err := check("se-std/item/nothing@1.0.0", bad); err == nil {
		t.Error("an unknown template gave no error")
	}
	if _, err := check("se-std/item/card@9.0.0", bad); err == nil {
		t.Error("another version gave no error")
	}
}
