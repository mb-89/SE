package sentinel_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/state"
)

// flowStep is what the sentinel names in a project that se-flow manages: the push of the card's branch, then the hand-in.
var flowStep = []string{"se push", "work/<id>", "mcp__flow__push"}

// In a project that se-flow manages, the sentinel refuses each line that brings work into the default branch of the remote
// past the merge of the flow. A line that writes the default branch here passes with a warning, as in any project: it
// reaches no remote. Each of them names the step of the flow.
func TestSentinelFlow(t *testing.T) {
	loose := level("git.force-push", "off", "git.push-release", "off", "private.send", "off", "shell.nested", "off") // they refuse their lines first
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
	// Each harness names the server of GitHub as it likes: a cloud session of claude.ai gives it a UUID.
	for _, server := range servers {
		if a := Guard(t, tree, sio.Event{Kind: "pre-tool", Name: "mcp__" + server + "__merge_pull_request", Cwd: "/w/proj", Args: `{"pullNumber": 12}`}); a.Kind != cli.Refusal {
			t.Errorf("the merge tool of the server %s: %+v", server, a)
		}
	}
	// A setting of the person for the project holds, as for every rule (DEC-U6).
	check("work", "git push origin HEAD:main", "warn", level("git.flow-merge", "warning"))
}

var servers = []string{"b6be2f0a-1533-41f3-8991-00692028c4db", "plugin_github_github", "claude_ai_GitHub"}

// In a project that se-flow manages, an issue and a pull request come from the flow, which checks them. Reading and a comment
// stay free, and in any other project all of them do.
func TestSentinelRawFiling(t *testing.T) {
	inFlow := func(line string) cli.Answer { // the project is o/r on GitHub
		x := alone(t)
		_ = x.Files.Write("a.json", []byte("{}"), "test")
		if err := x.VCS.(*vcs.Fake).AddRemote("origin", "https://github.com/o/r"); err != nil {
			t.Fatal(err)
		}
		args, _ := json.Marshal(map[string]string{"command": line})
		return Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
	}
	for line, tool := range map[string]string{"gh issue create --title a --body b": "mcp__flow__new", "gh pr create --fill": "mcp__flow__push",
		"gh issue new -t a -b b": "mcp__flow__new", "gh pr new --fill": "mcp__flow__push", "gh -R o/r issue create -t a": "mcp__flow__new",
		"gh --repo=o/r pr create": "mcp__flow__push", "gh issue -R o/r create -t a": "mcp__flow__new", "gh issue create -R o/r -t a": "mcp__flow__new",
		"gh api repos/o/r/issues -f title=a": "mcp__flow__new", "gh api -X POST /repos/o/r/pulls -f title=a": "mcp__flow__push",
		"gh api repos/{owner}/{repo}/issues -F title=a": "mcp__flow__new", "gh api --method=POST repos/o/r/issues": "mcp__flow__new"} {
		if a := inFlow(line); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, tool) {
			t.Errorf("%s: %+v; want a refusal that names %s", line, a, tool)
		}
		if a := guardProject(t, line, "work", "{}\n", false); a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Errorf("%s with no flow: %+v", line, a)
		}
	}
	for _, line := range []string{"gh issue list", "gh issue comment 7 --body a", "gh pr view 12", "node .flow/flow.html new work-item card.md",
		"gh pr create --help", "gh issue create -h", "gh issue create -R other/repo -t a", "gh -R other/repo pr new", "gh api repos/o/r/issues",
		"gh api -X GET repos/o/r/issues -f state=open", "gh api repos/other/repo/issues -f title=a", "gh api repos/o/r/issues/7/comments -f body=a"} {
		if a := inFlow(line); a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Errorf("%s: %+v", line, a)
		}
	}
	for tool, want := range map[string]cli.Kind{"mcp__github__create_issue": cli.Refusal, "mcp__github__create_pull_request": cli.Refusal, "mcp__github__add_issue_comment": cli.Done} {
		if a := Guard(t, alone(t), sio.Event{Kind: "pre-tool", Name: tool, Cwd: "/w/proj", Args: `{"title": "a"}`}); a.Kind != want {
			t.Errorf("%s: %+v", tool, a)
		}
	}
}

