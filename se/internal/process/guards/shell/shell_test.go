package shell

import (
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
)

// call is a shell call of the agent through the hook: the shell tool and the command line.
func call(tool, line string) *msg.Action {
	return &msg.Action{Actor: "agent", Via: "hook", Tool: tool, Args: []string{line}, Paths: []string{}}
}

// failure is one failure case: the shell, the line, the rule that refuses it, and where the case comes from.
type failure struct{ tool, line, rule, from string }

// failures are the failure cases of ch6/i2/shell-research.md and of the field reports.
func failures() []failure {
	return []failure{
		// Bash habits in PowerShell (octo-agent #2564, gemini-pc-agent #6).
		{"pwsh", "gh issue create --title 'Fix' --body \"Run `go test` first\"", "ps-expanding", "Markdown code span in double quotes"},
		{"pwsh", `Write-Output "the price is $5"`, "ps-expanding", "$ expands inside double quotes"},
		{"pwsh", `git commit -m "say \"hi\""`, "wrong-shell", "a bash escape of a quote"},
		{"pwsh", "export GOFLAGS=-mod=mod", "wrong-shell", "bash export in PowerShell"},
		{"pwsh", "go env 2>/dev/null", "wrong-shell", "/dev/null in PowerShell"},
		// Nested shells (sidekick #60, CraftBot #475).
		{"bash", `powershell -Command "Get-ChildItem $env:TEMP"`, "nested", "PowerShell wrapped in bash"},
		{"pwsh", `pwsh -c "Get-Date"`, "nested", "pwsh -c in pwsh"},
		{"pwsh", `pwsh -NoProfile -Command "& { $x = 1; $x }"`, "nested", "pwsh -Command in pwsh"},
		{"bash", `bash -c "ls | wc -l"`, "nested", "bash -c"},
		{"bash", `sh -lc 'make test'`, "nested", "sh -lc"},
		{"pwsh", `cmd /c "dir /b"`, "nested", "cmd /c"},
		{"bash", `cd se && timeout 60 bash -c "go test ./..."`, "nested", "bash -c behind a prefix"},
		{"pwsh", "pwsh -EncodedCommand ZQBjAGgAbwA=", "nested", "an encoded command"},
		// Wrong shell for the syntax (codex #9581, obsidian-copilot #3867).
		{"bash", "Get-ChildItem -Recurse | Select-String foo", "wrong-shell", "cmdlets in bash"},
		{"bash", "echo $env:PATH", "wrong-shell", "$env: in bash"},
		{"cmd", "dir", "old-shell", "cmd.exe as the shell"},
		// Argument passing to programs (about_Parsing, PowerShell #15239).
		{"powershell", "git status", "old-shell", "Windows PowerShell 5.1 as the shell"},
		{"bash", "powershell -NoProfile -File x.ps1", "old-shell", "Windows PowerShell 5.1 as a program"},
		// Code through a quoted argument (the field report: "a one-liner was mangled by native-command quoting").
		{"pwsh", `python -c "import sys; print(sys.argv[1])" "a b"`, "inline-code", "python -c"},
		{"bash", `python3 -c 'print(1)'`, "inline-code", "python3 -c"},
		{"bash", `node -e "console.log('x')"`, "inline-code", "node -e"},
		{"pwsh", `perl -e 'print 1'`, "inline-code", "perl -e"},
		// Expanding here-strings.
		{"pwsh", "$s = @\"\nline $x\n\"@", "here-string", "an expanding here-string"},
		// Long text in a quoted argument (rule 1).
		{"bash", "gh issue create --title Fix --body \"Run `go test` first\"", "long-text", "a code span in double quotes in bash"},
		{"bash", "git commit -m 'line one\n\nline two'", "long-text", "a message with line breaks"},
		{"pwsh", "gh issue comment 4 --body 'first\nsecond'", "long-text", "a body with line breaks"},
		// Breaks of this package that no test saw: what stands before the shell, and what its reader passes over.
		{"bash", `ruby -e 'puts 1'`, "inline-code", "a break of the reader"},
		{"bash", `php -r 'echo 1;'`, "inline-code", "a break of the reader"},
		{"bash", `perl -E 'say 1'`, "inline-code", "a break of the reader"},
		{"bash", `bun --eval '1'`, "inline-code", "a break of the reader"},
		{"pwsh", `cmd /k "dir"`, "nested", "a break of the reader"},
		{"bash", `powershell "Get-Date"`, "nested", "a break of the reader"},
		{"bash", `pwsh -ExecutionPolicy Bypass -c 'Get-Date'`, "nested", "a break of the reader"},
		{"bash", `env -u HOME -i A=1 bash -c 'ls'`, "nested", "a break of the reader"},
		{"bash", `sudo -u me bash -c 'ls'`, "nested", "a break of the reader"},
		{"bash", `sudo --user me bash -c 'ls'`, "nested", "a break of the reader"},
		{"bash", `sudo --user=me bash -c 'ls'`, "nested", "a break of the reader"},
		{"bash", `timeout --signal KILL 5 bash -c 'ls'`, "nested", "a break of the reader"},
		{"bash", `A=1 B=2 bash -c 'ls'`, "nested", "a break of the reader"},
		{"bash", `xargs -n 1 bash -c 'ls'`, "nested", "a break of the reader"},
		{"bash", `echo $(ls); bash -c 'ls'`, "nested", "a break of the reader"},
		{"bash", "echo `ls`; bash -c 'ls'", "nested", "a break of the reader"},
		{"bash", "ls # it's\nbash -c 'ls'", "nested", "a break of the reader"},
		{"bash", `ls 2>&1; bash -c 'ls'`, "nested", "a break of the reader"},
		{"bash", "cat <<-X\n\tit's\n\tX\nbash -c 'ls'", "nested", "a break of the reader"},
		{"bash", "cat <<X\nX y\nX\nbash -c 'ls'", "nested", "a break of the reader"},
		{"bash", `echo "$(ls "a b")"; bash -c 'ls'`, "nested", "a break of the reader"},
		{"pwsh", `Write-Output 'it''s'; bash -c 'ls'`, "nested", "a break of the reader"},
		{"pwsh", `Write-Output "a ""b"""; bash -c 'ls'`, "nested", "a break of the reader"},
		{"pwsh", "cat <<X\nX", "wrong-shell", "a break of the reader"},
		{"bash", "git commit -m \"a\nb\"", "long-text", "a break of the reader"},
		{"pwsh", `go test & bash -c 'ls'`, "nested", "a break of the reader"},
	}
}

