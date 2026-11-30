package template

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kern/v4/git"
	"kern/v4/git/gitfake"
)

// gateProject is a project whose home is example.com/o/r and whose se.toml switches the gate on,
// judged by SE's own templates (the checkout two folders up); its refusal counts in a home of the
// test's own.
func gateProject(t *testing.T, gate string) (string, GateOptions) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv(GateSwitch, "")
	for _, name := range SessionVariables {
		t.Setenv(name, "")
	}
	project := t.TempDir()
	t.Cleanup(git.Use(gitfake.New())) // the project's git; SE's checkout is none to it
	ctx := context.Background()
	for _, args := range [][]string{{"init", "-q"}, {"config", "remote.origin.url", "https://example.com/o/r.git"}} {
		if _, err := git.Run(ctx, project, args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(project, ".git"), 0o755); err != nil { // the gate finds a checkout by it
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(project, "se.toml"), "[templates]\nenforce = \"refuse\"\ngate = \""+gate+"\"\n")
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	saved := runPython
	runPython = func(_, _, _ string, _ ...string) (string, error) { return "[]", nil } // no private term
	s.mu.Lock()
	root, repository, checkout, tree, at := s.root, s.repository, s.se, s.tree, s.at
	s.mu.Unlock()
	t.Cleanup(func() { // the gate sets the engine's state for its catalog, as one run of the hook may
		runPython = saved
		s.mu.Lock()
		s.root, s.repository, s.se, s.tree, s.at = root, repository, checkout, tree, at
		s.mu.Unlock()
	})
	return project, GateOptions{SE: se, World: GateWorld{REST: func(_, _, path string) (map[string]any, error) {
		return nil, os.ErrNotExist
	}}}
}

