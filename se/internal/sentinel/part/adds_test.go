package part

import (
	"strings"
	"testing"
	"time"

	"se/internal/checks/edits"
	"se/internal/checks/takes"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel"
	"se/internal/testkit/faults"
	"se/internal/testkit/hubkit"
)

// A commit that adds a private file never passes with no word: where Git does not answer the guard, the verdict says what was not
// checked.
func TestNoFaultLetsAPrivateFileIntoACommitWithNoWord(t *testing.T) {
	for file, what := range map[string]string{"HANDOVER.md": "handover", "docs/retros/retro-1.md": "retro"} {
		t.Run(what, func(t *testing.T) {
			faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
				tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
				g := vcs.NewFake(tree)
				if err := g.Init("main"); err != nil {
					t.Fatal(err)
				}
				_ = tree.Seed("se.yaml", []byte("project:\n  name: proj\n"))
				if _, err := g.CommitAll("first", true); err != nil {
					t.Fatal(err)
				}
				_ = tree.Seed(file, []byte("# A private note\n"))
				c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
				b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: time.Second})
				if err != nil {
					t.Fatal(err)
				}
				defer b.Close()
				p, err := b.Port(sentinel.ModuleName)
				if err != nil {
					t.Fatal(err)
				}
				e, err := Sentinel(p, nil, edits.NewIn, takes.LineTakes, func(string) (sio.IO, func()) {
					return d.Wrap(sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: c, Env: map[string]string{}}), func() {}
				})
				if err != nil {
					t.Fatal(err)
				}
				stop, err := e.Serve()
				if err != nil {
					t.Fatal(err)
				}
				defer stop()
				from, err := b.Port("agent")
				if err != nil {
					t.Fatal(err)
				}
				ms, err := from.Call(sentinel.Name, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: "Bash", Args: []string{"git add -A && git commit -m note"}, Paths: []string{}, Session: "s"})
				if err != nil || len(ms) != 1 {
					t.Fatalf("%s: %v %v", d.Last, ms, err)
				}
				if v := ms[0].(*msg.Verdict); v.Allow && !strings.Contains(v.Cause+v.Reason, what) {
					t.Errorf("%s fails, and the commit passes with no word of the %s: %+v", d.Last, what, v)
				}
			})
		})
	}
}
