package checks

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/state"
)

// The parking fee project with the whole chain: a use case, the requirements that serve it, a design element, the code and
// its tests.
const (
	useCases = "# Use cases\n\n## UC1 Park for a day\n\nThe driver parks for a day and pays at most 15 euros.\n\n## UC2 Lose the ticket\n\nThe driver has no ticket and pays a flat fee.\n"
	chainReq = "# Requirements\n\n- R1: a day costs at most 15 euros\n  serves: UC1\n- R2: the first hour is free (serves UC1)\n- R3: a lost ticket costs 30 euros (serves UC2)\n"
	chainDes = "---\nid: D1\nkind: element\nserves: [R1, R2]\n---\n\nThe fee is a function of the hours, with a cap.\n"
	chainSrc = "# serves: D1\nMAX = 15\n\ndef fee(h): return min(2 * h, MAX)\n"
	chainTst = "# serves: R1\ndef test_max():\n    assert fee(24) == 15\n\n\n# serves: R2\ndef test_free():\n    assert fee(1) == 0\n\n\n# serves: R3\ndef test_lost():\n    assert lost() == 30\n"
)

// chain is that project with a remote whose main holds it, on the branch work.
func chain(t *testing.T) (x sio.IO, write func(p, text string), commit func(string)) {
	t.Helper()
	x = ruleWorld(t, map[string]string{"docs/use-cases.md": useCases, "docs/requirements.md": chainReq, "docs/design/D1.md": chainDes,
		"fee.py": chainSrc, "tests/test_fee.py": chainTst})
	g := x.VCS.(*vcs.Fake)
	g.InitBare("/far")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	if err := g.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	looked(t, x)
	write = func(p, text string) {
		t.Helper()
		if err := x.Files.(*files.Fake).Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	commit = func(m string) {
		t.Helper()
		if _, err := x.VCS.Commit(m, nil, []string{"."}); err != nil {
			t.Fatal(err)
		}
	}
	return x, write, commit
}

// pushed brings the work to the remote's main.
func pushed(t *testing.T, x sio.IO) {
	t.Helper()
	c, err := x.VCS.Head("HEAD")
	if err == nil {
		err = x.VCS.FastForward("main", c.ID)
	}
	if err == nil {
		err = x.VCS.Push("origin", "main")
	}
	if err != nil {
		t.Fatal(err)
	}
}

// openLooks gives "R1<UC1" for each open look, in the order of work, without what follows with nobody asked (following).
func openLooks(t *testing.T, x sio.IO) string {
	t.Helper()
	ls, err := Looks(x)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range ls {
		if l.Follows {
			continue
		}
		at := l.At.short() + "<" + l.On.ID
		if l.Prepared != "" { // it does not fit, and waits for the yes of the person
			at += "?"
		}
		out = append(out, at)
	}
	return strings.Join(out, " ")
}

// following gives "D1<R1" for each design and work package that follows a changed text, with a "!" when an agent shows a consequence.
func following(t *testing.T, x sio.IO) string {
	t.Helper()
	ls, err := Looks(x)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range ls {
		if !l.Follows {
			continue
		}
		at := l.At.ID + "<" + l.On.ID
		if l.Prepared != "" {
			at += "!"
		}
		out = append(out, at)
	}
	return strings.Join(out, " ")
}

func (n Node) short() string { return n.ID[strings.LastIndex(n.ID, ":")+1:] }

func wantOpen(t *testing.T, x sio.IO, when, want string) {
	t.Helper()
	if got := openLooks(t, x); got != want {
		t.Errorf("%s: open %q; want %q", when, got, want)
	}
}

// Before a change, as a question: what rests on an item, over every step of the chain in the order of work, each with the
// reason of its link; and what the item rests on.
func TestWhatDoesThisTouch(t *testing.T) {
	x, _, _ := chain(t)
	for id, want := range map[string]string{
		"UC1": `UC1 Park for a day (use case, docs/use-cases.md:3)
rests on: nothing
a change touches 6, in the order of work:
  requirement R1 a day costs at most 15 euros (docs/requirements.md:3): serves UC1
  requirement R2 the first hour is free (docs/requirements.md:5): serves UC1
  element     D1 The fee is a function of the hours, with a cap. (docs/design/D1.md:7): serves R1, R2
  code        fee.py: serves D1
  test        tests/test_fee.py::test_max: serves R1
  test        tests/test_fee.py::test_free: serves R2
without UC1 nothing needs them`,
		"fee.py": `fee.py (code)
rests on 4, the nearest first:
  element     D1 The fee is a function of the hours, with a cap. (docs/design/D1.md:7): fee.py serves it
  requirement R1 a day costs at most 15 euros (docs/requirements.md:3): D1 serves it
  requirement R2 the first hour is free (docs/requirements.md:5): D1 serves it
  use case    UC1 Park for a day (docs/use-cases.md:3): R1, R2 serve it
a change touches: nothing`,
		"test_lost": `tests/test_fee.py::test_lost (test)
rests on 2, the nearest first:
  requirement R3 a lost ticket costs 30 euros (docs/requirements.md:6): test_lost serves it
  use case    UC2 Lose the ticket (docs/use-cases.md:7): R3 serves it
a change touches: nothing`,
	} {
		if a := Trace(x, []string{id}); a.Kind != cli.Done || a.Result != want {
			t.Errorf("%s\n got\n%s\n want\n%s", id, a.Result+a.Note.Cause, want)
		}
	}
	if a := Trace(x, []string{"UC9"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "UC1") {
		t.Errorf("an unknown id: %+v", a)
	}
}

// A facet is a question of its own (F31.a): what names another facet does not hang on it, and what names the whole does.
func TestTraceOfAFacet(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"reqs/F1.md": "---\nid: F1\ntitle: Trace\ntemplate: requirement\nkind: functional\nstatement: \"SE shall trace:\"\nfacets:\n" +
			"  - letter: a\n    name: Design\n    text: each element.\n  - letter: b\n    name: Tests\n    text: each test.\n" +
			"  - letter: c\n    name: Gaps\n    text: each gap.\ntraces: [UC1]\n---\n",
		"design/D1.md": "---\nid: D1\nkind: element\ntraces: [F1.a, F1.b]\n---\n",
		"design/D2.md": "---\nid: D2\nkind: element\ntraces: [F1.b]\n---\n",
		"src/a.go":     "// traces: D1\npackage src\n",
	})
	for id, want := range map[string]string{
		"F1.a": "a change touches 2, in the order of work:\n  element     D1 (design/D1.md:6): serves F1.a, F1.b\n  code        src/a.go: serves D1",
		"F1.c": "a change touches: nothing (a gap: nothing serves it)",
	} {
		want = id + " of F1 Trace (requirement, reqs/F1.md:2)\nrests on: nothing\n" + want
		if a := Trace(x, []string{id}); a.Result != want {
			t.Errorf("got\n%s\nwant\n%s", a.Result, want)
		}
	}
	if a := Trace(x, []string{"F1.d"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "F1 has no facet d") || a.Note.Remedy != "se trace F1" {
		t.Errorf("a facet that is not there: %+v", a)
	}
}

// The facets of a requirement item are those of its front matter (F31.a): a letter that was deleted moves no other, a "b. " in
// a text begins none, and each rests on what it names itself. The item wins from the line of a design note with its ID.
func TestTheFacetsAreThoseOfTheFrontMatter(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"design/N1.md": "# Design\n\n## N1 Notes\n\n- F1: a note on the budget\n",
		"reqs/F1.md": "---\nid: F1\ntitle: Budget\ntemplate: requirement\nkind: functional\nstatement: \"SE shall:\"\nfacets:\n" +
			"  - letter: a\n    name: Time\n    text: stay in mode b. fast.\n  - letter: c\n    name: Size\n    text: stay small.\n    traces: [UC2]\ntraces: [UC1]\n---\n",
		"use-cases/UC1.md": "---\nid: UC1\nkind: use-case\ntitle: Start\n---\n\nStart it\n",
		"use-cases/UC2.md": "---\nid: UC2\nkind: use-case\ntitle: Remove\n---\n\nRemove it\n",
	})
	for id, want := range map[string]string{"F1.a": "UC1", "F1.c": "UC2", "F1": "UC1 UC2"} {
		a := Trace(x, []string{id})
		if a.Kind != cli.Done || !strings.Contains(a.Result, "requirement, reqs/F1.md:2)") {
			t.Errorf("%s: %+v; want the item, and not the line of the note", id, a)
		}
		var got []string
		for _, u := range []string{"UC1", "UC2"} {
			if strings.Contains(a.Result, "use case    "+u) {
				got = append(got, u)
			}
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s rests on %v; want %s\n%s", id, got, want, a.Result)
		}
	}
	if a := Trace(x, []string{"F1.b"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "F1 has no facet b") {
		t.Errorf("a facet that was deleted: %+v", a)
	}
	n := newRun(x).graph()
	i, _, _ := n.find("F1")
	if got := n.nodes[i].as(edge{part: "c"}).says(); got != "SE shall: c. Size: stay small." {
		t.Errorf("F1.c says %q", got)
	}
}

