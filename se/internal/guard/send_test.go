package guard_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/testkit/toolcall"
)

// sending gives a repository at /w/proj on the branch work, whose remote origin is at the address and holds main. mark makes
// it an SE project. The person's private list has the term Jane Roe and calls git.example.org not public.
func sending(t *testing.T, address string, mark bool) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Install: "/home/p/.se", Home: "/home"})
	_ = tree.Seed("README.md", []byte("Jane Roe stands in an old file.\n"))
	if mark { // the rule on a push to main refuses some of these lines too: off, so that this one speaks
		_ = tree.Seed("se.yaml", []byte(level("process", "git.push-dev", "off", "files.outside", "off")))
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("first, by Jane Roe", false); err != nil {
		t.Fatal(err)
	}
	g.InitBare(address)
	if err := g.AddRemote("origin", address); err != nil {
		t.Fatal(err)
	}
	if err := g.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	if err := g.Fetch("origin", "main"); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("/home/p/.se/private.local", []byte("Jane Roe\nhost:git\\.example\\.org\n"))
	return sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}), // no Home, as in the daemon
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj", Install: "/home/p/.se"}, tree, g
}

const public = "https://github.com/o/r.git"

// commit commits the file with the text.
func commit(t *testing.T, tree *files.Fake, g *vcs.Fake, p, text, message string) {
	t.Helper()
	_ = tree.Seed(p, []byte(text))
	if _, err := g.Commit(message, nil, []string{p}); err != nil {
		t.Fatal(err)
	}
}

// refusedSend checks that the answer refuses with the rule private.send, says each of want, and holds no private text.
func refusedSend(t *testing.T, what string, a cli.Answer, want ...string) {
	t.Helper()
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "private.send") {
		t.Errorf("%s: %+v; want a refusal of private.send", what, a)
		return
	}
	for _, w := range want {
		if !strings.Contains(a.Note.Cause+a.Note.Remedy, w) {
			t.Errorf("%s: %+v; want it to say %q", what, a.Note, w)
		}
	}
	if strings.Contains(a.Note.Cause+a.Note.Remedy, "Roe") {
		t.Errorf("%s: the refusal holds the private text: %+v", what, a.Note)
	}
}

// F54.d: a push by an agent to a public host with a private term in it is refused, in a project of SE and in one that is not.
func TestForeignPushToPublicHostRefused(t *testing.T) {
	for _, mark := range []bool{false, true} {
		x, tree, g := sending(t, public, mark)
		commit(t, tree, g, "notes/a.md", "one\ntwo Jane Roe\n", "a note")
		for _, line := range []string{"git push origin work", "git push", "git push -u origin HEAD", "git push origin work:refs/heads/x", "git push --all origin",
			"git -C /w/proj push origin work", "cd /w/proj && git push origin work", "git push origin \"$(git branch --show-current)\"", "git push " + public + " work", "git push git@github.com:o/other.git work"} {
			refusedSend(t, fmt.Sprintf("SE project %v, %s", mark, line), call(t, x, line), "github.com", "notes/a.md line 2 column 5: private-term")
		}
		for _, line := range []string{"git push origin main", "git push origin --delete work", "git push --dry-run origin work", "git status", "git fetch origin", "git push origin :old"} {
			if a := call(t, x, line); a.Kind != cli.Done && strings.Contains(a.Note.Cause, "private.send") {
				t.Errorf("SE project %v, %s: %+v; it sends nothing private", mark, line, a)
			}
		}
	}
}

// F54.d: a host that the person's list calls not public, and a folder of this computer, get the same push with no check.
func TestPushToPrivateHostNotChecked(t *testing.T) {
	for _, address := range []string{"git@git.example.org:o/r.git", "/w/far.git"} {
		x, tree, g := sending(t, address, false)
		commit(t, tree, g, "notes/a.md", "Jane Roe\n", "a note")
		if a := call(t, x, "git push origin work"); a.Kind != cli.Done {
			t.Errorf("%s: %+v", address, a)
		}
	}
}

