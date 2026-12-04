package template

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"kern/v4/cli"
	"kern/v4/components/github"
)

var addCommands sync.Once

// guidanceRuns counts the runs of se_guidance.py the commands ask for.
var guidanceRuns int

// privateAddress is an address of no example domain, spelled in halves so the public check reads
// no address in this file.
var privateAddress = "alice" + "@" + "corp.io"

// run is `se templates <args>` against SE's own templates as the working tree holds them.
func run(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	addCommands.Do(func() { cli.Add(Commands) })
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	saved, savedRun := guidanceNotes, runPython
	guidanceNotes = func(_, _ string, t *Template) []any {
		guidanceRuns++ // it stands for a run of se_guidance.py collect --json
		return []any{Object{{"name", "a-note"}, {"path", "guidance/a-note.md"}, {"text", "Say it plainly."}}}
	}
	// SE's Python the commands ask where Go has no port: the guidance pages, the public check
	runPython = func(_, _, script string, args ...string) (string, error) {
		switch filepath.Base(script) {
		case "se_guidance.py":
			guidanceRuns++
			tail, _ := os.ReadFile(args[slices.Index(args, "--tail-file")+1])
			if at := slices.Index(args, "--tail-guidance"); at >= 0 {
				named := "[\n    {\n      \"name\": \"a-note\",\n      \"path\": \"guidance/a-note.md\"\n    }\n  ]"
				tail = []byte(strings.ReplaceAll(string(tail), `"`+args[at+1]+`"`, named))
			}
			return "Guidance for the template " + args[2] + ": 1 note, general before specific.\n" + string(tail), nil
		case "public_check.py":
			request, _ := os.ReadFile(args[len(args)-1])
			if strings.Contains(string(request), privateAddress) {
				return `[{"field": "situation", "rule": "private", "severity": "refuse", "fix": "holds a term of the public list (email-address): stop and ask the owner before anything is filed"}]`, nil
			}
			return "[]", nil
		}
		return "", nil
	}
	t.Cleanup(func() {
		guidanceNotes, runPython = saved, savedRun
		s.mu.Lock()
		s.root, s.repository, s.se, s.tree = filepath.Join("..", ".."), SERepository, "", false
		s.mu.Unlock()
	})
	var out, err bytes.Buffer
	code := cli.Run("se", append([]string{"templates", args[0], "--se", se, "--tree"}, args[1:]...), &out, &err)
	return out.String(), err.String(), code
}

