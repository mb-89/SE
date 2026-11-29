package template

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kern/v4/git"
)

// The refusal's text a filing prints is the Python original's, word for word: the cases of
// testdata/reports.json, each findings against SE's work template with its expected text
// (scripts/templates.py `report`, as it stood at the port).
func TestTheReportOfFindingsIsTheFilingCommandsRefusal(t *testing.T) {
	s.mu.Lock()
	s.root, s.repository, s.se = filepath.Join("..", ".."), SERepository, ""
	s.mu.Unlock()
	data, err := os.ReadFile(filepath.Join("testdata", "reports.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Cases []struct {
			Name     string    `json:"name"`
			Command  string    `json:"command"`
			Findings []Finding `json:"findings"`
			Refused  bool      `json:"refused"`
			Hold     string    `json:"hold"`
			Gate     bool      `json:"gate"`
			Text     string    `json:"text"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases.Cases {
		request, _ := json.Marshal(ReportRequest{Address: Address{Template: "work"}, Command: c.Command,
			Findings: c.Findings, Refused: c.Refused, Hold: c.Hold, Gate: c.Gate, Scripts: "/se/scripts"})
		answer, err := Ask(context.Background(), "report", strings.NewReader(string(request)))
		if err != nil {
			t.Fatalf("%s: report answers %v", c.Name, err)
		}
		if got := answer.(Reported).Text; got != filepath.FromSlash(c.Text) && got != c.Text {
			t.Errorf("%s: report answers\n%s\nand wants\n%s", c.Name, got, c.Text)
		}
	}
}

// enforcementGit is a checkout whose origin's integration branch holds se.toml as given, or no
// such ref where it is "".
type enforcementGit struct{ toml string }

func (g enforcementGit) Run(_ context.Context, cmd git.Command) (string, error) {
	args := cmd.Args
	if len(args) > 1 && args[0] == "-C" {
		args = args[2:]
	}
	if g.toml != "" && len(args) == 4 && args[0] == "rev-parse" && args[3] == "origin/main^{commit}" {
		return "0123\n", nil
	}
	if g.toml != "" && len(args) == 2 && args[0] == "show" && args[1] == "origin/main:se.toml" {
		return g.toml, nil
	}
	return "", &git.Error{Command: cmd, Code: 128, Stderr: "fatal: no such ref\n", Err: os.ErrInvalid}
}

// [templates] is read at origin's integration branch, so a branch cannot switch its own check off;
// the working tree's only where that ref does not exist; a value outside its set is refused naming
// the file (scripts/switches/templates.toml).
func TestTheFilingSettingsAreOriginsAndAWrongOneIsRefused(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "se.toml"), []byte("[templates]\nenforce = \"off\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	read := func(g enforcementGit) (Enforcement, error) {
		defer git.Use(g)()
		return ReadEnforcement(context.Background(), root)
	}
	got, err := read(enforcementGit{"[templates]\nenforce = \"refuse\"\ngate = \"warn\"\nrefusals = 3\n"})
	if err != nil || got != (Enforcement{Enforce: Refuse, Refusals: 3, Gate: Warn, Where: "origin/main:se.toml"}) {
		t.Fatalf("enforcement at origin answers %+v, %v", got, err)
	}
	got, err = read(enforcementGit{})
	if err != nil || got != (Enforcement{Enforce: Off, Refusals: DefaultRefusals, Gate: Off, Where: "se.toml"}) {
		t.Fatalf("enforcement without origin's ref answers %+v, %v, and wants the working tree's", got, err)
	}
	for toml, want := range map[string]string{
		"[templates]\nenforce = \"strict\"\n": "templates: [templates] enforce = 'strict' in origin/main:se.toml is none of off, warn, refuse; set one of them (docs/templating.md)",
		"[templates]\nrefusals = 0\n":         "templates: [templates] refusals = 0 in origin/main:se.toml must be a whole number of at least 1",
		"templates = 1\n":                     "templates: [templates] in origin/main:se.toml must be a table",
	} {
		if _, err := read(enforcementGit{toml}); err == nil || err.Error() != want {
			t.Errorf("enforcement of %q answers %v, and wants %q", toml, err, want)
		}
	}
}

// A refusal is counted per session, under the template, the repository, the action and the issue
// (its number, or a new issue's title folded), in the session's file under the home.
func TestARefusalIsCountedForItsSessionAndIssue(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	t.Setenv("SE_SESSION", "session-a")
	ask := func(request string) Refusals {
		answer, err := Ask(context.Background(), "refusals", strings.NewReader(request))
		if err != nil {
			t.Fatalf("refusals answers %v", err)
		}
		return answer.(Refusals)
	}
	created := `{"template": "work", "repo": "Mb/SE", "action": "issue.create", "title": "  A  Title "`
	if got := ask(created + `}`); got != (Refusals{Key: "work|mb/se|issue.create|a title", Count: 0}) {
		t.Fatalf("an uncounted filing answers %+v", got)
	}
	ask(created + `, "count": true}`)
	if got := ask(created + `, "count": true}`); got.Count != 2 {
		t.Fatalf("a filing refused twice answers %+v", got)
	}
	if got := ask(`{"template": "work", "repo": "x/Y", "action": "issue.edit", "number": 7}`); got != (Refusals{Key: "work|x/y|issue.edit|#7", Count: 0}) {
		t.Fatalf("an edit answers %+v, and wants its own key", got)
	}
	t.Setenv("SE_SESSION", "session-b")
	if got := ask(created + `}`); got.Count != 0 {
		t.Fatalf("another session answers %+v, and wants its own count", got)
	}
}

// A filing's check reads the version the text as given records (Recorded), before the body's own
// findings, and a bare `scripts/…` path in another repository's issue is that repository's, which
// the rule dangling leaves alone (BareScripts false).
func TestAFilingsCheckReadsTheRecordedVersionAndAForeignRepositorysScripts(t *testing.T) {
	s.mu.Lock()
	s.root, s.repository, s.se = filepath.Join("..", ".."), SERepository, ""
	s.mu.Unlock()
	work := mustTemplate(t, "work")
	fields, _ := work.Example.Value("fields").(Object)
	body, err := RenderFields(work, fields)
	if err != nil {
		t.Fatal(err)
	}
	body = strings.Replace(body, "## Approach\n\n", "## Approach\n\nRun `scripts/no_such_script.py` first.\n", 1)
	// the text as an agent gave it: no recorded inputs, its marker at an older major version
	recorded := inputsPattern.ReplaceAllString(strings.Replace(body, " "+work.Version+" ", " 0.1.0 ", 1), "")
	check := func(request CheckRequest) Checked {
		data, _ := json.Marshal(request)
		answer, err := Ask(context.Background(), "check", strings.NewReader(string(data)))
		if err != nil {
			t.Fatalf("check answers %v", err)
		}
		return answer.(Checked)
	}
	rules := func(found []Finding) []string {
		var named []string
		for _, f := range found {
			named = append(named, f.Rule)
		}
		return named
	}
	foreign := false
	given := check(CheckRequest{Template: "work", Body: body, Recorded: &recorded, BareScripts: &foreign})
	if got := rules(given.Findings); len(got) == 0 || got[0] != versionRule || in("dangling", got) {
		t.Fatalf("the check of a body recorded at 0.1.0 in another repository finds %v, and wants the version first and no dangling", got)
	}
	if got := rules(check(CheckRequest{Template: "work", Body: body}).Findings); in(versionRule, got) || !in("dangling", got) {
		t.Fatalf("the check of SE's own body finds %v, and wants the dangling script and no version", got)
	}
}

// A filing renders the body it was given through its template again (render with a body): the
// document of the same fields, its sections in the template's order.
func TestRenderWritesAGivenBodyAgainThroughItsTemplate(t *testing.T) {
	s.mu.Lock()
	s.root, s.repository, s.se = filepath.Join("..", ".."), SERepository, ""
	s.mu.Unlock()
	work := mustTemplate(t, "work")
	fields, _ := work.Example.Value("fields").(Object)
	rendered, err := RenderFields(work, fields)
	if err != nil {
		t.Fatal(err)
	}
	given := strings.Replace(rendered, "## Goal\n", "## goal\n", 1) // a heading as an agent wrote it
	request, _ := json.Marshal(RenderRequest{Address: Address{Template: "work"}, Body: &given})
	answer, err := Ask(context.Background(), "render", strings.NewReader(string(request)))
	if err != nil {
		t.Fatalf("render of a body answers %v", err)
	}
	if got := answer.(Rendered).Document; got != rendered {
		t.Fatalf("render of a body answers\n%s\nand wants\n%s", got, rendered)
	}
}

const noteTemplate = `---
name: note
version: 1.0.0
kind: document
tags: ["test"]
reader: owner
says: "A note: its risks."
applies:
  actions: ["file.write"]
  paths: ["notes/*.md"]