// F54.d: only what the push adds is read: an old file and an old commit with a private term stop nothing.
func TestOnlyOutgoingLinesChecked(t *testing.T) {
	x, tree, g := sending(t, public, false)
	commit(t, tree, g, "README.md", "Jane Roe stands in an old file.\nA new line.\n", "a line more")
	if a := call(t, x, "git push origin work"); a.Kind != cli.Done {
		t.Errorf("%+v", a)
	}
}

// F54.d: the message of a commit and a tag are read, too.
func TestSeededMessageAndAuthor(t *testing.T) {
	x, tree, g := sending(t, public, false)
	commit(t, tree, g, "a.md", "fine\n", "Fix\n\nas Jane Roe said")
	refusedSend(t, "a message", call(t, x, "git push origin work"), "the message of commit", "line 3")

	x, tree, g = sending(t, public, false)
	commit(t, tree, g, "a.md", "fine\n", "Fix")
	if err := g.Tag("v1", "for Jane Roe"); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"git push origin v1", "git push origin tag v1", "git push --tags"} {
		refusedSend(t, line, call(t, x, line), "tag v1")
	}
}

// F54.d: a pull request, an issue, a comment and a release with a private term are refused, from an option, a file and the
// line itself.
func TestCommentToPublicHostRefused(t *testing.T) {
	for _, mark := range []bool{false, true} {
		x, tree, _ := sending(t, public, mark)
		_ = tree.Seed("body.md", []byte("fine\nby Jane Roe\n"))
		for _, line := range []string{
			`gh issue comment 7 --body "ask Jane Roe"`, `gh issue create -t "Jane Roe" -b x`, `gh pr create --title x --body-file body.md`, `gh pr review 3 --comment --body="Jane Roe"`,
			`gh release create v1 --notes-file body.md`, `gh api repos/o/r/issues/7/comments -f body="Jane Roe"`, `gh api repos/o/r/issues/7/comments -F body=@body.md`,
			`gh api repos/o/r/issues --input body.md`, "gh pr comment 3 --body-file - <<'EOF'\nJane Roe\nEOF", `gh gist create body.md`, `gh pr edit 3 -bJane\ Roe`,
			`GH_HOST=github.com gh issue comment 7 -b "Jane Roe"`, `gh issue comment 7 -R acme.example.com/o/r -b "Jane Roe"`,
		} {
			refusedSend(t, line, call(t, x, line))
		}
		refusedSend(t, "a file that is not there", call(t, x, "gh pr create --title x --body-file nosuch.md"), "nosuch.md", "second call")
		tool := func(name, input string) cli.Answer {
			return Guard(t, x, sio.Event{Kind: "pre-tool", Name: name, Cwd: "/w/proj", Chat: "c1", Args: input})
		}
		refusedSend(t, "the comment tool", tool("mcp__github__add_issue_comment", `{"owner":"o","issue_number":7,"body":"ask Jane Roe"}`), "body column 5")
		refusedSend(t, "files of a push tool", tool("mcp__github__push_files", `{"files":[{"path":"a.md","content":"Jane Roe"}]}`), "files.0.content")
	}
}

// F54.d: a clean text goes as it is, a host of the person's own gets each text, and the log keeps no text of a tool.
func TestCreateSendsAsGiven(t *testing.T) {
	x, tree, _ := sending(t, public, true)
	_ = tree.Seed("body.md", []byte("fine\n"))
	for _, line := range []string{`gh issue create -t "A fault" -b "It fails."`, "gh pr create --title x --body-file body.md", "gh pr view 3", "gh issue list --search 'Jane Roe'",
		`gh issue comment 7 --hostname git.example.org -b "Jane Roe"`, `gh issue comment 7 -R git.example.org/o/r -b "Jane Roe"`} {
		if a := call(t, x, line); a.Kind != cli.Done {
			t.Errorf("%s: %+v", line, a)
		}
	}
	args := `{"body":"a secret remark","state":"closed"}`
	event, _ := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "session_id": "c1", "cwd": "/w/proj", "tool_name": "mcp__github__update_issue", "tool_input": json.RawMessage(args)})
	_, _, _, log := toolcall.Hook(t, x, string(event))
	if len(log) == 0 || slices.ContainsFunc(log, func(l string) bool { return strings.Contains(l, "remark") }) {
		t.Errorf("the log: %q; want the call that it refuses, with no text of it", log)
	}
}