// The question goes over the items of a project as they are: an item in front matter, a gap, a loop, a file that is gone and
// what no other item needs (F37.d).
func TestTraceOfItems(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"reqs/R1.md":    "---\nid: R1\nkind: requirement\ntraces: []\ntitle: \"Pump\"\n---\n\nIt pumps.\n",
		"reqs/R2.md":    "---\nid: R2\nkind: requirement\n---\n\nIt stops.\n",
		"reqs/R3.md":    "---\nid: R3\nkind: requirement\n---\n\nIt is red.\n",
		"design/D1.md":  "---\nid: D1\nkind: element\ntraces: [R1, D2]\n---\n",
		"design/D2.md":  "---\nid: D2\nkind: element\ntraces: [D1, R2]\n---\n",
		"src/a.go":      "// traces: D1\npackage src\n",
		"src/gone.go":   "// traces: R1\npackage src\n",
		"src/a_test.go": "package src\n\n// serves: R1\nfunc TestA(t *testing.T) { a() }\n",
	})
	x.Files.(*files.Fake).Delete("src/gone.go")
	want := `R1 Pump (requirement, reqs/R1.md:8)
rests on: nothing
a change touches 4, in the order of work:
  element     D1 (design/D1.md:6): serves R1, D2
  element     D2 (design/D2.md:6): serves D1
  code        src/a.go: serves D1
  test        src/a_test.go::TestA: serves R1
without R1 nothing needs: TestA`
	if a := Trace(x, []string{"R1"}); a.Result != want {
		t.Errorf("got\n%s\nwant\n%s", a.Result, want)
	}
	if a := Trace(x, []string{"R3"}); !strings.HasSuffix(a.Result, "a change touches: nothing (a gap: nothing serves it)") {
		t.Error(a.Result)
	}
	if a := Trace(x, nil); a.Kind != cli.Refusal || a.Note.Remedy != "se trace <id>" {
		t.Errorf("no id: %+v", a)
	}
}