// GitHub's own server files an issue with issue_write, whose method says whether it is a new one.
func TestSentinelRawFilingOfAnyServer(t *testing.T) {
	for _, server := range append([]string{"github"}, servers...) {
		for call, want := range map[string]cli.Kind{"create_issue {}": cli.Refusal, "create_pull_request {}": cli.Refusal, `issue_write {"method":"create"}`: cli.Refusal,
			`issue_write {"method":"update"}`: cli.Done, "add_issue_comment {}": cli.Done, "create_issue_type {}": cli.Done} {
			name, args, _ := strings.Cut(call, " ")
			if a := Guard(t, alone(t), sio.Event{Kind: "pre-tool", Name: "mcp__" + server + "__" + name, Cwd: "/w/proj", Args: args}); a.Kind != want {
				t.Errorf("%s of %s: %+v", call, server, a)
			}
		}
	}
}

// A clone that holds the card's branch only does not know the default branch. The flow's rule then takes both names of it.
func TestSentinelFlowWithNoDefaultBranch(t *testing.T) {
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
func alone(t *testing.T) doorset.IO {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
	_, _ = tree.Seed("se.yaml", []byte("{}\n")), tree.Seed(state.FlowTool, []byte("the tool"))
	g := vcs.NewFake(tree)
	g.Init("work/12")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	return doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
}

// Without the flow the lines of the flow's rule pass, and the texts are SE's own.
func TestSentinelNoFlow(t *testing.T) {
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
// flow it brings nothing into the default branch, and in any project nothing into the release branch or a tag.
func TestSentinelToolsOfGitHub(t *testing.T) {
	for _, server := range []string{"github", "b6be2f0a-1533-41f3-8991-00692028c4db", "plugin_github_github", "claude_ai_GitHub"} {
		for _, c := range []struct{ tool, args, flow, plain string }{
			{"merge_pull_request", `{"pullNumber": 12}`, "refuse", "allow"},
			{"enable_pr_auto_merge", `{"pullNumber": 12}`, "refuse", "allow"},
			{"push_files", `{"branch": "main", "files": []}`, "refuse", "refuse"},
			{"create_or_update_file", `{"branch": "refs/heads/main", "path": "a.md"}`, "refuse", "refuse"},
			{"delete_file", `{"branch": "main", "path": "a.md"}`, "refuse", "refuse"},
			{"update_ref", `{"ref": "heads/main"}`, "refuse", "refuse"},
			{"push_files", `{"branch": "release", "files": []}`, "refuse", "refuse"},
			{"create_ref", `{"ref": "refs/tags/v9.9.9"}`, "refuse", "refuse"},
			{"push_files", `{"branch": "work/12", "files": []}`, "allow", "allow"},
			{"get_file_contents", `{"ref": "main", "path": "a.md"}`, "allow", "allow"},
			{"pull_request_read", `{"pullNumber": 12}`, "allow", "allow"},
			{"add_issue_comment", `{"issue_number": 7, "body": "merge_pull_request into main"}`, "allow", "allow"},
		} {
			for managed, want := range map[bool]string{true: c.flow, false: c.plain} {
				x := flowProject(t, "work", "{}\n", managed)
				a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "mcp__" + server + "__" + c.tool, Cwd: x.Dir, Args: c.args})
				got := kind(a)
				if a.Kind == cli.Done && len(a.Warnings) > 0 {
					got = "warn"
				}
				if !strings.HasPrefix(got, want) {
					t.Errorf("%s of %s %s, flow %v: %s, want %s", c.tool, server, c.args, managed, got, want)
				}
			}
		}
	}
}

// A tool of GitHub that works on another repository is no act on this project; one that names this project, or none, is.
func TestSentinelToolsOfAnotherRepository(t *testing.T) {
	x := flowProject(t, "work", "{}\n", true) // its origin is /r/origin.git
	for args, want := range map[string]cli.Kind{`{"owner": "r", "repo": "origin", "branch": "main"}`: cli.Refusal, `{"owner": "R", "repo": "Origin", "branch": "main"}`: cli.Refusal,
		`{"branch": "main"}`: cli.Refusal, `{"owner": "r", "branch": "main"}`: cli.Refusal, `{"owner": "r", "repo": "other", "branch": "main"}`: cli.Done} {
		for _, tool := range []string{"push_files", "merge_pull_request"} {
			if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "mcp__x__" + tool, Cwd: "/w/proj", Args: args}); a.Kind != want {
				t.Errorf("%s %s: %+v", tool, args, a)
			}
		}
	}
}
