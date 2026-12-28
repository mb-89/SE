package guard_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/state"
)

// flowStep is what the guard names in a project that se-flow manages: the push of the card's branch, then the hand-in.
var flowStep = []string{"se push", "work/<id>", "mcp__flow__push"}

// In a project that se-flow manages, the guard refuses each line that brings work into the default branch of the remote
// past the merge of the flow. A line that writes the default branch here passes with a warning, as in any project: it
// reaches no remote. Each of them names the step of the flow.
func TestGuardFlow(t *testing.T) {
	loose := level("process", "git.force-push", "off", "git.push-release", "off", "shell.nested", "off") // they refuse their lines first
	check := func(on, line, want, toml string) {
		t.Helper()
		a := guardProject(t, line, on, toml, true)
		got, text := "allow", ""
		switch {
		case a.Kind == cli.Refusal:
			got, text = "refuse", a.Note.Remedy
		case len(a.Warnings) > 0:
			got, text = "warn", a.Warnings[0].Remedy
		}
		if got != want {
			t.Errorf("on %s, %s: %s, want %s (%+v)", on, line, got, want, a)
			return
		}
		for _, w := range flowStep {
			if got != "allow" && !strings.Contains(text, w) {
				t.Errorf("on %s, %s: the remedy %q names no %q", on, line, text, w)
			}
		}
	}
	for _, c := range devLines() {
		want := "allow"
		switch {
		case c.lands && strings.Contains(c.line, "push"):
			want = "refuse"
		case c.lands:
			want = "warn"
		}
		check(c.on, c.line, want, loose)
	}
	for _, c := range []struct{ line, want string }{
		{"git push origin HEAD:work/12", "allow"},
		{"git pull origin work && git push origin HEAD:main", "refuse"}, // the refusal wins over the warning
		{"git pull", "allow"},
		{"gh pr merge 12 --squash", "refuse"},
		{"gh pr view 12", "allow"},
		{"gh api -X PUT repos/o/r/pulls/12/merge", "refuse"},
		{"gh api -X POST /repos/o/r/merges -f base=main -f head=work/12", "refuse"},
		{"gh api repos/o/r/pulls/12", "allow"},
		{"git push --force origin work/12", "refuse"},
		{"git push --no-verify origin work/12", "refuse"},
		{"git -c core.hooksPath=x push origin work/12", "refuse"},
		{"node .flow/flow.html push 12 card.md", "allow"},
		{"node .flow/flow.html round", "allow"}, // it starts the merge job of the flow
		{"se push", "allow"},
	} {
		check("main", c.line, c.want, "{}\n")
	}
	tree := alone(t)
	if a := Guard(t, tree, sio.Event{Kind: "pre-tool", Name: "mcp__github__merge_pull_request", Cwd: "/w/proj", Args: `{"pullNumber": 12}`}); a.Kind != cli.Refusal {
		t.Errorf("the merge tool of GitHub: %+v", a)
	}
	// Each harness names the server of GitHub as it likes: a cloud session of claude.ai gives it a UUID. There the merge gets a
	// warning, for the person may have asked for it (TestGuardToolsOfGitHub).
	for _, server := range servers {
		if a := Guard(t, tree, sio.Event{Kind: "pre-tool", Name: "mcp__" + server + "__merge_pull_request", Cwd: "/w/proj", Args: `{"pullNumber": 12}`}); a.Kind != cli.Done || !strings.Contains(fmt.Sprint(a.Warnings), "git.flow-merge warns") {
			t.Errorf("the merge tool of the server %s: %+v; want a warning", server, a)
		}
	}
	// A setting of the person for the project holds, as for every rule (DEC-U6).
	check("work", "git push origin HEAD:main", "warn", level("process", "git.flow-merge", "warn"))
}

var servers = []string{"b6be2f0a-1533-41f3-8991-00692028c4db", "plugin_github_github", "claude_ai_GitHub"}

// A clone that holds the card's branch only does not know the default branch. The flow's rule then takes both names of it.
func TestGuardFlowWithNoDefaultBranch(t *testing.T) {
	for line, want := range map[string]string{"git push origin HEAD:main": "refuse", "git push origin HEAD:master": "refuse",
		"git push origin HEAD": "allow", "git push origin HEAD:side": "allow"} {
		x := alone(t)
		args, _ := json.Marshal(map[string]string{"command": line})
		if got := kind(Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})); !strings.HasPrefix(got, want) {
			t.Errorf("%s: %s, want %s", line, got, want)
		}
	}
}

// alone is a project that se-flow manages, in a clone with the branch work/12 only.
func alone(t *testing.T) sio.IO {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(builtTable().Owners), Local: builtTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_, _ = tree.Seed("se.yaml", []byte("{}\n")), tree.Seed(state.FlowTool, []byte("the tool"))
	g := vcs.NewFake(tree)
	g.Init("work/12")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	return sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
}

