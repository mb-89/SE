package serve_test

import (
	"bytes"
	"crypto/rand"
	"io"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/testkit/faults"
	"se/internal/vc"
	"se/internal/vc/serve"
)

// Whatever call of a door fails during a take, no ID is given twice: none that the ledger, another branch or the working
// tree holds, and none that the take did not write down.
func TestNoFaultGivesAnIDTwice(t *testing.T) {
	inUse := []string{"REQ-AAAAA", "REQ-BBBBB", "REQ-CCCCC"}
	faults.Each(t, func(t *testing.T, d *faults.Doors) {
		o := files.Owners(resolve.BuiltinTable().Owners)
		o["docs/decisions/"] = "work"
		tree := files.NewFake(files.Rules{Owners: o, Local: resolve.BuiltinTable().Local})
		g := vcs.NewFake(tree)
		g.Init("main")
		seed := func(p, s string) {
			if err := tree.Seed(p, []byte(s)); err != nil {
				t.Fatal(err)
			}
		}
		commit := func() {
			if _, err := g.CommitAll("x", true); err != nil {
				t.Fatal(err)
			}
		}
		seed("se.yaml", "ids.prefixes.REQ: a requirement\n")
		commit()
		if err := g.CheckoutNew("other"); err != nil {
			t.Fatal(err)
		}
		seed("docs/decisions/REQ-BBBBB.md", "---\nid: REQ-BBBBB\n---\n")
		commit()
		if err := g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		seed("docs/decisions/REQ-CCCCC.md", "---\nid: REQ-CCCCC\n---\n")
		seed(vc.Ledger, "# format: ids/1\nREQ-AAAAA\n")
		x := d.Wrap(sio.IO{Files: tree, VCS: g})
		draws := bytes.NewReader(slices.Concat(bytes.Repeat([]byte{10}, 5), bytes.Repeat([]byte{11}, 5), bytes.Repeat([]byte{12}, 5))) // A, B, C
		ids, err := serve.Take(serve.Workspace{Files: x.Files, VCS: x.VCS, By: "work", IDs: serve.NewIDs(), Branches: serve.NewBranchIDs(),
			Rand: io.MultiReader(draws, rand.Reader),
			Used: func(_ string, ids []string) ([]string, int, error) { // the item index stands on its own door
				return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id != "REQ-CCCCC" }), 1, nil
			}}, "REQ", 1, "")
		if err != nil {
			return
		}
		if slices.Contains(inUse, ids[0]) {
			t.Errorf("%s fails, and the take gives %s, which is in use", d.Last, ids[0])
		}
		if b, _ := tree.Read(vc.Ledger); !strings.Contains(string(b), ids[0]) {
			t.Errorf("%s fails, and the ledger lacks %s", d.Last, ids[0])
		}
	})
}