// F54.d: the text that a worker hands in goes to an issue: se-flow is read in the shell and as a tool.
func TestFlowTextChecked(t *testing.T) {
	x, tree, _ := sending(t, public, false)
	_ = tree.Seed("card.md", []byte("# A card\nby Jane Roe\n"))
	for _, line := range []string{"node .flow/flow.html push 7 card.md", "node /x/flow.html new work-item card.md", `node .flow/flow.html send-back 7 --text="Jane Roe"`} {
		refusedSend(t, line, call(t, x, line))
	}
	refusedSend(t, "the tool", Guard(t, x, sio.Event{Kind: "pre-tool", Name: "mcp__flow__push", Cwd: "/w/proj", Args: `{"card":"7","file":"card.md"}`}), "card.md")
	if a := call(t, x, "node .flow/flow.html help"); a.Kind != cli.Done {
		t.Errorf("%+v", a)
	}
}

// F54.d: a line that commits and pushes is refused to a public host, for the guard cannot read the commit yet. What it cannot
// follow or read is refused, too.
func TestCommitAndPushInOneLine(t *testing.T) {
	x, tree, g := sending(t, public, false)
	commit(t, tree, g, "a.md", "fine\n", "Fix")
	refusedSend(t, "commit and push", call(t, x, "git commit -qam more && git push origin work"), "second call")
	refusedSend(t, "merge and push", call(t, x, "git merge other; git push"), "second call")
	refusedSend(t, "a variable", call(t, x, `git push "$REMOTE" work`), "with no variable")
	refusedSend(t, "a folder", call(t, x, `cd "$(mktemp -d)" && git push origin work`), "git -C")
	refusedSend(t, "an address of the call", call(t, x, "git -c remote.origin.pushurl=https://github.com/o/r push origin work"), "no setting of an address")
	commit(t, tree, g, "big.md", strings.Repeat("a line of text\n", 80000), "big")
	refusedSend(t, "a big push", call(t, x, "git push origin work"), "more than 512 KB", "se push")

	x, _, _ = sending(t, "/w/far.git", false)
	if a := call(t, x, "git commit -qam more && git push origin work"); a.Kind != cli.Done {
		t.Errorf("to a folder: %+v", a)
	}
}

// F54.d: the made-up names of a test stop no push of an agent; the folder of the person of this computer does, and so does a
// real form of a key, also in a test.
func TestMadeUpNamesOfATestPass(t *testing.T) {
	for text, passes := range map[string]bool{
		"cd /home/anna/x; mail jane@corp.net; PASSWORD=hunter22": true,
		"cd /home/jroe/x": false,
		"key ghp_" + "q7Zt2LmXv9KcR4sWb1Ny" + "E8uHd3PfJ6Ga5TkQ": false,
	} {
		x, tree, g := sending(t, public, false)
		x.Env = map[string]string{"HOME": "/home/jroe"}
		commit(t, tree, g, "a_test.go", text+"\n", "a test")
		if a := call(t, x, "git push origin work"); passes != (a.Kind == cli.Done) {
			t.Errorf("%q: %+v", text, a)
		}
	}
	x, tree, g := sending(t, public, false)
	commit(t, tree, g, "a.go", "// mail jane@corp.net\n", "code")
	refusedSend(t, "an address in code", call(t, x, "git push origin work"), "a.go line 1 column 9: email-address")
}

