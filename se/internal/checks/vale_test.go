package checks

import (
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/programs"
)

// valeOut is what `vale --output=JSON docs/a.md` (Vale 3.9.1, the Vale style) writes for two alerts: a map of path
// to alerts. Vale 3.9.1 writes no suggestions: a spelling alert names the action "suggest" ["spellings"], and the
// repetition alert the action "edit" ["truncate", " "] (finding 12 of the wave 4 review).
const valeOut = `{
  "docs/a.md": [
    {"Action": {"Name": "suggest", "Params": ["spellings"]}, "Span": [9, 11], "Check": "Vale.Spelling",
     "Description": "", "Link": "", "Message": "Did you really mean 'teh'?", "Severity": "error", "Match": "teh",
     "Line": 3},
    {"Action": {"Name": "edit", "Params": ["truncate", " "]}, "Span": [4, 8], "Check": "Vale.Repetition",
     "Description": "", "Link": "https://vale.sh/docs", "Message": "'is' is repeated!", "Severity": "error",
     "Match": "is is", "Line": 4}
  ]
}
`

// valeWorld is an SE project with the prose file docs/a.md; Vale answers as taught.
func valeWorld(t *testing.T, settings string, vale sio.Result) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"+settings))
	_ = tree.Seed("docs/a.md", []byte("# A\n\nThis is teh text.\nIt is is long.\n"))
	if _, err := g.CommitAll("start\n\nSE-Setting: x=y", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.Teach("vale --output=JSON docs/a.md", vale)
	return sio.IO{Files: tree, Git: g, Programs: p, Harness: harness.NewFake(nil), Env: map[string]string{}}, tree
}

// Finding 2 of the wave 3 review (C17, C38, F32, CR-4 I-2): Vale's alerts are findings of the prose rules it serves,
// at their level in force (warnings now), with path, line, cause and remedy; they replace the file's earlier ones.
func TestValeFindings(t *testing.T) {
	x, _ := valeWorld(t, "", sio.Result{Exit: 1, Stdout: valeOut})
	want := "2 findings\n" +
		`docs/a.md:3: doc-003 warning (Vale.Spelling: Did you really mean 'teh'?); remedy: fix the spelling of "teh"` + "\n" +
		`docs/a.md:4: doc-003 warning (Vale.Repetition: 'is' is repeated!); remedy: replace "is is" with "is" (https://vale.sh/docs)`
	if a := Check(x, []string{"docs/a.md"}); a.Kind != cli.Done || a.Result != want {
		t.Fatalf("got %+v\nwant %q", a, want)
	}
	if open, _ := Open(x); len(open) != 2 || open[0].Rule != "doc-003" || open[0].Line != 3 || open[1].Severity != "warning" {
		t.Fatalf("open: %+v", open)
	}
	x.Programs.(*programs.Fake).Teach("vale --output=JSON docs/a.md", sio.Result{Stdout: `{}` + "\n"})
	if a := Check(x, []string{"--all"}); a.Kind != cli.Done || a.Result != "checked 2 files: 0 findings" {
		t.Fatalf("fixed: %+v", a)
	}
	if open, _ := Open(x); len(open) != 0 {
		t.Fatalf("open after the fix: %+v", open)
	}
	// The person's level of the rule applies; a rule switched off finds nothing.
	x, _ = valeWorld(t, "rule.doc-003.level = \"error\"\n", sio.Result{Exit: 1, Stdout: valeOut})
	if a := Check(x, []string{"docs/a.md"}); !strings.Contains(a.Result, "doc-003 error") {
		t.Fatalf("level error: %+v", a)
	}
	x, _ = valeWorld(t, "rule.doc-003.on = false\n", sio.Result{Exit: 1, Stdout: valeOut})
	if a := Check(x, []string{"docs/a.md"}); a.Result != "0 findings" {
		t.Fatalf("off: %+v", a)
	}
}

// CR-7 G7 (C38, C05): Vale that did not run (missing, or a runtime error: exit 2 with its error on stderr) is se-001
// at the strictest level in force of the rules it serves. Finding 5 of the wave 4 review (C43): the cause of a
// runtime error is one line, as Vale 3.9.1 writes it, and its remedy fits: se new writes a missing .vale.ini.
func TestValeDidNotRun(t *testing.T) {
	stderr := `{"Code":"E100","Text":"E100 [.vale.ini not found] Runtime error\n\nno config file found\n\nExecution stopped with code 1."}` + "\n"
	x, tree := valeWorld(t, "", sio.Result{Exit: 2, Stderr: stderr})
	if a := Check(x, []string{"docs/a.md"}); a.Result != "1 finding\ndocs/a.md:0: se-001 warning (Vale did not run "+
		"(E100 [.vale.ini not found] Runtime error: no config file found)); remedy: se new (it writes the missing .vale.ini)" {
		t.Fatalf("runtime error: %+v", a)
	}
	_ = tree.Seed(".vale.ini", []byte("StylesPath = styles\n"))
	stderr = `{"Code":"E100","Text":"E100 [NewE201] Runtime error\n\nThe path '/w/styles' does not exist.\n\nExecution stopped with code 1."}`
	x.Programs.(*programs.Fake).Teach("vale --output=JSON docs/a.md", sio.Result{Exit: 2, Stderr: stderr})
	if a := Check(x, []string{"docs/a.md"}); a.Result != "1 finding\ndocs/a.md:0: se-001 warning (Vale did not run "+
		"(E100 [NewE201] Runtime error: The path '/w/styles' does not exist.)); remedy: fix .vale.ini as Vale says, then se check docs/a.md" {
		t.Fatalf("runtime error with a .vale.ini: %+v", a)
	}
	x, _ = valeWorld(t, "rule.doc-003.level = \"error\"\n", sio.Result{Exit: 1, Stdout: "not json"})
	if a := Check(x, []string{"docs/a.md"}); !strings.HasPrefix(a.Result, "1 finding\ndocs/a.md:0: se-001 error (Vale did not run (cannot read its output") {
		t.Fatalf("bad output: %+v", a)
	}
	x.Programs.(*programs.Fake).Missing("vale")
	if err := Apply(x, []Finding{{Rule: "doc-003", Path: "docs/a.md", Line: 1, Severity: "warning", Remedy: "r"}}); err != nil {
		t.Fatal(err)
	}
	if a := Check(x, []string{"docs/a.md"}); !strings.Contains(a.Result, "se-001 error (Vale is not installed); remedy: RUNME setup install vale") {
		t.Fatalf("missing: %+v", a)
	}
	// A Vale that did not run leaves the open prose findings as they are (C32.e1).
	if open, _ := Open(x); len(open) != 2 || open[0].Rule != "doc-003" {
		t.Fatalf("open: %+v", open)
	}
}

