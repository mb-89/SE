package queue

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The ticket commands' behaviour beyond the recorded answers (answers_python_test.go), moved here
// from tests/test_work_tickets.py and tests/test_worktree_removal.py with the Python original.

// run is one ticket command on the command line's terms: its output, its error stream and its exit
// code, 2 for a usage error.
func run(t *testing.T, lead string, args ...string) (string, string, int) {
	t.Helper()
	c, err := parseCall(lead, args)
	if err != nil {
		return "", err.Error(), 2
	}
	out, ok, err := c.Run(context.Background())
	if err != nil {
		return out, Refused(err), 1
	}
	if !ok {
		return out, "", 1
	}
	return out, "", 0
}

// queueRoot is a worktree folder with an initialized queue.
func queueRoot(t *testing.T) string {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "worktree")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, stderr, code := run(t, "init", "--worktree", root); code != 0 {
		t.Fatal(stderr)
	}
	return root
}

func create(t *testing.T, root, id string, acceptance ...string) string {
	t.Helper()
	args := []string{"--worktree", root, "--id", id, "--title", "Example ticket"}
	for _, item := range acceptance {
		args = append(args, "--acceptance", item)
	}
	if _, stderr, code := run(t, "create", args...); code != 0 {
		t.Fatal(stderr)
	}
	return filepath.Join(root, ".se", "work", "todo", id+".md")
}

