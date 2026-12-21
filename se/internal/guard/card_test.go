package guard

import (
	"testing"

	"se/internal/io/files"
	"se/internal/testkit/fakehub"
)

// TR1 (F56.a): the sentinel refuses a gh write of a card's body around tools/card_write.py with card.direct-write,
// reading the body file through the workspace's files; its texts are the ones module.yaml registers.
func TestCardDirectWriteRefused(t *testing.T) {
	h := fakehub.New(t, Instance)
	e, err := New(h.Port(), session)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	f := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	if err := f.Write("card.md", []byte("---\ntemplate: work-item\n---\n# XY1\n"), "test"); err != nil {
		t.Fatal(err)
	}
	stop, err := e.WithFiles(f).Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	v := verdict(t, h, action("agent", "hook", "bash", "gh issue edit 7 --body-file card.md"))
	g := registered(t, "card.direct-write")
	if v.Allow || v.Guard != "card.direct-write" || v.Expectation != g.Expectation || v.Remedy != g.Remedy {
		t.Errorf("the verdict: %+v; want a refusal of card.direct-write with the texts of module.yaml %+v", v, g)
	}
	if v := verdict(t, h, action("agent", "hook", "bash", "python3 tools/card_write.py --repo o/r --number 7 --body card.md")); !v.Allow {
		t.Errorf("the write path itself: %+v; want allowed", v)
	}
}
