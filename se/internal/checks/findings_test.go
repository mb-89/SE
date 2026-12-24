package checks

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"se/internal/checks/store"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// repo is a Git repository in memory over the tree: SE's mode needs one (C13).
func repo(tree *files.Fake) *vcs.Fake {
	g := vcs.NewFake(tree)
	g.Init("main")
	return g
}

// Finding 5 of the wave 1 review: the open findings of a deleted file are removed when a check meets it.
func TestDeletedFileHasNoFindings(t *testing.T) {
	x, _ := kvIO(t, kvHub(t))
	if err := store.Apply(x, []store.Finding{
		{Rule: "chk-029", Path: "ch6/contracts.json", Severity: "error", Cause: "c", Remedy: "r"},
		{Rule: "chk-029", Path: "other/contracts.json", Severity: "error", Cause: "c", Remedy: "r"}}); err != nil {
		t.Fatal(err)
	}
	run := newRun(x)
	if _, ok, err := run.checkFile("", "ch6/contracts.json", true); !ok || !errors.Is(err, sio.ErrNotFound) {
		t.Fatalf("%v %v", ok, err)
	}
	if err := run.flush(false); err != nil {
		t.Fatal(err)
	}
	if open := openOf(x); len(open) != 1 || open[0].Path != "other/contracts.json" {
		t.Fatalf("%+v", open)
	}
}

// Finding 10 of the wave 1 review (C13): in a foreign project the prose check keeps no finding; it still answers
// the breaks of the prose rules (CR-13 #829).
func TestProseInForeignProject(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed("notes/a.md", []byte("We leverage it.\n"))
	x := sio.IO{Files: tree, VCS: repo(tree), Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{},
		Hub: kvHub(t)}
	if a := Check(x, []string{"notes/a.md"}); a.Kind != cli.Done || !strings.Contains(a.Result, "chk-011 warning") {
		t.Fatalf("%+v", a)
	}
	if o, err := store.Open(x); err != nil || o.Known {
		t.Fatalf("kept a finding in a foreign project: %+v %v", o, err)
	}
}

// Finding 19 of the wave 1 review (C41 error 1): a file SE writes with no format line is an error finding that
// names the format.
func TestMissingFormatLine(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	x := sio.IO{Files: tree, VCS: repo(tree), Harness: harness.NewFake(nil), Env: map[string]string{}}
	for p, text := range map[string]string{
		"docs/decisions/0001-a.md": "---\nstatus: proposed\n---\n# A\n",
		"modules.yaml":             "module: []\n",
	} {
		_ = tree.Seed(p, []byte(text))
		found, ok, _ := newRun(x).checkFile("", p, true)
		if !ok || len(found) != 1 || found[0].Rule != "chk-038" || found[0].Severity != "error" ||
			!strings.Contains(found[0].Cause, formatOf(resolve.BuiltinTable().Formats, p)) {
			t.Errorf("%s: %+v", p, found)
		}
	}
	for p, text := range map[string]string{
		"docs/decisions/0001-a.md": "---\nformat: madr/4\nstatus: proposed\n---\n",
		".se/op.log":               "# format: op-log/1\n",
		"modules.yaml":             "format: modules/1\n",
	} {
		_ = tree.Seed(p, []byte(text))
		if found, ok, _ := newRun(x).checkFile("", p, true); !ok || len(found) != 0 {
			t.Errorf("%s: %+v", p, found)
		}
	}
}

