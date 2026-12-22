package state

import (
	"strings"
	"testing"

	"se/internal/cli"
)

// Story 8: each end of a step keeps the list of the documents: those of the steps in their order, then the others. A line
// of the person stays, and a document that is gone leaves the list.
func TestTheManifestListsEachDocument(t *testing.T) {
	x, tree, g := project(t, "work")
	tree.Delete("se.yaml")
	_ = tree.Seed("se.yaml", []byte("process:\n  size: small\n"))
	tree.Delete("process/steps.cue")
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
	if got, want := manifest(), "- [[need|Need and checks]]\n- [[glossary|glossary]]\n"; got != want {
		t.Errorf("%q; want %q", got, want)
	}
	_ = tree.Seed(manifestPath, []byte("---\ntitle: Pumps\n---\n\nRead this first.\n\n- [[glossary|Our words]]\n- [[need|Need and checks]]\n"))
	tree.Delete("docs/glossary.md")
	if _, err := x.VCS.Commit("no words", nil, []string{"docs/glossary.md"}); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("docs/shape.md", []byte("# Shape\n\n## Shape\n\nOne command.\n\n## Parts\n\n- src/main.go: counts. Serves R1.\n\nTest command: go test ./...\n"))
	end("shape")
	if got, want := manifest(), "Read this first.\n\n- [[need|Need and checks]]\n- [[shape|Shape and parts]]\n"; got != want {
		t.Errorf("%q; want %q", got, want)
	}
}
