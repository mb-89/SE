package work

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/work/state"
)

const (
	modelPath = "process/model.cue"
	marked    = "# 3.1\n<<<<<<< HEAD\nmine\n=======\ntheirs\n>>>>>>> side\n"
)

// commit commits the file p with the text and gives the commit's id.
func (x *bus) commit(message, p, text string) string {
	x.t.Helper()
	if err := x.tree.Seed(p, []byte(text)); err != nil {
		x.t.Fatal(err)
	}
	id, err := x.g.Commit(message, nil, []string{p})
	if err != nil {
		x.t.Fatal(err)
	}
	return id
}

// ids gives the commits of the history, newest first.
func (x *bus) ids() []string {
	x.t.Helper()
	log, err := x.g.Log("HEAD")
	if err != nil {
		x.t.Fatal(err)
	}
	var out []string
	for _, c := range log {
		out = append(out, c.ID)
	}
	return out
}

// whole gives the whole id of the commit that a command names by its first digits.
func (x *bus) whole(short string) string {
	x.t.Helper()
	i := slices.IndexFunc(x.ids(), func(id string) bool { return strings.HasPrefix(id, short) })
	if i < 0 {
		x.t.Fatalf("no commit %s", short)
	}
	return x.ids()[i]
}

// atModel is a project with a checkpoint of each step whose process the last commit broke: it takes step 3.3 out. It
// gives that commit and the last checkpoint.
func atModel(t *testing.T) (x *bus, broke, good string) {
	t.Helper()
	x = newBus(t, newRig(t))
	x.commit("The process", modelPath, "steps: 3\n")
	x.all()
	good = x.head()
	broke = x.commit("Take step 3.3 out\n\nIt was not used.", modelPath, "steps: 2\n")
	x.steps = x.steps[:2]
	x.resolved()
	return x, broke, good
}

// R-T1, R-T3, R-T4 (F4.e): a seeded breaking change is undone. The answer names the commit and the last good checkpoint and
// changes nothing; after the remedy no fault is left, and the commit is still in the history.
// serves: F4.e
func TestABreakingChangeIsUndone(t *testing.T) {
	x, broke, good := atModel(t)
	x.start()
	files, before := x.tree.Snapshot(), x.ids()
	got := x.ask()
	want := "broken: a checkpoint names step 3.3, which the process does not know; the last commit that changed the process is " +
		broke[:10] + ` "Take step 3.3 out"; the last good checkpoint is ` + good[:10] + ` (step 3.3, "step 3.3")` +
		"\nremedy: name the step it became with renamed_from: [\"3.3\"] in the process, or add step 3.3 back; or, on the person's yes, run git revert --no-edit " + broke[:10]
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
	if !reflect.DeepEqual(files, x.tree.Snapshot()) || !slices.Equal(before, x.ids()) {
		t.Fatal("the answer changed a file or a commit")
	}
	x.commit("Revert", modelPath, "steps: 3\n") // git revert: the files of the parent as a new commit
	x.steps = append(x.steps, state.Step{ID: "3.3", Inputs: []string{"3.2"}, Owns: []string{"3.3.md"}, DefHash: "d3"})
	x.resolved()
	x.minute()
	if got := x.ask(); got != "done: every step is green" {
		t.Errorf("after the revert: %q", got)
	}
	if !slices.Contains(x.ids(), broke) {
		t.Error("the commit that broke the state is gone from the history")
	}
}

// A process that does not load any more names the same.
func TestAProcessThatDoesNotLoadNamesItsCommit(t *testing.T) {
	x, broke, good := atModel(t)
	x.steps = nil
	x.resolved()
	x.start()
	if got := x.ask(); !strings.HasPrefix(got, "broken: "+stepsNone+"; ") || !strings.Contains(got, broke[:10]+` "Take`) ||
		!strings.Contains(got, good[:10]+" (step 3.3") || !strings.HasSuffix(got, "run git revert --no-edit "+broke[:10]) {
		t.Errorf("got %q", got)
	}
}

