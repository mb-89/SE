package checks

import (
	"errors"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
)

const ruleOf = "template: manifest/1\nelement: a\nrules:\n  - id: a-001\n    name: git.one\n"

// solved is Git with one join, whose content is that of the commit as: the fake solves no conflict by hand.
type solved struct {
	*vcs.Fake
	as string
}

func (s solved) Joins(ref, remote string) ([]sio.Join, error) {
	js, err := s.Fake.Joins(ref, remote)
	for i := range js {
		js[i].ID = s.as
	}
	return js, err
}

// joined is a project whose commit j joins two sides: each side changes files, and result is what the join has of them.
// A file with the text "-" is not there. later is the message of a commit after the join, "" for none.
func joined(t *testing.T, ours, theirs, result map[string]string, message, later string) (sio.IO, string) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: ModuleName}})
	g := vcs.NewFake(tree)
	g.Init("main")
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil)}
	put := func(what string, m map[string]string) string {
		t.Helper()
		var ps []string
		for p, s := range m {
			ps = append(ps, p)
			if s == "-" {
				tree.Delete(p)
			} else {
				_ = tree.Seed(p, []byte(s))
			}
		}
		if len(ps) == 0 {
			ps = []string{strings.Fields(what)[0] + ".txt"}
			_ = tree.Seed(ps[0], []byte(what))
		}
		id, err := g.Commit(what, nil, ps)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	base := put("base", map[string]string{"a_test.go": "package a\n\nfunc TestOld(t *testing.T) {}\n", "se/a/module.yaml": ruleOf})
	_ = g.CheckoutNew("side")
	put("theirs bring TestNew and git.two", theirs)
	_ = g.Checkout("main")
	put("ours", ours)
	id, conflicts, err := g.Merge("side", message, nil)
	if err != nil || len(conflicts) > 0 {
		t.Fatalf("%v %v", conflicts, err)
	}
	if len(result) > 0 { // the join itself, as a person solves it by hand
		id = put("solve", result)
		x.VCS = solved{g, id}
	}
	if later != "" {
		put(later, nil)
	}
	return x, base
}

// serves: F26.a
// A join that drops what one side brought is an error of the push that brings it, and the finding names the thing, its file and
// the parent that has it. What one side took away on purpose, what a message names, and what moved to another file, is none.
func TestAJoinThatLosesWork(t *testing.T) {
	const added = "package a\n\nfunc TestOld(t *testing.T) {}\n\nfunc TestNew(t *testing.T) {}\n"
	const old = "package a\n\nfunc TestOld(t *testing.T) {}\n"
	two := ruleOf + "  - id: a-002\n    name: git.two\n"
	for name, c := range map[string]struct {
		ours, theirs, result map[string]string
		message, later, want string
	}{
		"nothing is lost":         {theirs: map[string]string{"a_test.go": added}, want: ""},
		"a test":                  {theirs: map[string]string{"a_test.go": added}, result: map[string]string{"a_test.go": old}, want: "test TestNew"},
		"a rule":                  {theirs: map[string]string{"se/a/module.yaml": two}, result: map[string]string{"se/a/module.yaml": ruleOf}, want: "error git.two"},
		"what both had":           {result: map[string]string{"a_test.go": "-"}, want: "test TestOld"},
		"one side took it away":   {ours: map[string]string{"a_test.go": "-"}, want: ""},
		"it moved":                {theirs: map[string]string{"a_test.go": added}, result: map[string]string{"a_test.go": old, "b_test.go": "package a\n\nfunc TestNew(t *testing.T) {}\n"}, want: ""},
		"the join says it":        {theirs: map[string]string{"a_test.go": added}, result: map[string]string{"a_test.go": old}, message: "Join side\n\nTestNew goes: the other side has it.", want: ""},
		"a later commit says it":  {theirs: map[string]string{"a_test.go": added}, result: map[string]string{"a_test.go": old}, later: "TestNew went with the old door", want: ""},
		"a longer name is not it": {theirs: map[string]string{"a_test.go": added}, result: map[string]string{"a_test.go": old}, later: "TestNewer stays", want: "test TestNew"},
	} {
		if c.message == "" {
			c.message = "Join side"
		}
		x, base := joined(t, c.ours, c.theirs, c.result, c.message, c.later)
		fs, left, err := LostInJoins(x, Span{From: base, To: "HEAD"})
		if err != nil || left != 0 {
			t.Fatal(left, err)
		}
		switch {
		case c.want == "" && len(fs) == 0:
		case len(fs) != 1 || c.want == "" || !strings.Contains(fs[0].Cause, "lost the "+c.want+",") || fs[0].Severity != "error" || fs[0].Remedy == "":
			t.Errorf("%s: %+v; want %q", name, fs, c.want)
		}
	}
}

