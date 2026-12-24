package checks

import (
	"cmp"
	"encoding/json"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/sentinel"
)

const ruleOf = "template: manifest/1\nelement: a\nrules:\n  - id: a-001\n    name: git.one\n"

// joined is a project whose commit j joins two sides: each side changes files, and result is what the join has of them.
// A file with the text "-" is not there. later is the message of a commit after the join, "" for none.
func joined(t *testing.T, ours, theirs, result map[string]string, message, later string) (sio.IO, string) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: sentinel.ModuleName}})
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
		g.SolveJoin(id, put("solve", result))
	}
	if later != "" {
		put(later, nil)
	}
	return x, base
}

// serves: F26.a
// A join that drops what one side brought is a warning of the push that brings it, and the finding names the thing, its file and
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
		"a rule":                  {theirs: map[string]string{"se/a/module.yaml": two}, result: map[string]string{"se/a/module.yaml": ruleOf}, want: "entry git.two"},
		"a test of Python":        {theirs: map[string]string{"tests/test_a.py": "def test_new():\n    pass\n"}, result: map[string]string{"tests/test_a.py": "x = 1\n"}, want: "test test_new"},
		"a test of JavaScript":    {theirs: map[string]string{"a.test.js": "it('is new', () => {})\n"}, result: map[string]string{"a.test.js": "x()\n"}, want: "test is new"},
		"a request on one line":   {theirs: map[string]string{"se/a/module.yaml": ruleOf + "ports:\n  p: {port: answer, name: a/ask}\n"}, result: map[string]string{"se/a/module.yaml": ruleOf}, want: "entry a/ask"},
		"an item with its facets": {theirs: map[string]string{"docs/F1.md": "---\nid: F1\nfacets:\n  - letter: a\n---\n"}, result: map[string]string{"docs/F1.md": "-"}, want: "item F1"},
		"a facet":                 {theirs: map[string]string{"docs/F1.md": "---\nid: F1\nfacets:\n  - letter: a\n---\n"}, result: map[string]string{"docs/F1.md": "---\nid: F1\n---\n"}, want: "facet F1.a"},
		"a text that names it":    {theirs: map[string]string{"a_test.go": added}, result: map[string]string{"a_test.go": old, "notes.md": "TestNew is a good test\n"}, want: "test TestNew"},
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
		case len(fs) != 1 || c.want == "" || !strings.Contains(fs[0].Cause, "lost the "+c.want+",") || fs[0].Severity != "warning" || !strings.HasSuffix(fs[0].Remedy, "it is fine when the trace holds without it: se check --trace"):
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
		g := x.VCS.(*vcs.Fake)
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

