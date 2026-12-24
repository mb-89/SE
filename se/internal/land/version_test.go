package land

import (
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testkit/faults"
)

// versioned is schema with the setting that names VERSION as the file with the project's version.
func versioned() state.Schema {
	return state.NewSchema(schema(), state.Schema{VersionKey: "VERSION"})
}

// versionWorld is world with a remote, and the version 1.3.0 on main. The branch work is checked out, with one commit.
func versionWorld(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	x, tree, g := world(t)
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "VERSION", "1.3.0\n")
	if _, conflicts, err := onto(g, "work", "main"); err != nil || len(conflicts) != 0 {
		t.Fatal(err, conflicts)
	}
	far(t, g)
	return x, tree, g
}

// onto checks out branch and merges other into it.
func onto(g *vcs.Fake, branch, other string) (string, []string, error) {
	if err := g.Checkout(branch); err != nil {
		return "", nil, err
	}
	return g.Merge(other, "merge "+other, nil)
}

// put commits the file p with the text.
func put(t *testing.T, tree *files.Fake, g *vcs.Fake, p, text string) {
	t.Helper()
	if err := tree.Seed(p, []byte(text)); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Commit("change "+p, nil, []string{p}); err != nil {
		t.Fatal(err)
	}
}

func versionOn(g *vcs.Fake, ref string) string {
	b, _ := g.Show(ref, "VERSION")
	return string(b)
}

// IF4.b: se push --bump raises the number in the one file by the word, and pushes it. No word leaves the number alone,
// and another word is refused.
func TestPushBumps(t *testing.T) {
	for _, c := range []struct{ word, want string }{{"patch", "1.3.1"}, {"minor", "1.4.0"}, {"major", "2.0.0"}, {"", "1.3.0"}} {
		x, _, g := versionWorld(t)
		a := Push(x, versioned(), c.word, verify)
		if a.Kind != cli.Done || versionOn(g, "origin/main") != c.want+"\n" ||
			strings.Contains(a.Result, "the version is "+c.want) != (c.word != "") {
			t.Errorf("bump %q: %+v, the version %q; want %s", c.word, a, versionOn(g, "origin/main"), c.want)
		}
	}
	x, _, g := versionWorld(t)
	was, _ := g.Tip("work")
	if a := Push(x, versioned(), "huge", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "patch, minor or major") {
		t.Errorf("another word: %+v", a)
	}
	if a := Push(x, state.NewSchema(schema(), state.Schema{VersionKey: ""}), "patch", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, VersionKey) {
		t.Errorf("no setting: %+v; want a remedy with the setting", a)
	}
	if now, _ := g.Tip("work"); now != was || versionOn(g, "origin/main") != "1.3.0\n" {
		t.Error("a refused word changed something")
	}
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	if a := PushWork(x, versioned(), "patch", verify); a.Kind != cli.Refusal || versionOn(g, "main") != "1.3.0\n" {
		t.Errorf("on the default branch: %+v", a)
	}
}

// IF4.b, the owner's rule: two branches from one commit that raise by one word get one number, and both merge.
func TestTwoPushesOneNumber(t *testing.T) {
	x, tree, g := versionWorld(t)
	if err := errors.Join(g.Checkout("main"), g.CheckoutNew("other")); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "c.md", "c\n")
	for _, branch := range []string{"work", "other"} {
		if err := g.Checkout(branch); err != nil {
			t.Fatal(err)
		}
		if a := Push(x, versioned(), "minor", verify); a.Kind != cli.Done || versionOn(g, "origin/main") != "1.4.0\n" {
			t.Fatalf("%s: %+v, the version %q; want 1.4.0", branch, a, versionOn(g, "origin/main"))
		}
	}
}

// IF4.b: a branch that is pushed twice before it merges rises once: here a check stops the first push. A merge of the
// default branch in between changes nothing. After its merge the branch may raise again.
func TestBumpTwice(t *testing.T) {
	x, tree, g := versionWorld(t)
	put(t, tree, g, "ch6/contracts.json", noUsers)
	a := Push(x, versioned(), "patch", verify)
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+a.Note.Remedy, "1.3.1") || versionOn(g, "work") != "1.3.1\n" {
		t.Fatalf("a push that a check stops: %+v; want the raise kept and named", a)
	}
	put(t, tree, g, "ch6/contracts.json", `{"contracts": {}}`+"\n")
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "d.md", "d\n")
	if err := g.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	if _, conflicts, err := onto(g, "work", "main"); err != nil || len(conflicts) != 0 {
		t.Fatal(err, conflicts)
	}
	if a := Push(x, versioned(), "patch", verify); a.Kind != cli.Done || versionOn(g, "origin/main") != "1.3.1\n" {
		t.Fatalf("again: %+v, the version %q; want 1.3.1", a, versionOn(g, "origin/main"))
	}
	put(t, tree, g, "e.md", "e\n")
	if a := Push(x, versioned(), "patch", verify); a.Kind != cli.Done || versionOn(g, "origin/main") != "1.3.2\n" {
		t.Fatalf("after the merge: %+v, the version %q; want 1.3.2", a, versionOn(g, "origin/main"))
	}
}

