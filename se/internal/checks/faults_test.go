package checks

import (
	"fmt"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/testkit/faults"
	"se/internal/vc"
)

// Whatever call of a door fails during a check, each finding is in the answer, or the answer says what failed: a check
// that did not look says no "nothing found". (A link to a file that cannot be read is no broken link: the file is there.)
func TestNoFaultHidesAFinding(t *testing.T) {
	want := []string{"docs/b.md:0: chk-025", "docs/hand.md:0: chk-026", "docs/a.md:4: chk-011", "ch6/contracts.json:1: chk-029"}
	for _, args := range [][]string{{"docs/a.md", "docs/b.md", "docs/hand.md", "ch6/contracts.json"}, {"--all"}, {"--changed"}} {
		world := func(t *testing.T) (doorset.IO, func(cli.Answer) error) {
			tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
			g := vcs.NewFake(tree)
			g.Init("main")
			_ = tree.Seed("se.yaml", []byte("{}\n"))
			_ = tree.Seed("docs/start.md", []byte("---\nid: REQ-AAAAA\n---\n"))
			if _, err := g.CommitAll("start", false); err != nil {
				t.Fatal(err)
			}
			_ = tree.Seed(vc.Ledger, []byte("# given\nREQ-AAAAA\n"))
			_ = tree.Seed("docs/a.md", []byte("# A\n\nSee [the plan](missing.md).\nWe leverage it.\n"))
			_ = tree.Seed("docs/b.md", []byte("---\nid: REQ-AAAAA\n---\n"))
			_ = tree.Seed("docs/hand.md", []byte("---\nid: REQ-ABCDE\n---\n"))
			_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {"C1": {"users": []}}}`+"\n"))
			x := withIndex(t, doorset.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil),
				Env: map[string]string{"SE_CHAT": "c1"}})
			return x, func(a cli.Answer) error {
				var missing []string
				for _, f := range want {
					if !strings.Contains(a.Result, f) {
						missing = append(missing, f)
					}
				}
				if missing != nil && !strings.Contains(a.Result, faults.Err.Error()) {
					return fmt.Errorf("not in the answer: %v", missing)
				}
				return nil
			}
		}
		faults.Command(t, world, func(x doorset.IO) cli.Answer { return Check(x, args) })
		faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
			x, check := world(t)
			if a := Check(d.Wrap(x), args); a.Kind == cli.Done && check(a) != nil && !strings.Contains(fmt.Sprint(a.Warnings), "not checked: ") &&
				!strings.Contains(fmt.Sprint(a.Warnings), faults.Err.Error()) {
				t.Errorf("%s fails, and the answer does not say it: %v\n%+v", d.Last, check(a), a)
			}
		})
	}
}
