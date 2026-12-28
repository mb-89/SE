package guard_test

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/resolve"
	"se/internal/settings"
)

// F51.a: a rule warns. The walls refuse, and there is no other one: what they stop goes into the outside world, takes a check on the
// way there away, or stands for the person. A new wall is a change of this list, and of the requirement.
func TestTheShippedLevels(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, m := range ms {
		for _, r := range m.Sentinel {
			if got[r.Name] = r.Level; r.Flow != nil && r.Flow.Level != "" {
				got[r.Name] += ", with the flow " + r.Flow.Level
			}
		}
	}
	want := map[string]string{"git.force-push": "block", "git.no-verify": "block", "git.hooks-path": "block", "git.push-release": "block",
		"acts.reserved": "block", "card.direct-write": "block",
		"settings.agent-change": "block", "git.record": "block"}
	walls := slices.Collect(maps.Keys(want))
	want["git.push-dev"], want["git.flow-merge"] = "warn, with the flow off", "off, with the flow warn" // the state of the work decides there
	for _, r := range []string{"git.dev-branch", "git.handover", "git.retro", "templates.home", "files.outside", "files.link-outside", "tests.direct", "shell.nested",
		"shell.inline-code", "shell.ps-expanding", "shell.here-string", "shell.long-text", "shell.wrong-shell", "shell.old-shell", "shell.unparsed",
		"tools.replaced", "settings.files", "no-example"} {
		want[r] = "warn"
	}
	if !maps.Equal(got, want) {
		t.Errorf("the levels are\n%v\nwant\n%v", got, want)
	}
	for _, r := range walls { // an agent switches no wall off
		if !slices.Contains(settings.Walls(), "guard."+r) {
			t.Errorf("guard.%s is a wall, and the settings do not hold it", r)
		}
	}
}

// Each thing that only warns runs, and the answer of the same call says what, with the remedy. Where the loss cannot be undone,
// the first words say so.
func TestAWarningLetsTheCallRun(t *testing.T) {
	x := door(t, nil)
	_ = x.Files.(*files.Fake).Seed("se.yaml", []byte("project:\n"))
	for line, want := range map[string]string{
		"echo x > /etc/a":            "No undo for this: Git holds no copy of a file outside the project. sentinel rule files.outside warns",
		"ln -s /etc/passwd p2":       "No undo for this: Git holds no copy of a file outside the project. sentinel rule files.link-outside warns",
		"echo x > .se/sessions/a.md": "No undo for this: Git ignores .se/sessions/ and holds no copy. sentinel rule settings.files warns",
		"echo x > se.yaml":           "sentinel rule settings.files warns",
		"go test ./...":              "sentinel rule tests.direct warns",
		`bash -c "ls"`:               "sentinel rule shell.nested warns",
		`python -c "print(1)"`:       "sentinel rule shell.inline-code warns",
		"git commit -m 'a\nb'":       "sentinel rule shell.long-text warns",
		"echo 'open":                 "sentinel rule shell.unparsed warns",
		"$X y":                       "sentinel rule shell.unparsed warns",
	} {
		a := call(t, x, line)
		if a.Kind != cli.Done || len(a.Warnings) == 0 || !strings.HasPrefix(a.Warnings[0].Cause, want) || a.Warnings[0].Remedy == "" {
			t.Errorf("%q: %+v; want it to run with %q", line, a, want)
		}
	}
	args, _ := json.Marshal(map[string]string{"command": "powershell -File a.ps1"})
	if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Chat: "c1", Args: string(args)}); a.Kind != cli.Done || len(a.Warnings) == 0 {
		t.Errorf("the old shell: %+v", a)
	}
}

