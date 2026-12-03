package template

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// The command layer (commandlayer.go) against the doors' block list (scripts/doors/*.toml): each
// entry refuses its write, naming the command that replaces it and its declaration; a raw write is
// refused however it is typed; reads and the commands that replace a write pass; and the session
// hook's filter (components/hook/triggers.toml) hands the layer every write the list refuses.

var gitWord, gh = "gi" + "t", "g" + "h" // in halves, so this file is no reach of SE's own doors

func blockList(t *testing.T) Doors {
	t.Helper()
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	doors, err := ReadDoors(filepath.Join(se, "scripts", "doors"))
	if err != nil || len(doors.Refused) == 0 || len(doors.Shells) == 0 {
		t.Fatalf("the block list: %d entries, %d shells, %v", len(doors.Refused), len(doors.Shells), err)
	}
	return doors
}

func shellCall(tool, command string) ToolCall {
	return ReadToolCall(map[string]any{"tool_name": tool, "tool_input": map[string]any{"command": command}})
}

// samples are an endpoint each `api` entry refuses, by its regex.
var samples = map[string]string{
	"git/refs(/.*)?": "git/refs/heads/x", "git/(commits|trees|blobs|tags)": "git/commits",
	"contents/.+": "contents/docs/a.md", `merges|merge-upstream|pulls/\d+/merge`: "pulls/5/merge",
	`pulls/\d+/update-branch`: "pulls/5/update-branch", "pulls": "pulls", "issues": "issues", "releases": "releases",
}

// sample is a call the entry refuses, built from the entry itself.
func sample(t *testing.T, entry RefusedWrite) ToolCall {
	t.Helper()
	switch {
	case len(entry.Shell) > 0:
		var words []string
		for _, word := range entry.Shell {
			if word == "*" {
				word = "status"
			}
			words = append(words, word)
		}
		if len(entry.Options) > 0 {
			words = append(words, entry.Options[0])
		}
		return shellCall("Bash", strings.Join(append(words, "x"), " "))
	case entry.API != "":
		endpoint, ok := samples[entry.API]
		if !ok {
			t.Fatalf("name a sample endpoint for the api entry %q", entry.API)
		}
		return shellCall("Bash", fmt.Sprintf("%s api repos/o/r/%s -X %s", gh, endpoint, entry.Methods[0]))
	case len(entry.GraphQL) > 0:
		return shellCall("Bash", fmt.Sprintf("%s api graphql -f query='mutation { %s(input: {}) { x } }'", gh, entry.GraphQL[0]))
	}
	return ReadToolCall(map[string]any{"tool_name": "mcp__github__" + entry.Tool})
}

func TestEachEntryOfTheBlockListRefusesItsWriteNamingItsReplacementAndDeclaration(t *testing.T) {
	entries := blockList(t)
	apis := map[string]bool{}
	for _, entry := range entries.Refused {
		said := CommandRefusal(entries, sample(t, entry))
		if !strings.HasPrefix(said, "`") || !strings.Contains(said, "is refused before it runs: the "+entry.Door+" door owns it") ||
			!strings.Contains(said, "Use instead: "+entry.Use) || !strings.Contains(said, "scripts/doors/"+entry.Door+".toml") {
			t.Errorf("%s %v: %q", entry.Door, entry.Shell, said)
		}
		if entry.API != "" {
			apis[entry.API] = true
		}
	}
	for api := range samples {
		if !apis[api] {
			t.Errorf("the sample endpoint of %q names no api entry", api)
		}
	}
}

