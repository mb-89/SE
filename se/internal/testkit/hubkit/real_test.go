package hubkit

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/msg/kit"
)

// HUB1.8 T2: no fake of the hub's transport is left: every test of the hub runs on the real server.
func TestNoFakeTransport(t *testing.T) {
	root := ModuleRoot(t)
	gone := []string{"testkit/fake" + "hub", "fake" + "Conn", "fake" + "Hub", "hub.New" + "Fake("}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return err
		}
		b, err := os.ReadFile(p)
		for _, g := range gone {
			if strings.Contains(string(b), g) {
				t.Errorf("%s has %s; the tests use hubkit", p, g)
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// HUB1.8 T3: two workspaces on one server do not see each other's values.
func TestAccountsApart(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	m := Machine(t, c)
	open := func(ws string) *hub.Bus {
		b, err := hub.Open(m, c, ws, Contracts(t), hub.Options{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(b.Close)
		return b
	}
	one, two := open("one"), open("two")
	if m.Spawns() != 1 {
		t.Fatalf("%d hubs; want one for both workspaces", m.Spawns())
	}
	w, err := one.Port("work")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Write("work/state", kit.Load(t, "state/se-status.yaml")...); err != nil {
		t.Fatal(err)
	}
	for ws, b := range map[string]*hub.Bus{"one": one, "two": two} {
		p, err := b.Port("agent")
		if err != nil {
			t.Fatal(err)
		}
		if v, err := p.Read("work/state"); err != nil || v.Provided != (ws == "one") {
			t.Errorf("%s reads %+v, %v; want the value in the workspace that wrote it only", ws, v, err)
		}
	}
}
