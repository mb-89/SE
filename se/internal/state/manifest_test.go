package state

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/ownsteps"
)

// Story 8: each end of a step keeps the list of the documents: those of the steps in their order, then the others. A line
// of the person stays, and a document that is gone leaves the list.
func TestTheManifestListsEachDocument(t *testing.T) {
	x, tree, g := project(t, "work")
	tree.Delete("se.yaml")
	_ = tree.Seed("se.yaml", []byte("project: {}\n"))
	_ = tree.Seed(ownsteps.Path, []byte(ownsteps.CUE))
	if _, err := g.CommitAll("small", false); err != nil {
		t.Fatal(err)
	}
	const need = "# Need\n\n## Who and why\n\nA test engineer counts pumps by hand today.\n\n## Not in it\n\nNo drawing.\n\n" +
		"- R1: It counts pumps. Check: run `go run ./src 2` and see `2 pumps`.\n"
	end := func(step string) {
		t.Helper()
		if a := CommitStep(x, step); a.Kind != cli.Done {
			t.Fatalf("%s: %+v", step, a)
		}
	}
	manifest := func() string {
		t.Helper()
		b, err := x.VCS.Show("HEAD", manifestPath) // committed with the step
		if err != nil {
			t.Fatal(err)
		}
		_, list, _ := strings.Cut(string(b), "\n---\n\n")
		return list
	}
	_ = tree.Seed("docs/need.md", []byte(need))
	_ = tree.Seed("docs/glossary.md", []byte("# Glossary\n"))
	if _, err := x.VCS.Commit("words", nil, []string{"docs/glossary.md"}); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("docs/shape.md", []byte("# Shape\n")) // it waits for its own step, so this commit does not list it
	end("need")
	if got, want := manifest(), "- [[need|Need and checks]] ([need.md](need.md))\n- [[glossary|glossary]] ([glossary.md](glossary.md))\n"; got != want {
		t.Errorf("%q; want %q", got, want)
	}
	_ = tree.Seed(manifestPath, []byte("---\ntitle: Pumps\n---\n\nRead this first.\n\n- [[glossary|Our words]]\n- [[need|Need and checks]]\n"))
	tree.Delete("docs/glossary.md")
	if _, err := x.VCS.Commit("no words", nil, []string{"docs/glossary.md"}); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("docs/shape.md", []byte("# Shape\n\n## Shape\n\nOne command.\n\n## Parts\n\n- src/main.go: counts. Serves R1.\n\nTest command: go test ./...\n"))
	end("shape")
	if got, want := manifest(), "Read this first.\n\n- [[need|Need and checks]] ([need.md](need.md))\n- [[shape|Shape and parts]] ([shape.md](shape.md))\n"; got != want {
		t.Errorf("%q; want %q", got, want)
	}
}

// Story 8: a reader begins with README.md, and it leads to the documents. The README is the person's: SE asks, and writes nothing.
func TestTheReadmeNamesTheDocuments(t *testing.T) {
	x, tree, _ := project(t, "work")
	build := Step{ID: "build", Owns: []string{"README.md"}}
	for _, c := range []struct {
		readme, list string
		refused      bool
	}{
		{"", "- [[need|Need]]\n", false},
		{"# Pumps\n", "", false},
		{"# Pumps\n", "- [[need|Need]]\n", true},
		{"# Pumps\n\nThe documents: [docs/manifest.md](docs/manifest.md)\n", "- [[need|Need]]\n", false},
	} {
		tree.Delete("README.md")
		tree.Delete(manifestPath)
		for p, text := range map[string]string{"README.md": c.readme, manifestPath: c.list} {
			if text != "" {
				_ = tree.Seed(p, []byte(text))
			}
		}
		a := lead(x, build)
		if (a != nil) != c.refused || a != nil && !strings.Contains(a.Note.Remedy, "[docs/manifest.md](docs/manifest.md)") {
			t.Errorf("README %q, list %q: %+v", c.readme, c.list, a)
		}
		if b, _ := tree.Read("README.md"); string(b) != c.readme {
			t.Errorf("the README is %q now", b)
		}
	}
	if a := lead(x, Step{ID: "need", Owns: []string{"docs/need.md"}}); a != nil {
		t.Errorf("a step with no README: %+v", a)
	}
}