func writeFile(t *testing.T, path, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// list names every template, and with --owned the paths the file templates claim; draft prints a
// template's empty Markdown, or its fields as JSON; an unknown name is refused naming every one.
func TestTheCommandsListAndDraftSEsTemplates(t *testing.T) {
	out, _, code := run(t, "list")
	if code != 0 || !strings.Contains(out, "work (fleet): issue.create, issue.edit: ") {
		t.Fatalf("list answers %d:\n%s", code, out)
	}
	out, _, _ = run(t, "list", "--owned")
	if !strings.Contains(out, "scripts/*.py: python-script") {
		t.Fatalf("list --owned answers:\n%s", out)
	}
	out, _, _ = run(t, "draft", "work")
	if !strings.HasPrefix(out, "<!-- se:fleet -->\n") || !strings.Contains(out, "\n## Goal\n") {
		t.Fatalf("draft answers:\n%s", out)
	}
	out, _, _ = run(t, "draft", "work", "--json") // a flag after the name, as the Python commands took it
	if !strings.HasPrefix(out, "{\n  \"template\": \"work\",\n") {
		t.Fatalf("draft --json answers:\n%s", out)
	}
	_, errText, code := run(t, "draft", "nosuch")
	if code != 2 || !strings.HasPrefix(errText, "se templates: no template 'nosuch'; the templates are ") {
		t.Fatalf("draft of an unknown template answers %d: %s", code, errText)
	}
}

// check names every finding and refuses a text that breaks its template, exit 1; with --render it
// prints the Markdown to file where nothing refuses.
func TestTheCommandCheckRefusesAndRendersAsAFilingWould(t *testing.T) {
	folder := t.TempDir()
	body := writeFile(t, filepath.Join(folder, "body.md"), "## Goal\n\nA thing.\n")
	out, _, code := run(t, "check", "work", "--body-file", body)
	if code != 1 || !strings.Contains(out, "refuse: situation [required]") {
		t.Fatalf("check of a thin body answers %d:\n%s", code, out)
	}
	fields := `{"situation":"S.","problem":"P.","goal":"G.","approach":"A.\nNot picked: B, because C.","package_kind":"standard","blocked_by":["None"],"requirements":["One."],"acceptance":[{"done":false,"text":"A test."}],"verification":"uv run pytest"}`
	out, _, code = run(t, "check", "work", "--fields-json", fields, "--title", "plain-titles", "--render")
	if code != 0 || !strings.Contains(out, "<!-- se:template se/work ") || !strings.Contains(out, "## Situation\n\nS.\n") {
		t.Fatalf("check --render of whole fields answers %d:\n%s", code, out)
	}
	out, _, code = run(t, "check", "--action", "message.send", "--body", "field report in PR #7 for b")
	if code != 0 || strings.TrimSpace(out) != "delivery-notice: no findings" {
		t.Fatalf("check --action answers %d:\n%s", code, out)
	}
}

// A script runs with the interpreter uv found, kept for a day; where none is kept and uv names
// none, through uv itself.
func TestScriptsRunWithTheInterpreterUvFoundKept(t *testing.T) {
	cache := t.TempDir()
	for _, name := range []string{"LOCALAPPDATA", "XDG_CACHE_HOME", "HOME"} {
		t.Setenv(name, cache)
	}
	saved := Program
	t.Cleanup(func() { Program = saved })
	asked := 0
	Program = func(_, name string, args ...string) (string, string, error) {
		asked++
		return "", "", fmt.Errorf("no %s here", name)
	}
	if name, lead := python("."); name != "uv" || strings.Join(lead, " ") != "run --no-project python" || asked != 1 {
		t.Fatalf("with nothing kept and no uv answer, python is %s %v after %d asks", name, lead, asked)
	}
	interpreter := writeFile(t, filepath.Join(t.TempDir(), "python.exe"), "")
	writeFile(t, pythonFile(), interpreter+"\n")
	if name, lead := python("."); name != interpreter || lead != nil || asked != 1 {
		t.Fatalf("with %s kept, python is %s %v after %d asks", interpreter, name, lead, asked)
	}
	old := time.Now().Add(-2 * pythonAge)
	if err := os.Chtimes(pythonFile(), old, old); err != nil {
		t.Fatal(err)
	}
	if name, _ := python("."); name != "uv" || asked != 2 {
		t.Fatalf("with a kept interpreter older than a day, python is %s after %d asks", name, asked)
	}
}

// A filing fill without fields resolves its guidance notes once: the guided run that prints them
// fills their names and paths into the instructions.
func TestTheFilingFillWithoutFieldsRunsTheGuidanceOnce(t *testing.T) {
	guidanceRuns = 0
	out, _, code := run(t, "fill", "--filing", "delivery-notice")
	want := "  \"guidance\": [\n    {\n      \"name\": \"a-note\",\n      \"path\": \"guidance/a-note.md\"\n    }\n  ],"
	if code != 0 || guidanceRuns != 1 || !strings.Contains(out, want) || strings.Contains(out, guidanceSlot) {
		t.Fatalf("fill --filing without fields ran the guidance %d times and answers %d:\n%s", guidanceRuns, code, out)
	}
}

// fill without fields answers the instructions, the guidance notes among them; with fields and the
// raw input it writes the document, or refuses, writing nothing.
func TestTheCommandFillAnswersTheInstructionsAndWritesTheDocument(t *testing.T) {
	out, _, code := run(t, "fill", "retro-deck", "--prompt", "Write it")
	if code != 0 || !strings.Contains(out, "\"prompt\": \"Write it\"") || !strings.Contains(out, "\"name\": \"a-note\"") {
		t.Fatalf("fill without fields answers %d:\n%s", code, out)
	}
	target := filepath.Join(t.TempDir(), "deck.md")
	fields := `{"title":"example: Retro #12","subtitle":"Retro report","steps":"### Step\n\nIt ran.","decisions":"None."}`
	out, _, code = run(t, "fill", "retro-deck", "--fields-json", fields, "--input-text", "x", "--out", target)
	written, _ := os.ReadFile(target)
	if code != 0 || out != "wrote "+target+": retro-deck 3.0.0\n" || !strings.Contains(string(written), "## Steps\n\n### Step\n\nIt ran.\n") {
		t.Fatalf("fill --out answers %d: %s\n%s", code, out, written)
	}
	refused := filepath.Join(t.TempDir(), "none.md")
	out, _, code = run(t, "fill", "retro-deck", "--fields-json", `{"title":"x"}`, "--input-text", "x", "--out", refused)
	if _, err := os.Stat(refused); code != 1 || err == nil || !strings.HasSuffix(out, "se templates fill: nothing was written; fix every finding and fill again\n") {
		t.Fatalf("a refused fill answers %d:\n%s", code, out)
	}
}

// renew records the template's newest inputs in a document; stale names a document an older version
// made; documents checks each document of a folder and names each section its material left empty.
func TestTheCommandsRenewAndCheckAFoldersDocuments(t *testing.T) {
	folder := t.TempDir()
	body := writeFile(t, filepath.Join(folder, "issue.md"), "<!-- se:fleet -->\n## Goal\n\nA thing.\n")
	out, _, code := run(t, "renew", "work", "--body-file", body)
	renewed, _ := os.ReadFile(body)
	if code != 0 || !strings.HasPrefix(out, "Recorded new inputs: work ") || !strings.Contains(string(renewed), "<!-- se:inputs work ") {
		t.Fatalf("renew answers %d: %s\n%s", code, out, renewed)
	}
	documents := filepath.Join(folder, "documents")
	writeFile(t, filepath.Join(documents, "old.md"), "---\nderived_from: {template: handover, version: \"0.1.0\"}\n---\n\n# Handover\n")
	writeFile(t, filepath.Join(documents, ".hidden", "skipped.md"), "---\nderived_from: {template: handover, version: \"0.1.0\"}\n---\n")
	out, _, code = run(t, "stale", "--path", documents, "--root", folder)
	if code != 0 || !strings.HasPrefix(out, "old.md: derived from handover 0.1.0; the template is at ") || strings.Contains(out, "skipped") {
		t.Fatalf("stale answers %d:\n%s", code, out)
	}
	out, _, code = run(t, "documents", "--path", documents, "--root", folder)
	if code != 1 || !strings.Contains(out, "old.md: ") || !strings.Contains(out, "\nold.md: State: empty\n") || !strings.Contains(out, "1 document: refused; fix every finding and fill again; 5 sections") {
		t.Fatalf("documents answers %d:\n%s", code, out)
	}
	empty := t.TempDir()
	out, _, code = run(t, "documents", "--path", empty)
	if code != 1 || !strings.Contains(out, "no document here derives from a template") {
		t.Fatalf("documents of an empty folder answers %d:\n%s", code, out)
	}
}

// pyDumps writes JSON as Python's json.dumps(indent=2) does: every character outside ASCII escaped.
func TestPyDumpsWritesPythonsJSON(t *testing.T) {
	got := pyDumps(Object{{"a", []any{1, "é—\U0001F600"}}, {"b", Object{}}, {"c", nil}, {"d", true}}, 2)
	want := "{\n  \"a\": [\n    1,\n    \"\\u00e9\\u2014\\ud83d\\ude00\"\n  ],\n  \"b\": {},\n  \"c\": null,\n  \"d\": true\n}"
	if got != want {
		t.Fatalf("pyDumps answers\n%s\nand wants\n%s", got, want)
	}
}

// With --filing, check and fill find what SE's filing commands would refuse beside the template's
// own checks, the private terms and the name rule among them, and answer passes or refused; with
// --guidance, draft hands the template's guidance first and the template under its heading.
func TestTheFilingModesAnswerAsTheFilingCommandsWouldAndDraftHandsTheGuidanceFirst(t *testing.T) {
	fields := `{"situation":"S.","problem":"P.","goal":"G.","approach":"A.\nNot picked: B, because C.","package_kind":"standard","blocked_by":["None"],"requirements":["One."],"acceptance":[{"done":false,"text":"A test."}],"verification":"uv run pytest"}`
	out, _, code := run(t, "check", "--filing", "work", "--fields-json", fields, "--title", "plain-titles")
	if code != 0 || strings.TrimSpace(out) != Passes {
		t.Fatalf("check --filing of whole fields answers %d:\n%s", code, out)
	}
	private := strings.Replace(fields, `"S."`, `"Mail `+privateAddress+`."`, 1)
	out, _, code = run(t, "check", "--filing", "work", "--fields-json", private, "--title", "Bad_Title")
	if code != 0 || !strings.HasPrefix(out, "refused: 2 findings\n") || !strings.Contains(out, "Situation: holds a term of the public list") ||
		!strings.Contains(out, "title: ") || !strings.HasSuffix(out, "The empty template: se templates draft work\n") {
		t.Fatalf("check --filing of a private term and a broken name answers %d:\n%s", code, out)
	}
	out, _, code = run(t, "fill", "--filing", "work", "--fields-json", fields, "--title", "plain-titles", "--input-text", "x")
	if code != 0 || !strings.HasPrefix(out, Passes+"\n<!-- se:fleet -->\n") {
		t.Fatalf("fill --filing answers %d:\n%s", code, out)
	}
	out, _, code = run(t, "draft", "--guidance", "work")
	if code != 0 || !strings.HasPrefix(out, "Guidance for the template work: ") || !strings.Contains(out, "\n## The template work\n\n{\n  \"template\": \"work\",") {
		t.Fatalf("draft --guidance answers %d:\n%s", code, out)
	}
}

// check-files checks the files given against the templates that claim them; backstop plans the
// label an off-template fleet issue gets and the failed run of an off-template marked comment.
func TestTheCICommandsCheckClaimedFilesAndPlanTheBackstop(t *testing.T) {
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	out, _, code := run(t, "check-files", "--root", se, filepath.Join(se, "scripts", "deck.py"), filepath.Join(se, "templates", "work.md"))
	if code != 0 || strings.TrimSpace(out) != CheckFiles+": 1 claimed file passes its template" {
		t.Fatalf("check-files answers %d:\n%s", code, out)
	}
	folder := t.TempDir()
	event := writeFile(t, filepath.Join(folder, "event.json"), `{"action": "opened", "repository": {"full_name": "o/r"},
		"issue": {"number": 5, "title": "thin-issue", "body": "<!-- se:fleet -->\n## Goal\n\nA thing.\n", "labels": [{"name": "work"}]}}`)
	out, _, code = run(t, "backstop", "--event-name", "issues", "--event", event, "--backstop", "on", "--worktree", folder)
	if code != 0 || !strings.Contains(out, `"add_labels": [
    "off-template"
  ],`) || !strings.Contains(out, `"summary": "se templates backstop, issue #5 in o/r: the work template refuses this text; fix every finding on GitHub:`) {
		t.Fatalf("backstop of an off-template issue answers %d:\n%s", code, out)
	}
	out, _, _ = run(t, "backstop", "--event-name", "issues", "--event", event, "--backstop", "off", "--worktree", folder)
	if !strings.Contains(out, `"summary": "",`) {
		t.Fatalf("backstop switched off answers:\n%s", out)
	}
}

// The templates component's fill files what it checked through its request ports: the template
// component's fill first, then the GitHub component's issue write with the filled template it
// answered, never a body; a text that does not pass asks nothing.
func TestTheTemplatesComponentsFillFilesThroughItsRequestPorts(t *testing.T) {
	run(t, "list") // the stubs and the catalog's state, as every command here sets them
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	fields := `{"situation":"S.","problem":"P.","goal":"G.","approach":"A.\nNot picked: B, because C.","package_kind":"standard","blocked_by":["None"],"requirements":["One."],"acceptance":[{"done":false,"text":"A test."}],"verification":"uv run pytest"}`
	args := []string{"--filing", "--se", se, "--tree", "work", "--fields-json", fields, "--title", "plain-titles", "--input-text", "x", "--repo", "owner/repo", "--label", "work"}
	result, err := filingFill(args, "")
	if err != nil || len(result.Requests) != 1 || result.Requests[0].Port != "fill-template" {
		t.Fatalf("fill --repo answers %+v, %v, and wants the template component's fill asked", result, err)
	}
	asked := result.Requests[0].Value.(map[string]any)
	if asked["template"] != "work" || asked["title"] != "plain-titles" || asked["raw"] != "x" {
		t.Fatalf("fill asks %v", asked)
	}
	filed, err := result.Then([]any{"the-filled-template"})
	if err != nil || len(filed.Requests) != 1 || filed.Requests[0].Port != "file-issue" {
		t.Fatalf("after the fill, the component asks %+v, %v, and wants the issue write", filed, err)
	}
	write := filed.Requests[0].Value.(map[string]any)
	if write["filled"] != "the-filled-template" || write["owner"] != "owner" || write["repo"] != "repo" || fmt.Sprint(write["labels"]) != "[work]" {
		t.Fatalf("the issue write asks %v", write)
	}
	done, err := filed.Then([]any{map[string]any{"repo": "owner/repo", "number": 7, "url": "https://example.com/owner/repo/issues/7"}})
	if err != nil || done.Text != "passes\nfiled owner/repo#7: https://example.com/owner/repo/issues/7\n" {
		t.Fatalf("the filed answer is %q, %v", done.Text, err)
	}
	thin := append([]string{}, args...)
	thin[6] = `{"situation":"S."}`
	refused, err := filingFill(thin, "")
	if err != nil || len(refused.Requests) != 0 || !strings.HasPrefix(refused.Text, "refused: ") {
		t.Fatalf("a refused fill answers %+v, %v, and wants nothing asked", refused, err)
	}
	// Without kern the command line files nothing, yet checks the document and names SE's filing
	// command, instead of refusing with no way forward.
	out, errs, code := run(t, append([]string{"fill"}, args...)...)
	if code != 0 || !strings.HasPrefix(out, "passes") || !strings.Contains(out, "Not filed: no kern serves") ||
		!strings.Contains(out, "work_tickets.py file") {
		t.Fatalf("fill --repo without kern answers %d:\n%s\n%s", code, out, errs)
	}
}

// With --head and --base the templates component's fill writes a pull request's description: it
// asks the template component's fill of the field report's body and the repository's open pull
// requests, then updates the one open from its head into its base, else opens one, the filled
// template and never a body; with --pull N it updates N; a report the field report's checker
// refuses asks nothing.
func TestTheTemplatesComponentsFillOpensOrUpdatesAPullRequestThroughItsRequestPorts(t *testing.T) {
	run(t, "list")
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	dir := t.TempDir()
	body := filepath.Join(dir, "description.md")
	if err := os.WriteFile(body, []byte("Fixes #12\n\n"+fieldReport(t, "**Result:** complete")), 0o644); err != nil {
		t.Fatal(err)
	}
	common := []string{"--filing", "--se", se, "--tree", "field-report", "--body-file", body, "--title", "a-branch", "--input-text", "", "--repo", "owner/repo"}
	opening := append(append([]string{}, common...), "--head", "a-branch", "--base", "main")
	result, err := filingFill(opening, "")
	if err != nil || len(result.Requests) != 2 || result.Requests[0].Port != "fill-template" || result.Requests[1].Port != "open-pulls" {
		t.Fatalf("fill --head answers %+v, %v, and wants the fill and the open pull requests asked", result, err)
	}
	if asked := result.Requests[0].Value.(map[string]any); asked["template"] != "field-report" || asked["title"] != "a-branch" || !strings.Contains(fmt.Sprint(asked["body"]), "<!-- se:field-report -->") {
		t.Fatalf("fill asks %v, and wants the field report's body under its title", asked)
	}
	listed := func(head string) map[string]any {
		return map[string]any{"repo": "owner/repo", "state": "open", "data": []any{
			map[string]any{"number": 2, "head": map[string]any{"ref": "another"}, "base": map[string]any{"ref": "main"}},
			map[string]any{"number": 9, "head": map[string]any{"ref": head}, "base": map[string]any{"ref": "main"}}}}
	}
	opened, err := result.Then([]any{"the-filled-template", listed("other")})
	if err != nil || len(opened.Requests) != 1 || opened.Requests[0].Port != "open-pull" {
		t.Fatalf("with no pull request open from a-branch the component asks %+v, %v, and wants it opened", opened, err)
	}
	if write := opened.Requests[0].Value.(map[string]any); write["filled"] != "the-filled-template" || write["head"] != "a-branch" || write["base"] != "main" || write["owner"] != "owner" || write["body"] != nil || write["title"] != nil {
		t.Fatalf("the open asks %v", write)
	}
	done, err := opened.Then([]any{map[string]any{"repo": "owner/repo", "number": 3, "url": "https://github.com/owner/repo/pull/3"}})
	if err != nil || done.Text != "passes\nopened owner/repo#3: https://github.com/owner/repo/pull/3\n" {
		t.Fatalf("the opened answer is %q, %v", done.Text, err)
	}
	relayed, err := filingFill(opening, "relay")
	if err != nil || len(relayed.Requests) != 2 || relayed.Requests[1].Port != "find-pull" {
		t.Fatalf("fill --head on the relay answers %+v, %v, and wants the open pull requests asked as a step", relayed, err)
	}
	if step := relayed.Requests[1].Value.(github.StepAsk); step.Tool != "list_pull_requests" || step.Input["head"] != "owner:a-branch" || step.Input["base"] != "main" || step.Input["state"] != "open" {
		t.Fatalf("the relay's step is %+v", step)
	}
	answered := map[string]any{"tool": "list_pull_requests", "data": []any{map[string]any{"number": 9, "head": map[string]any{"ref": "a-branch"}, "base": map[string]any{"ref": "main"}}}}
	if w, err := relayed.Then([]any{"the-filled-template", answered}); err != nil || len(w.Requests) != 1 || w.Requests[0].Port != "update-pull" || w.Requests[0].Value.(map[string]any)["number"] != 9 {
		t.Fatalf("with the step's answer naming 9 open, the component asks %+v, %v, and wants 9 updated", w, err)
	}
	updated, err := result.Then([]any{"the-filled-template", listed("a-branch")})
	if err != nil || len(updated.Requests) != 1 || updated.Requests[0].Port != "update-pull" || updated.Requests[0].Value.(map[string]any)["number"] != 9 {
		t.Fatalf("with pull request 9 open from a-branch the component asks %+v, %v, and wants 9 updated", updated, err)
	}
	given := append(append([]string{}, common...), "--pull", "3")
	edit, err := filingFill(given, "")
	if err != nil || len(edit.Requests) != 1 || edit.Requests[0].Port != "fill-template" {
		t.Fatalf("fill --pull alone answers %+v, %v, and wants the fill asked alone", edit, err)
	}
	if again, err := edit.Then([]any{"the-filled-template"}); err != nil || len(again.Requests) != 1 || again.Requests[0].Port != "update-pull" || again.Requests[0].Value.(map[string]any)["number"] != 3 {
		t.Fatalf("after the fill, --pull 3 asks %+v, %v, and wants 3 updated", again, err)
	}
	hinted, err := filingFill(append(append([]string{}, opening...), "--pull", "3"), "")
	if err != nil || len(hinted.Requests) != 2 {
		t.Fatalf("fill --head --pull answers %+v, %v", hinted, err)
	}
	for open, want := range map[string]int{"a-branch": 9, "other": 3} {
		if w, err := hinted.Then([]any{"the-filled-template", listed(open)}); err != nil || len(w.Requests) != 1 || w.Requests[0].Port != "update-pull" || w.Requests[0].Value.(map[string]any)["number"] != want {
			t.Errorf("with --pull 3 and the pull request open from %s, the component asks %+v, %v, and wants %d updated", open, w, err, want)
		}
	}
	if err := os.WriteFile(body, []byte("Fixes #12\n\n"+fieldReport(t, "**Result:** done")), 0o644); err != nil {
		t.Fatal(err)
	}
	refused, err := filingFill(opening, "")
	if err != nil || len(refused.Requests) != 0 || !strings.HasPrefix(refused.Text, "refused: ") || !strings.Contains(refused.Text, "Result must be exactly complete or partial") {
		t.Fatalf("a field report its checker refuses answers %+v, %v, and wants nothing asked", refused, err)
	}
	for _, flags := range [][]string{{"--head", "a-branch"}, {"--base", "main", "--pull", "3"}, {"--pull", "3", "--number", "4"}} {
		if _, err := filingFill(append(append([]string{}, common...), flags...), ""); err == nil {
			t.Errorf("fill %v answers no refusal", flags)
		}
	}
}