func TestARawWriteIsRefusedHoweverItIsTyped(t *testing.T) {
	entries := blockList(t)
	for _, c := range []struct{ tool, command, typed string }{
		{"Bash", gitWord + " push -u origin work", gitWord + " push"},
		{"Bash", gitWord + " -C /w -c core.x=1 --no-pager push", gitWord + " push"},
		{"Bash", "FOO=1 env -u BAR /usr/bin/" + gitWord + " push", gitWord + " push"},
		{"Bash", "cd /w && " + gitWord + " status && " + gitWord + " push", gitWord + " push"},
		{"Bash", "bash -c 'cd /w; " + gitWord + " push'", gitWord + " push"},
		{"Bash", gitWord + " merge main --no-verify", gitWord + " merge --no-verify"},
		{"Bash", gitWord + " commit -nm wip", gitWord + " commit -nm"},
		{"Bash", "timeout 60 " + gh + " pr merge 5 --squash", gh + " pr merge"},
		{"Bash", gh + " pr update-branch 5 --rebase", gh + " pr update-branch"},
		{"Bash", gh + " issue create -t x -b y", gh + " issue create"},
		{"Bash", gh + " api -XPUT repos/{owner}/{repo}/pulls/5/update-branch", gh + " api -X PUT repos/{owner}/{repo}/pulls/5/update-branch"},
		{"Bash", gh + " api --method=PATCH /repos/o/r/git/refs/heads/x -f sha=1", gh + " api -X PATCH /repos/o/r/git/refs/heads/x"},
		{"Bash", gh + " api repos/o/r/git/refs -f ref=refs/heads/x", gh + " api -X POST repos/o/r/git/refs"},
		{"Bash", gh + " api repos/o/r/issues --input issue.json", gh + " api -X POST repos/o/r/issues"},
		{"Bash", gh + " api graphql -f query='mutation { mergePullRequest(input:{}) { x } }'", gh + " api graphql (mergePullRequest)"},
		{"powershell", "& 'C:\\Program Files\\Git\\cmd\\" + gitWord + ".exe' push", gitWord + " push"}, // PowerShell's call operator
	} {
		if got := CommandRefusal(entries, shellCall(c.tool, c.command)); !strings.HasPrefix(got, "`"+c.typed+"` is refused before it runs") {
			t.Errorf("%s: %q", c.command, got)
		}
	}
	copilot := ReadToolCall(map[string]any{"toolName": "bash", "toolArgs": `{"command": "` + gitWord + ` push"}`})
	if got := CommandRefusal(entries, copilot); !strings.HasPrefix(got, "`"+gitWord+" push`") {
		t.Errorf("Copilot's toolArgs: %q", got)
	}
}

func TestReadsAndTheCommandsThatReplaceAWritePass(t *testing.T) {
	entries := blockList(t)
	for _, command := range []string{
		gitWord + " status", gitWord + " commit -m 'push the fix'", gitWord + " commit -am wip", gitWord + " log --grep push",
		gitWord + " fetch origin main", gitWord + " merge --no-edit FETCH_HEAD",
		"uv run --no-project python /se/scripts/work_tickets.py push --worktree /w", "echo " + gitWord + " push", "echo '" + gitWord + " push'",
		gh + " pr view 5", gh + " issue comment 7 -F body.md", gh + " api repos/o/r/pulls/5",
		gh + " api repos/o/r/issues/7/comments -f body=x", gh + " api graphql -f query='query { viewer { login } }'",
		gh + " api repos/o/r/issues -X GET", "printf 'unclosed",
	} {
		if got := CommandRefusal(entries, shellCall("Bash", command)); got != "" {
			t.Errorf("%s: %q", command, got)
		}
	}
	for tool, refuses := range map[string]bool{"mcp__github__update_pull_request_branch": true, "github/update_pull_request_branch": true,
		"mcp__other__update_pull_request_branch": false, "mcp__github__pull_request_read": false} {
		if got := CommandRefusal(entries, ReadToolCall(map[string]any{"tool_name": tool})); (got != "") != refuses {
			t.Errorf("%s: %q", tool, got)
		}
	}
}

func TestAPowerShellCommandKeepsTheBackslashesOfAWindowsPath(t *testing.T) {
	command := gh + ` issue create -t x --body-file C:\Users\me\body.md; ` + gh + ` pr create -F 'D:\a b\r.md'`
	parts, err := ShellParts(command, true)
	if err != nil || len(parts) != 2 || parts[0].Words[6] != `C:\Users\me\body.md` || parts[1].Words[4] != `D:\a b\r.md` {
		t.Fatalf("%+v %v", parts, err)
	}
	if bash, _ := ShellParts(command, false); bash[0].Words[6] != "C:Usersmebody.md" {
		t.Fatalf("bash keeps them: %+v", bash[0].Words)
	}
}

