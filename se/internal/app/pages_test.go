package app

import (
	"strings"
	"testing"
)

// se snapshot docs writes the documentation as one file into the folder that Git ignores, and prints its path. An unknown
// page is refused with the pages that there are.
func TestSnapshotOfTheDocs(t *testing.T) {
	x := hubWorld(t)
	daemon(t, x)
	if err := x.Files.Write("stories/README.md", []byte("---\nkind: learning-path\n---\n\n# Path\n\nThe first day.\n"), ""); err != nil {
		t.Fatal(err)
	}
	code, out, errs := run(x, "", "snapshot", "docs")
	var file string
	for _, l := range strings.Fields(out) {
		if strings.HasPrefix(l, "review/docs-") {
			file = l
		}
	}
	b, err := x.Files.Read(file)
	if code != 0 || err != nil {
		t.Fatalf("se snapshot docs: %d %q %q: %v", code, out, errs, err)
	}
	for _, want := range []string{"The first day.", ` id="chk-001"`, ` id="requirement.status"`, "SE documentation"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if b, err := x.Files.Read("review/.gitignore"); err != nil || string(b) != "*\n" {
		t.Errorf("review/.gitignore: %q %v", b, err)
	}
	x = hubWorld(t) // a run closes its hub
	daemon(t, x)
	if code, _, errs := run(x, "", "snapshot", "nosuch"); code == 0 || !strings.Contains(errs, "pag-001") || !strings.Contains(errs, "docs") {
		t.Errorf("an unknown page: %d %q", code, errs)
	}
}

// se snapshot process writes the process view from the steps of the project: a new one starts with its first step.
func TestSnapshotOfTheProcess(t *testing.T) {
	x := hubWorld(t)
	daemon(t, x)
	code, out, errs := run(x, "", "snapshot", "process")
	at := strings.Index(out, "review/process-")
	if code != 0 || at < 0 {
		t.Fatalf("se snapshot process: %d %q %q", code, out, errs)
	}
	b, err := x.Files.Read(strings.Fields(out[at:])[0])
	if err != nil || !strings.Contains(string(b), "<h1>Next: Kickoff</h1>") {
		t.Errorf("the page does not name the first step: %v", err)
	}
}