// The ripple of story 3.2: a changed use case opens the look at what rests on it, and only there. When a requirement was
// changed for it, the next step opens; where the requirement still fits as it is, the ripple ends.
func TestTheRippleGoesStepByStep(t *testing.T) {
	x, write, commit := chain(t)
	wantOpen(t, x, "at the start", "")
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	wantOpen(t, x, "the use case changed", "R1<UC1 R2<UC1")
	commit("the use case")
	wantOpen(t, x, "and is committed", "R1<UC1 R2<UC1")
	write("docs/requirements.md", strings.Replace(chainReq, "at most 15 euros", "at most 20 euros", 1))
	wantOpen(t, x, "R1 follows", "R2<UC1 test_max<R1")
	if a := Fits(x, []string{"R2", "--why", "the first hour is another matter"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	wantOpen(t, x, "R2 fits as it is", "test_max<R1")
	commit("the requirement")
	write("tests/test_fee.py", strings.Replace(chainTst, "== 15", "== 20", 1))
	wantOpen(t, x, "the test follows", "")
	write("docs/design/D1.md", strings.Replace(chainDes, "a cap", "a cap for a day", 1))
	wantOpen(t, x, "a design opens nothing", "")
	commit("the rest")
	wantOpen(t, x, "all is committed", "")
}

// The other direction does not ripple: a changed requirement does not open its use case. A new item, a new wrap and a
// moved line open nothing.
func TestWhatOpensNothing(t *testing.T) {
	x, write, commit := chain(t)
	write("docs/requirements.md", "# Requirements\n\n- R3: a lost ticket costs\n  30 euros (serves UC2)\n- R2: the first hour is free (serves UC1)\n- R1: a day costs at most 15 euros (serves UC1)\n- R4: Sunday is free (serves UC1)\n")
	wantOpen(t, x, "moved, wrapped and one more", "")
	commit("moved")
	write("tests/test_fee.py", strings.Replace(chainTst, "== 15", "== 15.0", 1))
	write("fee.py", chainSrc+"\n")
	wantOpen(t, x, "only the lower ends changed", "")
}

// What was open before the last push is settled: a project that starts with SE has no old suspects.
func TestOldHistoryIsQuiet(t *testing.T) {
	x, write, commit := chain(t)
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	commit("the use case")
	if err := x.VCS.Push("origin", "work"); err != nil {
		t.Fatal(err)
	}
	wantOpen(t, x, "a pushed work branch is not the dev branch", "R1<UC1 R2<UC1")
	if err := x.VCS.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := x.VCS.Merge("work", "merge", nil); err != nil {
		t.Fatal(err)
	}
	if err := x.VCS.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	wantOpen(t, x, "after the push to dev", "")
}

// Without a remote, on one branch: what changed since the project is an SE project counts.
func TestARepositoryWithNoRemote(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/use-cases.md": useCases, "docs/requirements.md": chainReq})
	looked(t, x)
	write := func(p, text string) { _ = x.Files.(*files.Fake).Seed(p, []byte(text)) }
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	if _, err := x.VCS.Commit("the use case", nil, []string{"."}); err != nil {
		t.Fatal(err)
	}
	wantOpen(t, x, "committed on main", "R1<UC1 R2<UC1")
}

// A se.yaml with sections of other tools makes no SE project: what changed before the key project: came counts for nothing.
func TestARepositoryWhoseFileCameBeforeSE(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/use-cases.md": useCases, "docs/requirements.md": chainReq})
	looked(t, x)
	commit := func(p, text string) {
		_ = x.Files.(*files.Fake).Seed(p, []byte(text))
		if _, err := x.VCS.Commit(p, nil, []string{"."}); err != nil {
			t.Fatal(err)
		}
	}
	commit("se.yaml", "runme:\n  run: x\n")
	commit("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	commit("se.yaml", "runme:\n  run: x\nproject:\n  name: demo\n")
	_ = x.Files.Remove(lineFile, owner) // SE looks at an SE project only
	wantOpen(t, x, "changed before SE came", "")
	commit("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 25 euros", 1))
	wantOpen(t, x, "changed since", "R1<UC1 R2<UC1")
}

// What changed before SE first looked opens nothing. A project that SE did not make has this line on this machine until a push
// settles it, and nobody moves the one that the history has with a later commit.
func TestWhereTheLooksBegin(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/use-cases.md": useCases, "docs/requirements.md": chainReq, "docs/design/D1.md": chainDes})
	change := func(m, from, to string, tr sio.Trailers) {
		t.Helper()
		b, _ := x.Files.Read("docs/use-cases.md")
		if err := x.Files.(*files.Fake).Seed("docs/use-cases.md", []byte(strings.Replace(string(b), from, to, 1))); err != nil {
			t.Fatal(err)
		}
		if _, err := x.VCS.Commit(m, tr, []string{"."}); err != nil {
			t.Fatal(err)
		}
	}
	change("before SE looked", "at most 15 euros", "at most 20 euros", nil)
	wantOpen(t, x, "old", "")
	change("after it", "a flat fee", "a fee of 30 euros", nil)
	wantOpen(t, x, "new", "R3<UC2")
	change("the line of se new", "a fee of 30 euros", "a fee of 40 euros", sio.Trailers{{Key: state.LookLine, Value: state.Here}})
	wantOpen(t, x, "the history has a line", "")
	change("after the line", "at most 20 euros", "at most 25 euros", sio.Trailers{{Key: state.LookLine, Value: state.Here}})
	wantOpen(t, x, "a second line moves nothing", "R1<UC1 R2<UC1")
	change("a push", "a fee of 40 euros", "a fee of 50 euros", sio.Trailers{{Key: "SE-Push-Dev", Value: "1"}})
	wantOpen(t, x, "a push settles it", "")
}

// A commit from which SE looks can go from Git: the person rewrites the history, and Git tidies up. No check stops for it: SE looks from
// now on, and notes that commit.
func TestTheLineIsGoneFromGit(t *testing.T) {
	const gone = "9d0c98d5000000000000000000000000000000aa"
	for name, tr := range map[string]sio.Trailers{"the file of this machine": nil, "an old push": {{Key: state.LookLine, Value: gone}}, "a word that is no commit": {{Key: state.LookLine, Value: "soon"}}} {
		x := ruleWorld(t, map[string]string{"docs/use-cases.md": useCases, "docs/requirements.md": chainReq})
		if _, err := x.VCS.CommitEmpty("a commit", tr); err != nil {
			t.Fatal(err)
		}
		if err := x.Files.(*files.Fake).Seed(lineFile, []byte(gone+"\n")); err != nil {
			t.Fatal(err)
		}
		wantOpen(t, x, name+": now", "")
		head, _ := x.VCS.Tip("HEAD")
		if b, err := x.Files.Read(lineFile); err != nil || string(b) != head+"\n" {
			t.Errorf("%s: the file says %q %v; want %s", name, b, err, head)
		}
		_ = x.Files.(*files.Fake).Seed("docs/use-cases.md", []byte(strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1)))
		wantOpen(t, x, name+": a change after it", "R1<UC1 R2<UC1")
	}
}

// A project that becomes an SE project on a branch looks from there, and not from what the dev branch has.
func TestAProjectThatIsNewOnItsBranch(t *testing.T) {
	x, write, commit := chain(t)
	b, _ := x.Files.Read("se.yaml")
	write("se.yaml", "runme:\n  run: x\n")
	commit("no SE project")
	pushed(t, x)
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	write("se.yaml", string(b))
	commit("SE comes")
	_ = x.Files.Remove(lineFile, owner)
	wantOpen(t, x, "changed before SE looked", "")
	write("docs/use-cases.md", strings.Replace(useCases, "a flat fee", "30 euros", 1))
	wantOpen(t, x, "changed since", "R1<UC1 R2<UC1 R3<UC2")
}

// waitsOf gives the lines of the looks that wait for the yes of the person.
func waitsOf(x sio.IO) (head string, rows []string, err error) {
	ls, err := Looks(x)
	head, rows = preparedLines(ls)
	return head, rows, err
}

// A script in a session gives the word with no chat: the record does not say that a person gave it.
func TestAScriptInASessionIsNoPerson(t *testing.T) {
	x, write, _ := chain(t)
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	x.Env = map[string]string{"CLAUDE_CODE_SESSION_ID": "s"}
	if a := Fits(x, []string{"R1", "--issue", "7"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if _, got, err := waitsOf(x); err != nil || !slices.Equal(got, []string{"R1 does not fit UC1, see issue #7"}) {
		t.Errorf("%q %v; want the word of the agent", got, err)
	}
}

// A record that does not say who gave the word is no word of the person: an agent could leave the line out.
func TestAWordOfNobodyIsNoPerson(t *testing.T) {
	x, write, _ := chain(t)
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	ls, err := Looks(x)
	if err != nil || len(ls) == 0 {
		t.Fatal(ls, err)
	}
	if _, err := x.VCS.CommitEmpty("a word by hand", sio.Trailers{{Key: FitsTrailer, Value: fitsValue("R2", ls[0].On)},
		{Key: IssueTrailer, Value: fitsValue("R1", ls[0].On) + " 7"}}); err != nil {
		t.Fatal(err)
	}
	wantOpen(t, x, "the word counts as that of an agent", "R1<UC1?")
	now, err := Looks(x)
	if i := slices.IndexFunc(now, func(l Look) bool { return l.At.ID == "R1" }); err != nil || i < 0 || now[i].Prepared == "" {
		t.Errorf("%+v %v; want it to wait for the person", now, err)
	}
}

// The person reads only what does not fit: not what they said themselves, and no place that an agent read and that fits.
func TestWhoSaidThatItFits(t *testing.T) {
	x, write, _ := chain(t)
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	if a := Fits(x, []string{"R1", "--why", "a person says so"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if head, got, err := waitsOf(x); err != nil || head != "" || got != nil {
		t.Errorf("a person: %q %v", got, err)
	}
	x.Env = map[string]string{"SE_CHAT": "c1"}
	if a := Fits(x, []string{"R2", "--why", "the first hour has no cap"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if head, rows, err := waitsOf(x); err != nil || head != "" || rows != nil {
		t.Errorf("an agent, and it fits: %q %q %v", head, rows, err)
	}
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 25 euros", 1))
	if a := Fits(x, []string{"R1", "--why", "no number", "R2", "--issue", "7"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	want := "1 look waits for the yes of the person, with se fits --yes or the bless of the work; the agent says:\n  R2 does not fit UC1, see issue #7"
	if head, rows, err := waitsOf(x); err != nil || head != "1 look waits for the yes of the person" || !slices.Equal(rows, []string{"R2 does not fit UC1, see issue #7"}) {
		t.Errorf("%q %q %v; want %q", head, rows, err, want)
	}
	x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) { return map[string]string{}, nil }
	if a := Check(x, []string{"--trace"}); !strings.Contains(a.Result, want) {
		t.Errorf("%s", a.Result)
	}
}

// Form follows function: a design and a work package that rest on a changed requirement are named to the agent as an information. Nobody
// is asked, nothing stops, and the item is no suspect. It ends when it changed in the same work, or with the word of an agent. Code gets
// none, nor does a design that rests on the requirement through another one.
// serves: F37.c
func TestADesignFollowsItsRequirement(t *testing.T) {
	x, write, commit := chain(t)
	write("docs/design/D2.md", "---\nid: D2\nkind: element\nserves: [D1]\n---\n\nThe display shows the fee.\n")
	write("docs/packages/WP1.md", "---\nid: WP1\nkind: package\nserves: [R1]\n---\n\nBuild the cap.\n")
	write("docs/list.md", "| ID | Work | Serves |\n|---|---|---|\n| WP2 | A row of a list, which nobody calls a design | R1 |\n")
	commit("a package")
	pushed(t, x)
	write("docs/requirements.md", strings.Replace(chainReq, "at most 15 euros", "at most 20 euros", 1))
	write("tests/test_fee.py", strings.Replace(chainTst, "== 15", "== 20", 1))
	commit("the cap and its test")
	x.Env = map[string]string{"SE_CHAT": "c1"}
	x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) { return map[string]string{}, nil }
	follow := func(when, want string) {
		t.Helper()
		if got := following(t, x); got != want {
			t.Errorf("%s: %q follow; want %q", when, got, want)
		}
		wantOpen(t, x, when, "")
		g, ls, err := looksIn(x)
		if err != nil {
			t.Fatal(err)
		}
		if tr := traceOf(g, ls); len(tr.Suspects) != 0 {
			t.Errorf("%s: suspects %v", when, tr.Suspects)
		}
		r, err := Blocking(x, []string{"docs/requirements.md"})
		if err != nil || r.Waits != "" || slices.ContainsFunc(r.Blocking, func(f Finding) bool { return f.Rule == lookRule }) {
			t.Errorf("%s: a push waits for %q, blocked by %v, %v", when, r.Waits, r.Blocking, err)
		}
		if shown := strings.Contains(want, "!"); shown != (r.Shown != "") {
			t.Errorf("%s: a push shows %q", when, r.Shown)
		}
	}
	follow("the cap changed", "D1<R1 WP1<R1")
	ls, _ := Looks(x)
	i := slices.IndexFunc(ls, func(l Look) bool { return l.At.ID == "D1" })
	want := Finding{Rule: lookRule, Path: "docs/design/D1.md", Line: 7, Severity: "info",
		Cause:  `element D1 rests on R1, whose text changed from "costs at most 15 euros" to "costs at most 20 euros"`,
		Remedy: `change D1 with it: form follows function; or say that it holds: se fits D1 --why "<reason>"; show the person only a consequence that nobody wanted: se fits D1 --issue <number>`}
	if f := ls[i].finding(); f != want {
		t.Errorf("got  %+v\nwant %+v", f, want)
	}
	if a := Check(x, []string{"--trace"}); !strings.Contains(a.Result, "form follows function: change these 2 with the text, and ask nobody:\n  element (docs/design/D1.md:7): D1 rests on R1") {
		t.Errorf("se check --trace: %s", a.Result)
	}
	if a := Fits(x, []string{"WP1", "--why", "it names no cap"}); a.Kind != cli.Done || a.Result != "WP1 still fits R1: 1 look closed; nothing is open" {
		t.Errorf("%+v", a)
	}
	follow("the package fits", "D1<R1")
	if a := Fits(x, []string{"D1", "--issue", "7"}); a.Kind != cli.Done || a.Result != "D1 does not fit R1, see issue #7; nothing is open" {
		t.Errorf("%+v", a)
	}
	follow("nobody wanted this", "D1<R1!")
	if a := Check(x, []string{"--trace"}); !strings.Contains(a.Result, "a consequence that nobody wanted, says the agent; it stops nothing:\n  D1 does not fit R1, see issue #7") {
		t.Errorf("se check --trace: %s", a.Result)
	}
	x.Env = nil
	if a := Fits(x, []string{"--yes"}); a.Kind != cli.Refusal || a.Note.Cause != "nothing waits for your yes" {
		t.Errorf("it needs a yes: %+v", a)
	}
	write("docs/design/D1.md", strings.Replace(chainDes, "with a cap", "with a cap of 20", 1))
	follow("the design changed too", "")
}

// agentChain is the chain with a new price in the use case, and an agent that works on it.
func agentChain(t *testing.T) (x sio.IO, write func(p, text string), commit func(string)) {
	t.Helper()
	x, write, commit = chain(t)
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	x.Env = map[string]string{"SE_CHAT": "c1"}
	return x, write, commit
}

// refused wants a refusal of se fits that names the remedy, and no commit.
func refused(t *testing.T, x sio.IO, args []string, cause, remedy string) {
	t.Helper()
	was, _ := x.VCS.Head("HEAD")
	if a := Fits(x, args); a.Kind != cli.Refusal || a.Note.Cause != cause || !strings.HasSuffix(a.Note.Remedy, remedy) {
		t.Errorf("%q: %+v\nwant %s; remedy: %s", args, a, cause, remedy)
	}
	if now, _ := x.VCS.Head("HEAD"); now.ID != was.ID {
		t.Errorf("%q made a commit", args)
	}
}

// An agent closes several looks in one call, with one commit, and each place has its own reason. Nobody is asked, and the commit keeps
// each reason.
// serves: F37.c
func TestAnAgentGivesAReasonForEachPlace(t *testing.T) {
	x, _, commit := agentChain(t)
	refused(t, x, []string{"R1", "R2", "--why", "all fine"}, "one reason for 2 places: R1, R2", `se fits R1 --why "<reason>" R2 --why "<reason>"`)
	refused(t, x, []string{"R1", "--why", "the cap is elsewhere", "R2"}, "no reason for R2", `se fits R2 --why "<reason>": why it still fits the text that changed`)
	was, _ := x.VCS.Log("HEAD")
	a := Fits(x, []string{"R1", "--why", "the cap is elsewhere", "R2", "--why", "the first hour has no cap"})
	if a.Kind != cli.Done || a.Result != "R1 still fits UC1, R2 still fits UC1: 2 looks closed; nothing is open" {
		t.Errorf("%+v", a)
	}
	now, _ := x.VCS.Log("HEAD")
	if len(now) != len(was)+1 {
		t.Errorf("%d commits; want one", len(now)-len(was))
	}
	if c := now[0]; c.Trailers.Get(SaidBy) != "agent" || !strings.Contains(c.Message, "- R1 still fits UC1: the cap is elsewhere\n- R2 still fits UC1: the first hour has no cap") {
		t.Errorf("the record: %q %v", c.Message, c.Trailers)
	}
	commit("the price")
	wantOpen(t, x, "and the price is committed", "")
}

// A commit of an SE that wrote one reason for a commit still tells it.
func TestTheReasonOfAnOldCommit(t *testing.T) {
	x, _, _ := agentChain(t)
	ls, err := Looks(x)
	if err != nil || len(ls) != 2 {
		t.Fatalf("%v %v", ls, err)
	}
	if _, err := x.VCS.CommitEmpty("R1 does not fit UC1, see issue #7\n\nthe cap is elsewhere", sio.Trailers{{Key: IssueTrailer, Value: fitsValue("R1", ls[0].On) + " 7"}, {Key: SaidBy, Value: "agent"}}); err != nil {
		t.Fatal(err)
	}
	wantOpen(t, x, "the old word prepares", "R1<UC1? R2<UC1")
	if _, rows, err := waitsOf(x); err != nil || !slices.Equal(rows, []string{"R1 does not fit UC1, see issue #7: the cap is elsewhere"}) {
		t.Errorf("%q %v", rows, err)
	}
}

// A place that does not fit goes into an issue. That is what the person sees, and it opens nothing below; a later change of the text
// that it rests on asks again.
// serves: F37.c
func TestAMisfitNamesItsIssue(t *testing.T) {
	x, write, commit := agentChain(t)
	commit("the price")
	refused(t, x, []string{"R1", "--issue", "soon"}, `"soon" is no number of an issue`, "se fits R1 --issue <number>")
	refused(t, x, []string{"UC1", "--issue", "12"}, "UC1 is the text that changed: name the place that does not fit it", "se fits R1 --issue 12")
	a := Fits(x, []string{"R1", "--issue", "#12", "R2", "--why", "no cap"})
	if a.Kind != cli.Done || a.Result != "R1 does not fit UC1, see issue #12, R2 still fits UC1: 1 look closed; nothing is open; 1 look waits for the yes of the person" {
		t.Errorf("%+v", a)
	}
	log, _ := x.VCS.Log("HEAD")
	if got := log[0].Trailers.Get(IssueTrailer); !strings.HasPrefix(got, "R1 UC1 ") || !strings.HasSuffix(got, " 12") {
		t.Errorf("the trailer %q", got)
	}
	if _, rows, err := waitsOf(x); err != nil || !slices.Equal(rows, []string{"R1 does not fit UC1, see issue #12"}) {
		t.Errorf("%q %v", rows, err)
	}
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 25 euros", 1))
	wantOpen(t, x, "the text changed again", "R1<UC1 R2<UC1")
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	write("docs/requirements.md", strings.Replace(chainReq, "at most 15 euros", "at most 20 euros", 1))
	wantOpen(t, x, "the new sentence is in", "test_max<R1")
}

// A use case that still fits opens what rests on it; one that waits in an issue does not.
func TestAMisfitOfAUseCaseOpensNothingBelow(t *testing.T) {
	x, write, commit := chain(t)
	write("docs/story.md", "- S1: a driver pays at most 5 euros\n")
	write("docs/use-cases.md", strings.Replace(useCases, "Park for a day", "Park for a day (serves S1)", 1))
	commit("a story")
	pushed(t, x)
	write("docs/story.md", "- S1: a driver pays at most 8 euros\n")
	wantOpen(t, x, "the story changed", "UC1<S1")
	if a := Fits(x, []string{"UC1", "--issue", "7"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	wantOpen(t, x, "the use case waits", "")
}

// An agent cannot close all places at once by the name of the changed text: it reads each. A person can.
// serves: F37.c
func TestAnAgentReadsEachPlace(t *testing.T) {
	x, _, _ := agentChain(t)
	args := []string{"UC1", "--why", "only the wording"}
	refused(t, x, args, "UC1 is the text that changed: name each place that rests on it", `se fits R1 --why "<reason>" R2 --why "<reason>"`)
	x.Env = nil
	if a := Fits(x, args); a.Kind != cli.Done || a.Result != "UC1 means what it did: 2 looks closed; nothing is open" {
		t.Errorf("%+v", a)
	}
}

// A test that waits in an issue closes its own look only: the other tests of the requirement stay open, and the code does not
// open for it.
func TestAMisfitOfATest(t *testing.T) {
	x, write, commit := chain(t)
	write("lost.py", "# serves: R3\ndef lost(): return 30\n")
	write("tests/test_fee.py", chainTst+"\n\n# serves: R3\ndef test_lost_again():\n    assert lost() == 30\n")
	commit("more")
	pushed(t, x)
	write("docs/requirements.md", strings.Replace(chainReq, "30 euros", "40 euros", 1))
	wantOpen(t, x, "the requirement changed", "test_lost<R3 test_lost_again<R3")
	for _, c := range [][2]string{{"test_lost", "test_lost_again<R3"}, {"test_lost_again", ""}} {
		if a := Fits(x, []string{"tests/test_fee.py::" + c[0], "--issue", "7"}); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		wantOpen(t, x, c[0]+" waits", c[1])
	}
}

// A foreign project has no looks: SE forces nothing there.
func TestNoLooksInAForeignProject(t *testing.T) {
	x, write, _ := chain(t)
	if err := x.Files.Remove("se.yaml", "settings"); err != nil {
		t.Fatal(err)
	}
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	wantOpen(t, x, "foreign", "")
}

// A finding of a look says what changed above, with the words before and now, why it hangs on it, and both ways out.
func TestTheFindingOfALook(t *testing.T) {
	x, write, _ := chain(t)
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	ls, err := Looks(x)
	if err != nil || len(ls) != 2 {
		t.Fatalf("%v %v", ls, err)
	}
	f := ls[0].finding()
	want := Finding{Rule: "chk-027", Path: "docs/requirements.md", Line: 3, Severity: "error",
		Cause:  `look again at R1: it serves UC1, whose text changed from "pays at most 15 euros." to "pays at most 20 euros."`,
		Remedy: `change R1, or say that it still fits: se fits R1 --why "<reason>"`}
	if f != want {
		t.Errorf("got  %+v\nwant %+v", f, want)
	}
}

// se fits keeps a person's word in a commit: the lower end, the upper end and the text it fits. It wants a reason and an open
// look; a later change of the upper text opens the look again.
func TestFits(t *testing.T) {
	x, write, commit := chain(t)
	if a := Fits(x, []string{"R1", "--why", "x"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "R1 has no open look") {
		t.Errorf("nothing open: %+v", a)
	}
	write("docs/use-cases.md", strings.Replace(useCases, "for a day and", "for one day and", 1))
	if a := Fits(x, []string{"R1"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "--why") {
		t.Errorf("no reason: %+v", a)
	}
	a := Fits(x, []string{"R1", "R2", "--why", "only the wording"})
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "R1 still fits UC1, R2 still fits UC1: 2 looks closed; nothing is open") {
		t.Errorf("%+v", a)
	}
	wantOpen(t, x, "both fit", "")
	commit("the wording")
	wantOpen(t, x, "the use case committed after it", "")
	log, _ := x.VCS.Log("HEAD")
	if !slices.ContainsFunc(log, func(c sio.Commit) bool {
		return strings.Contains(c.Message, "only the wording") && strings.HasPrefix(c.Trailers.Get(FitsTrailer), "R1 UC1 ")
	}) {
		t.Errorf("no commit with the reason and the trailer: %+v", log)
	}
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	wantOpen(t, x, "changed again", "R1<UC1 R2<UC1")
}

// A use case that still fits its changed story ends the ripple: what rests on the use case rests on a text that did not change.
func TestAUseCaseThatFitsEndsTheRipple(t *testing.T) {
	x, write, commit := chain(t)
	write("docs/story.md", "- S1: a late driver pays at most 5 euros\n")
	write("docs/requirements.md", chainReq+"- R7: a late fee is at most 5 euros (serves UC3)\n")
	write("docs/use-cases.md", useCases+"\n## UC3 Come late (serves S1)\n\nThe exit names the late fee.\n")
	commit("late")
	pushed(t, x)
	write("docs/story.md", "- S1: a late driver pays at most 8 euros\n")
	wantOpen(t, x, "the story changed", "UC3<S1")
	if a := Fits(x, []string{"UC3", "--why", "it names no price"}); a.Kind != cli.Done {
		t.Errorf("%+v", a)
	}
	wantOpen(t, x, "the use case fits", "")
}

// A corrected word: the person says so once, for the changed item itself, and nothing that rests on it is open. A later
// change of its text opens again.
func TestOnlyTheWordsChanged(t *testing.T) {
	x, write, _ := chain(t)
	write("docs/use-cases.md", strings.Replace(useCases, "parks for a day and", "parks for one day and", 1))
	wantOpen(t, x, "a word changed", "R1<UC1 R2<UC1")
	if a := Fits(x, []string{"UC1", "--why", "a word corrected"}); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "UC1 means what it did: 2 looks closed; nothing is open") {
		t.Errorf("%+v", a)
	}
	wantOpen(t, x, "the words only", "")
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	wantOpen(t, x, "the price changed", "R1<UC1 R2<UC1")
}

// One test that follows the text is enough for a requirement: its other tests check parts that did not change. Code is
// looked at through its tests; code of a requirement with no test is looked at itself.
func TestTheTestsOfOneRequirement(t *testing.T) {
	x, write, commit := chain(t)
	write("tests/test_fee.py", chainTst+"\n\n# serves: R1\ndef test_max_again():\n    assert fee(30) == 15\n")
	write("lost.py", "# serves: R3\ndef lost(): return 30\n")
	write("sunday.py", "# serves: R5\ndef sunday(): return 0\n")
	write("docs/requirements.md", chainReq+"- R5: Sunday is free\n")
	commit("more")
	pushed(t, x)
	write("docs/requirements.md", strings.NewReplacer("15", "20", "30", "40", "is free\n", "costs 1 euro\n").Replace(chainReq+"- R5: Sunday is free\n"))
	if got := openLooks(t, x); strings.Contains(got, "lost.py") || !strings.Contains(got, "test_lost<R3") {
		t.Errorf("the code with a test: %s", got)
	}
	if got := openLooks(t, x); !strings.Contains(got, "test_max<R1") || !strings.Contains(got, "test_max_again<R1") {
		t.Errorf("both tests are open: %s", got)
	}
	write("tests/test_fee.py", strings.Replace(chainTst, "== 15", "== 20", 1)+"\n\n# serves: R1\ndef test_max_again():\n    assert fee(30) == 15\n")
	if got := openLooks(t, x); strings.Contains(got, "<R1 ") && !strings.HasPrefix(got, "D1<R1") || strings.Contains(got, "test_max") {
		t.Errorf("one test followed: %s", got)
	}
}

// What another person pushed is settled: when the dev branch comes in by a merge, only the changes of this work are open.
func TestAMergeOfTheDevBranchOpensNothing(t *testing.T) {
	x, write, commit := chain(t)
	g := x.VCS.(*vcs.Fake)
	merge := func(n int) { // main has the lost ticket as another person changed it
		if err := g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		write("docs/use-cases.md", strings.Replace(useCases, "a flat fee", "a flat fee of "+itoa(n)+" euros", 1))
		commit("the lost ticket")
		if err := g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		if err := g.Checkout("work"); err != nil {
			t.Fatal(err)
		}
		if _, c, err := g.Merge("main", "merge main", nil); err != nil || len(c) > 0 {
			t.Fatal(c, err)
		}
	}
	write("docs/requirements.md", strings.Replace(chainReq, "at most 15 euros", "at most 20 euros", 1))
	commit("the price of a day")
	wantOpen(t, x, "my work", "test_max<R1")
	merge(30)
	wantOpen(t, x, "after the merge", "test_max<R1")
	write("tests/test_fee.py", strings.Replace(chainTst, "== 15", "== 20", 1))
	commit("the test")
	merge(40)
	wantOpen(t, x, "after one more", "")
}

// Two states count: the last push, and now. What changed as well since then counts as looked at, also when it changed before the text
// that it rests on, and so does what came new in the same work. The next push settles it, and then a change opens it.
func TestAPlaceThatChangedInTheSameWorkIsClosed(t *testing.T) {
	x, write, commit := chain(t)
	write("docs/requirements.md", chainReq+"- R5: Sunday is free\n")
	write("tests/test_day.py", "# serves: R5\ndef test_sunday():\n    assert sunday() == 0\n")
	commit("Sunday")
	wantOpen(t, x, "new work", "")
	write("docs/requirements.md", strings.Replace(chainReq, "at most 15 euros", "at most 20 euros", 1)+"- R5: Sunday costs 1 euro\n")
	commit("two prices, after the test of Sunday")
	wantOpen(t, x, "the texts changed last", "test_max<R1")
	pushed(t, x)
	wantOpen(t, x, "a push settles it", "")
	write("docs/requirements.md", strings.Replace(chainReq, "at most 15 euros", "at most 20 euros", 1)+"- R5: Sunday costs 2 euros\n")
	wantOpen(t, x, "a change after it", "test_sunday<R5")
	write("docs/requirements.md", strings.Replace(chainReq, "at most 15 euros", "at most 20 euros", 1)+"- R5: Sunday costs 1 euro\n")
	wantOpen(t, x, "and back again", "")
}

// A shallow clone can be cut after the last push: then the oldest commit that it has of the work stands for it. What came after still
// opens, and SE does not take the newest commit for the last push.
func TestTheLastPushIsNotInTheClone(t *testing.T) {
	x, write, commit := chain(t)
	if err := x.VCS.(*vcs.Fake).Init("cut"); err != nil { // a history that shares nothing with main
		t.Fatal(err)
	}
	commit("the oldest commit here")
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	commit("the price")
	wantOpen(t, x, "after it", "R1<UC1 R2<UC1")
	if _, doubt, err := lastPush(x); err != nil || !errors.Is(doubt, sio.ErrNotFound) {
		t.Errorf("SE is sure of the last push: %v %v", doubt, err)
	}
}

// Nobody asks Git for a word about a look while none is open, and once for all of them when one is.
func TestTheWordsAreAskedForOnce(t *testing.T) {
	x, write, commit := chain(t)
	d := &askedGit{VersionControl: x.VCS}
	x.VCS = d
	write("docs/requirements.md", strings.Replace(strings.Replace(chainReq, "at most 15 euros", "at most 20 euros", 1), "first hour", "first two hours", 1))
	write("docs/design/D1.md", strings.Replace(chainDes, "a cap", "a cap for a day", 1))
	write("tests/test_fee.py", strings.NewReplacer("== 15", "== 20", "fee(1)", "fee(2)").Replace(chainTst))
	write("fee.py", strings.Replace(chainSrc, "15", "20", 1))
	commit("all of it")
	wantOpen(t, x, "all followed", "")
	if len(d.asked) > 0 {
		t.Errorf("nothing is open, and Git was asked %q", d.asked)
	}
	write("docs/use-cases.md", strings.NewReplacer("at most 15 euros", "at most 20 euros", "a flat fee", "30 euros").Replace(useCases))
	wantOpen(t, x, "two texts more", "R3<UC2")
	if len(d.asked) != 1 || !strings.HasSuffix(d.asked[0], "..HEAD ^SE-Fits") {
		t.Errorf("Git was asked %q; want one search of the commits that are not pushed", d.asked)
	}
}

// What did not change is not opened: with no text changed since the last push, a look at the project reads no file of it, neither now
// nor of then. Only the mark of an SE project is read.
func TestNoChangeOpensNoFile(t *testing.T) {
	x, write, commit := chain(t)
	write("fee.py", chainSrc+"\n# more\n")
	commit("code alone")
	d := &openedFiles{Files: x.Files}
	x.Files = d
	wantOpen(t, x, "no text changed", "")
	if got := slices.DeleteFunc(d.opened, func(p string) bool { return p == "se.yaml" }); len(got) > 0 {
		t.Errorf("no text changed, and SE opened %q", got)
	}
	write = func(p, text string) { _ = d.Files.(*files.Fake).Seed(p, []byte(text)) }
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	wantOpen(t, x, "a text changed", "R1<UC1 R2<UC1")
}

// openedFiles notes the files that are read.
type openedFiles struct {
	sio.Files
	opened []string
}

func (f *openedFiles) Read(p string) ([]byte, error) {
	f.opened = append(f.opened, p)
	return f.Files.Read(p)
}

// askedGit notes the searches and the logs. The steps of the process ask in another way (state.Read).
type askedGit struct {
	sio.VersionControl
	asked []string
}

func (g *askedGit) Search(ref, line string, most int) ([]sio.Commit, error) {
	g.asked = append(g.asked, ref+" "+line)
	return g.VersionControl.Search(ref, line, most)
}

func (g *askedGit) Log(ref string) ([]sio.Commit, error) {
	g.asked = append(g.asked, "log "+ref)
	return g.VersionControl.Log(ref)
}

// se check --all and the check of one page keep the looks as findings, and close them when nothing is open.
func TestTheCheckKeepsTheLooks(t *testing.T) {
	x, write, _ := chain(t)
	open := func() string {
		t.Helper()
		if a := Check(x, []string{"--all"}); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		o, err := Open(x)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, f := range o.Findings {
			if f.Rule == "chk-027" {
				out = append(out, f.Path)
			}
		}
		return strings.Join(out, " ")
	}
	if got := open(); got != "" {
		t.Errorf("at the start: %s", got)
	}
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	if got := open(); got != "docs/requirements.md docs/requirements.md" {
		t.Errorf("after the change: %q", got)
	}
	write("docs/use-cases.md", useCases)
	if got := open(); got != "" {
		t.Errorf("taken back: %s", got)
	}
}

// The push stops for every open look, also on a file that the push does not hold.
func TestAPushStopsForEveryLook(t *testing.T) {
	x, write, commit := chain(t)
	x.Calls["E7.results_for"] = func(sio.IO, json.RawMessage) (any, error) { return nil, nil }
	write("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	commit("the use case")
	r, err := Blocking(x, []string{"docs/use-cases.md"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range r.Blocking {
		got = append(got, f.Rule+" "+f.Path)
	}
	if strings.Join(got, ", ") != "chk-027 docs/requirements.md, chk-027 docs/requirements.md" {
		t.Errorf("blocking: %v", got)
	}
}

// The owner of the findings answers from what it keeps: a question reads no file (point 4 of the ripple). A change of a text
// opens its findings with no command, a commit with the person's word closes them, and the status counts them (S).
func TestTheOwnerKeepsTheTrace(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/use-cases.md": useCases, "docs/requirements.md": chainReq, "docs/design/D1.md": chainDes,
		"fee.py": chainSrc, "tests/test_fee.py": chainTst})
	looks := func() (out []string) {
		o, err := Open(w.x)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range o.Findings {
			if f.Rule == lookRule && f.Severity != "info" {
				out = append(out, f.Path)
			}
		}
		return out
	}
	suspects := func() int {
		p, _ := w.x.Hub.Port(Instance)
		v, err := p.Read(TraceName)
		if err != nil || len(v.Messages) != 1 {
			t.Fatalf("the trace on the hub: %+v %v", v, err)
		}
		n := 0
		for _, s := range v.Messages[0].(*msg.Trace).Suspects {
			n += len(s)
		}
		return n
	}
	if got := looks(); len(got) != 0 || suspects() != 0 {
		t.Fatalf("nothing changed: %v, %d", got, suspects())
	}
	clear(w.reads.reads)
	asked := Trace(w.x, []string{"UC1"}).Result
	if n := w.reads.reads["fee.py"] + w.reads.reads["docs/requirements.md"] + w.reads.reads["docs/design/D1.md"]; n != 0 {
		t.Errorf("the question read %v", w.reads.reads)
	}
	alone := w.x
	alone.Hub = nil
	if own := Trace(alone, []string{"UC1"}).Result; asked != own || !strings.Contains(asked, "a change touches 6") {
		t.Errorf("the owner tells\n%s\nthis process alone\n%s", asked, own)
	}
	w.edit("docs/use-cases.md", strings.Replace(useCases, "at most 15 euros", "at most 20 euros", 1))
	if got := looks(); !slices.Equal(got, []string{"docs/requirements.md", "docs/requirements.md"}) || suspects() != 2 {
		t.Errorf("a changed use case: %v, %d", got, suspects())
	}
	w.edit("docs/requirements.md", strings.NewReplacer("at most 15", "at most 20", "first hour", "first half hour").Replace(chainReq))
	if got := looks(); len(got) != 2 || slices.Contains(got, "docs/requirements.md") || suspects() != 2 { // test_max, test_free
		t.Errorf("the next step: %v, %d", got, suspects())
	}
	if a := Fits(w.x, []string{"test_max", "test_free", "--why", "they hold"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if suspects() != 0 {
		t.Errorf("all is looked at, and the status counts %d", suspects())
	}
	w.edit("docs/other.md", "Other.\n")
	if got := looks(); len(got) != 0 || suspects() != 0 {
		t.Errorf("all is looked at: %v, %d", got, suspects())
	}
}

// An item that traces to nothing stands as bare in the trace, and the status counts it in S until it names an item (AB5.6).
func TestTheTraceHasTheBareFiles(t *testing.T) {
	const f1, bare = "---\nid: F1\nkind: requirement\ntraces: [UC1]\n---\n\nIt works.\n", "docs/F1.md"
	w := newOwned(t, map[string]string{"docs/UC1.md": "---\nid: UC1\nkind: story\n---\n\nUse it.\n",
		bare: strings.Replace(f1, "UC1", "UC9", 1)})
	is := func(what string, want ...string) {
		t.Helper()
		if _, err := Open(w.x); err != nil {
			t.Fatal(err)
		}
		p, _ := w.x.Hub.Port(Instance)
		v, err := p.Read(TraceName)
		if err != nil || len(v.Messages) != 1 {
			t.Fatalf("%s: the trace on the hub: %+v %v", what, v, err)
		}
		if err := kit.Check(t, v.Messages[0]); err != nil {
			t.Errorf("%s: %v", what, err)
		}
		if got := v.Messages[0].(*msg.Trace).Bare; !slices.Equal(got, want) {
			t.Errorf("%s: the files that trace to nothing %v; want %v", what, got, want)
		}
	}
	is("a requirement that names no item", bare)
	w.edit(bare, f1)
	is("it names one")
	w.edit(bare, strings.Replace(f1, "UC1", "", 1))
	is("it names nothing", bare)
	w.edit("fee.py", "x = 1\n")
	is("a file of code with no serves line too", bare, "fee.py")
	w.edit("fee.py", "# serves: UC1\nx = 1\n")
	is("the code names an item", bare)
}

// A comma, a capital, a wrap or a mark-up is no change of a text; a value, a sign and a word are.
func TestWhatIsAChangeOfAText(t *testing.T) {
	for _, c := range []struct {
		was, now string
		same     bool
	}{
		{"Each hour after the first, costs 2 euros.", "each hour after the first costs **2 euros**", true},
		{"the fee:<br>a. Free: one hour", "the fee: a. Free: one hour.", true},
		{"at most 15 euros", "at most 20 euros", false},
		{"at least 5 degrees", "at least -5 degrees", false},
		{"below 1.5 seconds", "below 15 seconds", false},
		{"< 5 ms", "> 5 ms", false},
		{"the door opens", "the door never opens", false},
	} {
		if got := plain(c.was) == plain(c.now); got != c.same {
			t.Errorf("%q and %q: the same %v; want %v", c.was, c.now, got, c.same)
		}
	}
}

// A link to a facet (F1.b) rests on that facet and on what stands before the facets, not on the others.
func TestALinkToAFacet(t *testing.T) {
	x, write, _ := chain(t)
	page := "| ID | Requirement |\n|---|---|\n| F1 | The gate, e. g. at night:<br>a. Open: it opens in 2 s.<br>b. Close: it closes in 5 s. |\n"
	write("docs/requirements.md", page)
	write("docs/design/D1.md", "---\nid: D1\nkind: element\nserves: [F1.a]\n---\n\nA motor.\n")
	write("tests/test_f1.py", "# serves: F1.a\ndef test_f1():\n    pass\n")
	write("docs/design/D2.md", "---\nid: D2\nkind: element\nserves: [F1.b]\n---\n\nA spring.\n")
	write("tests/test_f2.py", "# serves: F1.b\ndef test_f2():\n    pass\n")
	write("docs/design/D3.md", "---\nid: D3\nkind: element\nserves: [F1]\n---\n\nA frame.\n")
	write("tests/test_f3.py", "# serves: F1\ndef test_f3():\n    pass\n")
	if _, err := x.VCS.Commit("the gate", nil, []string{"."}); err != nil {
		t.Fatal(err)
	}
	pushed(t, x)
	write("docs/requirements.md", strings.Replace(page, "in 5 s", "in 9 s", 1))
	wantOpen(t, x, "facet b changed", "test_f2<F1 test_f3<F1")
	write("docs/requirements.md", strings.Replace(page, "The gate", "The door", 1))
	wantOpen(t, x, "what stands before the facets changed", "test_f1<F1 test_f2<F1 test_f3<F1")
	if a := Trace(x, []string{"D2"}); !strings.Contains(a.Result, "rests on 1") {
		t.Errorf("%s", a.Result)
	}
	if a := Trace(x, []string{"F1"}); !strings.Contains(a.Result, "D2 A spring. (docs/design/D2.md:7): serves F1.b") {
		t.Errorf("%s", a.Result)
	}
}

// An item that much rests on: the answer stays short, and names every one.
func TestALongTrace(t *testing.T) {
	x, write, _ := chain(t)
	page := "# Requirements\n\n"
	for _, n := range []string{"11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22"} {
		page += "- R" + n + ": a rule (serves UC1)\n"
	}
	write("docs/requirements.md", page)
	a := Trace(x, []string{"UC1"}).Result
	if !strings.Contains(a, "a change touches 12, in the order of work:") || strings.Count(a, "\n  requirement ") != 9 ||
		!strings.Contains(a, "\n  requirement 4 more: R19, R20, R21, R22\n") {
		t.Errorf("%s", a)
	}
}

// A decorator over several lines belongs to its test, with the comment above it: the ID is of that test alone.
func TestADecoratorOverSeveralLines(t *testing.T) {
	page := "import pytest\n\n\ndef test_a():\n    pass\n\n\n# serves: R1\n@pytest.mark.slow\n@pytest.mark.parametrize(\"n\", [1, 2], ids=[\n" +
		"    \"one\", \"two\",\n])\ndef test_b(n):\n    pass\n\n\nLIST = [\n    1,\n]\ndef test_c():\n    pass\n"
	var got []string
	for _, s := range testsIn("test/test_x.py", []byte(page)) {
		got = append(got, s.Name+"="+strings.Join(s.Serves, ","))
	}
	if g := strings.Join(got, " "); g != "test_a= test_b=R1 test_c=" {
		t.Errorf("%s", g)
	}
}

// The word of an agent closes the look at a place that fits. A place that does not fit stays open for the person: as an information
// that stops no card, and no agent is asked again for it. Only the person says yes, to one place or to all.
// serves: F37.c, F64.c
func TestThePersonSeesOnlyWhatDoesNotFit(t *testing.T) {
	x, write, commit := chain(t)
	write("docs/story.md", "- S1: a driver pays at most 5 euros\n")
	write("docs/use-cases.md", strings.Replace(useCases, "## UC1 Park for a day", "## UC1 Park for a day (serves S1)", 1)+"\n## UC3 Come late (serves S1)\n\nThe exit names the fee.\n\n## UC4 Pay (serves S1)\n\nThe machine names the fee.\n")
	commit("a story")
	pushed(t, x)
	write("docs/story.md", "- S1: a driver pays at most 8 euros\n")
	commit("the story")
	x.Env = map[string]string{"SE_CHAT": "c1"}
	severities := func() string {
		t.Helper()
		ls, err := Looks(x)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, l := range ls {
			out = append(out, l.finding().Severity)
		}
		return strings.Join(out, " ")
	}
	if a := Fits(x, []string{"UC1", "--issue", "8"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	wantOpen(t, x, "one does not fit", "UC1<S1? UC3<S1 UC4<S1")
	if got := severities(); got != "info error error" {
		t.Errorf("the levels: %s", got)
	}
	if a := Fits(x, []string{"UC3", "--issue", "7", "UC4", "--why", "the first hour has no cap"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	wantOpen(t, x, "UC4 fits", "UC1<S1? UC3<S1?")
	x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) { return map[string]string{}, nil }
	res := Check(x, []string{"--all"})
	if res.Kind != cli.Done || strings.Contains(res.Result, "chk-027 error") || !strings.Contains(res.Result, "chk-027 info") {
		t.Errorf("the check of the tree: %+v", res)
	}
	if a := Fits(x, []string{"--yes"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "only the person says yes") {
		t.Errorf("an agent says yes: %+v", a)
	}
	wantOpen(t, x, "nothing changed", "UC1<S1? UC3<S1?")
	x.Env = nil
	if a := Fits(x, []string{"--yes", "D1"}); a.Kind != cli.Refusal || a.Note.Cause != "nothing is prepared for D1" {
		t.Errorf("a place with nothing prepared: %+v", a)
	}
	if a := Fits(x, []string{"--yes", "UC1"}); a.Kind != cli.Done || a.Result != "the person says yes to 1 look: 1 look closed; nothing is open; 1 look waits for the yes of the person" {
		t.Errorf("one place: %+v", a)
	}
	wantOpen(t, x, "UC1 has its yes", "UC3<S1?")
	if a := Fits(x, []string{"--yes"}); a.Kind != cli.Done || a.Result != "the person says yes to 1 look: 1 look closed; nothing is open" {
		t.Errorf("all: %+v", a)
	}
	wantOpen(t, x, "all have their yes", "")
	log, _ := x.VCS.Log("HEAD")
	if c := log[0]; c.Trailers.Get(SaidBy) != "person" || !strings.Contains(c.Message, "- UC3 does not fit S1, see issue #7") {
		t.Errorf("the record: %q %v", c.Message, c.Trailers)
	}
	if a := Fits(x, []string{"--yes"}); a.Kind != cli.Refusal || a.Note.Cause != "nothing waits for your yes" {
		t.Errorf("nothing left: %+v", a)
	}
	write("docs/story.md", "- S1: a driver pays at most 9 euros\n") // the yes was for another text
	wantOpen(t, x, "the text changed again", "UC1<S1 UC3<S1 UC4<S1")
}

// A record in which an agent said that a changed text means what it did closes nothing: an agent reads each place.
// serves: F37.c
func TestAnAgentsWordAboutTheTextClosesNoPlace(t *testing.T) {
	x, _, commit := agentChain(t)
	commit("the price")
	ls, err := Looks(x)
	if err != nil || len(ls) == 0 {
		t.Fatalf("%v %v", ls, err)
	}
	on := ls[0].On
	on.part = ""
	if _, err := x.VCS.CommitEmpty("UC1 means what it did\n\nonly the wording", sio.Trailers{{Key: FitsTrailer, Value: fitsValue("UC1", on)}, {Key: SaidBy, Value: "agent"}}); err != nil {
		t.Fatal(err)
	}
	wantOpen(t, x, "the record of an agent", "R1<UC1 R2<UC1")
}

// Each test of a changed requirement is a look of its own: the word about one says nothing of the others, be it the word of a
// person or of an agent.
// serves: F37.c
func TestAFitOfOneTestLeavesTheOthers(t *testing.T) {
	const max, night = "tests/test_fee.py::test_max", "tests/test_fee.py::test_night"
	for _, by := range []string{"person", "agent"} {
		x, write, commit := chain(t)
		write("tests/test_fee.py", chainTst+"\n\n# serves: R1\ndef test_night():\n    assert fee(30) == 15\n")
		commit("a second test of R1")
		pushed(t, x)
		write("docs/requirements.md", strings.Replace(chainReq, "at most 15 euros", "at most 20 euros", 1))
		if by == "agent" {
			x.Env = map[string]string{"SE_CHAT": "c1"}
		}
		tests := func() string {
			ls, err := Looks(x)
			if err != nil {
				t.Fatal(err)
			}
			var open []string
			for _, l := range todo(ls) {
				open = append(open, l.At.ID)
			}
			slices.Sort(open)
			return strings.Join(open, ", ")
		}
		if got := tests(); got != max+", "+night {
			t.Fatalf("after the change: open %q", got)
		}
		for i, id := range []string{max, night} {
			if a := Fits(x, []string{id, "--why", "it asks for no price"}); a.Kind != cli.Done {
				t.Errorf("%s: %+v", by, a)
			}
			if got := tests(); got != []string{night, ""}[i] {
				t.Errorf("%s, after the word about %s: open %q", by, id, got)
			}
		}
	}
}

// A use case with a page of its own, whose title names its ID again: its text opens what rests on it, and a change of its text closes
// the look at it.
func TestAUseCaseWithAPageOfItsOwnRipples(t *testing.T) {
	x, write, commit := chain(t)
	uc := func(text string) string {
		return "---\nkind: use-case\nid: UC9\ntraces: [Story 9]\n---\n\n# UC9 Pay by card\n\n" + text + "\n"
	}
	write("stories/story-9.md", "---\nkind: story\nid: Story 9\n---\n\n# Story 9: pay\n\nThe driver pays with coins.\n")
	write("use-cases/UC09.md", uc("The machine takes coins."))
	write("docs/card/requirements.md", "# Requirements\n\n- R90: the machine takes coins\n  serves: UC9\n")
	commit("cards")
	pushed(t, x)
	write("stories/story-9.md", "---\nkind: story\nid: Story 9\n---\n\n# Story 9: pay\n\nThe driver pays with a card.\n")
	commit("the story")
	wantOpen(t, x, "the story changed", "UC9<Story 9")
	write("use-cases/UC09.md", uc("The machine takes cards."))
	commit("the use case")
	wantOpen(t, x, "the use case followed", "R90<UC9")
}

// Only the form of a requirement changed: the row of a table is a page now, with its title apart. That opens nothing; a new word does.
func TestAChangeOfFormAloneOpensNothing(t *testing.T) {
	x, write, commit := chain(t)
	write("docs/requirements.md", "# Requirements\n\n| ID | Requirement | Serves |\n|---|---|---|\n| F9 | Gate. The gate shall:<br>a. Open: open in 2 s.<br>b. Close: close in 5 s. | UC1 |\n")
	write("tests/test_gate.py", "# serves: F9.a\ndef test_open():\n    pass\n\n\n# serves: F9\ndef test_gate():\n    pass\n")
	commit("the gate")
	pushed(t, x)
	page := "---\nid: F9\ntitle: Gate\ntemplate: requirement\nkind: functional\nstatement: 'The gate shall:'\nfacets:\n  - letter: a\n    name: Open\n    text: open in 2 s.\n  - letter: b\n    name: Close\n    text: close in 5 s.\ntraces: [UC1]\n---\n"
	write("docs/requirements.md", "# Requirements\n")
	write("requirements/F9.md", page)
	commit("a page")
	wantOpen(t, x, "the form", "")
	write("requirements/F9.md", strings.Replace(page, "in 2 s", "in 3 s", 1))
	wantOpen(t, x, "a word", "test_open<F9 test_gate<F9")
}

// A test that somebody says does not fit waits for the person, also when another test of the requirement follows the text afterwards.
//
// serves: F37.c
func TestAMisfitOfATestStaysWhenAnotherFollows(t *testing.T) {
	x, write, commit := chain(t)
	const again = "\n\n# serves: R1\ndef test_max_again():\n    assert fee(30) == 15\n"
	write("tests/test_fee.py", chainTst+again)
	commit("more")
	pushed(t, x)
	write("docs/requirements.md", strings.Replace(chainReq, "at most 15 euros", "at most 20 euros", 1))
	commit("the price")
	x.Env = map[string]string{"SE_CHAT": "c1"}
	if a := Fits(x, []string{"tests/test_fee.py::test_max_again", "--issue", "7"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	write("tests/test_fee.py", strings.Replace(chainTst, "== 15", "== 20", 1)+again)
	if got := openLooks(t, x); !strings.Contains(got, "test_max_again<R1?") || strings.Contains(got, "test_max<R1") {
		t.Errorf("open %q", got)
	}
}
