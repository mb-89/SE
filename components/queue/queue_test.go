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

// gitAnswers is a git door backend for the queue's git reads: each command's arguments, joined by
// spaces, answer an output, or refuse where they map to refused.
type gitAnswers struct {
	answers map[string]string
}

const refused = "\x00refused"

func (g gitAnswers) Run(_ context.Context, c git.Command) (string, error) {
	key := strings.Join(c.Args, " ")
	out, ok := g.answers[key]
	if !ok || out == refused {
		return "", &git.Error{Command: c, Code: 1, Err: os.ErrNotExist}
	}
	return out, nil
}

// worktree is a linked worktree of a primary checkout, both on disk, with the git answers that
// make it a clean worktree whose HEAD the target holds.
func worktree(t *testing.T) (string, map[string]string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	primary, root := filepath.Join(base, "primary"), filepath.Join(base, "work")
	for _, dir := range []string{filepath.Join(primary, ".git"), root} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root, map[string]string{
		"rev-parse --show-toplevel":                   root + "\n",
		"worktree list --porcelain":                   "worktree " + primary + "\nHEAD aaa\n\nworktree " + root + "\nHEAD bbb\n",
		"status --porcelain=v1 --untracked-files=all": "",
		"rev-parse --verify HEAD^{commit}":            "bbb\n",
		"rev-parse --verify main^{commit}":            "ccc\n",
		"merge-base --is-ancestor bbb ccc":            "",
	}
}