// A push from a folder that holds no repository sends nothing, so it passes, and git says why it fails.
func TestPushFromNoRepositoryPasses(t *testing.T) {
	x, _, _ := sending(t, public, false)
	x.VCS = vcs.NewFake(x.Files.(*files.Fake))
	if a := call(t, x, "git push origin main"); a.Kind != cli.Done {
		t.Errorf("%+v", a)
	}
}

// servers are names that a harness gives the server of GitHub.
var servers = []string{"github", "b6be2f0a-1533-41f3-8991-00692028c4db", "My_GitHub"}

// F54.d: each tool that writes on GitHub has its texts read, whatever its harness calls the server. A tool of another server that has a name
// like one of them, and one that only reads, go as before.
func TestEachToolThatWritesOnGitHubIsRead(t *testing.T) {
	x, _, _ := sending(t, public, false)
	at := `"owner":"o","repo":"r","note":"ask Jane Roe"}`
	for _, name := range []string{"create_release", "add_pull_request_review_comment", "create_pull_request_review", "submit_pending_pull_request_review", "add_comment_to_pending_review",
		"add_reply_to_pull_request_comment", "update_issue_comment", "push_files", "create_or_update_file", "delete_file", "sub_issue_write", "pull_request_review_write", "update_pull_request",
		"create_repository", "create_branch", "issue_write", "merge_pull_request", "create_gist", "label_write", "projects_write"} {
		for _, server := range servers {
			a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "mcp__" + server + "__" + name, Cwd: "/w/proj", Chat: "c1", Args: "{" + at})
			refusedSend(t, name+" of "+server, a, "note column 5")
		}
	}
	for tool, args := range map[string]string{"mcp__" + servers[0] + "__get_file_contents": "{" + at, "mcp__disk__delete_file": `{"path":"notes/Jane Roe.md"}`, "mcp__chat__send": "{" + at} {
		if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: tool, Cwd: "/w/proj", Chat: "c1", Args: args}); a.Kind != cli.Done && strings.Contains(a.Note.Cause, "private.send") {
			t.Errorf("%s: %+v", tool, a)
		}
	}
}

// F54.d: the files of a release and what curl sends to the API of GitHub are read before they go. A file that is no text holds none.
func TestFilesOfAReleaseAndCurlAreRead(t *testing.T) {
	x, tree, _ := sending(t, public, false)
	for p, s := range map[string]string{"dist/notes.txt": "fine\nby Jane Roe\n", "dist/fine.txt": "fine\n", "bin/se": "\x7fELF\x00by Jane Roe\n", "big.txt": strings.Repeat("a line of text\n", 80000)} {
		_ = tree.Seed(p, []byte(s))
	}
	const issues, assets = "https://api.github.com/repos/o/r/issues", "https://uploads.github.com/repos/o/r/releases/1/assets?name=a"
	for _, line := range []string{"gh release create v1 dist/notes.txt", "gh release create -d v1 --title x dist/fine.txt dist/notes.txt", "gh release new v1 -n x bin/se dist/notes.txt",
		"gh release upload v1 dist/notes.txt --clobber", "gh release upload v1 'dist/fine.txt#for Jane Roe'", "gh release upload v1 dist/*.txt", "cd dist && gh release upload v1 notes.txt",
		"cd dist && gh release upload v1 /w/proj/dist/notes.txt", "gh release upload v1 dist/nosuch.txt", "gh release upload v1 big.txt",
		`curl -X POST -H "Authorization: Bearer $T" ` + issues + ` -d '{"title":"ask Jane Roe"}'`, `curl -sSd '{"title":"ask Jane Roe"}' api.github.com/repos/o/r/issues`,
		"curl " + issues + " --data @dist/notes.txt", "curl --json @dist/notes.txt --url " + issues, "curl " + issues + " -d @- <<'EOF'\nJane Roe\nEOF",
		"curl --data-binary @dist/notes.txt '" + assets + "'", "curl -T dist/notes.txt '" + assets + "'", "curl -F 'file=@dist/notes.txt;type=text/plain' '" + assets + "'",
		"curl --data-urlencode 'body=ask Jane Roe' " + issues, "curl --data-urlencode body@dist/notes.txt " + issues} {
		refusedSend(t, line, call(t, x, line))
	}
	for _, line := range []string{"gh release create v1 dist/fine.txt bin/se", "gh release upload v1 bin/*", "gh release view v1", "gh release download v1", "curl " + issues, "curl " + issues + " -d '{\"title\":\"a fault\"}'",
		"curl --data-binary @bin/se '" + assets + "'", "curl https://git.example.org/x -d 'Jane Roe'"} {
		if a := call(t, x, line); a.Kind != cli.Done {
			t.Errorf("%s: %+v", line, a)
		}
	}
}

