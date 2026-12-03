package checks

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"kern/v4/git"
)

// noRepository is a git door backend over a folder that is no repository, as the commit hook's
// copy of the index is.
type noRepository struct{}

func (noRepository) Run(_ context.Context, c git.Command) (string, error) {
	return "", &git.Error{Command: c, Code: 128, Stderr: "fatal: not a git repository"}
}

func writeFiles(t *testing.T, root string, files map[string]string) []string {
	t.Helper()
	var names []string
	for name, text := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

const issueRemedy = ": a tracked file cites no specific issue or pull request: remove it, or allow it in " +
	IssueNumbersAllow + " with its reason"

func TestATrackedIssueNumberIsRefusedUnlessAnAllowEntryGivesItsReason(t *testing.T) {
	root := t.TempDir()
	names := writeFiles(t, root, map[string]string{
		"docs/a.md":  "See #12 and owner/repo#3.\nC# 5, #define, a heading.\nhttps://github.com/o/r/pull/4\n",
		"tests/c.py": "issue(\"#7\")\n",
		IssueNumbersAllow: "# a comment names #1 freely\n" +
			"tests/*  # fixtures of a faked tracker\n" +
			"docs/a.md:3  # an example URL\n" +
			"docs/gone.md:1  # covers nothing\n",
	})
	t.Cleanup(git.Use(tree{files: names}))
	h := &Hygiene{Root: root, ctx: context.Background()}
	found, err := h.issueNumbers()
	want := []string{"docs/a.md:1: #12" + issueRemedy, "docs/a.md:1: owner/repo#3" + issueRemedy,
		IssueNumbersAllow + ":4: docs/gone.md:1 covers no issue number; remove the entry"}
	if err != nil || !reflect.DeepEqual(found, want) {
		t.Errorf("%v\n got %q\nwant %q", err, found, want)
	}
}

func TestTheCommitHooksCopyOfTheIndexIsCheckedFileByFile(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"docs/a.md": "Fixed in #2.\n", ".se/work/note.md": "#9\n"})
	t.Cleanup(git.Use(noRepository{}))
	h := &Hygiene{Root: root, ctx: context.Background()}
	found, err := h.issueNumbers()
	if err != nil || !reflect.DeepEqual(found, []string{"docs/a.md:1: #2" + issueRemedy}) {
		t.Errorf("%v: %q", err, found)
	}
}

func TestAnAllowEntryWithoutItsReasonCannotRun(t *testing.T) {
	root := t.TempDir()
	names := writeFiles(t, root, map[string]string{IssueNumbersAllow: "docs/*\n"})
	t.Cleanup(git.Use(tree{files: names}))
	h := &Hygiene{Root: root, ctx: context.Background()}
	_, err := h.issueNumbers()
	if err == nil || !strings.Contains(err.Error(), IssueNumbersAllow+":1: write '<path glob>  # reason'") {
		t.Errorf("an entry without a reason passed: %v", err)
	}
}
