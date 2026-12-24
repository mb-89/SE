package checks

import (
	"strings"
	"testing"

	"se/internal/checks/finds"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// longSentence is a sentence of 26 words; the 25 words after its first word are a sentence SE's rule allows.
const longSentence = "One two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen " +
	"seventeen eighteen nineteen twenty one two three four five six."

// proseWorld is an SE project with the prose file docs/a.md, committed. No program is taught: the prose rules need
// none (CR-13 #829).
func proseWorld(t *testing.T, settings, text string) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte(settings))
	_ = tree.Seed("docs/a.md", []byte(text))
	if _, err := g.CommitAll("start\n\nSE-Setting: x=y", false); err != nil {
		t.Fatal(err)
	}
	return sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{}, Hub: kvHub(t)}, tree
}

// CR-13 #829 (E6, F32): SE checks its two prose rules itself: a sentence of more than 25 words, and a word
// of its list. Each break is a finding of its rule, chk-009 or chk-011, at the level in force (warnings now), with the texts Vale gave.
func TestProseFindings(t *testing.T) {
	text := "# A\n\nThis text leverages the tool.\n" + longSentence + "\n"
	x, _ := proseWorld(t, "", text)
	want := "2 findings\n" +
		`docs/a.md:3: chk-011 warning (SE.Words: Use the common word 'use', not 'leverages' (ASD-STE100).); remedy: replace "leverages" with "use"` + "\n" +
		`docs/a.md:4: chk-009 warning (SE.Sentences: Write shorter sentences: at most 25 words (ASD-STE100).); remedy: split this sentence into shorter ones`
	if a := Check(x, []string{"docs/a.md"}); a.Kind != cli.Done || a.Result != want {
		t.Fatalf("got %+v\nwant %q", a, want)
	}
	if open := openOf(x); len(open) != 2 || open[0].Rule != "chk-011" || open[0].Line != 3 || open[1].Severity != "warning" {
		t.Fatalf("open: %+v", open)
	}
	_ = x.Files.(*files.Fake).Seed("docs/a.md", []byte("# A\n\nThis text uses the tool.\n"+strings.TrimPrefix(longSentence, "One ")+"\n"))
	if a := Check(x, []string{"--all"}); a.Kind != cli.Done || a.Result != "checked 2 files: 0 findings" {
		t.Fatalf("fixed: %+v", a)
	}
	if open := openOf(x); len(open) != 0 {
		t.Fatalf("open after the fix: %+v", open)
	}
	// The person's level of the rule applies; a rule switched off finds nothing.
	x, _ = proseWorld(t, "rule.chk-011.level: error\n", text)
	if a := Check(x, []string{"docs/a.md"}); !strings.Contains(a.Result, "chk-011 error") || !strings.Contains(a.Result, "chk-009 warning") {
		t.Fatalf("level error: %+v", a)
	}
	x, _ = proseWorld(t, "rule.chk-011.level: \"off\"\n", text)
	if a := Check(x, []string{"docs/a.md"}); !strings.HasPrefix(a.Result, "1 finding\n") || strings.Contains(a.Result, "chk-011") {
		t.Fatalf("off: %+v", a)
	}
}

// CR-13 #829: a finding of chk-037 that Vale left on a prose file closes at the next check: no tool runs.
func TestProseClosesToolFinding(t *testing.T) {
	x, _ := proseWorld(t, "", "# A\n")
	if err := finds.Apply(x, []finds.Finding{{Rule: "chk-037", Path: "docs/a.md", Severity: "warning", Cause: "Vale is not installed", Remedy: "r"}}); err != nil {
		t.Fatal(err)
	}
	if a := Check(x, []string{"docs/a.md"}); a.Result != "0 findings" {
		t.Fatalf("%+v", a)
	}
	if open := openOf(x); len(open) != 0 {
		t.Fatalf("open: %+v", open)
	}
}

// Finding 7 of the wave 4 review (C29 use 6, E6, F32): after a Write or an Edit of a prose file, the prose rules
// run on it and their findings go to the agent.
func TestAfterRunsProse(t *testing.T) {
	x, _ := proseWorld(t, "", "# A\n\nThis text leverages the tool.\n"+longSentence+"\n")
	for _, tool := range []string{"Write", "Edit", "MultiEdit"} {
		a := After(x, sio.Event{Kind: "post-tool", Name: tool, Args: `{"file_path": "docs/a.md"}`}, nil, nil)
		if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "2 findings\ndocs/a.md:3: chk-011 warning") {
			t.Fatalf("%s: %+v", tool, a)
		}
	}
	if open := openOf(x); len(open) != 2 {
		t.Fatalf("open: %+v", open)
	}
}