// In a shallow clone, as each cloud session has, the push brings the commits that are missing and compares the join. With no way to
// them it says how many joins it did not compare.
func TestAJoinInAShallowClone(t *testing.T) {
	const added = "package a\n\nfunc TestOld(t *testing.T) {}\n\nfunc TestNew(t *testing.T) {}\n"
	for remote, want := range map[string]int{"origin": 0, "": 1, "gone": 1} {
		x, base := joined(t, nil, map[string]string{"a_test.go": added}, map[string]string{"a_test.go": "package a\n\nfunc TestOld(t *testing.T) {}\n"}, "Join side", "")
		g := x.VCS.(solved)
		side, err := g.Head("side")
		if err != nil {
			t.Fatal(err)
		}
		if err := g.AddRemote("origin", "/far.git"); err != nil {
			t.Fatal(err)
		}
		g.SetCut(side.ID)
		fs, left, err := LostInJoins(x, Span{Remote: remote, From: base, To: "HEAD"})
		if err != nil || left != want || len(fs) != 1-want {
			t.Errorf("remote %q: %+v, %d not compared, %v; want %d", remote, fs, left, err, want)
		}
	}
}

// counted is Git that counts the files read of commits.
type counted struct {
	solved
	shows *int
}

func (c counted) Show(ref, p string) ([]byte, error) {
	*c.shows++
	return c.solved.Show(ref, p)
}

// A join that a push of this machine found whole is not read again by the next one; one that lost something is, until it is whole.
func TestAJoinIsComparedOnce(t *testing.T) {
	const added = "package a\n\nfunc TestOld(t *testing.T) {}\n\nfunc TestNew(t *testing.T) {}\n"
	for name, c := range map[string]struct {
		result map[string]string
		lost   int
	}{"whole": {map[string]string{"a_test.go": added}, 0}, "with a loss": {map[string]string{"a_test.go": "package a\n\nfunc TestOld(t *testing.T) {}\n"}, 1}} {
		x, base := joined(t, nil, map[string]string{"a_test.go": added, "b_test.go": "package a\n"}, map[string]string{"c.txt": "c"}, "Join side", "")
		if c.lost > 0 {
			x, base = joined(t, nil, map[string]string{"a_test.go": added}, c.result, "Join side", "")
		}
		shows := 0
		x.VCS, x.Hub = counted{x.VCS.(solved), &shows}, kvHub(t)
		var reads []int
		for range 2 {
			shows = 0
			fs, _, err := LostInJoins(x, Span{From: base, To: "HEAD"})
			if err != nil || len(fs) != c.lost {
				t.Fatalf("%s: %+v %v", name, fs, err)
			}
			reads = append(reads, shows)
		}
		if reads[0] == 0 || (reads[1] == 0) != (c.lost == 0) {
			t.Errorf("%s: %d files read, then %d", name, reads[0], reads[1])
		}
		if ids := wholeJoins(x); len(ids) != 1-c.lost {
			t.Errorf("%s: the hub has %v", name, ids)
		}
	}
}