// IF4.b: the push of a card's branch raises too, and the default branch stays. A second push of the branch raises nothing.
func TestPushOfACardBumps(t *testing.T) {
	x, tree, g := versionWorld(t)
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, state.FlowTool, "the tool of the flow\n")
	if err := errors.Join(g.Push("origin", "main"), g.CheckoutNew("work/12")); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"f.md", "g.md"} {
		put(t, tree, g, p, "text\n")
		if a := Push(x, versioned(), "minor", verify); a.Kind != cli.Done || !strings.Contains(a.Result, "the version is 1.4.0") {
			t.Fatalf("%s: %+v", p, a)
		}
		if card, main := versionOn(g, "origin/work/12"), versionOn(g, "origin/main"); card != "1.4.0\n" || main != "1.3.0\n" {
			t.Fatalf("%s: the card has %q and main %q; want 1.4.0 and 1.3.0", p, card, main)
		}
	}
}

// IF4.b: two raises that differ are a conflict, whose remedy is the higher number. A raise after that lowers nothing.
func TestTwoRaisesThatDiffer(t *testing.T) {
	x, tree, g := versionWorld(t)
	if err := errors.Join(g.Checkout("main"), g.CheckoutNew("other")); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "c.md", "c\n")
	if a := Push(x, versioned(), "minor", verify); a.Kind != cli.Done {
		t.Fatalf("other: %+v", a)
	}
	if err := g.Checkout("work"); err != nil {
		t.Fatal(err)
	}
	if a := Push(x, versioned(), "patch", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "keep the higher number in VERSION, commit, then se push") {
		t.Fatalf("work: %+v; want the conflict with its remedy", a)
	}
	put(t, tree, g, "VERSION", "1.4.0\n") // as the person joins them
	if _, conflicts, err := onto(g, "work", "origin/main"); err != nil || len(conflicts) != 0 {
		t.Fatal(err, conflicts)
	}
	if a := Push(x, versioned(), "patch", verify); a.Kind != cli.Done || versionOn(g, "origin/main") != "1.4.0\n" {
		t.Fatalf("joined: %+v, the version %q; want 1.4.0", a, versionOn(g, "origin/main"))
	}
}

// F15.e: a release takes the number of the file, and refuses the one that has a tag already.
func TestReleaseTakesTheVersion(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	put(t, tree, g, "VERSION", "1.3.0\n")
	ask := func() (cli.Answer, string) {
		var out strings.Builder
		a := Release(x, versioned(), cli.Term{In: strings.NewReader("y\n"), Out: &out}, verify)
		return a, out.String()
	}
	if a, out := ask(); a.Result != "tagged v1.3.0 on release; not pushed: no remote" || !strings.HasPrefix(out, "1.3.0 (first release) on release") {
		t.Fatalf("the first release: %+v\n%s", a, out)
	}
	put(t, tree, g, "a.md", "more\n")
	if a, _ := ask(); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "v1.3.0") || a.Note.Remedy != "se push --bump patch, then se release" {
		t.Fatalf("the same number again: %+v", a)
	}
	put(t, tree, g, "VERSION", "1.4.0\n")
	if a, out := ask(); a.Result != "tagged v1.4.0 on release; not pushed: no remote" || !strings.HasPrefix(out, "1.4.0 (minor) on release") {
		t.Fatalf("the next number: %+v\n%s", a, out)
	}
	put(t, tree, g, "VERSION", "soon\n")
	if a, _ := ask(); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, `"soon"`) {
		t.Fatalf("no number: %+v", a)
	}
}

// IF4.b: a number that the person typed and did not commit is not lost: the raise is refused, and the file stays.
func TestBumpKeepsATypedNumber(t *testing.T) {
	x, tree, g := versionWorld(t)
	_ = tree.Seed("VERSION", []byte("5.0.0\n"))
	was, _ := g.Tip("work")
	a := Push(x, versioned(), "patch", verify)
	b, _ := tree.Read("VERSION")
	if now, _ := g.Tip("work"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "VERSION") || string(b) != "5.0.0\n" || now != was {
		t.Errorf("%+v, the file holds %q; want a refusal and 5.0.0", a, b)
	}
}