func use(t *testing.T, answers map[string]string) {
	t.Helper()
	t.Cleanup(git.Use(gitAnswers{answers}))
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func initQueue(t *testing.T, root string) {
	t.Helper()
	for _, d := range Directories {
		if err := os.MkdirAll(filepath.Join(root, ".se", "work", d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

const doneTicket = "# a1: Done\n\n## Acceptance\n\n- [x] it works\n\n## Evidence\n\n`go test` passed\n"

// A worktree without a queue is not initialized: every folder is named missing, and status fails.
func TestAWorktreeWithoutAQueueIsNotInitialized(t *testing.T) {
	root, answers := worktree(t)
	use(t, answers)
	r := Status(context.Background(), root, "main")
	if r.Initialized || r.OK() || r.Complete || r.CleanupEligible {
		t.Fatalf("an empty worktree reads %+v, and wants not initialized", r)
	}
	want := []string{"Missing or invalid queue directory: done", "Missing or invalid queue directory: held",
		"Missing or invalid queue directory: notes", "Missing or invalid queue directory: todo"}
	if !reflect.DeepEqual(r.Errors, want) {
		t.Fatalf("errors %q, want %q", r.Errors, want)
	}
}

// A complete queue in a clean, integrated linked worktree may be removed.
func TestACompleteIntegratedQueueIsEligibleForCleanup(t *testing.T) {
	root, answers := worktree(t)
	use(t, answers)
	initQueue(t, root)
	write(t, filepath.Join(root, ".se", "work", "done", "a1.md"), doneTicket)
	write(t, filepath.Join(root, ".se", "work", "notes", "n.md"), "a finding\nDisposition: fixed\n")
	r := Status(context.Background(), root, "main")
	if !r.OK() || !r.Complete || !r.CleanupEligible || len(r.CleanupReasons) != 0 {
		t.Fatalf("a complete queue reads %+v, and wants complete and eligible", r)
	}
	if !reflect.DeepEqual(r.Tickets["done"], []string{"a1"}) || r.Counts["done"] != 1 || r.NoteCounts["resolved"] != 1 {
		t.Fatalf("tickets %v, counts %v, notes %v", r.Tickets, r.Counts, r.NoteCounts)
	}
}

// A worktree whose branch landed as a squash (its tree is a commit's the target gained since they
// parted) and whose only untracked file is se's own lock may be removed.
func TestASquashLandedWorktreeWithSesOwnLockIsEligibleForCleanup(t *testing.T) {
	root, answers := worktree(t)
	answers["status --porcelain=v1 --untracked-files=all"] = "?? se.lock\n"
	answers["merge-base --is-ancestor bbb ccc"] = refused
	answers["rev-parse --verify bbb^{tree}"] = "t-branch\n"
	answers["merge-base bbb ccc"] = "aaa\n"
	answers["log --format=%T ccc ^aaa"] = "t-later\nt-branch\n"
	use(t, answers)
	initQueue(t, root)
	write(t, filepath.Join(root, ".se", "work", "done", "a1.md"), doneTicket)
	if r := Status(context.Background(), root, "main"); !r.CleanupEligible {
		t.Fatalf("a squash-landed worktree reads %+v, and wants eligible", r.CleanupReasons)
	}
	answers["log --format=%T ccc ^aaa"] = "t-later\n"
	answers["status --porcelain=v1 --untracked-files=all"] = "?? se.lock\n?? notes.txt\n"
	r := Status(context.Background(), root, "main")
	if r.CleanupEligible || !reflect.DeepEqual(r.CleanupReasons, []string{
		"Git worktree has dirty or untracked files", "Worker commits are not integrated into the target"}) {
		t.Fatalf("an unlanded tree with another untracked file reads %q", r.CleanupReasons)
	}
}

// What keeps a queue from cleanup is named, each reason once, sorted: open tickets, an unresolved
// note, a done ticket without its checks and evidence, a duplicate id, a dirty and unintegrated tree.
func TestEachReasonAgainstCleanupIsNamed(t *testing.T) {
	root, answers := worktree(t)
	answers["status --porcelain=v1 --untracked-files=all"] = "?? stray\n"
	answers["merge-base --is-ancestor bbb ccc"] = refused
	use(t, answers)
	initQueue(t, root)
	work := filepath.Join(root, ".se", "work")
	write(t, filepath.Join(work, "todo", "b1.md"), "# b1: Open\n")
	write(t, filepath.Join(work, "held", "b2.md"), "# b2: Held\n")
	write(t, filepath.Join(work, "done", "b3.md"), "# b3: Not done\n\n## Acceptance\n\n- [ ] item one\n\n## Evidence\n\n<!-- none -->\n")
	write(t, filepath.Join(work, "done", "b1.md"), "# b1: Twice\n")
	write(t, filepath.Join(work, "todo", "junk.txt"), "x")
	write(t, filepath.Join(work, "notes", "open.md"), "no decision yet\n")
	r := Status(context.Background(), root, "main")
	wantErrors := []string{
		"Duplicate ticket ID b1: todo/b1.md, done/b1.md",
		"Invalid completed ticket b1: empty Evidence section",
		"Invalid completed ticket b3: unchecked acceptance items: item one, empty Evidence section",
		"Malformed ticket entry: junk.txt",
	}
	if !reflect.DeepEqual(r.Errors, wantErrors) {
		t.Fatalf("errors\n%q\nwant\n%q", r.Errors, wantErrors)
	}
	for _, reason := range []string{"Tickets remain in todo", "Tickets remain in held", "1 unresolved note(s) remain",
		"Git worktree has dirty or untracked files", "Worker commits are not integrated into the target"} {
		found := false
		for _, got := range r.CleanupReasons {
			found = found || got == reason
		}
		if !found {
			t.Errorf("cleanup reasons %q lack %q", r.CleanupReasons, reason)
		}
	}
	if r.Complete || r.CleanupEligible || r.OK() {
		t.Fatalf("the queue reads complete or eligible: %+v", r)
	}
}

// The primary checkout, a path that is not the worktree's root and a missing target are each a
// reason; a folder outside git is the one reason.
func TestTheWorktreesGitIsJudged(t *testing.T) {
	root, answers := worktree(t)
	use(t, answers)
	initQueue(t, root)
	if got := GitReasons(context.Background(), root, ""); !reflect.DeepEqual(got, []string{"An integration target is required"}) {
		t.Fatalf("without a target: %q", got)
	}
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := GitReasons(context.Background(), root, "main"); !reflect.DeepEqual(got, []string{"Cannot close the primary checkout"}) {
		t.Fatalf("the primary checkout: %q", got)
	}
	answers["rev-parse --show-toplevel"] = refused
	if got := GitReasons(context.Background(), root, "main"); !reflect.DeepEqual(got, []string{"Worktree is not inside a Git repository"}) {
		t.Fatalf("outside git: %q", got)
	}
}

// The JSON report keeps work_tickets.py status --json's keys and shape, every list present.
func TestTheJSONReportKeepsItsShape(t *testing.T) {
	root, answers := worktree(t)
	use(t, answers)
	initQueue(t, root)
	text, ok, err := Answer(context.Background(), root, "main", true)
	if err != nil || !ok {
		t.Fatalf("answer %v, ok %v", err, ok)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(text), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"cleanup_eligible": true, "cleanup_reasons": []any{}, "complete": true,
		"counts": map[string]any{"done": 0.0, "held": 0.0, "todo": 0.0}, "errors": []any{}, "initialized": true,
		"note_counts": map[string]any{"resolved": 0.0, "unresolved": 0.0}, "notes": []any{},
		"tickets": map[string]any{"done": []any{}, "held": []any{}, "todo": []any{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("report %v\nwant %v", got, want)
	}
	if !strings.HasPrefix(text, "{\n  \"cleanup_eligible\"") {
		t.Fatalf("the JSON is not indented by two with sorted keys: %s", text)
	}
}

// The text report is the one a person reads.
func TestTheTextReportNamesEachPart(t *testing.T) {
	root, answers := worktree(t)
	use(t, answers)
	initQueue(t, root)
	write(t, filepath.Join(root, ".se", "work", "todo", "c1.md"), "# c1: Open\n")
	text, ok, err := Answer(context.Background(), root, "main", false)
	if err != nil || !ok {
		t.Fatalf("answer %v, ok %v", err, ok)
	}
	want := "Initialized: yes\nCounts: todo=1, held=0, done=0\ntodo: c1\nheld: (none)\ndone: (none)\n" +
		"notes: (none)\nnotes resolved/unresolved: 0/0\ncomplete: no\ncleanup eligible: no\n" +
		"cleanup reason: Tickets remain in todo\n"
	if text != want {
		t.Fatalf("text\n%s\nwant\n%s", text, want)
	}
}

// A worktree that is no folder is refused, naming it.
func TestAMissingWorktreeIsRefused(t *testing.T) {
	_, _, err := Answer(context.Background(), filepath.Join(t.TempDir(), "gone"), "", false)
	if err == nil || !strings.Contains(err.Error(), "Worktree is not an existing directory") {
		t.Fatalf("a missing worktree answers %v", err)
	}
}

// Status only reads: a worktree without a queue is left without one, a malformed ticket is named,
// and a note's text never reaches the report.
func TestStatusOnlyReadsAndKeepsNotesPrivate(t *testing.T) {
	root, answers := worktree(t)
	use(t, answers)
	Status(context.Background(), root, "main")
	if _, err := os.Stat(filepath.Join(root, ".se")); !os.IsNotExist(err) {
		t.Fatalf("status of a worktree without a queue made .se: %v", err)
	}
	initQueue(t, root)
	write(t, filepath.Join(root, ".se", "work", "todo", "broken.md"), "not a ticket")
	write(t, filepath.Join(root, ".se", "work", "notes", "private.txt"), "PRIVATE finding\nDisposition: Resolved after review\n")
	text, ok, err := Answer(context.Background(), root, "main", true)
	if err != nil || ok {
		t.Fatalf("a malformed ticket answers ok %v, %v", ok, err)
	}
	if !strings.Contains(text, "Malformed ticket identity in broken.md") {
		t.Fatalf("the report does not name the malformed ticket:\n%s", text)
	}
	for _, private := range []string{"PRIVATE", "Resolved after review"} {
		if strings.Contains(text, private) {
			t.Fatalf("the report holds the note's text %q:\n%s", private, text)
		}
	}
	if !strings.Contains(text, `"resolved": 1`) {
		t.Fatalf("the note with its disposition is not resolved:\n%s", text)
	}
}