// counted is a project with a story, its use case, a requirement of two facets, and what serves them: a part of the plan with its program
// and test, a command, and an output with its customer.
func counted() map[string]string {
	return map[string]string{
		"se.yaml":               "{}\n",
		"stories/s1.md":         "---\nkind: story\nid: Story 1\ntitle: ask a colleague\ntraces: [Trust]\n---\n\nThe person types `se share`.\n",
		"use-cases/uc1.md":      "---\nkind: use-case\nid: UC1\ntitle: Share a form\ntraces: [Story 1]\n---\n\nSend it.\n",
		"requirements/F1.md":    "---\nid: F1\ntitle: Colleagues\ntemplate: requirement\nstatus: done\nkind: requirement\nstatement: 'The tool shall:'\nfacets:\n  - letter: a\n    name: Fill in\n    text: a colleague fills in a form.\n  - letter: b\n    name: Read\n    text: a colleague reads the work.\ntraces: [UC1]\n---\n",
		"use-cases/uc2.md":      "---\nkind: use-case\nid: UC2\ntitle: Print a form\ntraces: [Story 1]\n---\n\nPrint it.\n",
		"requirements/F3.md":    "---\nid: F3\ntitle: Paper\ntemplate: requirement\nstatus: done\nkind: requirement\nstatement: 'The tool shall:'\nfacets:\n  - letter: a\n    name: Print\n    text: the form goes to paper.\n    traces: [UC2, every]\ntraces: [UC1, UC2]\n---\n",
		"src/print_test.go":     "package src\n\n// serves: F3.a\nfunc TestPrint(t *testing.T) {}\n",
		"plan/packages.yaml":    "groups:\n  G1:\n    packages:\n      G1.1: {title: Save in place, do: Save the answers., serves: [F1.a], where: [src/save/]}\n",
		"src/save/save.go":      "// Package save keeps the answers.\npackage save\n\n// Keep writes the answers of the form.\nfunc Keep() { write(theAnswers, intoTheForm) }\n",
		"src/save/s_test.go":    "package save\n\n// serves: F1.a\nfunc TestKeep(t *testing.T) {}\n",
		"src/read_test.go":      "package src\n\n// serves: F1.b\nfunc TestRead(t *testing.T) {}\n",
		"src/odd/odd.go":        "// Package odd turns the page.\npackage odd\n\nfunc Turn() { turnThePage(aroundOnce) }\n",
		"src/odd/two.go":        "package odd\n\nfunc Fold() {\n\tfoldThePage(inTheMiddle)\n}\n\nfunc Alone() {\n\tnobodyAsksForIt(atAll)\n}\n",
		"src/copy/two.go":       "package odd\n\nfunc Fold() {\n\tfoldThePage(inTheMiddle)\n}\n",
		"src/alone/alone.go":    "package alone\n\nfunc Alone() { nobodyAsksForThis(atAll) }\n",
		"src/empty/__init__.py": "",
		"src/empty/doc.go":      "package empty\n",
		"src/js/money.js":       "export function euros(cents) { return cents / 100 }\n",
		"src/use/use.go":        "// Package use reads. serves nothing\npackage use\n\nimport \"x/src/odd\"\n\nfunc Read() { odd.Fold() }\n",
		"mod/a/module.yaml":     "element: a\ntitle: Pages\ncommands:\n  - {name: share, purpose: send a form to a colleague}\nports:\n  p: {port: answer request answer, name: a/ask}\n  q: {port: answer request answer, name: a/fold}\n",
		"mod/b/module.yaml":     "element: b\ntitle: Learn\nports:\n  p: {port: call request answer, name: a/ask}\n  q: {port: call request answer, name: a/fold}\n",
	}
}

