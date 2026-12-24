package vc

import (
	"bytes"
	"crypto/rand"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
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
	return Workspace{Files: tree, VCS: f, By: by, IDs: NewIDs(), Used: usedIn(tree), Branches: NewBranchIDs()}, f, tree
}

// usedIn stands in for the item index: the IDs that the files of the tree use.
func usedIn(tree *files.Fake) func(string, []string) ([]string, int, error) {
	return func(prefix string, ids []string) (used []string, count int, err error) {
		in := map[string]bool{}
		for p, b := range tree.Snapshot() {
			in[NameID(p)] = true
			if strings.HasSuffix(p, ".md") {
				in[NormalID(ItemID(b))] = true
			}
		}
		for id := range in {
			if strings.HasPrefix(id, prefix+"-") {
				count++
			}
		}
		for _, id := range ids {
			if in[id] {
				used = append(used, id)
			}
		}
		return used, count, nil
	}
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

// silent is a Git that does not answer.
type silent struct{ sio.VersionControl }

func (silent) Tips() (map[string]string, error) { return nil, vcs.ErrLate }
func (silent) Head(string) (sio.Commit, error)  { return sio.Commit{}, vcs.ErrLate }
func (silent) Untracked() ([]string, error)     { return nil, vcs.ErrLate }

// While Git does not say which IDs the branches hold, nobody gets one: it can be in use there.
func TestNoIDWhileGitIsSilent(t *testing.T) {
	w, f, _ := idSpace(t)
	w.VCS = silent{f}
	if _, git, err := known(w); err == nil || !git {
		t.Errorf("git %v, %v; want why the branches cannot be read", git, err)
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
	taken, err := Taken(w.Files)
	if err != nil || !taken[ids[0]] {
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

// gitCalls counts what a take asks Git.
type gitCalls struct {
	sio.VersionControl
	calls []string
}

func (g *gitCalls) note(c string) { g.calls = append(g.calls, c) }
func (g *gitCalls) Tips() (map[string]string, error) {
	g.note("tips")
	return g.VersionControl.Tips()
}
func (g *gitCalls) Files(ref string) ([]string, error) {
	g.note("files")
	return g.VersionControl.Files(ref)
}
func (g *gitCalls) Changed(ref string) ([]string, error) {
	g.note("changed")
	return g.VersionControl.Changed(ref)
}
func (g *gitCalls) Show(ref, p string) ([]byte, error) {
	g.note("show")
	return g.VersionControl.Show(ref, p)
}

// A take after the first reads the tips of the branches and nothing else: its cost does not grow with the project. A
// branch with a new commit is read again, and the ID on it is known.
func TestASecondTakeReadsNoTree(t *testing.T) {
	w, f, tree := idSpace(t)
	g := &gitCalls{VersionControl: f}
	w.VCS = g
	take := func() []string {
		t.Helper()
		g.calls = nil
		ids, err := Take(w, "RSK", 1, "")
		if err != nil {
			t.Fatal(err)
		}
		return ids
	}
	take()
	if take(); strings.Join(g.calls, " ") != "tips" {
		t.Errorf("a second take asked Git: %v; want the tips only", g.calls)
	}
	if err := f.CheckoutNew("other"); err != nil {
		t.Fatal(err)
	}
	seed(t, tree, "docs/one.md", "---\nid: RSK-AAAAA\n---\n")
	if _, err := f.Commit("risk", nil, []string{"docs"}); err != nil {
		t.Fatal(err)
	}
	if err := f.Checkout("wp-3"); err != nil {
		t.Fatal(err)
	}
	w.Rand = first(append(body("AAAAA"), body("CCCCC")...)...)
	if ids := take(); ids[0] != "RSK-CCCCC" {
		t.Errorf("after a commit on another branch the take gave %v; want RSK-CCCCC", ids)
	}
}

// heldGit is a Git whose first read of a tree tells that it began, and waits until it may end.
type heldGit struct {
	sio.VersionControl
	hold func()
}

func (g heldGit) Files(ref string) ([]string, error) {
	g.hold()
	return g.VersionControl.Files(ref)
}

// A take reads the branches of its project, and asks the item index, with no lock that a take of another project needs. A
// take that comes meanwhile gets its IDs at once, and never one that the first one drew.
func TestASlowProjectHoldsNoOther(t *testing.T) {
	for _, at := range []string{"branches", "index"} {
		t.Run(at, func(t *testing.T) {
			slow, _, _ := idSpace(t)
			quick, _, _ := idSpace(t)
			quick.IDs = slow.IDs
			began, end := make(chan struct{}), make(chan struct{})
			hold := sync.OnceFunc(func() { close(began); <-end })
			if at == "branches" {
				slow.VCS = heldGit{slow.VCS, hold}
			} else {
				used := slow.Used
				slow.Used = func(prefix string, ids []string) ([]string, int, error) { hold(); return used(prefix, ids) }
			}
			slow.Rand = first(append(body("AAAAA"), body("BBBBB")...)...)
			quick.Rand = first(append(body("AAAAA"), body("CCCCC")...)...)
			type got struct {
				ids []string
				err error
			}
			take := func(w Workspace) <-chan got {
				out := make(chan got, 1)
				go func() { ids, err := Take(w, "REQ", 1, ""); out <- got{ids, err} }()
				return out
			}
			one := take(slow)
			<-began
			two := take(quick)
			var b got
			select {
			case b = <-two:
				close(end)
			case <-time.After(5 * time.Second): // a hang guard only
				t.Error("the take of the other project waits for the slow one")
				close(end)
				b = <-two
			}
			a := <-one
			if a.err != nil || b.err != nil || len(a.ids) != 1 || len(b.ids) != 1 || a.ids[0] == b.ids[0] {
				t.Errorf("the takes gave %v and %v; want two IDs", a, b)
			}
		})
	}
}

// Two takes of one project that name one new prefix at once add it once, and both get IDs.
func TestTwoTakersOfANewPrefix(t *testing.T) {
	w, _, tree := idSpace(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := Take(w, "XYZ", 1, "a test bench"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := strings.Count(readFile(t, tree, "se.yaml"), "XYZ"); n != 1 {
		t.Errorf("se.yaml names the prefix %d times", n)
	}
}

// C13: a new prefix writes nothing into the se.yaml of another tool.
func TestANewPrefixNeedsAnSEProject(t *testing.T) {
	const runme = "runme:\n  run: x\n"
	w, _, tree := idSpace(t)
	seed(t, tree, "se.yaml", runme)
	if _, err := Take(w, "XYZ", 1, "a test bench"); err == nil || !strings.Contains(err.Error(), "no SE project") {
		t.Errorf("%v; want a refusal", err)
	}
	if got := readFile(t, tree, "se.yaml"); got != runme {
		t.Errorf("se.yaml %q", got)
	}
}

// The id of a page of a docs site is no ID of an item; an id with the form of an ID is, and so is any id of a page that says
// what the item is.
func TestItemIDOfAPage(t *testing.T) {
	for front, want := range map[string]string{
		"id: intro": "", "id: 1_simple_cli\ntitle: A CLI": "", "id: getting-started\nsidebar_position: 2": "", "id: a-guide": "", "id: tab-panes": "", "id: 404": "",
		"id: R1": "R1", "id: REQ-7K3MQ": "REQ-7K3MQ", "id: req-aaaaa": "req-aaaaa", "id: A": "A", "id: F31.a": "F31.a", `id: "UC-2"`: "UC-2",
		"id: Budget\nkind: requirement": "Budget", "id: Story 4\ntraces: []": "Story 4",
		"title: x\n  id: R1": "", "se:\n  template: se-std/pugh@1.0.0\n  id: pump\n  state: draft": "pump", "se:\n  id: intro\nauthor:\n  state: Ohio": "",
	} {
		page := "---\n" + front + "\n---\n# T\n"
		for _, b := range []string{page, strings.ReplaceAll(page, "\n", "\r\n")} {
			if got := ItemID([]byte(b)); got != want {
				t.Errorf("%q: %q; want %q", b, got, want)
			}
		}
		if got := ItemID([]byte(strings.ReplaceAll("---\n"+front+"\n---\n# T\n", "\n", "\r\n"))); got != want {
			t.Errorf("with the line ends of Windows: %q: %q; want %q", front, got, want)
		}
	}
}

// A checkout on Windows can have each line end as CR LF: an item stays an item.
func TestAnItemWithWindowsLineEnds(t *testing.T) {
	page := "---\nid: R1\nkind: requirement\n---\n# T\n"
	if got := ItemID([]byte(strings.ReplaceAll(page, "\n", "\r\n"))); got != "R1" {
		t.Errorf("the ID is %q; want R1", got)
	}
}
