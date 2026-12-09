package checks

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/programs"
)

// ruleWorld is an SE project with the files, committed, and Vale missing.
func ruleWorld(t *testing.T, fs map[string]string) sio.IO {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	for p, s := range fs {
		_ = tree.Seed(p, []byte(s))
	}
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.Missing("vale")
	return sio.IO{Files: tree, Git: g, Programs: p, Harness: harness.NewFake(nil), Env: map[string]string{},
		Clock: clock.NewFake(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)),
		Calls: sio.Calls{"E7.io_stale": func(sio.IO, json.RawMessage) (any, error) { return false, nil }}}
}

// rulesOf runs the checks of p and gives its findings as "rule:line" words, se-001 left out.
func rulesOf(t *testing.T, x sio.IO, p string) string {
	t.Helper()
	found, _, err := Paths(x, "", []string{p})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range found {
		if f.Rule != toolRule {
			out = append(out, f.Rule+":"+f.Cause)
		}
	}
	return strings.Join(out, "; ")
}

// trc-001 (C30): a code file with no traces line; an item whose traces name no item; a story traces to nothing by
// design; a code file in a module folder of modules.toml traces to its module.
func TestTraces(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"reqs/R1.md":   "---\nid: R1\nkind: requirement\ntraces: [S1]\n---\n",
		"story/S1.md":  "---\nid: S1\nkind: story\ntraces: []\n---\n",
		"design/D1.md": "---\nid: D1\nkind: element\ntraces: [R1, R9]\n---\n",
		"design/D2.md": "---\nid: D2\nkind: element\ntraces: [R9]\n---\n",
		"src/a.go":     "// traces: D1\npackage src\n", "src/b.go": "package src\n", "src/c.go": "// traces: D9\npackage src\n",
		"m/m.go":       "package m\n",
		"modules.toml": "format = \"modules/1\"\n\n[[module]]\nname = \"m\"\nfolder = \"m\"\nio = false\nsuite = \"m/m_test.go\"\nblocks = []\n",
	})
	for p, want := range map[string]string{"src/a.go": "", "design/D1.md": "", "story/S1.md": "", "m/m.go": "",
		"src/b.go":     "trc-001:src/b.go has no traces line",
		"src/c.go":     "trc-001:src/c.go traces to nothing (no item D9)",
		"design/D2.md": "trc-001:D2 traces to nothing (no item R9)"} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q", p, got)
		}
	}
}

// tpl-001 (C05, F8): each heading of the step's template that the output lacks; none when the step has no template.
func TestTemplateHeadings(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"process/model.toml": "format = \"process/1\"\n\n[[step]]\nid = \"a\"\nname = \"A\"\ninputs = []\nowns = [\"a.md\", \"n/\"]\n" +
			"gate = false\nrepeatable = false\nrenamed_from = []\ntemplate = \"note\"\n",
		"templates/note.md": "# Note\n\n## Goal\n\n## Result\n", "a.md": "# Note\n\n## Goal\n", "n/x.md": "# Note\n## Goal\n## Result\n",
		"other.md": "# Other\n",
	})
	for p, want := range map[string]string{"a.md": "tpl-001:heading \"## Result\" of templates/note.md is missing",
		"n/x.md": "", "other.md": ""} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q", p, got)
		}
	}
}

// mod-001 (C17, F38): an entry of another module's block list is an error; the module's own folder may use it.
func TestBlockLists(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"modules.toml": "format = \"modules/1\"\n\n[[module]]\nname = \"gitio\"\nfolder = \"gitio\"\nio = true\n" +
			"suite = \"gitio/g_test.go\"\nblocks = [\"exec.Command(\\\"git\\\"\", \"net/http\"]\n",
		"gitio/g.go": "package gitio\n// exec.Command(\"git\")\n",
		"s/s.go":     "// traces: gitio\npackage s\nimport \"net/http\"\n",
	})
	if got := rulesOf(t, x, "gitio/g.go"); got != "" {
		t.Errorf("own folder: %q", got)
	}
	if got := rulesOf(t, x, "s/s.go"); got != "mod-001:holds net/http of gitio's block list" {
		t.Errorf("other folder: %q", got)
	}
}

// tst-002 (C17, F39): each contract use and error that no test names in a serves line; a line may name several.
func TestContractLines(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"ch6/contracts.json": `{"contracts": {"C01": {"users": ["E2"], "uses": ["a", "b", "c"], "errors": ["e"]}}}`,
		"s/s_test.go":        "package s\n\n// serves: C01.u1, C01.u3\n",
	})
	if got := rulesOf(t, x, "ch6/contracts.json"); got != "tst-002:C01.u2 has no test; tst-002:C01.e1 has no test" {
		t.Fatal(got)
	}
}

// After a tool call the trace and contract checks do not run: they read the whole tree (Q1: hook 0.2 s).
func TestAfterSkipsTreeRules(t *testing.T) {
	x := ruleWorld(t, map[string]string{"src/b.go": "package src\n"})
	a := After(x, sio.Event{Name: "Write", Args: `{"file_path": "src/b.go"}`}, nil)
	if strings.Contains(a.Result, "trc-001") {
		t.Fatal(a.Result)
	}
}

// C29 use 1, CR-13 #815: an allowed shell call of the agent comes back with the chat ID after each se in it (`se
// --chat <id>`, C39 door), every other command as it was; a line with no se call is not rewritten, so the person's
// permission rules (Bash(git:*)) see it as typed. A harness that cannot rewrite gets no shell; a foreign project
// gets no rewrite.
func TestGuardAddsChat(t *testing.T) {
	x := ruleWorld(t, nil)
	for line, want := range map[string]string{
		"se config show":                           "se --chat c1 config show",
		"git status":                               "",
		"cd sub && se check a.md | cat":            "cd sub && se --chat c1 check a.md | cat",
		"FOO=1 se state; git log -1":               "FOO=1 se --chat c1 state; git log -1",
		"/usr/local/bin/se state && se  explain x": "/usr/local/bin/se --chat c1 state && se --chat c1  explain x",
		"(se state)":                               "(se --chat c1 state)",
		"echo se state":                            "",
	} {
		args, _ := json.Marshal(map[string]string{"command": line})
		ev := sio.Event{Kind: "pre-tool", Dialect: "claude", Chat: "c1", Name: "Bash", Args: string(args)}
		a := Guard(x, ev)
		var in struct{ Command string }
		_ = json.Unmarshal([]byte(a.Input), &in)
		if in.Command != want {
			t.Errorf("%q: %+v", line, a)
		}
	}
	ev := sio.Event{Kind: "pre-tool", Dialect: "claude", Chat: "c1", Name: "Bash", Args: `{"command": "se config show"}`}
	ev.Dialect = "copilot"
	if a := Guard(x, ev); a.Kind != cli.Refusal || a.Note.Remedy != "run SE's commands through the tools of se mcp" {
		t.Fatalf("copilot: %+v", a)
	}
	x.Files.(*files.Fake).Delete("se.toml")
	ev.Dialect = "claude"
	if a := Guard(x, ev); a.Input != "" {
		t.Fatalf("foreign: %+v", a)
	}
}