// T1 (card): each failure case is refused with its rule.
func TestFailureCasesAreRefused(t *testing.T) {
	for _, f := range failures() {
		v := check(Rules{}, call(f.tool, f.line))
		switch {
		case v == nil:
			t.Errorf("%s (%s): %q gives no verdict", f.from, f.tool, f.line)
		case v.Allow:
			t.Errorf("%s (%s): %q is allowed; want rule %s", f.from, f.tool, f.line, f.rule)
		case v.Guard != "guard.shell."+f.rule:
			t.Errorf("%s (%s): %q is refused by %s; want guard.shell.%s", f.from, f.tool, f.line, v.Guard, f.rule)
		}
	}
}

// plain are plain commands of both shells.
func plain() [][2]string {
	return [][2]string{
		{"bash", "git status"},
		{"bash", "go test ./..."},
		{"bash", "ls -la | wc -l"},
		{"bash", "cd se && go vet ./..."},
		{"bash", "grep -rn 'func main' ."},
		{"bash", `echo "$HOME"`},
		{"bash", "git log --oneline -5; git branch"},
		{"bash", "cat <<'EOF' > x.sh\necho \"hi `date`\"\nEOF"},
		{"bash", "python -c pass"},
		{"pwsh", "git status"},
		{"pwsh", "Get-ChildItem -Recurse | Select-Object -First 3"},
		{"pwsh", "Write-Output 'the price is $5'"},
		{"pwsh", `Write-Output "plain text"`},
		{"pwsh", "$s = @'\nline $x\n'@"},
		{"pwsh", "go test ./... && git status"},
		{"pwsh", "Get-Content b.md | gh issue create --title Fix --body-file -"},
		{"git-bash", "git diff --stat"},
		{"bash", `bash -- x.sh -c`},
		{"bash", `bash x.sh -c 'a b'`},
		{"pwsh", `pwsh x.ps1 -c 'a b'`},
		{"pwsh", `pwsh -NoProfile -ep Bypass -File x.ps1 -c 'a b'`},
		{"pwsh", `go test ./... &`},
		{"pwsh", `$out = & git status`},
		{"bash", `ls # bash -c 'ls'`},
		{"bash", `echo "a \"b\" \$5"`},
		{"bash", `ruby x.rb -r 'a b'`},
		{"bash", "cat <<X\nbash -c 'ls'\nX"},
		{"pwsh", `Write-Output 'it''s'`},
	}
}

// fileRuns are runs of a file and long text through a file.
func fileRuns() [][2]string {
	return [][2]string{
		{"bash", "python -I x.py"},
		{"bash", "bash x.sh"},
		{"bash", "sh ./scripts/x.sh arg"},
		{"bash", "git commit -F msg.txt"},
		{"bash", "gh issue create --title Fix --body-file b.md"},
		{"pwsh", "pwsh -NoProfile -File x.ps1"},
		{"pwsh", "python -I x.py"},
		{"pwsh", "node x.js"},
		{"pwsh", "git commit -F msg.txt"},
	}
}

// T2 (card): plain commands pass.
func TestPlainCommandsPass(t *testing.T) {
	for _, c := range plain() {
		if v := check(Rules{}, call(c[0], c[1])); v == nil || !v.Allow {
			t.Errorf("%s: %q is refused: %+v", c[0], c[1], v)
		}
	}
}