// Without the flow the lines of the flow's rule pass, and the texts are SE's own.
func TestGuardNoFlow(t *testing.T) {
	for _, line := range []string{"gh pr merge 12 --squash", "gh api -X PUT repos/o/r/pulls/12/merge"} {
		if a := guardProject(t, line, "work", "{}\n", false); a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Errorf("%s: %+v", line, a)
		}
	}
	if a := guardProject(t, "git push --force origin work", "work", "{}\n", false); a.Kind != cli.Refusal || strings.Contains(a.Note.Remedy, "flow") {
		t.Errorf("a force push: %+v", a)
	}
}

// A tool of a GitHub server meets the rules of the command that does the same, under each name of the server: in a project of the
// flow the default branch gets a warning, for the person may have asked for it, in any other one it is refused as a push by hand (git.push-dev), and in any project nothing goes into the release branch or a tag.
func TestGuardToolsOfGitHub(t *testing.T) {
	for _, server := range []string{"github", "b6be2f0a-1533-41f3-8991-00692028c4db", "plugin_github_github", "claude_ai_GitHub"} {
		for _, c := range []struct{ tool, args, flow, plain string }{
			{"merge_pull_request", `{"pullNumber": 12}`, "warn", "allow"},
			{"enable_pr_auto_merge", `{"pullNumber": 12}`, "warn", "allow"},
			{"push_files", `{"branch": "main", "files": []}`, "warn", "refuse"},
			{"create_or_update_file", `{"branch": "refs/heads/main", "path": "a.md"}`, "warn", "refuse"},
			{"delete_file", `{"branch": "main", "path": "a.md"}`, "warn", "refuse"},
			{"update_ref", `{"ref": "heads/main"}`, "warn", "refuse"},
			{"push_files", `{"branch": "release", "files": []}`, "refuse", "refuse"},
			{"create_ref", `{"ref": "refs/tags/v9.9.9"}`, "refuse", "refuse"},
			{"push_files", `{"branch": "work/12", "files": []}`, "allow", "allow"},
			{"get_file_contents", `{"ref": "main", "path": "a.md"}`, "allow", "allow"},
			{"pull_request_read", `{"pullNumber": 12}`, "allow", "allow"},
			{"merge_pull_request", `{"pullNumber": 12, "commit_message": "x\n\nSE-Blessed: kim"}`, "refuse", "refuse"},
			{"create_pull_request", `{"title": "x", "body": "SE-Fits: R1 UC1"}`, "refuse", "refuse"},
			{"push_files", `{"branch": "work/12", "message": "x\n\nSE-Step: 5.2", "files": []}`, "refuse", "refuse"},
			{"issue_read", `{"title": "SE-Fits: R1 UC1"}`, "allow", "allow"},
			{"add_issue_comment", `{"issue_number": 7, "body": "SE-Fits: R1 UC1"}`, "allow", "allow"},
			{"add_issue_comment", `{"issue_number": 7, "body": "merge_pull_request into main"}`, "allow", "allow"},
		} {
			for managed, want := range map[bool]string{true: c.flow, false: c.plain} {
				if managed && server == "github" && c.tool == "merge_pull_request" {
					want = "refuse" // the one tool that the rule named before
				}
				x := flowProject(t, "work", "{}\n", managed)
				a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "mcp__" + server + "__" + c.tool, Cwd: x.Dir, Args: c.args})
				got := kind(a)
				if a.Kind == cli.Done && len(a.Warnings) > 0 {
					got = "warn"
					if text := a.Warnings[0].Cause + a.Warnings[0].Remedy; managed && want == "warn" && !strings.Contains(fmt.Sprint(a.Warnings), "after the bless") {
						t.Errorf("%s of %s: the warning does not say that the flow merges: %s", c.tool, server, text)
					}
				}
				if !strings.HasPrefix(got, want) {
					t.Errorf("%s of %s %s, flow %v: %s, want %s", c.tool, server, c.args, managed, got, want)
				}
			}
		}
	}
}

// A tool of GitHub that works on another repository is no act on this project; one that names this project, or none, is.
func TestGuardToolsOfAnotherRepository(t *testing.T) {
	x := flowProject(t, "work", "{}\n", true) // its origin is /r/origin.git
	for args, told := range map[string]bool{`{"owner": "r", "repo": "origin", "branch": "main"}`: true, `{"owner": "R", "repo": "Origin", "branch": "main"}`: true,
		`{"branch": "main"}`: true, `{"owner": "r", "branch": "main"}`: true, `{"owner": "r", "repo": "other", "branch": "main"}`: false} {
		for _, tool := range []string{"push_files", "merge_pull_request"} {
			if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "mcp__x__" + tool, Cwd: "/w/proj", Args: args}); (len(a.Warnings) > 0) != told {
				t.Errorf("%s %s: %+v", tool, args, a)
			}
		}
	}
}