// Finding 23 of the wave 1 review: E6 passes its own settings schema (no schema filled by an init), so a check
// without the app reads the levels in force: the default, or the project's.
func TestCheckReadsItsSchema(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("rule.chk-029.level: \"warning\"\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {"C1": {"users": []}}}`))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{}}
	found, _, err := newRun(x).checkFile("", "ch6/contracts.json", true)
	if err != nil || len(found) != 1 || found[0].Severity != "warning" {
		t.Fatalf("%+v %v", found, err)
	}
}

// counting counts the git calls of a check.
type counting struct {
	sio.VersionControl
	calls []string
}

func (c *counting) Changed(base string) ([]string, error) {
	c.calls = append(c.calls, "changed")
	return c.VersionControl.Changed(base)
}

func (c *counting) Show(ref, p string) ([]byte, error) {
	c.calls = append(c.calls, "show "+p)
	return c.VersionControl.Show(ref, p)
}

// Finding 25 of the wave 1 review: a check reads the settings layers once, as they are on disk (C04 use 6): it
// reads no file from Git.
func TestSettingsReadOnce(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("rule.chk-031.level: \"off\"\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {"C1": {"users": ["A"]}}}`)) // a finding asks Git what stood there before
	if _, err := g.CommitAll("settings", false); err != nil {
		t.Fatal(err)
	}
	c := &counting{VersionControl: g}
	x := sio.IO{Files: tree, VCS: c, Harness: harness.NewFake(nil), Env: map[string]string{}}
	if _, _, err := newRun(x).checkFile("", "ch6/contracts.json", true); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(c.calls, ","), "show") { // chk-035 lists the tree, but reads no file from Git
		t.Fatalf("git calls %v", c.calls)
	}
}

// C05: a finding reported again while open stays as first reported, unless its severity changed; Resolve closes it;
// `se findings --open` counts.
func TestReportFinding(t *testing.T) {
	x, _ := kvIO(t, kvHub(t))
	w := store.Finding{Rule: "chk-043", Path: "se.yaml", Severity: "critical", Cause: "changed", Remedy: "r"}
	_ = store.ReportFinding(x, w)
	w.Severity, w.Cause = "warning", "committed"
	if err := store.ReportFinding(x, w); err != nil || len(store.Critical(x)) != 0 {
		t.Fatalf("another severity: %v %+v", err, store.Critical(x))
	}
	_ = store.Resolve(x, "chk-043", "se.yaml")
	f := store.Finding{Rule: "chk-039", Path: ".se/op.log", Severity: "critical", Cause: "first", Remedy: "r"}
	for _, cause := range []string{"first", "second"} {
		f.Cause = cause
		if err := store.ReportFinding(x, f); err != nil {
			t.Fatal(err)
		}
	}
	if n := store.Critical(x); len(n) != 1 || n[0].Cause != "first" {
		t.Fatalf("%+v", n)
	}
	if a := Findings(x, []string{"--open"}); !strings.HasPrefix(a.Result, "? open: not checked: a check of the whole tree is missing; run se check --all") ||
		!strings.Contains(a.Result, "chk-039 critical") {
		t.Fatalf("%q", a.Result)
	}
	if err := store.Resolve(x, "chk-039", ".se/op.log"); err != nil || len(store.Critical(x)) != 0 {
		t.Fatal(err)
	}
	f.Severity = "fatal"
	if err := store.ReportFinding(x, f); err == nil {
		t.Fatal("a fifth severity passed")
	}
	f.Rule, f.Severity = "zz-001", "error" // a rule with no expectation is refused (CK1.1)
	if err := store.ReportFinding(x, f); err == nil {
		t.Fatal("a rule with no expectation passed")
	}
}

// Finding 3 of the wave 2 review (C05): hooks that run at the same time keep every finding, and no reader meets a
// half-written set.
func TestParallelFindings(t *testing.T) {
	x, _ := kvIO(t, kvHub(t))
	const n = 30
	errs := make(chan error, 2*n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(2)
		go func() {
			defer wg.Done()
			errs <- store.ReportFinding(x, store.Finding{Rule: "chk-038", Path: fmt.Sprintf("docs/decisions/c%d.md", i),
				Severity: "error", Cause: "no format line", Remedy: "add it"})
		}()
		go func() {
			defer wg.Done()
			_, err := store.Open(x)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	if o, err := store.Open(x); err != nil || len(o.Findings) != n {
		t.Fatalf("%d findings kept of %d (%v)", len(o.Findings), n, err)
	}
}

// Finding 2 of the wave 2 review (C29, C43 use 6): after a tool call, an absolute file_path in the repository, as
// Claude Code sends it, is checked as its path in the repository; a path outside is not checked.
func TestAfterAbsolutePath(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/repo"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("docs/decisions/c1.md", []byte("# Decision 1\n"))
	x := sio.IO{Files: tree, VCS: repo(tree), Harness: harness.NewFake(nil), Env: map[string]string{}, Hub: kvHub(t)}
	ev := sio.Event{Kind: "post-tool", Name: "Edit", Chat: "c1", Cwd: "/w/repo/docs", Args: `{"file_path": "/w/repo/docs/decisions/c1.md"}`}
	if a := After(x, ev, nil, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "docs/decisions/c1.md:1: chk-038 error") || len(a.Warnings) > 0 {
		t.Fatalf("%+v", a)
	}
	if open := openOf(x); len(open) != 1 || open[0].Path != "docs/decisions/c1.md" {
		t.Fatalf("%+v", open)
	}
	ev.Args = `{"file_path": "/etc/c1.md"}`
	if a := After(x, ev, nil, nil); a.Kind != cli.Done || a.Result != "" || len(a.Warnings) > 0 {
		t.Fatalf("outside: %+v", a)
	}
	// Finding 4 of the wave 3 review: the event names the repository through a symbolic link (macOS /var).
	tree.Link("/var", "/private/var")
	tree.Repo = "/private/var/repo"
	ev.Cwd, ev.Args = "/var/repo", `{"file_path": "/var/repo/docs/decisions/c1.md"}`
	if a := After(x, ev, nil, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "docs/decisions/c1.md:1: chk-038 error") {
		t.Fatalf("through a link: %+v", a)
	}
}

// se findings --open counts what is open per severity, the worst first: a person decides by it whether a push waits.
// A severity with none is not named, and with nothing open there is no list of zeros.
func TestOpenFindingsAreCounted(t *testing.T) {
	x, _ := kvIO(t, kvHub(t))
	if _, err := Whole(x, "", nil); err != nil { // a check ran: the findings are known
		t.Fatal(err)
	}
	if a := Findings(x, []string{"--open"}); a.Result != "0 open" {
		t.Errorf("none: %q", a.Result)
	}
	f := func(rule, path, severity string) store.Finding {
		return store.Finding{Rule: rule, Path: path, Severity: severity, Cause: "c", Remedy: "r"}
	}
	if err := store.Apply(x, []store.Finding{f("chk-031", "a.md", "warning"), f("chk-031", "b.md", "warning"), f("chk-029", "c.json", "error")}); err != nil {
		t.Fatal(err)
	}
	if head, _, _ := strings.Cut(Findings(x, nil).Result, "\n"); head != "3 open (1 error, 2 warning)" {
		t.Errorf("three: %q", head)
	}
}

// A page that is deleted has no findings at all: also those of a rule that reads no text of it close, as the open looks and the rules of
// another part. Of a code file only the rules that read it close theirs.
func TestADeletedPageClosesTheFindingsOfEachRule(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/a.md": "# A\n", "src/a.go": "package a\n"})
	const other = "chk-029" // it reads contracts.json alone
	for _, p := range []string{"docs/a.md", "src/a.go"} {
		if err := store.Apply(x, []store.Finding{{Rule: other, Path: p, Severity: "error", Cause: "c", Remedy: "r"}}); err != nil {
			t.Fatal(err)
		}
		x.Files.(*files.Fake).Delete(p)
	}
	if _, err := Paths(x, "", []string{"docs/a.md", "src/a.go"}); err != nil {
		t.Fatal(err)
	}
	o, err := store.Open(x)
	if err != nil {
		t.Fatal(err)
	}
	var left []string
	for _, f := range o.Findings {
		if f.Rule == other {
			left = append(left, f.Path)
		}
	}
	if !slices.Equal(left, []string{"src/a.go"}) {
		t.Errorf("open: %v; want that of the code file alone", left)
	}
}