// The session hook's filter hands the gate the calls it judges: exactly its tools and the strings of
// the shell reader's input keys. The command layer needs no filter: the hook runs it for every call.
func TestTheHooksFilterListsAreTheGates(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "hook", "triggers.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var triggers struct {
		ShellKeys       []string `toml:"shell_keys"`
		GateTools       []string `toml:"gate_tools"`
		FileTools       []string `toml:"file_tools"`
		GitHubFileTools []string `toml:"github_file_tools"`
		SessionTools    []string `toml:"session_tools"`
	}
	if err := toml.Unmarshal(data, &triggers); err != nil {
		t.Fatal(err)
	}
	for _, list := range []struct {
		name        string
		hook, gates []string
	}{{"shell_keys", triggers.ShellKeys, ShellKeys}, {"gate_tools", triggers.GateTools, sortedKeys(GateTools)},
		{"file_tools", triggers.FileTools, FileTools}, {"github_file_tools", triggers.GitHubFileTools, GitHubFileTools},
		{"session_tools", triggers.SessionTools, SessionTools}} {
		hook := append([]string{}, list.hook...)
		if list.name == "gate_tools" {
			sort.Strings(hook)
		}
		if strings.Join(hook, " ") != strings.Join(list.gates, " ") {
			t.Errorf("the hook's %s %v are not the gate's %v", list.name, list.hook, list.gates)
		}
	}
}

// The test door: only the one test command runs tests, however a test runner is launched.
func TestATestRunnerIsRefusedNamingTheOneTestCommand(t *testing.T) {
	doors := blockList(t)
	py, gotest := "py"+"test", "go"+" test"
	for _, c := range []struct{ tool, command, typed string }{
		{"Bash", py + " tests/test_x.py -q", py},
		{"Bash", "python -m " + py + " -n 0 tests", py},
		{"Bash", "/w/.venv/bin/python3.12 -X utf8 -m " + py, py},
		{"powershell", `C:\w\.venv\Scripts\python.exe -m ` + py, py},
		{"Bash", "uv run " + py + " -k x", py},
		{"Bash", "uv run --no-sync --with " + py + "-xdist " + py, py},
		{"Bash", "uv run --no-project python -m " + py, py},
		{"Bash", "uv run -m " + py, py},
		{"Bash", "uvx " + py, py},
		{"Bash", "cd components && " + gotest + " ./hook/", gotest},
		{"powershell", "cd components; " + gotest + " -run TestX ./template/", gotest},
	} {
		got := CommandRefusal(doors, shellCall(c.tool, c.command))
		if !strings.HasPrefix(got, "`"+c.typed+"` is refused before it runs: the test door owns it") || !strings.Contains(got, "work_tickets.py suite") {
			t.Errorf("%s: %q", c.command, got)
		}
	}
	for _, command := range []string{
		"uv run --no-project python scripts/work_tickets.py suite --worktree .", "go build ./...", "go vet ./template/",
		"echo " + py, "uv run python scripts/x.py", gitWord + " log --grep " + py, "uv sync",
	} {
		if got := CommandRefusal(doors, shellCall("Bash", command)); got != "" {
			t.Errorf("%s: %q", command, got)
		}
	}
}

