package checks

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/programs"
)

// repo is a Git repository in memory over the tree: SE's mode needs one (C13).
func repo(tree *files.Fake) *git.Fake {
	g := git.NewFake(tree)
	g.Init("main")
	return g
}

// Finding 5 of the wave 1 review: the open findings of a deleted file are removed when a check meets it.
func TestDeletedFileHasNoFindings(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	_ = tree.Seed(findingsPath, []byte(`{"format": "findings/1", "findings": [`+
		`{"rule": "des-004", "path": "ch6/contracts.json", "severity": "error", "cause": "c", "remedy": "r"},`+
		`{"rule": "des-004", "path": "other/contracts.json", "severity": "error", "cause": "c", "remedy": "r"}]}`))
	x := sio.IO{Files: tree, Git: repo(tree), Harness: harness.NewFake(nil), Env: map[string]string{}}
	if _, ok, err := checkFile(x, "", "ch6/contracts.json", true); !ok || !errors.Is(err, sio.ErrNotFound) {
		t.Fatalf("%v %v", ok, err)
	}
	b, _ := tree.Read(findingsPath)
	if strings.Contains(string(b), "ch6/contracts.json") || !strings.Contains(string(b), "other/contracts.json") {
		t.Fatalf("%s", b)
	}
}

// Finding 10 of the wave 1 review (C13): in a foreign project the prose check keeps no finding. A missing Vale is
// the warning se-001 (CR-6 E3).
func TestProseInForeignProject(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	_ = tree.Seed("notes/a.md", []byte("A.\n"))
	x := sio.IO{Files: tree, Git: repo(tree), Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{}}
	if a := Check(x, []string{"notes/a.md"}); a.Kind != cli.Done || !strings.Contains(a.Result, "se-001 warning") {
		t.Fatalf("%+v", a)
	}
	if _, err := tree.Read(findingsPath); err == nil {
		t.Fatal("kept a finding in a foreign project")
	}
}

// Finding 19 of the wave 1 review (C41): a newer major of the findings file is refused, an older one is read.
func TestFindingsFormat(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	_ = tree.Seed(findingsPath, []byte(`{"format": "findings/2", "findings": []}`))
	if _, err := open(tree); err == nil || !strings.HasSuffix(err.Error(), "findings/2 is newer than this SE reads; run RUNME --upgrade") {
		t.Fatalf("newer: %v", err)
	}
	_ = tree.Seed(findingsPath, []byte(`{"format": "findings/0", "findings": [{"rule": "x-001", "path": "a"}]}`))
	if ff, err := open(tree); err != nil || len(ff.Findings) != 1 {
		t.Fatalf("older: %+v %v", ff, err)
	}
}

// Finding 19 of the wave 1 review (C41 error 1): a file SE writes with no format line is an error finding that
// names the format.
func TestMissingFormatLine(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	x := sio.IO{Files: tree, Git: repo(tree), Harness: harness.NewFake(nil), Env: map[string]string{}}
	for p, text := range map[string]string{
		"docs/raid.md":             "# RAID\n",
		"docs/decisions/0001-a.md": "---\nstatus: proposed\n---\n# A\n",
		".se/findings.json":        `{"findings": []}`,
		"process/model.toml":       "[[step]]\nid = \"a\"\n",
	} {
		_ = tree.Seed(p, []byte(text))
		found, ok, _ := checkFile(x, "", p, true)
		if !ok || len(found) != 1 || found[0].Rule != "se-002" || found[0].Severity != "error" ||
			!strings.Contains(found[0].Cause, formatOf(p)) {
			t.Errorf("%s: %+v", p, found)
		}
	}
	for p, text := range map[string]string{
		"docs/raid.md":             "---\nformat: raid/1\n---\n# RAID\n",
		"docs/decisions/0001-a.md": "---\nformat: madr/4\nstatus: proposed\n---\n",
		".se/op.log":               "# format: op-log/1\n",
		"process/model.toml":       "format = \"process/1\"\n",
		"se.toml":                  "format = \"settings/1\"\n",
	} {
		_ = tree.Seed(p, []byte(text))
		if found, ok, _ := checkFile(x, "", p, true); !ok || len(found) != 0 {
			t.Errorf("%s: %+v", p, found)
		}
	}
}