// A step changes only the lines of SE in the list: the words of the person stay, on a line of a document that is gone too.
func TestTheListKeepsTheWordsOfThePerson(t *testing.T) {
	const old = "---\ntitle:  Pumps\n---\n\n\nRead.  \n\n- [[gone|Gone]] ([gone.md](gone.md))\n- [[lost|Lost]] was the best of all\n- [[Glossary]]\n```\n- [[old|Old]] ([old.md](old.md))\n```\n- [[need|Need and checks]]\n\n\n## Mine\n\nWords.\n"
	want := strings.NewReplacer("- [[gone|Gone]] ([gone.md](gone.md))\n", "", "- [[need|Need and checks]]\n", "- [[need|Need and checks]] ([need.md](need.md))\n",
		"Words.\n", "Words.\n- [[more|more]] ([more.md](more.md))\n").Replace(old)
	for _, form := range []func(string) string{func(s string) string { return s }, func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }} {
		x, tree, _ := project(t, "work")
		for p, s := range map[string]string{"docs/need.md": "x", "docs/more.md": "x", manifestPath: form(old)} {
			_ = tree.Seed(p, []byte(s))
		}
		step := Step{ID: "need", Name: "Need and checks", Owns: []string{"docs/need.md"}}
		if _, err := list(x, []Step{step}, step, nil); err != nil {
			t.Fatal(err)
		}
		if b, _ := tree.Read(manifestPath); string(b) != form(want) {
			t.Errorf("%q\nwant\n%q", b, form(want))
		}
	}
}

// A step adds no document twice, whatever stands above the list: words that begin with a code span, a block of ~~~, or one that nobody closed.
func TestTheListHasEachDocumentOnce(t *testing.T) {
	const line = "- [[need|Need and checks]] ([need.md](need.md))\n"
	for name, above := range map[string]string{"a code span": "```se state``` prints the state.\n\n", "an open block": "```\nse state\n\n", "tildes": "~~~\n```\n~~~\n\n",
		"a longer mark": "````\n```\n````\n\n", "a block": "```sh\nse state\n```\n\n"} {
		x, tree, _ := project(t, "work")
		_ = tree.Seed("docs/need.md", []byte("x"))
		_ = tree.Seed(manifestPath, []byte(above+line))
		step := Step{ID: "need", Name: "Need and checks", Owns: []string{"docs/need.md"}}
		for range 3 {
			if _, err := list(x, []Step{step}, step, nil); err != nil {
				t.Fatal(err)
			}
		}
		if b, _ := tree.Read(manifestPath); string(b) != above+line {
			t.Errorf("%s: %q; want %q", name, b, above+line)
		}
	}
}

// Story 8: a new project has the list from its first step on. It names the documents of the chapters in the order of the steps, at the
// places that the project set, then the others in docs/; a document that waits for its own step comes with that step.
func TestTheManifestListsTheChapters(t *testing.T) {
	x, tree, g := project(t, "work")
	tree.Delete("se.yaml")
	tree.Delete(fivesteps.Path) // it walks the chapters of SE
	_ = tree.Seed("se.yaml", []byte("project: {name: boat}\ncomponents: {se: {config: {process: {process.outputs: \"1.2 = today.md\"}}}}\n"))
	_ = tree.Seed("docs/words.md", []byte("# Words\n"))
	if _, err := g.CommitAll("new", false); err != nil {
		t.Fatal(err)
	}
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	end := func(id string, later ...string) string {
		t.Helper()
		i := slices.IndexFunc(model, func(s Step) bool { return s.ID == id })
		if _, err := list(x, model, model[i], later); err != nil {
			t.Fatal(err)
		}
		b, _ := tree.Read(manifestPath)
		_, list, _ := strings.Cut(string(b), "\n---\n\n")
		return list
	}
	const kickoff, words = "- [[../ch1/kickoff/a|Kickoff]] ([../ch1/kickoff/a.md](../ch1/kickoff/a.md))\n", "- [[words|words]] ([words.md](words.md))\n"
	const vision, today = "- [[../ch1/vision/b|Vision]] ([../ch1/vision/b.md](../ch1/vision/b.md))\n", "- [[../today|As-is]] ([../today.md](../today.md))\n"
	_ = tree.Seed("ch1/kickoff/a.md", []byte("x"))
	_ = tree.Seed("ch1/kickoff/drawing.svg", []byte("x"))
	_ = tree.Seed("ch1/vision/b.md", []byte("x"))
	if got := end("1.0", "ch1/vision/b.md"); got != kickoff+words {
		t.Errorf("after 1.0: %q", got)
	}
	_ = tree.Seed("today.md", []byte("x"))
	if got := end("1.2"); got != kickoff+words+vision+today {
		t.Errorf("after 1.2: %q", got)
	}
	// A line of the person stays, one that SE wrote for a document that is gone goes, and a folder with two pages names both.
	_ = tree.Seed(manifestPath, []byte("---\ntitle: x\n---\n\nRead this.\n\n- [[../ch1/lost|Lost]] was good\n- [[../ch1/gone/a|Gone]] ([../ch1/gone/a.md](../ch1/gone/a.md))\n"+kickoff+words+today))
	_ = tree.Seed("ch1/vision/more/c.md", []byte("x"))
	if got, want := end("1.1"), "Read this.\n\n- [[../ch1/lost|Lost]] was good\n"+kickoff+words+today+
		"- [[../ch1/vision/b|Vision: b]] ([../ch1/vision/b.md](../ch1/vision/b.md))\n- [[../ch1/vision/more/c|Vision: c]] ([../ch1/vision/more/c.md](../ch1/vision/more/c.md))\n"; got != want {
		t.Errorf("after 1.1: %q\nwant %q", got, want)
	}
}