// The shell door: a shell it declares, started with a command, is read as a shell call of its own.
func TestAShellStartedWithACommandIsReadThrough(t *testing.T) {
	doors := blockList(t)
	encoded := func(command string) string {
		var data []byte
		for _, r := range command {
			data = append(data, byte(r), 0)
		}
		return base64.StdEncoding.EncodeToString(data)
	}
	for _, c := range []struct{ tool, command, typed string }{
		{"powershell", "pwsh -NoProfile -Command \"" + gitWord + " push\"", gitWord + " push"},
		{"powershell", "powershell.exe -c 'cd /w; " + gh + " pr merge 5'", gh + " pr merge"},
		{"powershell", "pwsh -EncodedCommand " + encoded(gitWord+" push origin x"), gitWord + " push"},
		{"Bash", "cmd /c \"" + gitWord + " push\"", gitWord + " push"},
		{"Bash", "bash -lc '" + "py" + "test -q'", "py" + "test"},
		{"Bash", "sh -c \"bash -c 'pwsh -c " + gitWord + " push'\"", gitWord + " push"},
	} {
		if got := CommandRefusal(doors, shellCall(c.tool, c.command)); !strings.HasPrefix(got, "`"+c.typed+"` is refused before it runs") {
			t.Errorf("%s: %q", c.command, got)
		}
	}
	for _, command := range []string{"pwsh -NoProfile -File build.ps1", "cmd /c dir", "bash -c 'ls -la'", "pwsh -c Get-ChildItem"} {
		if got := CommandRefusal(doors, shellCall("Bash", command)); got != "" {
			t.Errorf("%s: %q", command, got)
		}
	}
}

// The shell door: inline Python that uses what an error door owns is refused, naming that door.
func TestInlineCodeUsingAnErrorDoorsEntryIsRefusedNamingTheDoor(t *testing.T) {
	doors := blockList(t)
	run := "subprocess" + ".run"
	for _, c := range []struct{ tool, command, use string }{
		{"Bash", "python -c \"import subprocess; " + run + "(['" + gitWord + "', 'push'])\"", "call " + run},
		{"Bash", "uv run --no-project python -c 'from subprocess import run as r; r([1])'", "call " + run},
		{"Bash", "python3 -c 'import os; os . system(\"x\")'", "call os.system"},
		{"Bash", "python - <<'EOF'\nimport subprocess as s\ns.Popen(['x'])\nEOF", "call subprocess.Popen"},
		{"powershell", "@'\nimport os\nos.startfile(\"x\")\n'@ | python -", "call os.startfile"},
		{"Bash", "echo 'import asyncio; asyncio.create_subprocess_exec(1)' | python", "call asyncio.create_subprocess_exec"},
	} {
		got := CommandRefusal(doors, shellCall(c.tool, c.command))
		if !strings.Contains(got, "is refused before it runs: its inline code uses "+c.use+", which only the process door may use") ||
			!strings.Contains(got, "scripts/process_door.py") {
			t.Errorf("%s: %q", c.command, got)
		}
	}
	for _, command := range []string{
		"python -c 'import json; print(json.dumps(1))'", "python -c 'import time; print(time.time())'", // clock is a warn door
		"python -c 'print(\"subprocess\")'", "python scripts/x.py -c 'subprocess.run(1)'", "python -m json.tool x.json",
	} {
		if got := CommandRefusal(doors, shellCall("Bash", command)); got != "" {
			t.Errorf("%s: %q", command, got)
		}
	}
}

// A declaration that cannot be read refuses what the layer judges, and leaves a file tool free.
func TestUnreadableDeclarationsRefuseAShellCallAndLeaveAFileToolFree(t *testing.T) {
	se := t.TempDir()
	folder := filepath.Join(se, "scripts", "doors")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "git.toml"), []byte("door = \"git\"\n[[refused]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	shell := []byte(`{"tool_name":"Bash","tool_input":{"command":"ls"}}`)
	if got := CommandLayer(se, shell); !strings.Contains(got, `"deny"`) || !strings.Contains(got, "git.toml") {
		t.Errorf("shell: %q", got)
	}
	if got := CommandLayer(se, []byte(`{"tool_name":"Edit","tool_input":{"file_path":"x"}}`)); got != "" {
		t.Errorf("file tool: %q", got)
	}
	refused := []byte(`{"tool_name":"Bash","tool_input":{"command":"` + gitWord + ` push"}}`)
	if got := CommandLayer(filepath.Join("..", ".."), refused); !strings.Contains(got, `"permissionDecision": "deny"`) {
		t.Errorf("the hook's answer: %q", got)
	}
}
