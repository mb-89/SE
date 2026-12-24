package part

import (
	"bytes"
	. "se/internal/sedoc"
	"strings"
	"testing"

	"se/std"
)

func card(t *testing.T) *Template {
	t.Helper()
	tp, err := Load(std.FS, "item/card")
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
	_, err := s.Create(req(CreateName, map[string]any{"template": "se-std/item/card@2.0.0", "path": "cards/PS2.6.md",
		"state": Complete, "instance": bad}))
	if err == nil || !strings.Contains(err.Error(), "/estimate_min") || !strings.Contains(err.Error(), "is missing") || !strings.Contains(err.Error(), "Remedy: add /estimate_min") {
		t.Fatalf("a card without estimate_min: want a refusal at /estimate_min, got %v", err)
	}
	if _, rerr := fsys.Read("cards/PS2.6.md"); rerr == nil {
		t.Error("the refused card was written")
	}
	a, err := s.Create(req(CreateName, map[string]any{"template": "se-std/item/card@2.0.0", "path": "cards/PS2.6.md",
		"state": Complete, "instance": okCard(t)}))
	if err != nil {
		t.Fatalf("a right card: %v", err)
	}
	home, _ := fsys.Read("cards/PS2.6.md")
	if !bytes.HasPrefix(home, []byte("---\nid: PS2.6\n")) || bytes.Contains(home, []byte("```")) {
		t.Errorf("the home is no front matter home:\n%s", home)
	}
	g, err := s.Get(req(GetName, map[string]any{"path": "cards/PS2.6.md"}))
	if err != nil {
		t.Fatalf("a read of the card: %v", err)
	}
	if hashOf(t, g) != hashOf(t, a) {
		t.Error("the card read back is another instance")
	}
	patch := []any{map[string]any{"op": "replace", "path": "/estimate_min", "value": -1}}
	if _, err := s.Patch(req(PatchName, map[string]any{"path": "cards/PS2.6.md", "patch": patch})); err == nil {
		t.Error("a patch with a negative estimate_min passed")
	}
}
