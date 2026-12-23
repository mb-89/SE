package datalang

import (
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/msg"
	"se/internal/msg/kit"
)

// check runs the check on the files m with the rows of a list.
func check(t *testing.T, m map[string]string, rows ...Row) []msg.Finding {
	t.Helper()
	fsys := fstest.MapFS{}
	var paths []string
	for p, s := range m {
		fsys[p] = &fstest.MapFile{Data: []byte(s)}
		paths = append(paths, p)
	}
	slices.Sort(paths)
	out, err := Check(fsys, paths, List{Name: "list.yaml", Rows: rows})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func valid(t *testing.T, f msg.Finding) {
	t.Helper()
	if err := kit.Check(t, &f); err != nil {
		t.Errorf("the finding breaks its type: %v", err)
	}
	if f.Severity != "error" || f.Cause == "" || f.Expectation == "" || f.Remedy == "" || f.Link != "se help "+f.Rule {
		t.Errorf("%+v; want an error with cause, expectation, remedy and link (Q5)", f)
	}
}

// PS2.5 (C10): a planted TOML file is one error finding.
// serves: C10
func TestPlantedTOMLIsAFinding(t *testing.T) {
	fs := check(t, map[string]string{"a/b.toml": "x = 1\n", "a/b.yaml": "x: 1\n"})
	if len(fs) != 1 || fs[0].ID != "chk-098@a/b.toml" || fs[0].Path != "a/b.toml" || !strings.Contains(fs[0].Cause, "TOML") {
		t.Fatalf("%+v; want chk-098@a/b.toml", fs)
	}
	valid(t, fs[0])
}

// PS2.5 (C10): a file that a row covers passes; * stays in one folder, ** goes into all below.
func TestProtocolFilePasses(t *testing.T) {
	files := map[string]string{"events/a.json": "{}", "events/more/b.json": "{}"}
	if fs := check(t, files, Row{Path: "events/**", Kind: Protocol, Reason: "the hook events of Claude Code"}); len(fs) != 0 {
		t.Errorf("events/**: %+v", fs)
	}
	fs := check(t, files, Row{Path: "events/*.json", Kind: Protocol, Reason: "the hook events of Claude Code"})
	if len(fs) != 1 || fs[0].Path != "events/more/b.json" {
		t.Errorf("events/*.json: %+v; want a finding of the file in the folder below", fs)
	}
	for pattern, want := range map[string]bool{"**/b.json": true, "events/**/b.json": true, "events/more": false, "**": true, "events/more/b.json/**": false} {
		if Match(pattern, "events/more/b.json") != want {
			t.Errorf("%s: want %v", pattern, want)
		}
	}
}

// PS2.5 (C10): each other language is found by its extension, in any letter case.
// serves: C10
func TestEachLanguage(t *testing.T) {
	for ext := range languages() {
		if fs := check(t, map[string]string{"a b/x." + strings.ToUpper(ext): ""}); len(fs) != 1 {
			t.Errorf("%s: %+v; want one finding", ext, fs)
		} else {
			valid(t, fs[0])
		}
	}
	if fs := check(t, map[string]string{"a.yaml": "", "b.yml": "", "c.md": "---\nid: A\n---\n", "d.cue": "", "e.go": ""}); len(fs) != 0 {
		t.Errorf("YAML, Markdown and CUE: %+v", fs)
	}
}

// PS2.5 (C10): the front matter of a Markdown file can be TOML too.
func TestTOMLFrontMatter(t *testing.T) {
	fs := check(t, map[string]string{"a.md": "+++\r\nid = 1\r\n+++\r\n", "b.md": "text\n+++\n"})
	if len(fs) != 1 || fs[0].Path != "a.md" || fs[0].Line != 1 {
		t.Fatalf("%+v; want one finding at a.md:1", fs)
	}
	valid(t, fs[0])
}

// PS2.5: a row that covers no file is a finding, so the list only shrinks.
func TestStaleRow(t *testing.T) {
	fs := check(t, map[string]string{"a.yaml": ""}, Row{Path: "old files/*.json", Kind: Generated, Reason: "a program"})
	if len(fs) != 1 || fs[0].Rule != StaleRule || !strings.Contains(fs[0].Cause, "old files/*.json") {
		t.Fatalf("%+v", fs)
	}
	valid(t, fs[0])
}

// PS2.5: each row of a list says why, and a row of a tool names the decision that chose it.
func TestLoadRefusesABadRow(t *testing.T) {
	row := func(s string) error {
		_, err := Load("list.yaml", []byte("format: datalang/1\nrows:\n  - "+s+"\n"))
		return err
	}
	if err := row("{path: a.json, kind: protocol, reason: MCP}"); err != nil {
		t.Errorf("a right row: %v", err)
	}
	if err := row("{path: cliff.toml, kind: tool, reason: git-cliff (DEC-9f)}"); err != nil {
		t.Errorf("a tool with its decision: %v", err)
	}
	for _, bad := range []string{"{path: a.json, kind: protocol}", "{kind: protocol, reason: MCP}", "{path: a.json, reason: MCP}",
		"{path: a.json, kind: other, reason: MCP}", "{path: cliff.toml, kind: tool, reason: git-cliff}",
		"{path: 'a[', kind: protocol, reason: MCP}", "{path: a.json, kind: protocol, reason: MCP, more: 1}"} {
		if row(bad) == nil {
			t.Errorf("%s: no error", bad)
		}
	}
	if _, err := Load("list.yaml", []byte("rows: []\n")); err == nil {
		t.Error("a list with no format: no error")
	}
}

// open are the files of today's tree that people or agents edit and that fit no kind of the list: C10 wants them as
// YAML. The list says nothing about them, so each stays a finding. Take a line off once its files are YAML or gone.
func open() []string {
	return []string{
		"ch4/i2/box/box.json", // the options of step 4.4
		"ch5/i2/*.json",       // the criteria and reviews of the decision
		"ch5/i2/elements/*.json",
		"ch5/i2/facets/*.json", // the marks of the scorers
		"ch5/i2/scoring/*.json",
		"se/tests/cases/**", // the cases of the runner
		"se/tests/stories/path.json",
		"se/tests/stories/walks/*.json",
	}
}

// PS2.5 (C10): SE's own tree has no other finding than the files of open, and no stale row.
// serves: C10
func TestTodaysTree(t *testing.T) {
	const top = "../../../.."
	paths := tracked(t, top)
	fs, err := Check(os.DirFS(top), paths, SE())
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range fs {
		i := slices.IndexFunc(open(), func(o string) bool { return f.Rule == OtherRule && Match(o, f.Path) })
		if i < 0 {
			t.Errorf("%s: %s; remedy: %s", f.ID, f.Cause, f.Remedy)
			continue
		}
		seen[open()[i]] = true
	}
	for _, o := range open() {
		if !seen[o] {
			t.Errorf("%s has no finding any more: take it off open", o)
		}
	}
}

// tracked gives the files of the repository at top but the ones that Git does not track: hidden folders, node_modules,
// vendor, and what a plain line of the top .gitignore names.
func tracked(t *testing.T, top string) []string {
	t.Helper()
	b, err := os.ReadFile(top + "/.gitignore")
	if err != nil {
		t.Fatal(err)
	}
	var ignored []string
	for _, l := range strings.Fields(string(b)) {
		if !strings.ContainsAny(l, "*!#") {
			ignored = append(ignored, strings.Trim(l, "/"))
		}
	}
	var out []string
	err = fs.WalkDir(os.DirFS(top), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		skip := slices.Contains(ignored, p) || slices.Contains(ignored, path.Base(p))
		if d.IsDir() {
			if n := d.Name(); p != "." && (skip || n == "node_modules" || n == "vendor" || strings.HasPrefix(n, ".")) {
				return fs.SkipDir
			}
			return nil
		}
		if !skip {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
