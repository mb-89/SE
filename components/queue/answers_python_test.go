package queue

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kern/v4/git"
)

// The ticket commands answer as their Python original did: testdata/python-answers.json holds
// what scripts/work_tickets.py's init, create, move, review-note, probe and close printed, exited
// with and left on disk, step by step on one fixture checkout, recorded once before the original
// went (work issue tickets-commands-to-go). This test runs every step through the Go commands on
// the same fixture and holds each answer word for word.

type pythonStep struct {
	Argv   []string          `json:"argv"`
	Code   int               `json:"code"`
	Stdout string            `json:"stdout"`
	Stderr string            `json:"stderr"`
	Files  map[string]string `json:"files"`
}

// fixtureGit answers the git the close steps read for the fixture: a clean linked worktree of
// primary on branch work, whose HEAD the target work holds; `worktree remove` removes it.
type fixtureGit struct{ primary, root string }

func (f fixtureGit) Run(_ context.Context, c git.Command) (string, error) {
	switch key := strings.Join(c.Args, " "); key {
	case "rev-parse --show-toplevel":
		return f.root + "\n", nil
	case "worktree list --porcelain":
		return "worktree " + f.primary + "\nHEAD bbb\nbranch refs/heads/main\n\nworktree " + f.root + "\nHEAD bbb\nbranch refs/heads/work\n\n", nil
	case "status --porcelain=v1 --untracked-files=all", "merge-base --is-ancestor bbb bbb":
		return "", nil
	case "rev-parse --verify HEAD^{commit}", "rev-parse --verify work^{commit}":
		return "bbb\n", nil
	case "worktree remove " + f.root:
		return "", os.RemoveAll(f.root)
	default:
		return "", &git.Error{Command: c, Code: 128, Err: os.ErrNotExist, Stderr: "unexpected: git " + key}
	}
}

// tree is every file under dir but git's, by its slash path, with its text.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.ToSlash(rel)] = string(data)
		return nil
	})
	return files
}

func TestTicketCommandsAnswerAsPython(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "python-answers.json"))
	if err != nil {
		t.Fatal(err)
	}
	var recorded struct {
		Steps []pythonStep `json:"steps"`
	}
	if err := json.Unmarshal(data, &recorded); err != nil {
		t.Fatal(err)
	}
	if len(recorded.Steps) == 0 {
		t.Fatal("testdata/python-answers.json holds no step")
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	primary, root := filepath.Join(base, "primary"), filepath.Join(base, "worktree")
	for _, dir := range []string{filepath.Join(primary, ".git"), root} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(root, ".gitignore"), ".se/\n")
	t.Cleanup(git.Use(fixtureGit{primary, root}))
	work := filepath.Join(root, ".se", "work")

	// What the recording did on disk before a step, by the step's words.
	before := func(argv []string) {
		joined := strings.Join(argv, " ")
		switch {
		case strings.HasPrefix(joined, "review-note") && strings.Contains(joined, "two\nlines"):
			write(t, filepath.Join(work, "notes", "n.md"), "A finding.\n")
		case joined == "move --worktree <base>/worktree --id T-1 --to held":
			write(t, filepath.Join(work, "issue.json"), `{"number": 5, "title": "x", "body": "Body\n"}`+"\n")
			write(t, filepath.Join(work, "reread-before-hold.json"), `{"updatedAt": "2026-01-01T00:00:00Z"}`+"\n")
			write(t, filepath.Join(base, "other.json"), `{"number": 6, "title": "x", "body": "Body"}`)
			write(t, filepath.Join(base, "edited.json"), `{"number": 5, "title": "x", "body": "Other", "updated_at": "2026-01-02T00:00:00Z"}`)
			write(t, filepath.Join(base, "same.json"), `{"number": 5, "title": "x", "body": "<!-- se:beat 2026-01-02T00:00Z -->\nBody", "updatedAt": "2026-01-02T00:00:00Z"}`)
			write(t, filepath.Join(base, "none.json"), `{"title": "x"}`)
		case joined == "close --worktree <base>/worktree --json":
			for _, gone := range []string{filepath.Join(work, "issue.json"), filepath.Join(work, "held", "T-1.md")} {
				if err := os.Remove(gone); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	norm := func(text string) string { return strings.ReplaceAll(filepath.ToSlash(text), filepath.ToSlash(base), "<base>") }

	for n, step := range recorded.Steps {
		before(step.Argv)
		args := make([]string, len(step.Argv)-1)
		for i, word := range step.Argv[1:] {
			args[i] = strings.ReplaceAll(word, "<base>", base)
		}
		var stdout, stderr string
		code := 0
		c, err := parseCall(step.Argv[0], args)
		if err != nil {
			t.Fatalf("step %d %q: usage error %v", n, step.Argv, err)
		}
		stdout, ok, err := c.Run(context.Background())
		if err != nil {
			stderr, code = Refused(err), 1
		} else if !ok {
			code = 1
		}
		got := pythonStep{Argv: step.Argv, Code: code, Stdout: norm(stdout), Stderr: norm(stderr), Files: tree(t, root)}
		if !reflect.DeepEqual(got, step) {
			gotJSON, _ := json.MarshalIndent(got, "", " ")
			wantJSON, _ := json.MarshalIndent(step, "", " ")
			t.Fatalf("step %d answers otherwise than Python:\ngot  %s\nwant %s", n, gotJSON, wantJSON)
		}
	}
}