func move(t *testing.T, root, id, to string, more ...string) (string, int) {
	t.Helper()
	_, stderr, code := run(t, "move", append([]string{"--worktree", root, "--id", id, "--to", to}, more...)...)
	return stderr, code
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestQueueLifecycleRequiresChecklistAndEvidence(t *testing.T) {
	root := queueRoot(t)
	if _, stderr, code := run(t, "init", "--worktree", root); code != 0 {
		t.Fatal(stderr)
	}
	queue := filepath.Join(root, ".se", "work")
	if got := entries(queue); !reflect.DeepEqual(got, []string{"done", "held", "notes", "todo"}) {
		t.Fatalf("queue folders %v", got)
	}
	ticket := create(t, root, "T-1")
	for _, heading := range []string{"Design", "Scope", "Dependencies", "Acceptance", "Evidence"} {
		if !strings.Contains(read(t, ticket), "## "+heading) {
			t.Fatalf("ticket lacks ## %s", heading)
		}
	}
	held := filepath.Join(queue, "held", "T-1.md")
	if stderr, code := move(t, root, "T-1", "held"); code != 0 || exists(ticket) || !exists(held) {
		t.Fatalf("hold: %s", stderr)
	}
	if _, code := move(t, root, "T-1", "done"); code == 0 {
		t.Fatal("an unchecked ticket went to done")
	}
	if stderr, _ := move(t, root, "missing", "held"); !strings.Contains(strings.ToLower(stderr), "not found") {
		t.Fatalf("missing ticket: %s", stderr)
	}
	if stderr, code := move(t, root, "T-1", "todo"); code != 0 || !exists(ticket) || exists(held) {
		t.Fatalf("back to todo: %s", stderr)
	}
	move(t, root, "T-1", "held")
	body := strings.ReplaceAll(read(t, held), "- [ ]", "- [x]")
	write(t, held, body)
	if _, code := move(t, root, "T-1", "done"); code == 0 {
		t.Fatal("a ticket without evidence went to done")
	}
	write(t, held, body+"\nEvidence: focused test passed.\n")
	if stderr, code := move(t, root, "T-1", "done"); code != 0 || !exists(filepath.Join(queue, "done", "T-1.md")) || exists(held) {
		t.Fatalf("done: %s", stderr)
	}
	if _, code := move(t, root, "T-1", "todo"); code == 0 {
		t.Fatal("a done ticket moved back")
	}
}

func TestDoneChecksEveryAcceptanceSection(t *testing.T) {
	root := queueRoot(t)
	ticket := create(t, root, "T-1")
	content := strings.Replace(read(t, ticket), "## Evidence\n",
		"## Acceptance: additional criteria\n\n- [ ] Complete the additional criterion.\n\n## Evidence\n", 1)
	content = strings.Replace(content, "- [ ] "+Placeholder, "- [x] "+Placeholder, 1)
	write(t, ticket, content+"\nEvidence: focused test passed.\n")
	if stderr, code := move(t, root, "T-1", "done"); code == 0 || !strings.Contains(stderr, "unchecked") {
		t.Fatalf("second acceptance section unchecked: %d %s", code, stderr)
	}
	write(t, ticket, strings.ReplaceAll(read(t, ticket), "- [ ]", "- [x]"))
	if stderr, code := move(t, root, "T-1", "done"); code != 0 {
		t.Fatal(stderr)
	}
}

func TestDoneAllowsATicketWithoutChecklist(t *testing.T) {
	root := queueRoot(t)
	ticket := create(t, root, "T-1")
	write(t, ticket, strings.Replace(read(t, ticket), "- [ ] "+Placeholder, "No checklist needed.", 1)+"\nEvidence: focused test passed.\n")
	if stderr, code := move(t, root, "T-1", "done"); code != 0 {
		t.Fatal(stderr)
	}
}

func TestCreateAcceptanceReplacesThePlaceholder(t *testing.T) {
	root := queueRoot(t)
	ticket := create(t, root, "T-1", "Focused test passes.", "Help names the option.")
	content := read(t, ticket)
	if strings.Contains(content, Placeholder) || !strings.Contains(content, "- [ ] Focused test passes.\n- [ ] Help names the option.\n") {
		t.Fatalf("ticket:\n%s", content)
	}
	if stderr, code := move(t, root, "T-1", "done", "--checked", "1", "--checked", "2", "--evidence", "focused test passed"); code != 0 {
		t.Fatal(stderr)
	}
}

func TestCreateRefusesAMultilineAcceptance(t *testing.T) {
	root := queueRoot(t)
	_, stderr, code := run(t, "create", "--worktree", root, "--id", "T-1", "--title", "x", "--acceptance", "one\ntwo")
	if code == 0 || !strings.Contains(stderr, "--acceptance") || exists(filepath.Join(root, ".se", "work", "todo", "T-1.md")) {
		t.Fatalf("%d %s", code, stderr)
	}
}

func TestDoneRefusingThePlaceholderNamesFileLineAndRemedy(t *testing.T) {
	root := queueRoot(t)
	ticket := create(t, root, "T-1")
	write(t, ticket, read(t, ticket)+"\nEvidence: focused test passed.\n")
	move(t, root, "T-1", "held")
	held := filepath.Join(root, ".se", "work", "held", "T-1.md")
	line := 0
	for n, l := range lines(read(t, held)) {
		if l == "- [ ] "+Placeholder {
			line = n + 1
		}
	}
	stderr, code := move(t, root, "T-1", "done")
	for _, want := range []string{".se/work/held/T-1.md:" + itoa(line), Placeholder, "create --acceptance", "edit line " + itoa(line)} {
		if code == 0 || !strings.Contains(stderr, want) {
			t.Fatalf("refusal lacks %q: %s", want, stderr)
		}
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func TestMoveRefusesAFlagItDoesNotTake(t *testing.T) {
	root := queueRoot(t)
	if stderr, code := move(t, root, "T-1", "done", "--force"); code != 2 || !strings.Contains(stderr, "force") {
		t.Fatalf("%d %s", code, stderr)
	}
	if _, stderr, code := run(t, "move", "--worktree", root, "--id", "T-1", "--to", "done", "--title", "x"); code != 2 || !strings.Contains(stderr, "takes no --title") {
		t.Fatalf("%d %s", code, stderr)
	}
	if _, stderr, code := run(t, "move", "--worktree", root, "--id", "T-1"); code != 2 || !strings.Contains(stderr, "--to") {
		t.Fatalf("%d %s", code, stderr)
	}
}

func TestCreateRefusesUnsafeIDs(t *testing.T) {
	root := queueRoot(t)
	for _, id := range []string{"../escape", "..", "bad/name", ""} {
		if _, stderr, code := run(t, "create", "--worktree", root, "--id", id, "--title", "Unsafe"); code == 0 || !strings.Contains(stderr, "Unsafe ticket ID") {
			t.Fatalf("%q: %d %s", id, code, stderr)
		}
	}
	if exists(filepath.Join(root, "escape.md")) || exists(filepath.Join(filepath.Dir(root), "escape.md")) {
		t.Fatal("an unsafe id wrote outside the queue")
	}
}

func TestCreateAndMoveNeverOverwriteATicket(t *testing.T) {
	root := queueRoot(t)
	ticket := create(t, root, "T-1")
	original := read(t, ticket)
	if _, _, code := run(t, "create", "--worktree", root, "--id", "T-1", "--title", "Replacement"); code == 0 || read(t, ticket) != original {
		t.Fatal("create overwrote a ticket")
	}
	collision := filepath.Join(root, ".se", "work", "held", "T-1.md")
	write(t, collision, "do not overwrite")
	if _, code := move(t, root, "T-1", "held"); code == 0 || read(t, collision) != "do not overwrite" {
		t.Fatal("move overwrote a ticket")
	}
}

func TestAMoveOfADuplicateIDIsAmbiguous(t *testing.T) {
	root := queueRoot(t)
	ticket := create(t, root, "T-1")
	write(t, filepath.Join(root, ".se", "work", "held", "copy.md"), read(t, ticket))
	if stderr, code := move(t, root, "T-1", "held"); code == 0 || !strings.Contains(stderr, "ambiguous") {
		t.Fatalf("%d %s", code, stderr)
	}
}

func TestALinkedStateFolderCannotEscapeTheWorktree(t *testing.T) {
	root := queueRoot(t)
	outside := filepath.Join(filepath.Dir(root), "outside")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	todo := filepath.Join(root, ".se", "work", "todo")
	if err := os.Remove(todo); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, todo); err != nil {
		t.Skipf("directory links are unavailable: %v", err)
	}
	if _, _, code := run(t, "create", "--worktree", root, "--id", "T-escape", "--title", "Escape"); code == 0 {
		t.Fatal("create wrote through a link")
	}
	if got := entries(outside); len(got) != 0 {
		t.Fatalf("outside holds %v", got)
	}
}

func TestReviewNoteAppendsTheDispositionWithoutSayingIt(t *testing.T) {
	root := queueRoot(t)
	note := filepath.Join(root, ".se", "work", "notes", "private.txt")
	private := "PRIVATE unfiltered finding: credentials and details"
	write(t, note, private)
	out, stderr, code := run(t, "review-note", "--worktree", root, "--note", "private.txt",
		"--disposition", "Resolved after owner review", "--backlog-ref", "backlog/future.md")
	if code != 0 || strings.Contains(out, "Resolved after owner review") {
		t.Fatalf("%d %q %s", code, out, stderr)
	}
	if got := read(t, note); got != private+"\nDisposition: Resolved after owner review (backlog-ref: backlog/future.md)\n" {
		t.Fatalf("note %q", got)
	}
	if _, stderr, code := run(t, "review-note", "--worktree", root, "--note", "private.txt", "--disposition", "x", "--backlog-ref", " "); code == 0 || !strings.Contains(stderr, "Backlog reference") {
		t.Fatalf("%d %s", code, stderr)
	}
}

func TestMoveWritesEvidenceAndChecksItems(t *testing.T) {
	root := queueRoot(t)
	todo := create(t, root, "T-2", "first", "second")
	if stderr, code := move(t, root, "T-2", "done", "--checked", "3"); code == 0 || !strings.Contains(stderr, "2 acceptance item(s)") {
		t.Fatal(stderr)
	}
	if stderr, code := move(t, root, "T-2", "done", "--checked", "1", "--evidence", "`pytest` passed"); code == 0 || !strings.Contains(stderr, "unchecked acceptance items: second") {
		t.Fatal(stderr)
	}
	if strings.Count(read(t, todo), "- [ ]") != 2 {
		t.Fatal("a refused move wrote the ticket")
	}
	if stderr, code := move(t, root, "T-2", "done", "--checked", "1", "--checked", "2", "--evidence", "`pytest` passed", "--evidence", "file.py:3 holds it"); code != 0 {
		t.Fatal(stderr)
	}
	done := read(t, filepath.Join(root, ".se", "work", "done", "T-2.md"))
	if !strings.Contains(done, "- [x] first\n- [x] second\n") || !strings.HasSuffix(done, "## Evidence\n\n- `pytest` passed\n- file.py:3 holds it\n") || exists(todo) {
		t.Fatalf("done:\n%s", done)
	}
	if _, stderr, code := run(t, "move", "--worktree", root, "--id", "T-2", "--to", "held", "--checked", "x"); code != 1 || !strings.Contains(stderr, "invalid int value: 'x'") {
		t.Fatalf("%d %s", code, stderr)
	}
}

func TestWithEvidenceAddsTheSectionWhereTheTicketHasNone(t *testing.T) {
	got, err := WithEvidence("# T-1: x\n\n## Acceptance\n\n- [ ] a\n", []string{"seen"}, []int{1})
	if err != nil || got != "# T-1: x\n\n## Acceptance\n\n- [x] a\n\n## Evidence\n\n- seen\n" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestInitWithDiscoveryRecordsTheIndexAndProbeUsesIt(t *testing.T) {
	root := queueRoot(t)
	if _, stderr, code := run(t, "init", "--worktree", root, "--probe-root", "probe"); code == 0 || !strings.Contains(stderr, "--discovery") {
		t.Fatalf("%d %s", code, stderr)
	}
	if _, stderr, code := run(t, "init", "--worktree", root, "--discovery", "--probe-root", "/abs"); code == 0 || !strings.Contains(stderr, "relative") {
		t.Fatalf("%d %s", code, stderr)
	}
	if _, stderr, code := run(t, "init", "--worktree", root, "--discovery", "--probe-root", ".se/work/probes"); code != 0 {
		t.Fatal(stderr)
	}
	if got := read(t, filepath.Join(root, ".se", "work", "discovery.json")); got != "{\n  \"root\": \".se/work/probes\"\n}\n" {
		t.Fatalf("config %q", got)
	}
	out, stderr, code := run(t, "probe", "--worktree", root, "--command", "ls", "--output", "out.txt")
	index := filepath.Join(root, ".se", "work", "probes", "evidence.md")
	if code != 0 || out != "Appended discovery evidence to "+index+"\n" {
		t.Fatalf("%d %q %s", code, out, stderr)
	}
	if got := read(t, index); got != "# Discovery evidence\n\n| Command | Output |\n|---|---|\n| `ls` | `out.txt` |\n" {
		t.Fatalf("index %q", got)
	}
	if got, err := DiscoveryIndex(root); err != nil || got != index {
		t.Fatalf("%q %v", got, err)
	}
}

func TestCloseRemovesOnlyWithATargetAndOnlyThroughGit(t *testing.T) {
	root, answers := worktree(t)
	if err := Init(root); err != nil {
		t.Fatal(err)
	}
	removed := false
	answers["worktree remove "+root] = ""
	use(t, answers)
	if _, stderr, code := run(t, "close", "--worktree", root, "--remove", "--json"); code != 1 || !strings.Contains(stderr, "--remove requires --integration-target") || !exists(root) {
		t.Fatalf("%d %s", code, stderr)
	}
	out, stderr, code := run(t, "close", "--worktree", root, "--remove", "--integration-target", "main", "--json")
	var report map[string]any
	if err := json.Unmarshal([]byte(out), &report); err != nil || code != 0 {
		t.Fatalf("%d %s %s", code, out, stderr)
	}
	removed, _ = report["removed"].(bool)
	if !removed || exists(filepath.Join(root, ".se")) {
		t.Fatalf("report %v", report)
	}
}

func TestCloseSaysWhyGitRefusedTheRemoval(t *testing.T) {
	root, answers := worktree(t)
	if err := Init(root); err != nil {
		t.Fatal(err)
	}
	use(t, answers) // `worktree remove` is no answer: git refuses it
	closing, err := Close(context.Background(), root, "main", true)
	if err != nil || closing.CleanupEligible || closing.Removed || len(closing.CleanupReasons) != 1 {
		t.Fatalf("%+v %v", closing, err)
	}
}

// close --remove stops the se core rooted in the worktree before it removes the folder, whose log
// that core keeps open (SE#1869).
func TestCloseStopsTheWorktreesCoreBeforeItRemovesIt(t *testing.T) {
	root, answers := worktree(t)
	if err := Init(root); err != nil {
		t.Fatal(err)
	}
	answers["worktree remove "+root] = ""
	use(t, answers)
	var stopped []string
	was := StopCore
	StopCore = func(dir string) error {
		if !exists(filepath.Join(dir, ".se")) {
			t.Errorf("the core of %s was stopped after its folder went", dir)
		}
		stopped = append(stopped, dir)
		return nil
	}
	t.Cleanup(func() { StopCore = was })
	closing, err := Close(context.Background(), root, "main", true)
	if err != nil || !closing.Removed || !reflect.DeepEqual(stopped, []string{root}) {
		t.Fatalf("%+v %v, stopped %v", closing, err, stopped)
	}
}

// A cloud worker's queue lives in its container: the worktree start made here holds none, and
// close --remove removes it by its git alone (SE#1864).
func TestCloseRemovesAWorktreeWithoutAQueueByItsGitAlone(t *testing.T) {
	root, answers := worktree(t)
	answers["worktree remove "+root] = ""
	use(t, answers)
	closing, err := Close(context.Background(), root, "main", true)
	if err != nil || !closing.Removed || len(closing.CleanupReasons) != 0 {
		t.Fatalf("%+v %v", closing, err)
	}
	dirty, answers := worktree(t)
	answers["status --porcelain=v1 --untracked-files=all"] = " M x\n"
	use(t, answers)
	if closing, _ := Close(context.Background(), dirty, "main", true); closing.Removed ||
		!reflect.DeepEqual(closing.CleanupReasons, []string{"Git worktree has dirty or untracked files"}) {
		t.Fatalf("a dirty worktree without a queue reads %+v", closing)
	}
}

// A worktree made with plain `git worktree add` has no ticket queue, and its .se/work may hold only
// the field report SE wrote, untracked in a project whose .gitignore names none of it: close
// --remove removes it by its git alone, while tickets left in todo still keep one (SE#2196).
func TestCloseRemovesAPlainWorktreeWhateverSEWroteIntoIt(t *testing.T) {
	root, answers := worktree(t)
	write(t, filepath.Join(root, ".se", "work", "field-report.md"), "report\n")
	answers["status --porcelain=v1 --untracked-files=all"] = "?? .se/work/field-report.md\n?? se.lock\n"
	answers["worktree remove "+root] = ""
	use(t, answers)
	closing, err := Close(context.Background(), root, "main", true)
	if err != nil || !closing.Removed || len(closing.CleanupReasons) != 0 || exists(filepath.Join(root, ".se")) {
		t.Fatalf("a plain worktree reads %+v %v", closing, err)
	}
	queued, answers := worktree(t)
	write(t, filepath.Join(queued, ".se", "work", "todo", "T-1.md"), "# T-1: open\n")
	use(t, answers)
	if closing, _ := Close(context.Background(), queued, "main", true); closing.Removed ||
		!reflect.DeepEqual(closing.CleanupReasons, []string{"Tickets remain in todo"}) {
		t.Fatalf("a worktree with a ticket left reads %+v", closing)
	}
	if !LocalWork("?? notes.txt\n") || !LocalWork(" M .se/tracked\n") || LocalWork("?? .se/work/x\n?? se.lock\n") {
		t.Fatal("LocalWork counts SE's own untracked files as the worker's, or a worker's file as SE's")
	}
}

// outsideFolder is a read-only folder beside the worktree that holds one read-only file, and what
// it holds.
func outsideFolder(t *testing.T) (string, func() string) {
	t.Helper()
	folder := filepath.Join(t.TempDir(), "outside")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	held := filepath.Join(folder, "held.txt")
	write(t, held, "another checkout's object\n")
	if err := os.Chmod(held, 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(folder, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(folder, 0o700); os.Chmod(held, 0o600) })
	return folder, func() string {
		info, _ := os.Stat(folder)
		fileInfo, _ := os.Stat(held)
		return info.Mode().String() + fileInfo.Mode().String() + strings.Join(entries(folder), ",") + read(t, held)
	}
}

func TestRemovingThePrivateQueueLeavesALinkedFolderAlone(t *testing.T) {
	outside, state := outsideFolder(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".se"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, ".se", "linked")); err != nil {
		t.Skipf("directory links are unavailable: %v", err)
	}
	before := state()
	if err := RemovePrivateQueue(filepath.Join(root, ".se")); err != nil || exists(filepath.Join(root, ".se")) {
		t.Fatalf("not removed: %v", err)
	}
	if state() != before {
		t.Fatal("the linked folder changed")
	}
}

func TestRemovingAReadOnlyPrivateQueueLeavesALinkedFolderAlone(t *testing.T) {
	outside, state := outsideFolder(t)
	root := t.TempDir()
	private := filepath.Join(root, ".se")
	if err := os.MkdirAll(private, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(private, "linked")); err != nil {
		t.Skipf("directory links are unavailable: %v", err)
	}
	if err := os.Chmod(private, 0o500); err != nil { // the first removal fails
		t.Fatal(err)
	}
	before := state()
	if err := RemovePrivateQueue(private); err != nil || exists(private) {
		t.Fatalf("not removed: %v", err)
	}
	if state() != before {
		t.Fatal("the linked folder changed")
	}
}

func TestMakingTheWorktreeRemovableLeavesALinkedFolderAlone(t *testing.T) {
	outside, state := outsideFolder(t)
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(sub, "linked")); err != nil {
		t.Skipf("directory links are unavailable: %v", err)
	}
	own := filepath.Join(sub, "own.txt")
	write(t, own, "the worktree's own\n")
	if err := os.Chmod(own, 0o400); err != nil {
		t.Fatal(err)
	}
	before := state()
	if err := MakeRemovable(root); err != nil {
		t.Fatal(err)
	}
	if state() != before {
		t.Fatal("the linked folder changed")
	}
	if info, _ := os.Stat(own); info.Mode().Perm()&0o200 == 0 {
		t.Fatal("the worktree's own file stays read-only")
	}
}
