package queue

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// The queue's writes, as `se queue <command>` runs them: the tests that held work_tickets.py's
// init, create, move, review-note, probe and close, moved here with the commands.

func run(t *testing.T, lead string, argv ...string) (string, int, string) {
	t.Helper()
	out, code, err := Run(context.Background(), lead, argv)
	said := ""
	if err != nil {
		said = err.Error()
	}
	return out, code, said
}

func emptyRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func initialized(t *testing.T) string {
	t.Helper()
	root := emptyRoot(t)
	if _, code, said := run(t, "init", "--worktree", root); code != 0 {
		t.Fatalf("init: %s", said)
	}
	return root
}

func created(t *testing.T, root, id string, acceptance ...string) string {
	t.Helper()
	argv := []string{"--worktree", root, "--id", id, "--title", "Example ticket"}
	for _, item := range acceptance {
		argv = append(argv, "--acceptance", item)
	}
	if _, code, said := run(t, "create", argv...); code != 0 {
		t.Fatalf("create %s: %s", id, said)
	}
	return filepath.Join(root, ".se", "work", "todo", id+".md")
}

func move(t *testing.T, root, id, to string, more ...string) (int, string) {
	t.Helper()
	_, code, said := run(t, "move", append([]string{"--worktree", root, "--id", id, "--to", to}, more...)...)
	return code, said
}

// The lifecycle: init twice, a created ticket with its sections, todo to held and back, and done
// only once every item is checked and the Evidence section holds something.
func TestTheQueueLifecycleRequiresTheChecklistAndEvidence(t *testing.T) {
	root := initialized(t)
	if _, code, said := run(t, "init", "--worktree", root); code != 0 {
		t.Fatalf("a second init: %s", said)
	}
	queue := filepath.Join(root, ".se", "work")
	names, _ := os.ReadDir(queue)
	if len(names) != 4 {
		t.Fatalf("the queue holds %v, wants todo, held, done and notes", names)
	}
	ticket := created(t, root, "T-1")
	body := read(t, ticket)
	for _, heading := range []string{"Design", "Scope", "Dependencies", "Acceptance", "Evidence"} {
		if !strings.Contains(body, "## "+heading) {
			t.Fatalf("the ticket lacks ## %s:\n%s", heading, body)
		}
	}
	if code, said := move(t, root, "T-1", "held"); code != 0 {
		t.Fatal(said)
	}
	held := filepath.Join(queue, "held", "T-1.md")
	if !exists(held) || exists(ticket) {
		t.Fatal("the held ticket did not move")
	}
	if code, _ := move(t, root, "T-1", "done"); code == 0 {
		t.Fatal("an unchecked ticket moved to done")
	}
	if _, said := move(t, root, "missing", "held"); !strings.Contains(strings.ToLower(said), "not found") {
		t.Fatalf("a missing ticket says %q", said)
	}
	if code, said := move(t, root, "T-1", "todo"); code != 0 || !exists(ticket) || exists(held) {
		t.Fatalf("held back to todo: %s", said)
	}
	if code, said := move(t, root, "T-1", "held"); code != 0 {
		t.Fatal(said)
	}
	checked := strings.ReplaceAll(read(t, held), "- [ ]", "- [x]")
	write(t, held, checked)
	if code, _ := move(t, root, "T-1", "done"); code == 0 {
		t.Fatal("a ticket without evidence moved to done")
	}
	write(t, held, checked+"\nEvidence: focused test passed.\n")
	if code, said := move(t, root, "T-1", "done"); code != 0 {
		t.Fatal(said)
	}
	if !exists(filepath.Join(queue, "done", "T-1.md")) || exists(held) {
		t.Fatal("the ticket is not in done")
	}
	if code, _ := move(t, root, "T-1", "todo"); code == 0 {
		t.Fatal("a done ticket moved back")
	}
}

// Done checks the items of every Acceptance section, and passes a ticket without a checklist.
func TestDoneChecksEveryAcceptanceSectionAndPassesOneWithoutAChecklist(t *testing.T) {
	root := initialized(t)
	ticket := created(t, root, "T-1")
	content := strings.Replace(read(t, ticket), "## Evidence\n",
		"## Acceptance: additional criteria\n\n- [ ] Complete the additional criterion.\n\n## Evidence\n", 1)
	write(t, ticket, strings.Replace(content, "- [ ] "+Placeholder, "- [x] "+Placeholder, 1)+"\nEvidence: focused test passed.\n")
	if code, said := move(t, root, "T-1", "done"); code == 0 || !strings.Contains(said, "unchecked") {
		t.Fatalf("an unchecked second section: %d %q", code, said)
	}
	write(t, ticket, strings.ReplaceAll(read(t, ticket), "- [ ]", "- [x]"))
	if code, said := move(t, root, "T-1", "done"); code != 0 {
		t.Fatal(said)
	}
	bare := created(t, root, "T-2")
	write(t, bare, strings.Replace(read(t, bare), "- [ ] "+Placeholder, "No checklist needed.", 1)+"\nEvidence: focused test passed.\n")
	if code, said := move(t, root, "T-2", "done"); code != 0 {
		t.Fatal(said)
	}
}