// F54.d: a text that comes out of a variable or of another command stops the call, for the guard cannot read it. The words of a
// here-document stand in the line, and they are read.
func TestATextFromElsewhereIsNotSent(t *testing.T) {
	x, _, _ := sending(t, public, false)
	for _, line := range []string{`gh issue comment 7 --body "$TEXT"`, `gh pr create --title x --body "$(cat notes.md)"`, "curl https://api.github.com/repos/o/r/issues -d \"$DATA\""} {
		refusedSend(t, line, call(t, x, line), "write the text to a file first")
	}
	const doc = "gh pr create --title x --body \"$(cat <<'EOF'\nWORDS\nEOF\n)\""
	refusedSend(t, "a here-document", call(t, x, strings.Replace(doc, "WORDS", "ask Jane Roe", 1)), "private-term")
	if a := call(t, x, strings.Replace(doc, "WORDS", "a fault", 1)); a.Kind != cli.Done {
		t.Errorf("a here-document with nothing private: %+v", a)
	}
}

// F54.d: a line of the private list lets a find pass, so only the person writes one, in each project.
func TestAnAgentWritesNoPrivateList(t *testing.T) {
	for _, mark := range []bool{false, true} {
		x, _, _ := sending(t, public, mark)
		const list = "/home/p/.se/private.local"
		for _, line := range []string{"echo off:secret >> " + list, "rm " + list, "cp a.txt ~/.se/private.local", "mv a " + list} {
			refusedSend(t, fmt.Sprintf("SE project %v, %s", mark, line), call(t, x, line), "the person changes the list")
		}
		a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Write", Cwd: "/w/proj", Chat: "c1", Args: `{"file_path":"` + list + `","content":"x"}`})
		refusedSend(t, fmt.Sprintf("SE project %v, the write tool", mark), a, "the person changes the list")
		if a := call(t, x, "cat "+list); a.Kind != cli.Done {
			t.Errorf("SE project %v, a read: %+v", mark, a)
		}
	}
}