// serves: F26.a
// Two branches take the same next number, and Git joins both entries: the finding names both places and a number that is free here and
// on the branches of the remote. A number that one side gave, or that has another one later, is none.
func TestANumberThatEachSideTook(t *testing.T) {
	manifest := func(errs ...string) string {
		s := "template: manifest/1\nelement: a\nerrors:\n"
		for _, e := range errs {
			id, name, _ := strings.Cut(e, " ")
			s += "  - id: " + id + "\n    name: " + name + "\n"
		}
		return s
	}
	const p = "se/a/module.yaml"
	for name, c := range map[string]struct {
		theirs, result, later string
		want                  string
	}{
		"each side":      {manifest("a-001 x.one", "a-002 x.theirs"), manifest("a-001 x.one", "a-002 x.ours", "a-002 x.theirs"), "", "a-002 twice: at " + p + ":6 (x.ours) and at " + p + ":8 (x.theirs)"},
		"one side":       {manifest("a-001 x.one", "a-002 x.theirs"), manifest("a-001 x.one", "a-002 x.theirs", "a-003 x.ours"), "", ""},
		"repaired later": {manifest("a-001 x.one", "a-002 x.theirs"), manifest("a-001 x.one", "a-002 x.ours", "a-002 x.theirs"), manifest("a-001 x.one", "a-002 x.ours", "a-003 x.theirs"), ""},
	} {
		x, tree, base := numbered(t, p, manifest("a-001 x.one"), manifest("a-001 x.one", "a-002 x.ours"), c.theirs, c.result)
		g := x.VCS.(told)
		if c.later != "" {
			_ = tree.Seed(p, []byte(c.later))
			if _, err := g.Commit("another number", nil, []string{p}); err != nil {
				t.Fatal(err)
			}
		}
		fs, _, err := LostInJoins(x, Span{Remote: "origin", From: base, To: "HEAD"})
		if err != nil || len(fs) != min(1, len(c.want)) || c.want != "" && (!strings.Contains(fs[0].Cause, c.want) || fs[0].Rule != NumberRule) {
			t.Fatalf("%s: %+v %v; want %q", name, fs, err, c.want)
		}
		if c.want != "" && !strings.Contains(fs[0].Remedy, "give x.theirs the number a-005") { // the branch far of origin has a-004
			t.Errorf("%s: %q", name, fs[0].Remedy)
		}
	}
}

// numbered is a project in which the file p has the text base, then each side has its own, and the join has result. A branch of origin
// that is not in the join has a-004.
func numbered(t *testing.T, p, base, ours, theirs, result string) (sio.IO, *files.Fake, string) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: ModuleName}})
	g := vcs.NewFake(tree)
	g.Init("main")
	put := func(text string) string {
		t.Helper()
		_ = tree.Seed(p, []byte(text))
		id, err := g.Commit("x", nil, []string{p})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	from := put(base)
	g.InitBare("/far.git")
	if err := errors.Join(g.AddRemote("origin", "/far.git"), g.CheckoutNew("far")); err != nil {
		t.Fatal(err)
	}
	put(strings.Replace(base, "a-001", "a-004", 1))
	if err := errors.Join(g.Push("origin", "far"), g.Checkout("main"), g.CheckoutNew("side")); err != nil {
		t.Fatal(err)
	}
	right := put(theirs)
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	left := put(ours)
	j := sio.Join{ID: put(result), Message: "Join side", Parents: []string{left, right}, Bases: []string{from}}
	return sio.IO{Files: tree, VCS: told{g, j}, Harness: harness.NewFake(nil)}, tree, from
}

// told is Git that tells of one join, which the fake cannot make: both sides changed the same lines.
type told struct {
	*vcs.Fake
	join sio.Join
}

func (g told) Joins(string, string) ([]sio.Join, error) { return []sio.Join{g.join}, nil }