// No commit is blamed that cannot have broken the state: a change of the process that is not committed did it, or the
// checkpoint that names the unknown step is newer than the change.
func TestNoCommitIsBlamedForNothing(t *testing.T) {
	for name, do := range map[string]func(x *bus){
		"not committed": func(x *bus) { _ = x.tree.Seed(modelPath, []byte("steps: x\n")) },
		"a newer checkpoint": func(x *bus) {
			if _, err := x.g.CommitEmpty("step 3.3", sio.Trailers{{Key: "SE-Step", Value: "3.3"}}); err != nil {
				t.Fatal(err)
			}
		},
	} {
		x, _, _ := atModel(t)
		do(x)
		x.start()
		if got := x.ask(); !strings.HasPrefix(got, "broken: a checkpoint names step 3.3, which the process does not know\nremedy: ") || strings.Contains(got, "git ") {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// conflict names what the answer of a conflict says: the file, its last good checkpoint and the command.
var conflict = regexp.MustCompile(`^broken: conflict marker in (.+) \(step 3\.1\); the last good checkpoint is (\w{10}) \(step 3\.1, "step 3\.1"\)\n` +
	`remedy: on the person's yes, run git checkout (\w{10}) -- (.+), then git commit$`)

// R-T2, R-T3, R-T4 (F4.e): a conflicting state goes back to the last good one, committed or not, and also when the newest
// checkpoint holds a marker. Every earlier commit is still in the history.
// serves: F4.e
func TestAConflictGoesBackToTheLastGoodState(t *testing.T) {
	for name, do := range map[string]func(x *bus){
		"not committed": func(x *bus) { _ = x.tree.Seed("3.1.md", []byte(marked)) },
		"committed":     func(x *bus) { x.commit("Merge side", "3.1.md", strings.ReplaceAll(marked, "\n", "\r\n")) },
		"in the newest checkpoint too": func(x *bus) {
			x.checkpoint("3.1", marked)
			_ = x.tree.Seed("3.1.md", []byte(marked+"more\n"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			x := newBus(t, newRig(t))
			x.checkpoint("3.1", "# 3.1\n")
			good := x.head()
			x.checkpoint("3.2", "# 3.2\n")
			do(x)
			x.resolved()
			x.start()
			files, before := x.tree.Snapshot(), x.ids()
			m := conflict.FindStringSubmatch(x.ask())
			if m == nil || m[1] != "3.1.md" || m[4] != "3.1.md" || m[2] != m[3] || x.whole(m[3]) != good {
				t.Fatalf("got %q; want 3.1.md and the checkpoint %s", x.ask(), good)
			}
			if !reflect.DeepEqual(files, x.tree.Snapshot()) || !slices.Equal(before, x.ids()) {
				t.Fatal("the answer changed a file or a commit")
			}
			b, err := x.g.Show(good, "3.1.md") // git checkout <good> -- 3.1.md, then git commit
			if err != nil {
				t.Fatal(err)
			}
			_ = x.tree.Seed("3.1.md", b)
			if _, err := x.g.CommitAll("back", true); err != nil {
				t.Fatal(err)
			}
			x.minute()
			if got := x.ask(); strings.Contains(got, "broken: ") {
				t.Errorf("after the remedy: %q", got)
			}
			if after := x.ids(); !slices.Equal(after[1:], before) {
				t.Errorf("the history %v; want one commit on %v", after, before)
			}
		})
	}
}

// A path with a blank is one word of the command, and a file that no checkpoint holds has no state to go back to.
func TestTheFilesOfAConflict(t *testing.T) {
	x := newBus(t, newRig(t))
	x.steps[0].Owns = []string{"3.1.md", "my notes/"}
	_ = x.tree.Seed("my notes/a b.md", []byte("a\n"))
	if _, err := x.g.CommitAll("step 3.1", false); err != nil {
		t.Fatal(err)
	}
	if _, err := x.g.CommitEmpty("step 3.1", sio.Trailers{{Key: "SE-Step", Value: "3.1"}}); err != nil {
		t.Fatal(err)
	}
	_ = x.tree.Seed("my notes/a b.md", []byte(marked))
	_ = x.tree.Seed("my notes/new.md", []byte(marked))
	x.resolved()
	x.start()
	got := strings.Split(x.ask(), "\n")
	if len(got) != 4 || !strings.HasSuffix(got[1], ` -- 'my notes/a b.md', then git commit`) ||
		got[2] != "broken: conflict marker in my notes/new.md (step 3.1); no checkpoint of the step holds it without one" ||
		got[3] != "remedy: solve the conflict, then git commit" {
		t.Errorf("got %q", got)
	}
}

// A text that explains conflicts holds none: a code block, a mark that stands alone, an example in a test file. The marks of a
// conflict that Git still has open count also there.
func TestATextAboutConflictsIsNone(t *testing.T) {
	block := "# 3.1\n\n```\n" + marked + "```\n"
	for _, c := range []struct {
		p, text string
		open    bool
		want    string
	}{
		{"3.1.md", block, false, ""},
		{"3.1.md", strings.ReplaceAll(block, "```", "~~~"), false, ""},
		{"3.1.md", "The first line is\n<<<<<<< HEAD\nand the last one\n>>>>>>> side\n", false, ""},
		{"3.1.md", ">>>>>>> side\n=======\n<<<<<<< HEAD\n", false, ""},
		{"tests/merge_test.go", "const x = `\n" + marked + "`\n", false, ""},
		{"3.1.md", block + marked, false, "conflict marker in 3.1.md"},
		{"src/merge.go", "package x\n" + marked, false, "conflict marker in src/merge.go"},
		{"3.1.md", block, true, "conflict marker in 3.1.md"},
		{"3.1.md", "one side is solved\n>>>>>>> side\n", true, "conflict marker in 3.1.md"},
		{"tests/merge_test.go", marked, true, "conflict marker in tests/merge_test.go"},
		{"3.1.md", "solved, and not added\n", true, ""},
	} {
		x := newBus(t, newRig(t))
		x.steps[0].Owns = []string{"3.1.md", "tests/", "src/"}
		x.checkpoint("3.1", "# 3.1\n")
		_ = x.tree.Seed(c.p, []byte(c.text))
		if c.open {
			x.g.Open = []string{c.p}
		}
		x.resolved()
		x.start()
		x.vcOps = nil
		got := x.ask()
		if c.want == "" && strings.Contains(got, "broken: ") || !strings.Contains(got, c.want) {
			t.Errorf("%s (open %v) %q: got %q; want %q", c.p, c.open, c.text, got, c.want)
		}
		if n := len(slices.DeleteFunc(x.vcOps, func(op string) bool { return op != "unmerged" })); n > 1 {
			t.Errorf("%s: asked Git %d times for the open files", c.p, n)
		}
	}
}

// A checkpoint that explains conflicts is a good one to go back to.
func TestACheckpointWithAnExampleIsGood(t *testing.T) {
	x := newBus(t, newRig(t))
	block := "```\n" + marked + "```\n"
	x.checkpoint("3.1", block)
	good := x.head()
	_ = x.tree.Seed("3.1.md", []byte(block+marked))
	x.resolved()
	x.start()
	if m := conflict.FindStringSubmatch(x.ask()); m == nil || x.whole(m[3]) != good {
		t.Errorf("got %q; want the checkpoint %s", x.ask(), good)
	}
}

// Only a line that starts with seven signs and a blank is a marker (D3).
func TestWhatIsNoMarker(t *testing.T) {
	for _, text := range []string{"# 3.1\n=======\n", "a <<<<<<< HEAD\n", "    <<<<<<< HEAD\n", ">>>>>>>>> x\n", "<<<<<<<\n"} {
		if marker([]byte(text)) {
			t.Errorf("%q is taken for a conflict marker", text)
		}
	}
}

// R-T5: a change that is more than 50 commits back is not looked for: the answer names the range, and no command.
func TestALongHistoryNamesTheRange(t *testing.T) {
	x, _, _ := atModel(t)
	first := x.head()
	for i := range 50 {
		x.commit("edit "+itoa(i), "README.md", itoa(i))
	}
	x.start()
	x.vcOps, x.vcRefs = nil, nil
	got := x.ask()
	if !strings.Contains(got, "; no commit in "+first[:10]+".."+x.head()[:10]+" changed the process\n") || strings.Contains(got, "git ") {
		t.Errorf("got %q", got)
	}
	if i := slices.Index(x.vcOps, "log"); i < 0 || x.vcRefs[i] != first+"..HEAD" {
		t.Errorf("asked %v of %v; want the log of the last 50 commits only", x.vcOps, x.vcRefs)
	}
}

// R-T6: a sound state gives no line of this, and asks version control nothing more.
func TestNothingToRecover(t *testing.T) {
	x := newBus(t, newRig(t))
	x.all()
	x.resolved()
	x.start()
	x.vcOps = nil
	if got := x.ask(); got != "done: every step is green" || len(x.vcOps) != 0 {
		t.Errorf("got %q, asked %v", got, x.vcOps)
	}
	_ = x.tree.Seed("3.2.md", []byte("# 3.2 changed\n"))
	x.changed("3.2.md")
	x.vcOps = nil
	if got := x.ask(); !strings.HasPrefix(got, "next: 3.2: ") || len(x.vcOps) != 0 {
		t.Errorf("got %q, asked %v", got, x.vcOps)
	}
}