// serves: F26.a, F31.h
// Who deletes something hears what is lost, up to the story and its value: a part of the plan, the last test, a wanted item, a command that a
// text still names, the supplier of an output, and code that the trace does not know. A move, a new text and a test more lose nothing. A message
// that names the thing, or the wanted items that nothing serves any more, makes it a word and no error.
func TestADeletionSaysWhatIsLost(t *testing.T) {
	const pages = "mod/a/module.yaml"
	was := counted()
	type files = map[string]string
	for name, c := range map[string]struct {
		change  files // "-" is no file
		message string
		earlier string       // the message of a commit before, which works on the part
		by      sio.Trailers // of the commit
		want    []string     // what each finding says, with its level first
	}{
		"nothing went": {change: files{"notes.md": "A note.\n"}},
		"a part": {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"},
			want: []string{`error the part G1.1 (Save in place: Save the answers) is gone; people need it for UC1 Share a form; no program and no test names any more F1.a Fill in: a colleague fills in a form; the stories: Story 1 ask a colleague; the values: Trust`}},
		"a part, with its name": {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"}, message: "G1.1 goes",
			want: []string{"info the part G1.1 (Save in place"}},
		"a part, with what nothing serves": {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"}, message: "nobody needs F1.a",
			want: []string{"info the part G1.1 (Save in place"}},
		"a part, with a longer name": {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"}, message: "G1.10 goes",
			want: []string{"error the part G1.1 (Save in place"}},
		"a part that moved": {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-", "new/save.go": was["src/save/save.go"], "new/s_test.go": was["src/save/s_test.go"]}},
		"a piece of a part": {change: files{"src/save/more.go": "package save\n", "src/save/save.go": "-"}},
		"the last test": {change: files{"src/read_test.go": "package src\n"},
			want: []string{`error the last test of F1.b (TestRead) is gone; people need it for UC1 Share a form; no program and no test names any more F1.b Read: a colleague reads the work`}},
		"the last test of a facet with a use case of its own": {change: files{"src/print_test.go": "package src\n"},
			want: []string{`error the last test of F3.a (TestPrint) is gone; people need it for UC2 Print a form; no program and no test names any more F3.a Print: the form goes to paper`}},
		"one test of two": {change: files{"src/read_test.go": "package src\n\n// serves: F1.b\nfunc TestReadAll(t *testing.T) {}\n"}},
		"a use case":      {change: files{"use-cases/uc1.md": "-"}, want: []string{"error the use case UC1 (Share a form) is gone; the stories: Story 1 ask a colleague; the values: Trust"}},
		"a facet": {change: files{"requirements/F1.md": strings.Replace(was["requirements/F1.md"], "  - letter: b\n    name: Read\n    text: a colleague reads the work.\n", "", 1)},
			want: []string{"error the facet F1.b (Read: a colleague reads the work) is gone; people need it for UC1 Share a form"}},
		"a command": {change: files{pages: strings.Replace(was[pages], "  - {name: share, purpose: send a form to a colleague}\n", "", 1)},
			want: []string{"error the command se share (send a form to a colleague) is gone; the stories: Story 1 ask a colleague; the values: Trust"}},
		"the supplier of an output": {change: files{pages: strings.Split(was[pages], "ports:")[0]},
			want: []string{"error the output a/ask (of Pages) is gone, which Learn asked for; the trace does not say what it was for", "error the output a/fold"}},
		"an output with its supplier and its customer": {change: files{pages: strings.Replace(was[pages], "  q: {port: answer request answer, name: a/fold}\n", "", 1), "mod/b/module.yaml": strings.Replace(was["mod/b/module.yaml"], "  q: {port: call request answer, name: a/fold}\n", "", 1)},
			want: []string{"error the output a/fold (of Pages) is gone, which Learn asked for; the trace does not say what it was for"}},
		"code that somebody asked for and nothing names": {change: files{"src/odd/odd.go": "-", "src/odd/two.go": "-", "src/use/use.go": "package use\n"},
			want: []string{"error the code of src/odd is gone, which src/use asked for; the trace does not say what it was for"}},
		"an output of another module":                        {change: files{pages: strings.Replace(was[pages], "a/ask", "c/ask", 1), "mod/b/module.yaml": strings.Replace(was["mod/b/module.yaml"], "a/ask", "c/ask", 1)}},
		"an empty package that moved":                        {change: files{"src/empty/__init__.py": "-", "lib/empty/__init__.py": ""}},
		"a package with a file of its name alone that moved": {change: files{"src/empty/doc.go": "-", "lib/empty/doc.go": "package empty\n"}},
		"a module of another ending":                         {change: files{"src/js/money.js": "-", "src/js/money.mjs": was["src/js/money.js"]}},
		"a copy that goes":                                   {change: files{"src/copy/two.go": "-"}},
		"a folder that nobody asks for":                      {change: files{"src/alone/alone.go": "-"}, want: []string{"warning the code of src/alone is gone; the trace does not say what it was for"}},
		"a requirement with a new ID": {change: files{"requirements/F1.md": "-", "requirements/F2.md": strings.ReplaceAll(was["requirements/F1.md"], "F1", "F2"),
			"plan/packages.yaml": strings.ReplaceAll(was["plan/packages.yaml"], "F1", "F2"), "src/save/s_test.go": strings.ReplaceAll(was["src/save/s_test.go"], "F1", "F2"), "src/read_test.go": strings.ReplaceAll(was["src/read_test.go"], "F1", "F2")}},
		"a facet with a new letter": {change: files{"requirements/F1.md": strings.Replace(was["requirements/F1.md"], "letter: b", "letter: c", 1), "src/read_test.go": strings.Replace(was["src/read_test.go"], "F1.b", "F1.c", 1)}},
		"the last test of what a comment names": {change: files{"src/read_test.go": "package src\n", "src/odd/odd.go": was["src/odd/odd.go"] + "\n// F1.b: the page is read here.\n"},
			want: []string{"error the last test of F1.b (TestRead) is gone; people need it for UC1 Share a form; it served F1.b Read: a colleague reads the work (0 tests and 1 programs or parts still)"}},
		"a part, with the branch in the message of se push": {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"}, message: "push work/G1.1 to main", want: []string{"error the part G1.1"}},
		"a part, with a message of before":                  {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"}, earlier: "G1.1: make the save faster", want: []string{"error the part G1.1"}},
		"a part, with a trailer":                            {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"}, by: sio.Trailers{{Key: "SE-Fits", Value: "G1.1 F1 abc"}}, want: []string{"error the part G1.1"}},
		"a folder, with its name as a word":                 {change: files{"src/odd/odd.go": "-", "src/odd/two.go": "-", "src/use/use.go": "package use\n"}, message: "An odd day, see src/odd/size.md", want: []string{"error the code of src/odd"}},
		"a folder, with its path":                           {change: files{"src/odd/odd.go": "-", "src/odd/two.go": "-", "src/use/use.go": "package use\n"}, message: "src/odd goes", want: []string{"info the code of src/odd"}},
		"one test less":                                     {change: files{"src/read_test.go": "package src\n", "src/more_test.go": "package src\n\n// serves: F1.b\nfunc TestMore(t *testing.T) {}\n"}},
	} {
		x := ruleWorld(t, counted())
		base, err := x.VCS.Tip("HEAD")
		if err != nil {
			t.Fatal(err)
		}
		tree := x.Files.(interface {
			Seed(p string, b []byte) error
			Delete(p string)
		})
		if c.earlier != "" {
			_ = tree.Seed("src/save/save.go", []byte(was["src/save/save.go"]+"\n// faster\n"))
			if _, err := x.VCS.Commit(c.earlier, nil, []string{"."}); err != nil {
				t.Fatal(err)
			}
		}
		for p, text := range c.change {
			if text == "-" {
				tree.Delete(p)
			} else if err := tree.Seed(p, []byte(text)); err != nil {
				t.Fatal(err)
			}
		}
		open, err := LostByDeletion(x, base, "") // not committed yet: nobody has said why
		if err != nil {
			t.Fatal(name, err)
		}
		if _, err := x.VCS.Commit(cmp.Or(c.message, "work"), c.by, []string{"."}); err != nil {
			t.Fatal(err)
		}
		fs, err := LostByDeletion(x, base, "HEAD")
		if err != nil || len(fs) != len(c.want) || len(open) != len(fs) {
			t.Errorf("%s: %v\n%+v\nuncommitted: %+v\nwant %q", name, err, fs, open, c.want)
			continue
		}
		for i, w := range c.want {
			if got := fs[i].Severity + " " + fs[i].Cause; !strings.HasPrefix(got, w) || fs[i].Rule != GoneRule || fs[i].Path == "" ||
				strings.Contains(fs[i].Remedy, "name its new place in the plan") != strings.Contains(w, " the part ") { // only the plan says where a part stands
				t.Errorf("%s: %+v\nwant %q", name, fs[i], w)
			}
		}
	}
}

// serves: F31.h
// se check --trace names what the work since the last push took away, before anybody pushes it.
func TestTheTraceSaysWhatTheWorkTakesAway(t *testing.T) {
	const head, line = "what the work since the last push takes away:", "  the use case UC1 (Share a form) is gone;"
	x := ruleWorld(t, counted())
	x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) { return map[string]string{}, nil }
	looked(t, x)
	if a := Check(x, []string{"--trace"}).Result; strings.Contains(a, head) {
		t.Errorf("nothing went:\n%s", a)
	}
	x.Files.(*files.Fake).Delete("use-cases/uc1.md")
	if a := Check(x, []string{"--trace"}); !strings.Contains(a.Result, head+"\n"+line) {
		t.Errorf("the use case went:\n%+v", a)
	}
}

// serves: F31.h
// A branch of work that takes the default branch in hears nothing of what is gone there already.
func TestALossOfTheDefaultBranchIsNotToldAgain(t *testing.T) {
	x := ruleWorld(t, counted())
	g := x.VCS.(*vcs.Fake)
	tree := x.Files.(*files.Fake)
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	base, err := g.Tip("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	for branch, p := range map[string]string{"main": "use-cases/uc1.md", "work": "stories/s1.md"} {
		if err := g.Checkout(branch); err != nil {
			t.Fatal(err)
		}
		tree.Delete(p)
		if _, err := g.Commit("less to read", nil, []string{p}); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Checkout("work"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := g.Merge("main", "Merge main", nil); err != nil {
		t.Fatal(err)
	}
	fs, _, err := Lost(x, Span{From: base, To: "HEAD", New: true, Main: "main"})
	if err != nil || len(fs) != 1 || !strings.Contains(fs[0].Cause, "the story Story 1") {
		t.Errorf("%v %+v", err, fs)
	}
}
