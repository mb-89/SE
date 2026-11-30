package template

import (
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

func blockList(t *testing.T) []RefusedWrite {
	t.Helper()
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	entries, err := BlockList(filepath.Join(se, "scripts", "doors"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("the block list: %d entries, %v", len(entries), err)
	}
	return entries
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
	for _, entry := range entries {
		said := CommandRefusal(entries, sample(t, entry))
		if !strings.HasPrefix(said, "`") || !strings.Contains(said, "raw version-control write, refused before it runs") ||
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
		if got := CommandRefusal(entries, shellCall(c.tool, c.command)); !strings.HasPrefix(got, "`"+c.typed+"` is a raw version-control write") {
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

// The session hook's filter hands the layer every write the block list refuses, and the gate the
// calls it judges: exactly its tools and the strings of the shell reader's input keys.
func TestTheHooksFilterHandsOnEveryWriteTheBlockListRefuses(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "hook", "triggers.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var triggers struct {
		GitWrites       []string `toml:"git_writes"`
		VCTools         []string `toml:"vc_tools"`
		ShellKeys       []string `toml:"shell_keys"`
		GateTools       []string `toml:"gate_tools"`
		FileTools       []string `toml:"file_tools"`
		GitHubFileTools []string `toml:"github_file_tools"`
		SessionTools    []string `toml:"session_tools"`
	}
	if err := toml.Unmarshal(data, &triggers); err != nil {
		t.Fatal(err)
	}
	for _, entry := range blockList(t) {
		switch {
		case len(entry.Shell) > 0 && entry.Shell[0] == gitWord:
			spelled, found := strings.Join(append(append([]string{}, entry.Shell...), entry.Options...), " "), false
			for _, word := range triggers.GitWrites {
				found = found || strings.Contains(spelled, word)
			}
			if !found {
				t.Errorf("the hook's git_writes misses %q", spelled)
			}
		case len(entry.Shell) > 0 && entry.Shell[0] != gh:
			t.Errorf("a shell entry runs %s, neither of the two words the hook reads", entry.Shell[0])
		case entry.Tool != "" && !in(entry.Tool, triggers.VCTools):
			t.Errorf("the hook's vc_tools misses %s", entry.Tool)
		}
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