// A raise that fails names the way that raises: se push alone would push without it.
//
// serves: IF4.b
func TestTheWayOnAfterARaiseThatFails(t *testing.T) {
	x, _, g := versionWorld(t)
	x.VCS = hooked{g}
	if a := Push(x, versioned(), "minor", verify); a.Kind != cli.Critical || !strings.HasPrefix(a.Note.Remedy, "se push --bump minor") {
		t.Errorf("%+v", a)
	}
	x.VCS = g
	if a := Push(x, versioned(), "minor", verify); a.Kind != cli.Done || versionOn(g, "origin/main") != "1.4.0\n" {
		t.Errorf("again: %+v, the version %q", a, versionOn(g, "origin/main"))
	}
}

// Settings that do not read stop what rests on them, before anything moves. On the default alone SE would take another branch, or no file
// for the number. The first read is the one of the release branch: the conflict of the merge comes after it.
//
// serves: F15.e, IF4.b
func TestNothingRestsOnSettingsThatDoNotRead(t *testing.T) {
	const cause, ofProject = "cannot read the settings (", "cannot read the settings of the project (" // a push counts on those of the chat too
	named := state.NewSchema(schema(), state.Schema{VersionKey: ""})                                   // the default names no file: the project does
	broken := func(t *testing.T, tree *files.Fake, g *vcs.Fake) { put(t, tree, g, "se.yaml", "release: [\n") }
	x, tree, g := versionWorld(t)
	broken(t, tree, g)
	for _, on := range []string{"work", "work/12"} { // the second is the branch of a card, in a project of the flow
		if on != "work" {
			mustDo(t, g.CheckoutNew(on))
			put(t, tree, g, state.FlowTool, "the tool of the flow\n")
		}
		a := Push(x, named, "patch", verify)
		if a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, cause) || !strings.HasSuffix(a.Note.Remedy, "then se push --bump patch") || versionOn(g, on) != "1.3.0\n" {
			t.Errorf("%s: %+v", on, a)
		}
	}
	x, tree, g, _ = releaseWorld(t)
	put(t, tree, g, "a.md", "one\n")
	mustDo(t, g.Checkout("release"))
	put(t, tree, g, "a.md", "two\n")
	mustDo(t, g.Checkout("main"))
	broken(t, tree, g)
	if a, _ := release(x, "y\n"); !strings.HasPrefix(a.Note.Cause, ofProject) || !strings.HasSuffix(a.Note.Remedy, "then se release") {
		t.Errorf("a release: %+v", a)
	}
	// the settings that read at first and not later: the file of the number
	x, tree, g, _ = releaseWorld(t)
	put(t, tree, g, "VERSION", "5.0.0\n")
	put(t, tree, g, "se.yaml", "components: {se: {config: {sentinel: {release.version-file: VERSION}}}}\n")
	for at := 1; ; at++ {
		f := &oneRead{Files: tree, at: at}
		x.Files = f
		var out strings.Builder
		a := Release(x, named, cli.Term{In: strings.NewReader("n\n"), Out: &out}, verify)
		if f.n < at {
			break
		}
		if a.Kind == cli.Done && !strings.HasPrefix(out.String(), "5.0.0 ") || a.Kind != cli.Done && !strings.Contains(a.Note.Cause, "the disk is gone") {
			t.Errorf("the read %d of the settings fails: %+v\n%s", at, a, out.String())
		}
	}
}

// oneRead fails the read of se.yaml that has the number at.
type oneRead struct {
	sio.Files
	at, n int
}

func (f *oneRead) Read(p string) ([]byte, error) {
	if p == "se.yaml" {
		if f.n++; f.n == f.at {
			return nil, errors.New("the disk is gone")
		}
	}
	return f.Files.Read(p)
}

// A key with nothing behind it sets nothing: the default holds, and no release goes to a branch with the name of nothing.
//
// serves: F15.e
func TestAnEmptySettingIsTheDefault(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	put(t, tree, g, "se.yaml", "components: {se: {config: {sentinel: {release.branch: }}}}\n")
	if a, _ := release(x, "y\n"); a.Kind != cli.Done || !strings.Contains(a.Result, "tagged v0.1.0 on release") {
		t.Errorf("%+v", a)
	}
}

// A setting that breaks in the middle of a push stops it before it moves anything: the default branch here stays behind the remote's.
//
// serves: IF4.b
func TestSettingsThatBreakMoveNoBranch(t *testing.T) {
	var met atomic.Int64
	faults.Each(t, func(t *testing.T, d *faults.Doors) {
		x, _, g := versionWorld(t)
		machine(t, g)("c.md", "c\n")
		was, err := g.Tip("main")
		if err != nil {
			t.Fatal(err)
		}
		a := Push(d.Wrap(x), versioned(), "", verify)
		if !strings.HasPrefix(a.Note.Cause, "cannot read the settings of the project (") {
			return
		}
		met.Add(1)
		if now, _ := g.Tip("main"); now != was {
			t.Errorf("%s fails, and main moved from %.7s to %.7s: %+v", d.Last, was, now, a.Note)
		}
	}, inLand)
	if met.Load() == 0 {
		t.Error("no fault hits the setting")
	}
}