rules:
  required: refuse
fields:
  - name: risks
    kind: list
    required: true
---

## Risks

<!-- risks: One item per risk, or None. -->
`

// filesGit is a checkout at root whose merge base with the ref is known, nothing committed since,
// and the working tree's untracked files as given; every other command fails.
type filesGit struct {
	root      string
	untracked []string
}

func (g filesGit) Run(_ context.Context, cmd git.Command) (string, error) {
	args := cmd.Args
	if len(args) > 1 && args[0] == "-C" {
		args = args[2:]
	}
	switch {
	case len(args) == 3 && args[0] == "merge-base" && args[1] == "origin/main":
		return "0123\n", nil
	case len(args) == 2 && args[0] == "rev-parse" && args[1] == "--show-toplevel":
		return g.root + "\n", nil
	case len(args) > 0 && args[0] == "diff":
		return "", nil
	case len(args) > 0 && args[0] == "status":
		listed := ""
		for _, name := range g.untracked {
			listed += "?? " + name + "\x00"
		}
		return listed, nil
	}
	return "", &git.Error{Command: cmd, Code: 128, Stderr: "fatal: unknown revision\n", Err: os.ErrInvalid}
}

// A file a template claims is checked against it, as given or as changed since a ref: off its
// template it refuses, naming the file, the template and the finding; on it, it passes; a ref with
// no merge base is answered as such, for the caller to refuse or let pass (scripts/se_templates.py
// check-files, work_tickets.py push and stop-check).
func TestAClaimedFileIsCheckedAgainstTheTemplateThatClaimsIt(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{"templates/note.md": noteTemplate,
		"notes/off.md": "---\nderived_from: {template: note, version: \"1.0.0\"}\n---\n\n# A note\n\n## Risks\n\n",
		"notes/on.md":  "---\nderived_from: {template: note, version: \"1.0.0\"}\n---\n\n# A note\n\n## Risks\n\n- The scan misses a tool.\n",
		"other.md":     "free text\n"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	s.mu.Lock()
	s.root, s.repository, s.se = root, ProjectRepository, se
	s.mu.Unlock()
	t.Cleanup(func() {
		s.mu.Lock()
		s.root, s.repository, s.se = filepath.Join("..", ".."), SERepository, ""
		s.mu.Unlock()
	})
	ask := func(g filesGit, req FilesRequest) FilesChecked {
		defer git.Use(g)()
		req.SE = se
		data, _ := json.Marshal(req)
		answer, err := Ask(context.Background(), "files", strings.NewReader(string(data)))
		if err != nil {
			t.Fatalf("files answers %v", err)
		}
		return answer.(FilesChecked)
	}
	given := ask(filesGit{root: root}, FilesRequest{Paths: []string{filepath.Join(root, "notes", "off.md"), filepath.Join(root, "other.md")}})
	if given.Code != 1 || !given.Carried || len(given.Lines) != 2 || !strings.HasPrefix(given.Lines[0], "notes/off.md (note): Risks: empty") ||
		!strings.HasPrefix(given.Lines[1], "The empty template of each: ") || !strings.HasSuffix(given.Lines[1], "--templates "+filepath.Join(root, "templates")) {
		t.Fatalf("files of a note off its template answers %+v", given)
	}
	passing := ask(filesGit{root: root}, FilesRequest{Paths: []string{filepath.Join(root, "notes", "on.md")}})
	if passing.Code != 0 || strings.Join(passing.Lines, "\n") != CheckFiles+": 1 claimed file passes its template" {
		t.Fatalf("files of a note on its template answers %+v", passing)
	}
	changed := ask(filesGit{root: root, untracked: []string{"notes/off.md", "other.md"}}, FilesRequest{Changed: "origin/main"})
	if changed.Code != 1 || len(changed.Lines) != 2 || !strings.HasPrefix(changed.Lines[0], "notes/off.md (note): Risks") {
		t.Fatalf("files changed since origin/main answers %+v", changed)
	}
	unbased := ask(filesGit{root: root}, FilesRequest{Changed: "origin/other"})
	if !strings.Contains(unbased.Unbased, "--changed origin/other: no merge base with HEAD") || len(unbased.Lines) != 0 {
		t.Fatalf("files changed since a ref without a merge base answers %+v", unbased)
	}
}

// The shell reader splits a command as the Python original did (testdata/shell.json, recorded from
// scripts/version_control.py `shell_parts` and `unprefixed` at the port): each part's words, its
// stdin, its words without prefixes, and a command it cannot split.
func TestTheShellReaderSplitsACommandAsThePythonOriginalDid(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "shell.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Cases []struct {
			Command    string `json:"command"`
			PowerShell bool   `json:"powershell"`
			Error      string `json:"error"`
			Parts      []struct {
				Words      []string `json:"words"`
				Stdin      []string `json:"stdin"`
				Unprefixed []string `json:"unprefixed"`
			} `json:"parts"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases.Cases {
		parts, err := ShellParts(c.Command, c.PowerShell)
		if c.Error != "" {
			if err == nil || !errors.Is(err, ErrShell) {
				t.Errorf("%q: answers %v, %v, and wants the reader's refusal %q", c.Command, parts, err, c.Error)
			}
			continue
		}
		if err != nil || len(parts) != len(c.Parts) {
			t.Errorf("%q: answers %d parts, %v, and wants %d", c.Command, len(parts), err, len(c.Parts))
			continue
		}
		for i, want := range c.Parts {
			got := parts[i]
			stdin := []string(nil)
			if got.Stdin.Kind != "" {
				stdin = []string{got.Stdin.Kind, got.Stdin.Value}
			}
			if fmt.Sprintf("%q %q %q", got.Words, stdin, Unprefixed(got.Words)) != fmt.Sprintf("%q %q %q", want.Words, want.Stdin, want.Unprefixed) {
				t.Errorf("%q part %d: answers %q %q %q, and wants %q %q %q", c.Command, i, got.Words, stdin, Unprefixed(got.Words), want.Words, want.Stdin, want.Unprefixed)
			}
		}
	}
}