// --acceptance replaces the placeholder, one item each; a multi-line one is refused and writes
// nothing.
func TestCreateTakesEachAcceptanceItemAndRefusesAMultilineOne(t *testing.T) {
	root := initialized(t)
	ticket := created(t, root, "T-1", "Focused test passes.", "Help names the option.")
	content := read(t, ticket)
	if strings.Contains(content, Placeholder) || !strings.Contains(content, "- [ ] Focused test passes.\n- [ ] Help names the option.\n") {
		t.Fatalf("the items:\n%s", content)
	}
	_, code, said := run(t, "create", "--worktree", root, "--id", "T-2", "--title", "Example", "--acceptance", "one\ntwo")
	if code == 0 || !strings.Contains(said, "--acceptance") || exists(filepath.Join(root, ".se", "work", "todo", "T-2.md")) {
		t.Fatalf("a multi-line item: %d %q", code, said)
	}
}

// Done refuses the placeholder item, naming the file, its line and the remedy.
func TestDoneRefusingThePlaceholderNamesFileLineAndRemedy(t *testing.T) {
	root := initialized(t)
	ticket := created(t, root, "T-1")
	write(t, ticket, read(t, ticket)+"\nEvidence: focused test passed.\n")
	if code, said := move(t, root, "T-1", "held"); code != 0 {
		t.Fatal(said)
	}
	held := filepath.Join(root, ".se", "work", "held", "T-1.md")
	line := 0
	for i, l := range strings.Split(read(t, held), "\n") {
		if l == "- [ ] "+Placeholder {
			line = i + 1
		}
	}
	code, said := move(t, root, "T-1", "done")
	for _, want := range []string{".se/work/held/T-1.md:" + itoa(line), Placeholder, "create --acceptance", "edit line " + itoa(line)} {
		if code == 0 || !strings.Contains(said, want) {
			t.Fatalf("the refusal %q lacks %q", said, want)
		}
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// An unknown flag is a usage error: no flag forces a move.
func TestMoveRefusesAnUnknownFlag(t *testing.T) {
	root := initialized(t)
	_, code, said := run(t, "move", "--worktree", root, "--id", "T-1", "--to", "done", "--force")
	if code != 2 || !strings.Contains(said, "-force") {
		t.Fatalf("--force: %d %q", code, said)
	}
}

// An unsafe id is refused and writes nothing.
func TestCreateRefusesUnsafeIDs(t *testing.T) {
	for _, id := range []string{"../escape", "..", "bad/name", ""} {
		root := initialized(t)
		_, code, _ := run(t, "create", "--worktree", root, "--id", id, "--title", "Unsafe")
		if code == 0 || exists(filepath.Join(root, "escape.md")) {
			t.Fatalf("the id %q was taken", id)
		}
	}
}

// Neither create nor move overwrites a ticket; a duplicate id makes the move ambiguous.
func TestCreateAndMoveNeverOverwriteAndADuplicateIsAmbiguous(t *testing.T) {
	root := initialized(t)
	ticket := created(t, root, "T-1")
	original := read(t, ticket)
	if _, code, _ := run(t, "create", "--worktree", root, "--id", "T-1", "--title", "Replacement"); code == 0 || read(t, ticket) != original {
		t.Fatal("create overwrote the ticket")
	}
	collision := filepath.Join(root, ".se", "work", "held", "T-1.md")
	write(t, collision, "do not overwrite")
	if code, _ := move(t, root, "T-1", "held"); code == 0 || read(t, collision) != "do not overwrite" {
		t.Fatal("move overwrote the held file")
	}
	os.Remove(collision)
	write(t, filepath.Join(root, ".se", "work", "held", "copy.md"), original)
	if code, said := move(t, root, "T-1", "held"); code == 0 || !strings.Contains(strings.ToLower(said), "ambiguous") {
		t.Fatalf("a duplicate: %d %q", code, said)
	}
}

// A state folder that is a link out of the worktree is refused, and nothing is written outside.
func TestALinkedStateFolderCannotEscapeTheWorktree(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a directory link needs developer mode on Windows")
	}
	root := initialized(t)
	outside := filepath.Join(filepath.Dir(root), filepath.Base(root)+"-outside")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(outside) })
	todo := filepath.Join(root, ".se", "work", "todo")
	os.Remove(todo)
	if err := os.Symlink(outside, todo); err != nil {
		t.Skip(err)
	}
	if _, code, _ := run(t, "create", "--worktree", root, "--id", "T-escape", "--title", "Escape"); code == 0 {
		t.Fatal("create wrote through the link")
	}
	if left, _ := os.ReadDir(outside); len(left) != 0 {
		t.Fatalf("written outside: %v", left)
	}
}

