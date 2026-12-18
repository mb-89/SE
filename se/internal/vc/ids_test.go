package vc

import (
	"bytes"
	"crypto/rand"
	"io"
	"strings"
	"sync"
	"testing"

	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// first is a random source that gives its bytes first, then crypto/rand: a test makes the first draw a known ID.
func first(b ...byte) io.Reader { return io.MultiReader(bytes.NewReader(b), rand.Reader) }

// body gives the bytes that draw s ("AAAAA" draws 10 five times).
func body(s string) []byte {
	out := make([]byte, len(s))
	for i, r := range s {
		out[i] = byte(strings.IndexRune(crockford, r))
	}
	return out
}

// idSpace is a project with no hub and no network: files and Git only, on the work branch wp-3.
func idSpace(t *testing.T) (Workspace, *vcs.Fake, *files.Fake) {
	t.Helper()
	o := files.Owners(resolve.BuiltinTable().Owners)
	o["docs/decisions/"], o["docs/changes/"], o["se.yaml"] = by, by, by
	tree := files.NewFake(files.Rules{Owners: o, Local: resolve.BuiltinTable().Local})
	seed(t, tree, "se.yaml", "{}\n")
	f := vcs.NewFake(tree)
	f.Init("main")
	if _, err := f.CommitAll("start", true); err != nil {
		t.Fatal(err)
	}
	if err := f.CheckoutNew("wp-3"); err != nil {
		t.Fatal(err)
	}
	return Workspace{Files: tree, VCS: f, By: by, IDs: NewIDs()}, f, tree
}

func idForm(t *testing.T, id, prefix string, size int) {
	t.Helper()
	b, ok := strings.CutPrefix(id, prefix+"-")
	if !ok || len(b) != size || strings.Trim(b, crockford) != "" {
		t.Errorf("the ID %q is not %s- and %d characters of Crockford base32", id, prefix, size)
	}
}

// U-T1 (card): two takers at once never get the same ID.
func TestTwoTakersNeverSameID(t *testing.T) {
	w, _, _ := idSpace(t)
	var mu sync.Mutex
	got := map[string]bool{}
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ids, err := Take(w, "REQ", 20, "")
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			for _, id := range ids {
				got[id] = true
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	if len(got) != 1000 {
		t.Fatalf("50 takers of 20 got %d distinct IDs; want 1000", len(got))
	}
	for id := range got {
		idForm(t, id, "REQ", 5)
		break
	}
	// A draw of a known ID is drawn again.
	seed(t, w.Files.(*files.Fake), "docs/r.md", "---\nid: REQ-AAAAA\n---\n")
	w.Rand = first(append(body("AAAAA"), body("AAAAA")...)...)
	ids, err := Take(w, "REQ", 1, "")
	if err != nil || len(ids) != 1 || ids[0] == "REQ-AAAAA" {
		t.Errorf("Take: %v, %v; want one ID that is not REQ-AAAAA", ids, err)
	}
}

// U-T2 (card): it works with no hub and no network: the workspace holds files and Git only.
func TestWorksWithNoHub(t *testing.T) {
	w, _, _ := idSpace(t)
	ids, err := Take(w, "d", 3, "")
	if err != nil || len(ids) != 3 {
		t.Fatalf("Take: %v, %v; want 3 IDs", ids, err)
	}
	for _, id := range ids {
		idForm(t, id, "D", 5)
	}
}

// U-T3 (card): an unknown prefix is refused unless it comes with a description.
func TestUnknownPrefixNeedsDescription(t *testing.T) {
	w, _, tree := idSpace(t)
	_, err := Take(w, "XYZ", 1, "")
	isRefusal(t, err)
	if !strings.Contains(err.Error(), "description") {
		t.Errorf("the refusal %q does not ask for a description", err)
	}
	ids, err := Take(w, "XYZ", 2, "a test bench")
	if err != nil || len(ids) != 2 {
		t.Fatalf("Take with a description: %v, %v", ids, err)
	}
	if got := readFile(t, tree, "se.yaml"); !strings.Contains(got, "ids.prefixes.XYZ: a test bench") {
		t.Errorf("se.yaml lacks the prefix:\n%s", got)
	}
	if _, err := Take(w, "XYZ", 1, ""); err != nil {
		t.Errorf("a prefix of se.yaml with no description: %v; want IDs", err)
	}
	for name, c := range map[string]struct {
		p string
		n int
	}{"a prefix of digits": {"R2D2", 1}, "a long prefix": {"ABCDE", 1}, "no ID": {"REQ", 0}, "too many": {"REQ", 101}} {
		if _, err := Take(w, c.p, c.n, "x"); err == nil {
			t.Errorf("%s: IDs given; want a refusal", name)
		} else {
			isRefusal(t, err)
		}
	}
}

// U-T4 (card): records no longer claim numbers: a decision gets D-<5 characters> from the ID service.
func TestRecordsTakeIDs(t *testing.T) {
	w, _, tree := idSpace(t)
	w.Rand = first(body("7K3MQ")...)
	r, err := Decide(w, photos())
	if err != nil || r.ID != "D-7K3MQ" || r.Path != "docs/decisions/D-7K3MQ.md" || r.Commit == "" {
		t.Fatalf("Decide: %+v, %v; want D-7K3MQ, committed", r, err)
	}
	if got := readFile(t, tree, r.Path); !strings.Contains(got, "id: D-7K3MQ") {
		t.Errorf("the record reads:\n%s", got)
	}
	w.Rand = first(body("7K3MQ")...)
	cr, err := Request(w, ChangeRequest{Title: "x"})
	if err != nil || cr.ID != "CR-7K3MQ" {
		t.Errorf("Request: %+v, %v; want CR-7K3MQ: each prefix has its own IDs", cr, err)
	}
}

// U-T5: an ID on another local branch is known; a draw of it is drawn again.
func TestIDOnOtherBranchKnown(t *testing.T) {
	w, f, tree := idSpace(t)
	if err := f.CheckoutNew("other"); err != nil {
		t.Fatal(err)
	}
	seed(t, tree, "docs/risks/one.md", "---\nid: RSK-AAAAA\n---\n")
	seed(t, tree, "docs/risks/RSK-BBBBB.md", "x")
	if _, err := f.Commit("risk", nil, []string{"docs/risks"}); err != nil {
		t.Fatal(err)
	}
	if err := f.Checkout("wp-3"); err != nil {
		t.Fatal(err)
	}
	if _, err := tree.Read("docs/risks/one.md"); err == nil {
		t.Fatal("the risk is in the working tree; want it on the branch other only")
	}
	w.Rand = first(append(body("AAAAA"), append(body("BBBBB"), body("CCCCC")...)...)...)
	ids, err := Take(w, "RSK", 1, "")
	if err != nil || len(ids) != 1 || ids[0] != "RSK-CCCCC" {
		t.Errorf("Take: %v, %v; want RSK-CCCCC: the front matter and the file name on other are known", ids, err)
	}
}

// U-T6: the length grows with the known IDs of the prefix (U2). Take counts them from KnownIDs, which U-T5 tests.
func TestLengthGrows(t *testing.T) {
	for _, c := range []struct{ count, want int }{{0, 5}, {33000, 5}, {33600, 6}, {1100000, 7}} {
		if got := bodyLength(c.count); got != c.want {
			t.Errorf("bodyLength(%d) = %d; want %d", c.count, got, c.want)
		}
	}
}

// U-T7: a duplicate across branches is found after the merge; the newer file is named to rename.
func TestDuplicateAfterMerge(t *testing.T) {
	w, f, tree := idSpace(t)
	seed(t, tree, "docs/a.md", "---\nid: REQ-AAAAA\n---\n")
	if _, err := f.Commit("a", nil, []string{"docs/a.md"}); err != nil {
		t.Fatal(err)
	}
	if err := f.CheckoutNew("other"); err != nil {
		t.Fatal(err)
	}
	seed(t, tree, "docs/b.md", "---\nid: req-aaaaa\n---\n")
	if _, err := f.Commit("b", nil, []string{"docs/b.md"}); err != nil {
		t.Fatal(err)
	}
	if err := f.Checkout("wp-3"); err != nil {
		t.Fatal(err)
	}
	if d, _ := Duplicates(w.Files, w.VCS); len(d) != 0 {
		t.Fatalf("before the merge: %+v; want none", d)
	}
	if _, c, err := f.Merge("other", "merge other", nil); err != nil || len(c) != 0 {
		t.Fatalf("merge: %v, %v", c, err)
	}
	d, err := Duplicates(w.Files, w.VCS)
	if err != nil || len(d) != 1 || d[0].ID != "REQ-AAAAA" || d[0].Keep != "docs/a.md" ||
		strings.Join(d[0].Rename, " ") != "docs/b.md" {
		t.Errorf("Duplicates: %+v, %v; want REQ-AAAAA, keep docs/a.md, rename docs/b.md", d, err)
	}
}

// U-T8: input is case-insensitive; I and L read as 1, O as 0.
func TestIDInputCaseInsensitive(t *testing.T) {
	for in, want := range map[string]string{"d-x92hb": "D-X92HB", "D-X92HB": "D-X92HB", "req-o1lio": "REQ-01110"} {
		if got := NormalID(in); got != want {
			t.Errorf("NormalID(%q) = %q; want %q", in, got, want)
		}
	}
}

// VC2.6 T4: a new decision record takes its ID from the service: the ledger holds it.
func TestWritersTake(t *testing.T) {
	w, _, _ := idSpace(t)
	ids, err := Take(w, "D", 1, "")
	if err != nil {
		t.Fatal(err)
	}
	taken, ok := Taken(w.Files)
	if !ok || !taken[ids[0]] {
		t.Errorf("the ledger %v does not hold %s", taken, ids[0])
	}
	r, err := Decide(w, photos())
	if err != nil {
		t.Fatal(err)
	}
	if taken, _ := Taken(w.Files); !taken[r.ID] {
		t.Errorf("the record %s is not in the ledger", r.ID)
	}
}