// The finds of the second reader: a text goes out in each of these forms, and the sound ones of the same form pass. NAME is the
// private word, or a sound one.
func TestTheFormsThatAgentsUse(t *testing.T) {
	x, tree, _ := sending(t, public, false)
	_ = tree.Seed("secret.md", []byte("ask Jane Roe\n"))
	_ = tree.Seed("body.md", []byte("fine\n"))
	for _, line := range []string{
		`gh pr review 3 --comment --body "NAME"`, `gh pr review 3 -c -b "NAME"`, `gh pr create -d --body "NAME" --title x`, `gh pr create -d -t "NAME" -b x`,
		`gh pr create -db "NAME" -t x`, `gh pr merge 3 -s -d -b "NAME"`, `gh.exe issue comment 7 -b "NAME"`,
		"gh issue comment 5 -F - <<'EOF'\nNAME\nEOF", `echo "NAME" | gh issue comment 5 -F -`, "cat <<'EOF' | gh issue comment 5 -F -\nNAME `code`\nEOF",
		"cat > body.md <<'EOF'\nNAME, use `code` and $HOME\nEOF\ngh pr create --title x --body-file body.md",
		"cat > new.md <<'EOF'\nNAME\nEOF\nnode .flow/flow.html push 7 new.md",
		"gh pr create --title x --body \"$(cat <<'EOF'\nNAME: use `code` here, and $(date).\nEOF\n)\"",
		`gh gist create -d "NAME" body.md`, `gh gist edit abc123 -a body.md -d "NAME"`,
	} {
		refusedSend(t, line, call(t, x, strings.ReplaceAll(line, "NAME", "Jane Roe")), "private-term")
		if a := call(t, x, strings.ReplaceAll(line, "NAME", "a fault")); a.Kind != cli.Done {
			t.Errorf("%s, with nothing private: %+v", line, a.Note)
		}
	}
	for _, line := range []string{
		"cat secret.md | gh issue comment 5 --body-file -", "gh issue comment 5 -F - < secret.md", "cat secret.md | gh api repos/o/r/issues --input -",
		"cat secret.md | curl -d @- https://api.github.com/repos/o/r/issues", "cat secret.md | gh gist create -", "cat secret.md | gh gist create",
		"cp secret.md body.md && gh pr create --title x --body-file body.md", "cat secret.md > body.md; gh pr create --title x --body-file body.md",
		"cp secret.md new.md; node .flow/flow.html push 7 new.md", "gh pr create --title x --body \"$(cat <<EOF\n$TEXT\nEOF\n)\"",
	} {
		refusedSend(t, line, call(t, x, line), "the guard cannot read")
	}
	refusedSend(t, "PowerShell", Guard(t, x, sio.Event{Kind: "pre-tool", Name: "PowerShell", Cwd: "/w/proj", Chat: "c1", Args: `{"command":"gh issue create -t x -b \"Jane Roe\""}`}), "private-term")
	refusedSend(t, "a server of se-flow", Guard(t, x, sio.Event{Kind: "pre-tool", Name: "mcp__plugin_x_flow__push", Cwd: "/w/proj", Chat: "c1", Args: `{"file":"secret.md"}`}), "private-term")
}

// F54.d: what a push takes along beside its commits: the history to a new repository, the tags of a pattern, and the names.
func TestAPushTakesMoreThanItsBranch(t *testing.T) {
	x, tree, g := sending(t, public, false)
	refusedSend(t, "a new repository", call(t, x, "gh repo create o/new --public --source=. --push"), "README.md line 1")
	commit(t, tree, g, "a.md", "fine\n", "Fix")
	if err := g.Tag("v1", "for Jane Roe"); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"git push origin 'refs/tags/*'", "git push origin 'refs/*:refs/*'", "git push origin v1", "git push origin 'HEAD:refs/heads/for-Jane Roe'"} {
		refusedSend(t, line, call(t, x, line), "private-term")
	}
	for _, line := range []string{"git push origin work", "git checkout -b feat && git push -u origin feat", "git branch -M feat && git push -u origin feat", "git switch -c feat && git push -u origin HEAD"} {
		if a := call(t, x, line); a.Kind != cli.Done {
			t.Errorf("%s: %+v; it sends nothing private", line, a.Note)
		}
	}
}

// A refusal tells no token of an address and no private word of a path.
func TestARefusalTellsNothingPrivate(t *testing.T) {
	const token = "ghp_" + "q7Zt2LmXv9KcR4sWb1NyE8uHd3PfJ6Ga5TkQ"
	x, tree, g := sending(t, "https://x-access-token:"+token+"@github.com/o/r.git", false)
	commit(t, tree, g, "clients/Jane Roe.md", "ask Jane Roe\n", "a client")
	for _, line := range []string{`gh issue comment 7 --body "$TEXT"`, "git push origin work", "git -c url.https://u:" + token + "@github.com/.insteadOf=gh: push origin work",
		"git push https://u:" + token + "@github.com/o/r work"} {
		a := call(t, x, line)
		refusedSend(t, line, a)
		if strings.Contains(a.Note.Cause+a.Note.Remedy, token[:12]) {
			t.Errorf("%s: the refusal tells the token: %+v", line, a.Note)
		}
	}
}