// Finding 23 of the wave 1 review: E6 passes its own settings schema (no schema filled by an init), so a check
// without the app reads the levels in force: the default, or the project's.
func TestCheckReadsItsSchema(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\nrule.des-004.level = \"warning\"\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {"C1": {"users": []}}}`))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, Git: g, Harness: harness.NewFake(nil), Env: map[string]string{}}
	found, _, err := checkFile(x, "", "ch6/contracts.json", true)
	if err != nil || len(found) != 1 || found[0].Severity != "warning" {
		t.Fatalf("%+v %v", found, err)
	}
}

// counting counts the git calls of a check.
type counting struct {
	sio.Git
	calls []string
}

func (c *counting) Changed(base string) ([]string, error) {
	c.calls = append(c.calls, "changed")
	return c.Git.Changed(base)
}

func (c *counting) Show(ref, p string) ([]byte, error) {
	c.calls = append(c.calls, "show "+p)
	return c.Git.Show(ref, p)
}

// Finding 25 of the wave 1 review: a check reads the settings layers once, and compares se.toml with HEAD only
// when the op log does not name its hash (after a clone), reading that one file.
func TestSettingsReadOnce(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\nrule.doc-003.on = false\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {"C1": {"users": []}}}`))
	if _, err := g.CommitAll("settings\n\nSE-Setting: rule.doc-003.on=false", false); err != nil {
		t.Fatal(err)
	}
	c := &counting{Git: g}
	x := sio.IO{Files: tree, Git: c, Harness: harness.NewFake(nil), Env: map[string]string{}}
	if _, _, err := checkFile(x, "", "ch6/contracts.json", true); err != nil {
		t.Fatal(err)
	}
	if strings.Count(strings.Join(c.calls, ","), "show se.toml") != 1 { // tst-002 lists the tree too
		t.Fatalf("git calls %v", c.calls)
	}
}

// C05: a finding reported again while open stays as first reported, unless its severity changed; Resolve closes it;
// `se findings --open` counts.
func TestReportFinding(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	x := sio.IO{Files: tree, Git: repo(tree), Harness: harness.NewFake(nil), Env: map[string]string{}}
	w := Finding{Rule: "se-004", Path: "se.toml", Severity: "critical", Cause: "changed", Remedy: "r"}
	_ = ReportFinding(x, w)
	w.Severity, w.Cause = "warning", "committed"
	if err := ReportFinding(x, w); err != nil || len(Critical(x)) != 0 {
		t.Fatalf("another severity: %v %+v", err, Critical(x))
	}
	_ = Resolve(x, "se-004", "se.toml")
	f := Finding{Rule: "se-003", Path: ".se/op.log", Severity: "critical", Cause: "first", Remedy: "r"}
	for _, cause := range []string{"first", "second"} {
		f.Cause = cause
		if err := ReportFinding(x, f); err != nil {
			t.Fatal(err)
		}
	}
	if n := Critical(x); len(n) != 1 || n[0].Cause != "first" {
		t.Fatalf("%+v", n)
	}
	if a := Findings(x, []string{"--open"}); !strings.HasPrefix(a.Result, "1 open (1 critical)\n") {
		t.Fatalf("%q", a.Result)
	}
	if err := Resolve(x, "se-003", ".se/op.log"); err != nil || len(Critical(x)) != 0 {
		t.Fatal(err)
	}
	f.Severity = "fatal"
	if err := ReportFinding(x, f); err == nil {
		t.Fatal("a fifth severity passed")
	}
}

// Finding 3 of the wave 2 review (C05): hooks that run at the same time keep every finding, and no reader meets a
// half-written findings file.
func TestParallelFindings(t *testing.T) {
	tree := files.Real{Root: t.TempDir(), Rules: files.Rules{Owners: files.Default()}}
	if err := tree.Write("se.toml", []byte("format = \"settings/1\"\n"), "E2 Session and state"); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, Git: repo(files.NewFake(files.Rules{})), Harness: harness.NewFake(nil), Env: map[string]string{}}
	const n = 30
	errs := make(chan error, 2*n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(2)
		go func() {
			defer wg.Done()
			errs <- ReportFinding(x, Finding{Rule: "se-002", Path: fmt.Sprintf("docs/changes/c%d.md", i),
				Severity: "error", Cause: "no format line", Remedy: "add it"})
		}()
		go func() {
			defer wg.Done()
			_, err := open(tree)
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
	if ff, err := open(tree); err != nil || len(ff.Findings) != n {
		t.Fatalf("%d findings kept of %d (%v)", len(ff.Findings), n, err)
	}
}

// Finding 2 of the wave 2 review (C29, C43 use 6): after a tool call, an absolute file_path in the repository, as
// Claude Code sends it, is checked as its path in the repository; a path outside is not checked.
func TestAfterAbsolutePath(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default(), Repo: "/w/repo"})
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	_ = tree.Seed("docs/changes/c1.md", []byte("# Change 1\n"))
	x := sio.IO{Files: tree, Git: repo(tree), Harness: harness.NewFake(nil), Env: map[string]string{}}
	ev := sio.Event{Kind: "post-tool", Name: "Edit", Chat: "c1", Cwd: "/w/repo/docs", Args: `{"file_path": "/w/repo/docs/changes/c1.md"}`}
	if a := After(x, ev, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "docs/changes/c1.md:1: se-002 error") || len(a.Warnings) > 0 {
		t.Fatalf("%+v", a)
	}
	if b, _ := tree.Read(findingsPath); !strings.Contains(string(b), `"path": "docs/changes/c1.md"`) {
		t.Fatalf("%s", b)
	}
	ev.Args = `{"file_path": "/etc/c1.md"}`
	if a := After(x, ev, nil); a.Kind != cli.Done || a.Result != "" || len(a.Warnings) > 0 {
		t.Fatalf("outside: %+v", a)
	}
	// Finding 4 of the wave 3 review: the event names the repository through a symbolic link (macOS /var).
	tree.Link("/var", "/private/var")
	tree.Repo = "/private/var/repo"
	ev.Cwd, ev.Args = "/var/repo", `{"file_path": "/var/repo/docs/changes/c1.md"}`
	if a := After(x, ev, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "docs/changes/c1.md:1: se-002 error") {
		t.Fatalf("through a link: %+v", a)
	}
}

// CR-6 E3 (C05): se-001, a check tool that did not run, has the severity of the strictest rule in force that the
// tool serves (Vale: the prose rules), unless the person set rule.se-001.level.
func TestToolRuleSeverity(t *testing.T) {
	for settings, want := range map[string]string{
		"":                               "se-001 warning",
		"rule.doc-003.level = \"error\"": "se-001 error",
		"rule.doc-003.level = \"error\"\nrule.se-001.level = \"info\"": "se-001 info",
		"rule.doc-003.on = false":                                      "0 findings",
	} {
		tree := files.NewFake(files.Rules{Owners: files.Default()})
		g := git.NewFake(tree)
		g.Init("main")
		_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"+settings+"\n"))
		_ = tree.Seed("docs/a.md", []byte("# A\n"))
		if _, err := g.CommitAll("settings\n\nSE-Setting: x=y", false); err != nil {
			t.Fatal(err)
		}
		x := sio.IO{Files: tree, Git: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{}}
		if a := Check(x, []string{"docs/a.md"}); !strings.Contains(a.Result, want) {
			t.Errorf("%q: %+v", settings, a)
		}
	}
}