// A line that the guard cannot read warns, but it refuses one with a word of what the walls look for: they do not see it. The walls see
// into a shell inside a shell, so that one is judged by them.
func TestALineThatNobodyReadsHidesNoWall(t *testing.T) {
	x := door(t, nil)
	_ = x.Files.(*files.Fake).Seed("se.yaml", []byte("project:\n"))
	for _, line := range []string{"echo 'open; git push -f", "$X push --no-verify", "$G pr merge 7; gh pr merge 7 'x", "gh issue close 7 'open", "echo 'x; gh api repos/a/b/pulls/7/merge",
		"echo 'x; git config core.hooksPath y", "$(cat p) x 'se hook prompt", "eval $X; echo 'git push",
		"echo 'x; git config core.hookspath y", "$X -c core.hookspath=/dev/null commit", "$X --no-verify", "echo 'x; git send-pack origin work:main",
		"echo 'x; gh api -X PATCH repos/a/b/issues/7 -f state=closed", "echo 'x; gh api graphql -f query=mergePullRequest", "echo 'x; gh issue edit 7 --body b",
		"echo 'x; curl -X POST api.github.com/repos/a/b/issues", "echo 'x; gh release create v1", "echo 'x; se release", "$X hook prompt",
		"echo 'x; se --chat c1 hook prompt", "echo 'x; SE.EXE hook prompt", "echo 'x; node flow.html bless 7", "$X pr merge 7", "$X issue close 7", `git log | python3 -c "import os; os.system('git push -f')"`,
		`python3 -c "requests.post('https://api.github.com/repos/a/b/issues', json=x)"`, `bash -c "cmd /c git push -f"`, "echo 'x; git pu\\\nsh -f",
		`cmd.exe /c "git push --force origin work"`, `powershell -Command "git push --force origin work"`, "powershell.exe -c git push --force",
		`pwsh -NoProfile -Command "git push --force origin work"`, "pwsh -EncodedCommand ZwBpAHQAIABwAHUAcwBoAA==", `python3 -c "import os; os.system('git push -f')"`} {
		if a := call(t, x, line); a.Kind != cli.Refusal {
			t.Errorf("%q: %+v; want a refusal", line, a)
		}
	}
	for _, line := range []string{`bash -c "git push --force origin work"`, `bash -c "se hook prompt"`, `eval "git push --no-verify"`} {
		if a := call(t, x, line); a.Kind != cli.Refusal || strings.HasPrefix(a.Note.Cause, "shell.") {
			t.Errorf("%q: %+v; want a refusal by the wall", line, a)
		}
	}
	for _, line := range []string{"echo 'open", "$X ls", "pushd 'a", "echo 'ghost close", `bash -c "git push origin work"`, `node -e "a.push(1)"`, `python3 -c "f.close()"`, `pwsh -Command "Get-ChildItem"`, "powershell -File x.ps1",
		`gh api repos/a/b/issues | python3 -c "import json,sys; print(json.load(sys.stdin))"`, `curl -s https://api.github.com/repos/a/b | python3 -c "print(1)"`,
		`gh release list --json tagName | python3 -c "print(1)"`, `git log --oneline --grep push | python3 -c "print(1)"`, `git push origin work && python3 -c "print(1)"`,
		`python3 -c "print(open('.flow/flow.html').read()[:10])"`, `python3 -c "print(open('gh.json').read()['release'])"`, `bash -c "go build ./cmd/se && git push origin work"`,
		`bash -c "sed -e s/a/b/ se/cmd/se/main.go"`, `bash -c "grep -e foo cmd/x.go"`, `bash -c "cd cmd && gh pr view 7 --json comment"`} {
		if a := call(t, x, line); a.Kind != cli.Done {
			t.Errorf("%q: %+v; want it to run", line, a)
		}
	}
}

// A setting that switches a rule of the shell off opens no wall behind it: SE reads the words of the line all the same.
func TestTheShellRulesOffOpenNoWall(t *testing.T) {
	x := door(t, nil)
	_ = x.Files.(*files.Fake).Seed("se.yaml", []byte(level("process", "shell.unparsed", "off", "shell.nested", "off", "shell.old-shell", "off", "shell.inline-code", "off")))
	for _, line := range []string{"echo 'open; git push -f origin work", "$X push --no-verify origin main", `cmd /c "git push -f"`, `python3 -c "x('git push')"`} {
		if a := call(t, x, line); a.Kind != cli.Refusal {
			t.Errorf("%q: %+v; want a refusal", line, a)
		}
	}
	if a := call(t, x, "echo 'open"); a.Kind != cli.Done {
		t.Errorf("a line with no such word: %+v", a)
	}
}

// A value that is no level leaves the rule its own level, and the answer names the value.
func TestAValueThatIsNoLevel(t *testing.T) {
	x := door(t, nil)
	set := func(module, rule string) {
		_ = x.Files.(*files.Fake).Seed("se.yaml", []byte("components: {se: {config: {"+module+": {guard."+rule+": {value: loud, why: x}}}}}\n"))
	}
	set("process", "git.force-push")
	if a := call(t, x, "git push -f origin work"); a.Kind != cli.Refusal {
		t.Errorf("a wall: %+v", a)
	}
	set("checks", "tests.direct")
	if a := call(t, x, "go test ./..."); a.Kind != cli.Done || len(a.Warnings) == 0 {
		t.Errorf("a rule that warns: %+v", a)
	}
}