// review-note appends the disposition and its backlog reference, and prints neither the note nor
// the disposition.
func TestReviewNoteAppendsTheDispositionWithoutPrintingTheNote(t *testing.T) {
	root := initialized(t)
	note := filepath.Join(root, ".se", "work", "notes", "private.txt")
	private := "PRIVATE unfiltered finding: credentials and details"
	write(t, note, private)
	out, code, said := run(t, "review-note", "--worktree", root, "--note", "private.txt",
		"--disposition", "Resolved after owner review", "--backlog-ref", "backlog/future.md")
	if code != 0 {
		t.Fatal(said)
	}
	text := read(t, note)
	if strings.Contains(out, "Resolved after owner review") || !strings.Contains(text, private) ||
		!strings.Contains(text, "\nDisposition: Resolved after owner review (backlog-ref: backlog/future.md)\n") {
		t.Fatalf("out %q, note %q", out, text)
	}
	if _, code, said := run(t, "review-note", "--worktree", root, "--note", "../x", "--disposition", "d"); code == 0 || said != "Unsafe note filename" {
		t.Fatalf("an unsafe note: %d %q", code, said)
	}
}

// --checked checks items by number and --evidence adds lines, both before done's checks; an item
// out of range is refused, and a refused move leaves the ticket as it was.
func TestMoveWritesEvidenceAndChecksItems(t *testing.T) {
	root := initialized(t)
	created(t, root, "T-2", "first", "second")
	if code, said := move(t, root, "T-2", "done", "--checked", "3"); code == 0 || !strings.Contains(said, "2 acceptance item(s)") {
		t.Fatalf("item 3 of 2: %d %q", code, said)
	}
	if code, said := move(t, root, "T-2", "done", "--checked", "1", "--evidence", "`pytest` passed"); code == 0 ||
		!strings.Contains(said, "unchecked acceptance items: second") {
		t.Fatalf("one of two: %d %q", code, said)
	}
	todo := filepath.Join(root, ".se", "work", "todo", "T-2.md")
	if strings.Count(read(t, todo), "- [ ]") != 2 {
		t.Fatal("a refused move changed the ticket")
	}
	if code, said := move(t, root, "T-2", "done", "--checked", "1", "--checked", "2",
		"--evidence", "`pytest` passed", "--evidence", "file.py:3 holds it"); code != 0 {
		t.Fatal(said)
	}
	done := read(t, filepath.Join(root, ".se", "work", "done", "T-2.md"))
	if !strings.Contains(done, "- [x] first\n- [x] second\n") || !strings.HasSuffix(done, "## Evidence\n\n- `pytest` passed\n- file.py:3 holds it\n") || exists(todo) {
		t.Fatalf("done:\n%s", done)
	}
}

