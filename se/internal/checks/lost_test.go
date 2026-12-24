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
		"se.yaml":            "{}\n",
		"stories/s1.md":      "---\nkind: story\nid: Story 1\ntitle: ask a colleague\ntraces: [Trust]\n---\n\nThe person types `se share`.\n",
		"use-cases/uc1.md":   "---\nkind: use-case\nid: UC1\ntitle: Share a form\ntraces: [Story 1]\n---\n\nSend it.\n",
		"requirements/F1.md": "---\nid: F1\ntitle: Colleagues\ntemplate: requirement\nstatus: done\nkind: requirement\nstatement: 'The tool shall:'\nfacets:\n  - letter: a\n    name: Fill in\n    text: a colleague fills in a form.\n  - letter: b\n    name: Read\n    text: a colleague reads the work.\ntraces: [UC1]\n---\n",
		"plan/packages.yaml": "groups:\n  G1:\n    packages:\n      G1.1: {title: Save in place, do: Save the answers., serves: [F1.a], where: [src/save/]}\n",
		"src/save/save.go":   "// Package save keeps the answers.\npackage save\n\n// Keep writes the answers of the form.\nfunc Keep() { write(theAnswers, intoTheForm) }\n",
		"src/save/s_test.go": "package save\n\n// serves: F1.a\nfunc TestKeep(t *testing.T) {}\n",
		"src/read_test.go":   "package src\n\n// serves: F1.b\nfunc TestRead(t *testing.T) {}\n",
		"src/line_test.go":   "package src\n\n// serves: UC1.f1\nfunc TestLine(t *testing.T) {}\n",
		"src/odd/odd.go":     "// Package odd turns the page.\npackage odd\n\nfunc Turn() { turnThePage(aroundOnce) }\n",
		"src/odd/two.go":     "package odd\n\nfunc Fold() {\n\tfoldThePage(inTheMiddle)\n}\n\nfunc Alone() {\n\tnobodyAsksForIt(atAll)\n}\n",
		"src/use/use.go":     "// Package use reads. serves nothing\npackage use\n\nimport \"x/src/odd\"\n\nfunc Read() { odd.Fold() }\n",
		"mod/a/module.yaml":  "element: a\ntitle: Pages\ncommands:\n  - {name: share, purpose: send a form to a colleague}\nports:\n  p: {port: answer request answer, name: a/ask}\n  q: {port: answer request answer, name: a/fold}\n",
		"mod/b/module.yaml":  "element: b\ntitle: Learn\nports:\n  p: {port: call request answer, name: a/ask}\n  q: {port: call request answer, name: a/fold}\n",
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
		want    []string // what each finding says, with its level first
	}{
		"nothing went": {change: files{"notes.md": "A note.\n"}},
		"a part": {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"},
			want: []string{`error the part G1.1 Save in place, "Save the answers", is gone. It served F1.a Fill in, "a colleague fills in a form" (no program and no test is left for it); people need it for: UC1 Share a form; the stories: Story 1 ask a colleague; the values: Trust`}},
		"a part, with its name": {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"}, message: "G1.1 goes",
			want: []string{"info the part G1.1 Save in place"}},
		"a part, with what nothing serves": {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"}, message: "nobody needs F1.a",
			want: []string{"info the part G1.1 Save in place"}},
		"a part, with a longer name": {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-"}, message: "G1.10 goes",
			want: []string{"error the part G1.1 Save in place"}},
		"a part that moved":                  {change: files{"src/save/save.go": "-", "src/save/s_test.go": "-", "new/save.go": was["src/save/save.go"], "new/s_test.go": was["src/save/s_test.go"]}},
		"a piece of a part whose test stays": {change: files{"src/save/more.go": "package save\n", "src/save/save.go": "-"}},
		"the last test": {change: files{"src/read_test.go": "package src\n"},
			want: []string{`error nothing tests F1.b any more: TestRead went. It served F1.b Read, "a colleague reads the work" (no program and no test is left for it); people need it for: UC1 Share a form`}},
		"one test of two": {change: files{"src/read_test.go": "package src\n\n// serves: F1.b\nfunc TestReadAll(t *testing.T) {}\n"}},
		"a use case":      {change: files{"use-cases/uc1.md": "-"}, want: []string{"error the use case UC1 Share a form is gone. The stories: Story 1 ask a colleague; the values: Trust"}},
		"a facet": {change: files{"requirements/F1.md": strings.Replace(was["requirements/F1.md"], "  - letter: b\n    name: Read\n    text: a colleague reads the work.\n", "", 1)},
			want: []string{`error the part F1.b Read, "a colleague reads the work" of the requirement F1 is gone. People need it for: UC1 Share a form`}},
		"a command": {change: files{pages: strings.Replace(was[pages], "  - {name: share, purpose: send a form to a colleague}\n", "", 1)},
			want: []string{"error the command se share is gone: a person used it to send a form to a colleague. The stories: Story 1 ask a colleague; the values: Trust. The text of Story 1 still names it"}},
		"the supplier of an output": {change: files{pages: strings.Split(was[pages], "ports:")[0]},
			want: []string{"error nobody gives a/ask any more, which came from Pages. The trace does not say what it was for: no part of the plan names it; left with nothing: Learn",
				"error nobody gives a/fold any more"}},
		"an output with its supplier and its customer": {change: files{pages: strings.Replace(was[pages], "  q: {port: answer request answer, name: a/fold}\n", "", 1), "mod/b/module.yaml": strings.Replace(was["mod/b/module.yaml"], "  q: {port: call request answer, name: a/fold}\n", "", 1)},
			want: []string{"error a/fold is gone: Pages gave it, and Learn asked for it. The trace does not say what it was for: no part of the plan names it"}},
		"code that somebody asked for and nothing names": {change: files{"src/odd/odd.go": "-", "src/odd/two.go": "-", "src/use/use.go": "package use\n"},
			want: []string{`error the code of src/odd is gone ("odd turns the page"), which src/use asked for. The trace does not say what it was for`}},
		"a function that somebody asked for and nothing names": {change: files{"src/odd/two.go": "package odd\n", "src/use/use.go": "package use\n"},
			want: []string{"info odd.Fold is gone, which src/use asked for. The trace does not say what it was for"}},
		"a function with a new name":         {change: files{"src/odd/two.go": strings.Replace(was["src/odd/two.go"], "Fold()", "Crease()", 1), "src/use/use.go": "package use\n"}},
		"the last test of a line of a story": {change: files{"src/line_test.go": "package src\n"}, want: []string{"info no test walks these lines of UC1 any more: UC1.f1"}},
		"an output of another module":        {change: files{pages: strings.Replace(was[pages], "a/ask", "c/ask", 1), "mod/b/module.yaml": strings.Replace(was["mod/b/module.yaml"], "a/ask", "c/ask", 1)}},
		"one test less":                      {change: files{"src/read_test.go": "package src\n", "src/more_test.go": "package src\n\n// serves: F1.b\nfunc TestMore(t *testing.T) {}\n"}},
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
		if _, err := x.VCS.Commit(cmp.Or(c.message, "work"), nil, []string{"."}); err != nil {
			t.Fatal(err)
		}
		fs, err := LostByDeletion(x, base, "HEAD")
		if err != nil || len(fs) != len(c.want) || len(open) != len(fs) {
			t.Errorf("%s: %v\n%+v\nuncommitted: %+v\nwant %q", name, err, fs, open, c.want)
			continue
		}
		for i, w := range c.want {
			if got := fs[i].Severity + " " + fs[i].Cause; !strings.HasPrefix(got, w) || fs[i].Rule != GoneRule || fs[i].Path == "" || fs[i].Remedy == "" {
				t.Errorf("%s: %+v\nwant %q", name, fs[i], w)
			}
		}
	}
}

// serves: F31.h
// se check --trace names what the work since the last push took away, before anybody pushes it.
func TestTheTraceSaysWhatTheWorkTakesAway(t *testing.T) {
	const head, line = "what the work since the last push takes away:", "  the use case UC1 Share a form is gone."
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
// While others stay, a wanted item that lost some of its tests is told in one line, and stops nothing.
func TestFewerTestsAreTold(t *testing.T) {
	fs := counted()
	fs["src/read_test.go"] += "\n// serves: F1.b\nfunc TestReadAgain(t *testing.T) {}\n"
	x := ruleWorld(t, fs)
	base, err := x.VCS.Tip("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	_ = x.Files.(*files.Fake).Seed("src/read_test.go", []byte(counted()["src/read_test.go"]))
	got, err := LostByDeletion(x, base, "")
	if err != nil || len(got) != 1 || got[0].Severity != "info" || !strings.HasSuffix(got[0].Cause, ": F1.b (1 of its tests, 1 left)") {
		t.Errorf("%v %+v", err, got)
	}
}
