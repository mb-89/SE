package shell

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/io/harness"
	"se/internal/msg/kit"
	rules "se/internal/process/guards/shell"
)

// pre gives a Claude Code PreToolUse event of a shell tool with the command line, in the folder cwd.
func pre(tool, line, cwd string) []byte {
	b, _ := json.Marshal(map[string]any{
		"session_id": "s-1", "cwd": cwd, "hook_event_name": "PreToolUse", "tool_name": tool,
		"tool_input": map[string]any{"command": line, "description": "a call"}, "tool_use_id": "toolu_1",
	})
	return b
}

// stopped fails t unless the hook stops the call with the rule's guard id and the file route.
func stopped(t *testing.T, tool, line, cwd, rule string) {
	t.Helper()
	code, out, errs := Hook(pre(tool, line, cwd), nil)
	if code != 2 || out != "" || !strings.Contains(errs, "guard.shell."+rule) || !strings.Contains(errs, rules.FileRoute) {
		t.Errorf("%s %q: exit %d, stderr %q; want exit 2 naming guard.shell.%s and the file route", tool, line, code, errs, rule)
	}
}

// passes fails t unless the hook lets the input through with no output.
func passes(t *testing.T, what string, in []byte, env map[string]string) {
	t.Helper()
	if code, out, errs := Hook(in, env); code != 0 || out != "" || errs != "" {
		t.Errorf("%s: exit %d, stdout %q, stderr %q; want exit 0 and no output", what, code, out, errs)
	}
}

// T1: one risky call per rule is stopped.
func TestRiskyCallsAreStopped(t *testing.T) {
	for _, c := range [][3]string{
		{"Bash", `bash -c "echo hi"`, "nested"},
		{"Bash", `python3 -c 'print(1)'`, "inline-code"},
		{"Bash", "git commit -m 'line one\n\nline two'", "long-text"},
		{"Bash", "Get-ChildItem -Recurse | Select-String foo", "wrong-shell"},
		{"Bash", "powershell -NoProfile -File x.ps1", "old-shell"},
		{"Bash", `echo "open`, "unparsed"},
		{"PowerShell", `Write-Output "the price is $5"`, "ps-expanding"},
		{"PowerShell", "$s = @\"\nline $x\n\"@", "here-string"},
		{"PowerShell", "export GOFLAGS=-mod=mod", "wrong-shell"},
	} {
		stopped(t, c[0], c[1], "/work/proj", c[2])
	}
}

// T2: plain calls and file runs pass; so does the recorded Bash event.
func TestPlainCallsPass(t *testing.T) {
	for _, c := range [][2]string{
		{"Bash", "git status"}, {"Bash", "cd se && go vet ./..."}, {"Bash", "python -I x.py"},
		{"Bash", "git commit -F msg.txt"}, {"Bash", "cat <<'EOF' > x.sh\necho \"hi `date`\"\nEOF"},
		{"PowerShell", "git status"}, {"PowerShell", "pwsh -NoProfile -File x.ps1"},
		{"PowerShell", "Write-Output 'the price is $5'"},
	} {
		passes(t, c[0]+" "+c[1], pre(c[0], c[1], "/work/proj"), nil)
	}
	passes(t, "the recorded PreToolUse.Bash.json", recorded(t, "PreToolUse.Bash.json"), nil)
}

// recorded gives a recorded Claude Code event of se/tests/events/claude/.
func recorded(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "events", "claude", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// T3: the tool names the shell: the same form is stopped in PowerShell and passes in Bash.
func TestTheToolNamesTheShell(t *testing.T) {
	stopped(t, "PowerShell", `Write-Output "$x"`, "/work/proj", "ps-expanding")
	passes(t, `Bash echo "$x"`, pre("Bash", `echo "$x"`, "/work/proj"), nil)
}

// T4: other events, other tools and input the hook cannot read pass.
func TestOtherEventsPass(t *testing.T) {
	for _, f := range []string{"PreToolUse.Edit.json", "PreToolUse.Write.json", "PostToolUse.Edit.json", "UserPromptSubmit.json"} {
		passes(t, f, recorded(t, f), nil)
	}
	post, _ := json.Marshal(map[string]any{"hook_event_name": "PostToolUse", "tool_name": "Bash",
		"tool_input": map[string]any{"command": `bash -c "x"`}})
	passes(t, "a PostToolUse of a risky Bash call", post, nil)
	passes(t, "a Bash event with no command", []byte(`{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{}}`), nil)
	passes(t, "empty input", nil, nil)
	passes(t, "broken input", []byte(`{"hook_event_name":`), nil)
}

// T5: the person switches rules off in the hook's environment.
func TestThePersonSwitchesOff(t *testing.T) {
	nested, inline := pre("Bash", `bash -c "echo hi"`, "/w"), pre("Bash", `python -c "print(1)"`, "/w")
	off := map[string]string{OffVar: "nested"}
	passes(t, `off "nested": bash -c`, nested, off)
	if code, _, _ := Hook(inline, off); code != 2 {
		t.Errorf(`off "nested": python -c "print(1)" gives exit %d; want 2`, code)
	}
	all := map[string]string{OffVar: "all"}
	passes(t, `off "all": bash -c`, nested, all)
	passes(t, `off "all": python -c`, inline, all)
	if code, _, _ := Hook(nested, map[string]string{OffVar: " long-text , inline-code "}); code != 2 {
		t.Errorf("off other rules: bash -c gives exit %d; want 2", code)
	}
}

// T6: the action of a shell call meets the type of SH1.1's input.
func TestTheAction(t *testing.T) {
	ev, err := harness.Real{}.Event(pre("Bash", "git push --force origin main", "/w"))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := Action(ev)
	if !ok || a == nil {
		t.Fatalf("Action of a Bash event: no action")
	}
	if a.Tool != "bash" || len(a.Args) != 1 || a.Args[0] != "git push --force origin main" || a.Actor != "agent" || a.Via != "hook" {
		t.Errorf("Action: %+v", a)
	}
	if err := kit.Check(t, a); err != nil {
		t.Errorf("the action breaks its type: %v", err)
	}
	kit.Sends(t, a, "action/a-force-push-by-the-agent.yaml")
	ps, _ := harness.Real{}.Event(pre("PowerShell", "git status", "/w"))
	if a, ok := Action(ps); !ok || a.Tool != "pwsh" {
		t.Errorf("Action of a PowerShell event: %+v %v; want tool pwsh", a, ok)
	}
	edit, _ := harness.Real{}.Event(recorded(t, "PreToolUse.Edit.json"))
	if a, ok := Action(edit); ok {
		t.Errorf("Action of an Edit event: %+v; want none", a)
	}
}

// T7 (card): the Windows forms: Git Bash in a Windows folder and PowerShell 7.
func TestWindowsCalls(t *testing.T) {
	stopped(t, "Bash", `cd /c/work && bash -c "go test ./..."`, `C:\work`, "nested")
	stopped(t, "Bash", `echo $env:PATH`, `C:\work`, "wrong-shell")
	passes(t, "Git Bash plain call", pre("Bash", `git -C /c/work status`, `C:\work`), nil)
	stopped(t, "PowerShell", "gh issue create --title Fix --body @\"\nRun $x\n\"@", `C:\work`, "here-string")
	stopped(t, "PowerShell", `cmd /c "dir /b"`, `C:\work`, "nested")
	passes(t, "PowerShell 7 plain call", pre("PowerShell", `Get-ChildItem C:\work | Select-Object -First 3`, `C:\work`), nil)
}
