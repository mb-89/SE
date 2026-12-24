package part

import (
	"testing"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/sedoc"
)

// T5 (SET1.2): a pull through a push-only adapter is refused with doc.pull.pushonly; the HTML page pulls.
func TestPullPushOnlyRefused(t *testing.T) {
	s, _ := service(t)
	if _, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "pugh", "path": "docs/transport.md", "state": sedoc.Complete, "instance": transport(t)})); err != nil {
		t.Fatal(err)
	}
	a, err := s.Render(req(sedoc.RenderName, map[string]any{"path": "docs/transport.md", "adapter": "markdown"}))
	if err != nil || a.Link != "docs/transport.render.md" {
		t.Fatalf("markdown render: %+v %v", a, err)
	}
	_, err = s.Get(req(sedoc.GetName, map[string]any{"from": "docs/transport.render.md"}))
	if r, ok := err.(*msg.Refusal); !ok || r.ID != errid.DocPullPushonly || r.Remedy != "edit the home file" {
		t.Errorf("pull of the markdown render: %v; want doc.pull.pushonly", err)
	}
	if _, err := s.Render(req(sedoc.RenderName, map[string]any{"path": "docs/transport.md"})); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(req(sedoc.GetName, map[string]any{"from": "docs/transport.html"})); err != nil {
		t.Errorf("pull of the HTML page: %v", err)
	}
}