// Finding 12 of the wave 4 review (C38): the remedy follows the action of a Vale 3.9.1 alert on the text it matched.
func TestValeRemedy(t *testing.T) {
	for _, c := range []struct {
		name   string
		params []string
		match  string
		want   string
	}{
		{"replace", []string{"use", "employ"}, "utilize", `replace "utilize" with "use" or "employ"`},
		{"remove", nil, "very", `remove "very"`},
		{"suggest", []string{"spellings"}, "teh", `fix the spelling of "teh"`},
		{"edit", []string{"truncate", " "}, "the the", `replace "the the" with "the"`},
		{"edit", []string{"split", "-", "2"}, "a-b-c", `replace "a-b-c" with "c"`},
		{"edit", []string{"trim_right", ".?!"}, "Wow!", `replace "Wow!" with "Wow"`},
		{"edit", []string{"trim_left", " "}, "  x", `replace "  x" with "x"`},
		{"edit", []string{"trim", "*"}, "*x*", `replace "*x*" with "x"`},
		{"edit", []string{"regex", "(\\w+)ize", "${1}ise"}, "realize", `replace "realize" with "realise"`},
		{"edit", []string{"split", "-", "9"}, "a-b", `rewrite "a-b"`},
		{"convert", []string{"simple"}, "X", `rewrite "X"`},
	} {
		var a alert
		a.Action.Name, a.Action.Params, a.Match = c.name, c.params, c.match
		if got := a.remedy(); got != c.want {
			t.Errorf("%s %v on %q: %s, want %s", c.name, c.params, c.match, got, c.want)
		}
	}
	// SE's sentence rule matches the sentence's first word: the remedy names the sentence, not the word (review r2 #16).
	if got := (alert{Check: "SE.Sentences", Match: "We"}).remedy(); got != "split this sentence into shorter ones" {
		t.Errorf("SE.Sentences: %s", got)
	}
}

// Review r2 #16: SE's .vale.ini names SE's style; with the style gone, se new writes it again.
func TestValeStyleMissing(t *testing.T) {
	stderr := `{"Code":"E100","Text":"E100 [NewE201] Runtime error\n\nThe path '/w/.vale/styles' does not exist.\n\nExecution stopped with code 1."}`
	x, tree := valeWorld(t, "", sio.Result{Exit: 2, Stderr: stderr})
	if _, err := Start(x.Files); err != nil {
		t.Fatal(err)
	}
	tree.Delete(".vale/styles/SE/Words.yml")
	if a := Check(x, []string{"docs/a.md"}); !strings.HasSuffix(a.Result, "remedy: se new (it writes SE's missing Vale style)") {
		t.Fatalf("%+v", a)
	}
}

// Review r2 #9 (C04: no setting is locked): each of SE's rules has rule.<id>.on and rule.<id>.level.
func TestEveryRuleHasSettings(t *testing.T) {
	s := Settings()
	for _, id := range []string{"tst-001", "tst-002", "tst-003", "mod-001", "trc-001", "se-008", "se-009"} {
		if _, ok := s["rule."+id+".on"]; !ok {
			t.Errorf("no rule.%s.on", id)
		}
	}
}

// Finding 7 of the wave 4 review (C29 use 6, E6, F32): after a Write or an Edit of a prose file, Vale runs on it and
// its findings go to the agent.
func TestAfterRunsVale(t *testing.T) {
	x, _ := valeWorld(t, "", sio.Result{Exit: 1, Stdout: valeOut})
	for _, tool := range []string{"Write", "Edit", "MultiEdit"} {
		a := After(x, sio.Event{Kind: "post-tool", Name: tool, Args: `{"file_path": "docs/a.md"}`}, nil)
		if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "2 findings\ndocs/a.md:3: doc-003 warning") {
			t.Fatalf("%s: %+v", tool, a)
		}
	}
	if open, _ := Open(x); len(open) != 2 {
		t.Fatalf("open: %+v", open)
	}
}