// T3 (card): file runs pass.
func TestFileRunsPass(t *testing.T) {
	for _, c := range fileRuns() {
		if v := check(Rules{}, call(c[0], c[1])); v == nil || !v.Allow {
			t.Errorf("%s: %q is refused: %+v", c[0], c[1], v)
		}
	}
}

// T4: every refusal has Q5 cause, expectation and remedy, and the remedy names the file route.
func TestRemedyNamesTheFileRoute(t *testing.T) {
	for _, f := range failures() {
		v := check(Rules{}, call(f.tool, f.line))
		if v == nil || v.Allow {
			continue // T1 reports it
		}
		if v.Cause == "" || v.Expectation == "" || v.Reason == "" {
			t.Errorf("%q: the refusal lacks a cause, an expectation or a reason: %+v", f.line, v)
		}
		if !strings.Contains(v.Remedy, "scratch folder") || !strings.Contains(v.Remedy, "file") {
			t.Errorf("%q: the remedy names no file route: %q", f.line, v.Remedy)
		}
	}
}

// T5: a refusal meets the verdict type and the recorded verdict of guard/check.
func TestVerdictMeetsTheType(t *testing.T) {
	v := check(Rules{}, call("bash", `bash -c "ls"`))
	if v == nil {
		t.Fatal("no verdict")
	}
	if err := kit.Check(t, v); err != nil {
		t.Fatalf("Check: %v", err)
	}
	kit.Sends(t, v, "verdict/a-force-push-refused.yaml")
}

// T6: shell words inside a quoted argument are text, not a nested shell.
func TestQuotedShellWordsPass(t *testing.T) {
	for _, c := range [][2]string{
		{"bash", `grep -rn "bash -c" docs`},
		{"pwsh", `Select-String -Pattern 'pwsh -c' -Path x.md`},
		{"bash", `echo 'python -c "x"'`},
	} {
		if v := check(Rules{}, call(c[0], c[1])); v == nil || !v.Allow {
			t.Errorf("%s: %q is refused: %+v", c[0], c[1], v)
		}
	}
}

// T7: an installed pwsh before 7.3 refuses every PowerShell call; 7.4 and an unknown version do not.
func TestOldPowerShell(t *testing.T) {
	if v := check(Rules{Pwsh: "7.2.19"}, call("pwsh", "git status")); v == nil || v.Allow || v.Guard != "guard.shell.old-shell" {
		t.Errorf("pwsh 7.2: %+v; want a refusal of guard.shell.old-shell", v)
	}
	for _, ver := range []string{"7.4.6", "7.3.0", "", "unknown"} {
		if v := check(Rules{Pwsh: ver}, call("pwsh", "git status")); v == nil || !v.Allow {
			t.Errorf("pwsh %q: %+v; want allowed", ver, v)
		}
	}
	if v := check(Rules{Pwsh: "7.2.19"}, call("bash", "git status")); v == nil || !v.Allow {
		t.Errorf("bash with an old pwsh installed: %+v; want allowed", v)
	}
}

// T8: an action of a tool that is no shell is not for these rules.
func TestNotAShell(t *testing.T) {
	a := &msg.Action{Actor: "agent", Via: "hook", Tool: "git", Args: []string{"push", "--force"}, Paths: []string{}}
	if v := check(Rules{}, a); v != nil {
		t.Errorf("git: %+v; want no verdict", v)
	}
}

// T9: a line the rules cannot read is refused, with the file route.
func TestUnparsableLine(t *testing.T) {
	for _, c := range [][2]string{{"bash", `echo "open`}, {"pwsh", `Write-Output 'open`}} {
		v := check(Rules{}, call(c[0], c[1]))
		if v == nil || v.Allow || v.Guard != "guard.shell.unparsed" || !strings.Contains(v.Remedy, "scratch folder") {
			t.Errorf("%s %q: %+v; want a refusal of guard.shell.unparsed with the file route", c[0], c[1], v)
		}
	}
}

// The same line differs by shell (the harness's shell, claude-code #53068).
func TestTheShellDecides(t *testing.T) {
	line := `echo "$HOME"`
	if v := check(Rules{}, call("bash", line)); v == nil || !v.Allow {
		t.Errorf("bash: %+v; want allowed", v)
	}
	if v := check(Rules{}, call("pwsh", line)); v == nil || v.Allow {
		t.Errorf("pwsh: %+v; want refused", v)
	}
}

// check gives the first refusal of CheckAll, an allowing verdict for a shell line with none, and nil for no shell:
// what the old Check gave (SH1.1's tests).
func check(r Rules, a *msg.Action) *msg.Verdict {
	if !Shell(a.Tool) {
		return nil
	}
	if vs := r.CheckAll(a); len(vs) > 0 {
		return vs[0]
	}
	return &msg.Verdict{Allow: true, Reason: "no risky shell form (DEC-U28)", Guard: Guard}
}