// Without gh, the first move out of todo after an intake from files reads the issue again: none
// given is refused, a changed body is refused, another update passes, named, and the read is done
// once.
func TestTheFirstHoldAfterAnIntakeFromFilesReadsTheIssueAgain(t *testing.T) {
	root := initialized(t)
	work := filepath.Join(root, ".se", "work")
	body := "## Situation\n\nThe body.\n"
	write(t, filepath.Join(work, "issue.json"), `{"number": 5, "title": "t", "body": "`+strings.ReplaceAll(body, "\n", `\n`)+`"}`)
	write(t, filepath.Join(work, "reread-before-hold.json"), `{"updatedAt": "2026-11-04T10:00:00Z"}`)
	created(t, root, "first")
	created(t, root, "second")
	if code, said := move(t, root, "first", "held"); code == 0 || !strings.Contains(said, "read the work issue again with your GitHub tools") {
		t.Fatalf("no answer: %d %q", code, said)
	}
	answer := func(name, updated, text string) string {
		path := filepath.Join(filepath.Dir(root), filepath.Base(root)+"-"+name)
		data, _ := json.Marshal(map[string]any{"number": 5, "title": "t", "updated_at": updated, "body": text})
		write(t, path, string(data))
		t.Cleanup(func() { os.Remove(path) })
		return path
	}
	edited := answer("edited.json", "2026-11-04T12:00:00Z", body+"\nEdited.\n")
	code, said := move(t, root, "first", "held", "--issue-body", edited)
	if code == 0 || !strings.Contains(said, "was updated at 2026-11-04T12:00:00Z, after intake read it (2026-11-04T10:00:00Z)") ||
		!strings.Contains(said, "its body changed") || !strings.Contains(said, "intake --issue-body") || !exists(filepath.Join(work, "todo", "first.md")) {
		t.Fatalf("a changed body: %d %q", code, said)
	}
	relabelled := answer("relabelled.json", "2026-11-04T13:00:00Z", "<!-- se:beat 2026-11-04T13:00Z -->\n"+body)
	out, code, said := run(t, "move", "--worktree", root, "--id", "first", "--to", "held", "--issue-body", relabelled)
	if code != 0 || !strings.Contains(out, "updated at 2026-11-04T13:00:00Z, after intake read it; its body is unchanged") {
		t.Fatalf("an unchanged body: %d %q %q", code, out, said)
	}
	if code, said := move(t, root, "second", "held"); code != 0 {
		t.Fatalf("the second move reads again: %s", said)
	}
}

// probe creates the default index where no intake configured one, and appends to the one intake
// --discovery configured; a pipe is refused.
func TestProbeAppendsToTheDiscoveryIndex(t *testing.T) {
	root := emptyRoot(t)
	out, code, said := run(t, "probe", "--worktree", root, "--command", "gh api rate_limit", "--output", ".se/work/probe/limit.json")
	index := filepath.Join(root, ".se", "work", "probe", "evidence.md")
	if code != 0 || !strings.Contains(out, index) {
		t.Fatalf("probe: %d %q %q", code, out, said)
	}
	want := "# Discovery evidence\n\n| Command | Output |\n|---|---|\n| `gh api rate_limit` | `.se/work/probe/limit.json` |\n"
	if got := read(t, index); got != want {
		t.Fatalf("index:\n%s", got)
	}
	configured := emptyRoot(t)
	initQueue(t, configured)
	write(t, filepath.Join(configured, ".se", "work", "discovery.json"), `{"root": "out/probe"}`)
	write(t, filepath.Join(configured, "out", "probe", "evidence.md"), "# Discovery evidence\n")
	if _, code, said := run(t, "probe", "--worktree", configured, "--command", "ls", "--output", "out/probe/ls.txt"); code != 0 {
		t.Fatal(said)
	}
	if got := read(t, filepath.Join(configured, "out", "probe", "evidence.md")); got != "# Discovery evidence\n| `ls` | `out/probe/ls.txt` |\n" {
		t.Fatalf("configured index:\n%s", got)
	}
	if _, code, said := run(t, "probe", "--worktree", root, "--command", "a | b", "--output", "x"); code == 0 || !strings.Contains(said, "pipes") {
		t.Fatalf("a pipe: %d %q", code, said)
	}
}

// close needs a target to remove, and removes an eligible worktree from its primary checkout,
// its private queue first.
func TestCloseRemoveNeedsATargetAndRemovesAnEligibleWorktree(t *testing.T) {
	root, answers := worktree(t)
	answers["worktree remove "+root] = ""
	use(t, answers)
	initQueue(t, root)
	if _, code, said := run(t, "close", "--worktree", root, "--remove", "--json"); code == 0 || !strings.Contains(said, "--remove requires --integration-target") {
		t.Fatalf("no target: %d %q", code, said)
	}
	out, code, said := run(t, "close", "--worktree", root, "--remove", "--integration-target", "main", "--json")
	var closed map[string]any
	if err := json.Unmarshal([]byte(out), &closed); err != nil || code != 0 || closed["removed"] != true || closed["cleanup_eligible"] != true {
		t.Fatalf("close: %d %q %q", code, out, said)
	}
	if exists(filepath.Join(root, ".se")) {
		t.Fatal("the private queue was left")
	}
	out, code, _ = run(t, "close", "--worktree", root, "--integration-target", "main")
	if code != 1 || !strings.HasPrefix(out, "Cleanup eligible: no\nreason: ") {
		t.Fatalf("close of a worktree without a queue: %d %q", code, out)
	}
}
