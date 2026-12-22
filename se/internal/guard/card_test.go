package guard

import (
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// TR1 (F56.a): the sentinel refuses a gh write of a card's body around se-flow's write path with card.direct-write,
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
	stop, err := e.In(func(*msg.Action) (Place, func()) {
		return Place{IO: sio.IO{Files: f, VCS: vcs.NewFake(f), Harness: harness.NewFake(nil)}}, func() {}
	}).Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	v := verdict(t, h, action("agent", "hook", "bash", "gh issue edit 7 --body-file card.md"))
	g := registered(t, "card.direct-write")
	if v.Allow || v.Guard != "card.direct-write" || v.Expectation != g.Expectation || v.Remedy != g.Remedy {
		t.Errorf("the verdict: %+v; want a refusal of card.direct-write with the texts of module.yaml %+v", v, g)
	}
	if v := verdict(t, h, action("agent", "hook", "bash", "node flow.html push 7 card.md")); !v.Allow {
		t.Errorf("the write path itself: %+v; want allowed", v)
	}
}