func payload(t *testing.T, project, session, tool string, input map[string]any) string {
	t.Helper()
	data, err := json.Marshal(map[string]any{"tool_name": tool, "tool_input": input, "cwd": project, "session_id": session})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// answered is the gate's answer as the hook reads it: the decision ("" where it passes) and its text.
func decision(t *testing.T, answer string) (string, string) {
	t.Helper()
	if answer == "" {
		return "", ""
	}
	var read struct {
		Out map[string]string `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(answer), &read); err != nil {
		t.Fatalf("no JSON answer: %s", answer)
	}
	if read.Out["permissionDecision"] == "deny" {
		return "deny", read.Out["permissionDecisionReason"]
	}
	return "context", read.Out["additionalContext"]
}

func wants(t *testing.T, answer, want string, says ...string) {
	t.Helper()
	got, text := decision(t, answer)
	if got != want {
		t.Fatalf("answered %q, want %q: %s", got, want, text)
	}
	for _, part := range says {
		if !strings.Contains(text, part) {
			t.Fatalf("the answer lacks %q:\n%s", part, text)
		}
	}
}

func TestTheGateRefusesARawWriteAndAnOffTemplateIssueAtHomeAndOffersTheHold(t *testing.T) {
	project, o := gateProject(t, "refuse")
	wants(t, Gate(payload(t, project, "s", "Bash", map[string]any{"command": "cd x && git push -u origin x"}), o),
		"deny", "`git push` is a raw version-control write", "scripts/doors/git.toml")
	thin := map[string]any{"method": "create", "owner": "o", "repo": "r", "title": "A title", "body": "thin"}
	first := Gate(payload(t, project, "s", "mcp__github__issue_write", thin), o)
	wants(t, first, "deny", "issue.create in o/r: the ticket template refuses this text", "Situation: missing")
	if strings.Contains(first, OffTemplateLabel) {
		t.Fatal("the first refusal offers the hold")
	}
	wants(t, Gate(payload(t, project, "s", "mcp__github__issue_write", thin), o), "deny", "the label off-template and without ready")
	thin["labels"] = []any{OffTemplateLabel}
	wants(t, Gate(payload(t, project, "s", "mcp__github__issue_write", thin), o), "") // held once the hold is open
	thin["owner"] = "elsewhere"
	wants(t, Gate(payload(t, project, "s", "mcp__github__issue_write", thin), o), "") // away from home: free
	o.Switch = Warn
	delete(thin, "labels")
	thin["owner"] = "o"
	wants(t, Gate(payload(t, project, "t", "mcp__github__issue_write", thin), o), "context", "([templates] gate = warn); sent anyway")
}

func TestTheGateJudgesAnEditByTheDocumentItLeavesBehind(t *testing.T) {
	project, o := gateProject(t, "refuse")
	current := map[string]any{"title": "T", "labels": []any{map[string]any{"name": "work"}},
		"body": "<!-- se:template se/work 1.0.0 sha256:00 -->\nthin"}
	o.World.REST = func(_, repo, path string) (map[string]any, error) {
		if repo != "o/r" || path != "issues/7" {
			t.Fatalf("read %s %s", repo, path)
		}
		return current, nil
	}
	// a label-only edit keeps the body: no finding of a dropped marker, but of the dropped label
	edit := map[string]any{"method": "update", "owner": "o", "repo": "r", "issue_number": 7, "labels": []any{"x"}}
	answer := Gate(payload(t, project, "s", "mcp__github__issue_write", edit), o)
	wants(t, answer, "deny", "the work template refuses", "it needs the labels work, and the edit leaves it without them")
	if strings.Contains(answer, "drops the line") {
		t.Fatal(answer)
	}
	edit = map[string]any{"method": "update", "owner": "o", "repo": "r", "issue_number": 7, "body": "thin"}
	wants(t, Gate(payload(t, project, "s", "mcp__github__issue_write", edit), o), "deny", "the edit drops the line that names its template (work)")
	command := "gh issue edit 7 -R o/r -b \"$(cat body.md)\""
	wants(t, Gate(payload(t, project, "s", "Bash", map[string]any{"command": command}), o),
		"deny", "gh issue edit: SE cannot read this body (the shell computes it", "against the work template", "pass --body-file <file>")
	current["body"] = "thin" // a document that names no template: its stamp
	wants(t, Gate(payload(t, project, "s", "mcp__github__issue_write", edit), o), "deny", "#7 names no template", "work_tickets.py stamp 7")
}

func TestTheSessionGateTakesAWholePromptForItsRepository(t *testing.T) {
	project, o := gateProject(t, "refuse")
	spawn := func(input map[string]any) string {
		return Gate(payload(t, project, "s", "mcp__claude-code-remote__create_session", input), o)
	}
	good := "Act as the worker agent defined in /se/agents/worker.md (read it first, plus the project's AGENTS.md).\n" +
		"Work issue: https://example.com/issues/12\nRepository: o/r\nBranch: x\nIntegrator session to notify at delivery: s1"
	wants(t, spawn(map[string]any{"prompt": good, "source_url": "https://example.com/o/r"}), "")
	cloud := strings.Replace(good, "/se/agents/worker.md", "~/.claude/skills/se/agents/worker.md", 1) // a cloud session's SE root
	wants(t, spawn(map[string]any{"prompt": cloud, "source_url": "https://example.com/o/r"}), "")
	wants(t, spawn(map[string]any{"prompt": "Work on it."}), "deny", "this prompt is none of", "worker-prompt")
	wants(t, spawn(map[string]any{"prompt": good}), "deny", "the prompt names o/r, and the call carries no source_url")
	wants(t, spawn(map[string]any{"prompt": good, "source_url": "https://example.com/o/other"}), "deny", "source_url https://example.com/o/other another")
	wants(t, spawn(map[string]any{"prompt": good + "\nan extra line"}), "deny", "is not it as a whole")
}

func TestTheGateRefusesAFileWriteThatBreaksTheTemplateClaimingItsPath(t *testing.T) {
	project, o := gateProject(t, "refuse")
	path := filepath.Join(project, ".se", "issues", "x.md")
	wants(t, Gate(payload(t, project, "s", "Write", map[string]any{"file_path": path, "content": "thin"}), o),
		"deny", "Write of .se/issues/x.md: the file it leaves breaks the template", "its fill: se templates fill work-file")
	wants(t, Gate(payload(t, project, "s", "Edit", map[string]any{"file_path": path, "old_string": "a", "new_string": "b"}), o), "") // the edit itself fails
	wants(t, Gate(payload(t, project, "s", "Write", map[string]any{"file_path": filepath.Join(project, "notes.md"), "content": "x"}), o), "")
	if err := Runtime(project, o.SE); err != nil {
		t.Fatal(err)
	}
	written, _ := os.ReadFile(filepath.Join(project, FilesRuntime))
	if !strings.HasPrefix(string(written), FilesClaimed+"\n") || !strings.Contains(string(written), "\n.se/issues/*.md\n") {
		t.Fatalf("the runtime file:\n%s", written)
	}
}

// A code template's new file (work issue go-template-engine-only): a new test file, a new
// component's __init__.py, a new Go package's first file and a new script, each written without
// its template's marker, is refused naming the scaffold call; a file that stood before a template
// claiming new files only (applies.new) is not claimed, and one that carries the marker stays held.
func TestTheGateRefusesANewCodeFileWithoutItsMarkerNamingTheScaffold(t *testing.T) {
	project, o := gateProject(t, "refuse")
	write := func(relative, content string) string {
		path := filepath.Join(project, filepath.FromSlash(relative))
		return Gate(payload(t, project, "s", "Write", map[string]any{"file_path": path, "content": content}), o)
	}
	for _, each := range []struct{ path, template string }{
		{"tests/test_x.py", "python-test"},
		{"tests/unit/test_y.py", "python-test"},
		{"components/thing/__init__.py", "python-component"},
		{".se/components/thing/__init__.py", "python-component"},
		{"components/thing/thing.go", "go-package"},
		{"scripts/new_thing.py", "python-module"},
		{"scripts/new_thing.py", "python-script"},
	} {
		wants(t, write(each.path, "print('hand-written')\n"), "deny",
			"Write of "+each.path+": the file it leaves breaks the template",
			each.path+": its scaffold ("+each.template+"): "+ScaffoldCall+" --root "+project,
			`"template": "`+each.template+`", "path": "`+each.path+`"`)
	}
	marked := "# se:template se/python-test 1.0.0\n\"\"\"Tests of x.\"\"\"\n\n\ndef test_x() -> None:\n    assert True\n"
	wants(t, write("tests/test_x.py", marked), "")

	writeFile(t, filepath.Join(project, "tests", "test_old.py"), "def test_old():\n    pass\n")
	wants(t, write("tests/test_old.py", "def test_old():\n    assert True\n"), "") // it stood before: not claimed
	writeFile(t, filepath.Join(project, "components", "old", "old.go"), "package old\n")
	wants(t, write("components/old/more.go", "package old\n"), "") // its folder held Go before
	writeFile(t, filepath.Join(project, "tests", "test_marked.py"), marked)
	wants(t, write("tests/test_marked.py", "def test_x():\n    pass\n"), "deny", "tests/test_marked.py: its scaffold (python-test)")
}

// check-files --changed holds the files a change adds as the gate does: a test file new since the
// merge base is claimed, one that stood there is not.
func TestCheckFilesClaimsTheCodeFilesAChangeAdds(t *testing.T) {
	templates, err := CatalogAt(filepath.Join("..", ".."), SERepository, "")
	if err != nil {
		t.Fatal(err)
	}
	before := standingFiles{"tests/test_old.py": "def test_old():\n    pass\n"}
	hand := "def test_new():\n    pass\n"
	claimed, lines, err := claimedRefusals(templates, "tests/test_new.py", hand, before)
	if err != nil || !claimed || len(lines) == 0 || !strings.Contains(strings.Join(lines, "\n"), "carries no template marker: scaffold it, "+ScaffoldCall) {
		t.Fatalf("a new test file: claimed %v, %v, %v", claimed, lines, err)
	}
	if claimed, lines, _ = claimedRefusals(templates, "tests/test_old.py", hand, before); claimed || len(lines) > 0 {
		t.Fatalf("a test file that stood: claimed %v, %v", claimed, lines)
	}
}

// standingFiles is a Standing of the files it names.
type standingFiles map[string]string

func (s standingFiles) Text(relative string) (string, bool) { text, ok := s[relative]; return text, ok }
func (s standingFiles) Files(folder string) []string {
	var files []string
	for path := range s {
		if filepath.ToSlash(filepath.Dir(path)) == folder {
			files = append(files, path)
		}
	}
	return files
}
