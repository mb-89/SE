package checks

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
)

const ruleOf = "template: manifest/1\nelement: a\nsentinel:\n  - name: git.one\n"

// solved is Git with one join, whose content is that of the commit as: the fake solves no conflict by hand.
type solved struct {
	*vcs.Fake
	as string
}

func (s solved) Joins(ref string) ([]sio.Join, error) {
	js, err := s.Fake.Joins(ref)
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

// F12: a join that drops what one side brought is an error of the push that brings it, and the finding names the thing, its file and
// the parent that has it. What one side took away on purpose, what a message names, and what moved to another file, is none.
func TestAJoinThatLosesWork(t *testing.T) {
	const added = "package a\n\nfunc TestOld(t *testing.T) {}\n\nfunc TestNew(t *testing.T) {}\n"
	const old = "package a\n\nfunc TestOld(t *testing.T) {}\n"
	two := ruleOf + "  - name: git.two\n"
	for name, c := range map[string]struct {
		ours, theirs, result map[string]string
		message, later, want string
	}{
		"nothing is lost":         {theirs: map[string]string{"a_test.go": added}, want: ""},
		"a test":                  {theirs: map[string]string{"a_test.go": added}, result: map[string]string{"a_test.go": old}, want: "test TestNew"},
		"a guard rule":            {theirs: map[string]string{"se/a/module.yaml": two}, result: map[string]string{"se/a/module.yaml": ruleOf}, want: "guard rule git.two"},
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
		fs, left, err := LostInJoins(x, "", base, "HEAD")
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
		fs, left, err := LostInJoins(x, remote, base, "HEAD")
		if err != nil || left != want || len(fs) != 1-want {
			t.Errorf("remote %q: %+v, %d not compared, %v; want %d", remote, fs, left, err, want)
		}
	}
}
