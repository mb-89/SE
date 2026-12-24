package joinloss

import (
	"cmp"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
)

// world is an SE project with the files fs in its first commit, and with no hub: what a deletion loses is read from Git and the files.
func world(t *testing.T, fs map[string]string) sio.IO {
	t.Helper()
	tree := files.NewFake(files.Rules{})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	for p, s := range fs {
		_ = tree.Seed(p, []byte(s))
	}
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	return sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{},
		Clock: clock.NewFake(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))}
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
		x := world(t, counted())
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
// A branch of work that takes the default branch in hears nothing of what is gone there already.
func TestALossOfTheDefaultBranchIsNotToldAgain(t *testing.T) {
	x := world(t, counted())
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
