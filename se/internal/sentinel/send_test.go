package sentinel_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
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
	"se/internal/testkit/faults"
	"se/internal/testkit/toolcall"
)

// sending gives a repository at /w/proj on the branch work, whose remote origin is at the address and holds main. mark makes
// it an SE project. The person's private list has the term Jane Roe and calls git.example.org not public.
func sending(t *testing.T, address string, mark bool) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Install: "/home/p/.se", Home: "/home"})
	_ = tree.Seed("README.md", []byte("Jane Roe stands in an old file.\n"))
	if mark {
		_ = tree.Seed("se.yaml", []byte(level("git.push-dev", "off")))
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
			if mark && strings.Contains(line, "--all") {
				continue // in an SE project git.push-dev refuses it first: it writes the default branch
			}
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
			`gh release create v1 --notes-file body.md`, `gh issue new -t "Jane Roe" -b x`, `gh -R o/r issue create -t "Jane Roe" -b x`, `gh pr new --title x --body-file body.md`, `gh api repos/o/r/issues/7/comments -f body="Jane Roe"`, `gh api repos/o/r/issues/7/comments -F body=@body.md`,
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
		for _, server := range servers {
			refusedSend(t, "the comment tool of "+server, tool("mcp__"+server+"__add_issue_comment", `{"owner":"o","issue_number":7,"body":"ask Jane Roe"}`), "body column 5")
		}
		refusedSend(t, "files of a push tool", tool("mcp__github__push_files", `{"files":[{"path":"a.md","content":"Jane Roe"}]}`), "files.0.content")
	}
}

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

// F54.d: a text reaches gh and curl in many ways. What stands in the line, a file and a cat are read; what nobody can read before the line
// runs is refused, and the remedy is a second call. Neither holds up a clean text, a line that sends nothing, and a host that is not public.
func TestEachWayOfATextIsRead(t *testing.T) {
	x, tree, _ := sending(t, public, false)
	for p, s := range map[string]string{"body.md": "fine\nby Jane Roe\n", "fine.md": "fine\n", "q.graphql": "query { viewer { login } }\n"} {
		_ = tree.Seed(p, []byte(s))
	}
	const c, f, post = "gh issue comment 7 ", "gh issue comment 7 --body-file ", "curl https://api.github.com/repos/o/r/issues "
	for _, line := range []string{f + "- < body.md", "cat body.md | " + f + "-", "cat fine.md body.md | " + f + "-", "cat < body.md | " + f + "-", "cat fine.md | cat - body.md | " + f + "-",
		c + `-b "$(cat body.md)"`, c + `-b "$(< body.md)"`, c + "-b \"`cat body.md`\"", c + `-b "$(cat fine.md | cat - body.md)"`, "cd /w/proj && " + f + "- < body.md",
		post + "-d @- < body.md", "cat body.md | " + post + "-d @-", post + `-d "$(cat body.md)"`, "wget --post-file=body.md https://api.github.com/x", "wget --post-data='Jane Roe' https://api.github.com/x",
		"for p in body.md fine.md; do cat $p | " + f + "-; done", "for p in fine.md body.md; do " + f + "$p; done",
		"echo 'by Jane Roe' | " + f + "-", `printf 'by %s\n' 'Jane Roe' | ` + f + "-", f + "- <<< 'by Jane Roe'", c + "-b \"$(cat <<'EOF'\nby Jane Roe\nEOF\n)\"",
		"cat <<'EOF' | " + f + "-\nby Jane Roe\nEOF", "N='Jane Roe'; " + f + "- <<EOF\nby $N\nEOF", "sudo env A=1 " + c + `-b "$(cat body.md)"`} {
		refusedSend(t, line, call(t, x, line), "column")
	}
	for _, line := range []string{"cp body.md fine.md && " + f + "fine.md", "cat > fine.md <<'EOF'\nsecond\nEOF\n" + f + "fine.md", "echo more >> fine.md; " + f + "fine.md",
		"sed -i s/a/b/ fine.md && " + f + "fine.md", "cp body.md fine.md && " + f + "/w/proj/fine.md", "cp body.md fine.md; cat fine.md | " + f + "-", "echo x | tee fine.md; " + c + `-b "$(cat fine.md)"`,
		c + `-b "$BODY"`, c + `-b "$(sh make.sh)"`, "BODY=$(cat body.md); " + c + `-b "$BODY"`, `B=x; B+=$(cat body.md); ` + c + `-b "$B"`, "B=x; read B < body.md; " + c + `-b "$B"`,
		"export B=$(cat body.md); " + c + `-b "$B"`, "sort body.md | " + f + "-", f + "-", "(cat fine.md; cat body.md) | " + f + "-", "{ cat body.md; cat fine.md; } | " + f + "-", "for p in fine.md body.md; do cat $p; done | " + f + "-",
		f + "- <<EOF\nby $(cat body.md)\nEOF", post + "-d @- < $F", post + `-d "$BODY"`, f + `"$F"`, "cp body.md card.md; node .flow/flow.html new work-item card.md",
		"node .flow/flow.html push 7 $F", "while read l; do " + c + `-b "$l"; done < body.md`} {
		refusedSend(t, line, call(t, x, line), "second call")
	}
	for _, line := range []string{f + "- < fine.md", "cat fine.md | " + f + "-", c + `-b "$(cat fine.md)"`, "echo fine | " + f + "-", c + "-b \"$(cat <<'EOF'\nit's $5 and `x`\nEOF\n)\"",
		f + "- <<'EOF'\nfine $X\nEOF", f + "- <<EOF\na \"quoted\" text\nEOF", "mkdir -p dist && chmod +x fine.md && " + f + "fine.md", "cp body.md other.md && " + f + "fine.md", f + "fine.md > out.txt",
		"git add -A && git commit -qm x && " + f + "fine.md", "V=1.2; gh release create v$V --title \"v$V\" --notes-file fine.md", c + `-b "$((1+2)) places"`, "N=7; gh issue comment $N -b fine",
		"gh issue view $N", `gh issue list --search "$Q"`, `gh pr view "$(git branch --show-current)"`, `gh api -X GET repos/o/r/issues -f state="$S"`, `gh api "repos/$R/issues"`,
		`gh api graphql -f query='query($o: String!) { x }' -f o="$OWNER"`, "gh api graphql -F query=@q.graphql", `curl -G https://api.github.com/search/issues -d q="$Q"`,
		"cat body.md | sort", `echo "$(cat body.md)" > other.md`, "cat body.md | curl https://git.example.org/x -d @-", "gh pr list | cat - body.md", "node .flow/flow.html look $N",
		`gh issue comment 7 -R git.example.org/o/r -b "$(cat body.md)"`, "cp body.md fine.md && gh issue comment 7 -R git.example.org/o/r --body-file fine.md"} {
		if a := call(t, x, line); a.Kind != cli.Done && strings.Contains(a.Note.Cause, "private.send") {
			t.Errorf("%s: %+v; want it to pass", line, a)
		}
	}
}

// F54.d: a gh repo create that pushes sends the whole history, so it is read as a push is. One that sends nothing goes on.
func TestANewRepositoryOnGitHubGetsNoPrivateHistory(t *testing.T) {
	for _, address := range []string{public, "git@git.example.org:o/r.git"} { // where the folder pushes to today says nothing of the new place
		x, _, _ := sending(t, address, false)
		for _, line := range []string{"gh repo create o/x --public --source . --push", "gh repo create o/x --private --source=/w/proj --push", "gh repo new o/x -s . --push --remote up", "cd notes && gh repo create x --push -s .."} {
			refusedSend(t, line, call(t, x, line), "github.com", "README.md line 1")
		}
		refusedSend(t, "a folder that nobody can read", call(t, x, `gh repo create o/x --push --source "$D"`), "cannot follow")
		refusedSend(t, "a commit first", call(t, x, "git commit -qam more && gh repo create o/x --push --source ."), "second call")
		for _, line := range []string{"gh repo create o/x --public", "gh repo create o/x --public --source .", "gh repo create o/x --source . --push=false", "gh repo view o/x", "gh repo create git.example.org/o/x --source . --push"} {
			if a := call(t, x, line); a.Kind != cli.Done {
				t.Errorf("%s: %+v", line, a)
			}
		}
	}
}

// F54.d: the name of a file of a release or a gist goes out with it, and no refusal says a private name. The ID of a gist and the name
// that -f gives are no files here.
func TestNamesOfFilesAndGists(t *testing.T) {
	x, tree, _ := sending(t, public, false)
	for p, s := range map[string]string{"dist/Jane Roe.txt": "fine\n", "dist/of Jane Roe.md": "by Jane Roe\n", "bin/Jane Roe": "\x7fELF\x00", "a/Jane Roe/fine.md": "fine\n", "x.md": "fine\n", "body.md": "by Jane Roe\n"} {
		_ = tree.Seed(p, []byte(s))
	}
	for _, line := range []string{"gh release upload v1 'dist/Jane Roe.txt'", "gh release create v1 dist/*.txt", "gh release upload v1 'bin/Jane Roe'", "gh gist create 'dist/Jane Roe.txt'", "gh gist edit 5f0a -a 'dist/Jane Roe.txt'"} {
		refusedSend(t, line, call(t, x, line), "the name of a file column 1")
	}
	for _, line := range []string{"gh release upload v1 'dist/of Jane Roe.md'", "gh issue comment 7 --body-file 'dist/of Jane Roe.md'", "gh issue comment 7 --body-file 'no Jane Roe.md'", "gh gist create body.md",
		"gh gist edit 5f0a -f a.md body.md", "gh gist edit 5f0a --add body.md", "gh gist create -f a.md - < body.md", "cat body.md | gh gist create", "gh gist create -d 'of Jane Roe' x.md", "gh gist create -f 'Jane Roe.md' - < x.md"} {
		refusedSend(t, line, call(t, x, line))
	}
	for _, line := range []string{"gh gist edit 5f0a -f a.md x.md", "gh gist create -f a.md - < x.md", "echo fine | gh gist create -f a.md -", "gh gist edit 5f0a -f a.md", "gh gist create x.md -p", "gh gist edit 5f0a --add x.md",
		"gh gist view 5f0a", "gh gist list", "gh release upload v1 'a/Jane Roe/fine.md'"} { // of a path only the name goes out
		if a := call(t, x, line); a.Kind != cli.Done {
			t.Errorf("%s: %+v", line, a)
		}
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

// folders is a disk on which docs and the project are folders: they do not read.
type folders struct{ sio.Files }

func (f folders) Read(p string) ([]byte, error) {
	if strings.HasSuffix(p, "docs") || strings.HasSuffix(p, "proj") {
		return nil, errors.New("is a directory")
	}
	return f.Files.Read(p)
}

// F54.d: the text that a worker hands in goes to an issue: se-flow is read in the shell and as a tool.
func TestFlowTextChecked(t *testing.T) {
	x, tree, _ := sending(t, public, false)
	_ = tree.Seed("card.md", []byte("# A card\nby Jane Roe\n"))
	for _, line := range []string{"node .flow/flow.html push 7 card.md", "node /x/flow.html new work-item card.md", `node .flow/flow.html release 7 --text="Jane Roe"`} {
		refusedSend(t, line, call(t, x, line))
	}
	refusedSend(t, "the tool", Guard(t, x, sio.Event{Kind: "pre-tool", Name: "mcp__flow__push", Cwd: "/w/proj", Args: `{"card":"7","file":"card.md"}`}), "card.md")
	if a := call(t, x, "node .flow/flow.html help"); a.Kind != cli.Done {
		t.Errorf("%+v", a)
	}
	x.Files = folders{x.Files} // a path of a tool for GitHub is one there, whatever stands here
	for _, p := range []string{"docs", "./", "card.md"} {
		if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "mcp__github__get_file_contents", Cwd: "/w/proj", Args: `{"owner":"o","repo":"r","path":"` + p + `"}`}); a.Kind != cli.Done {
			t.Errorf("a read of %s on GitHub: %+v", p, a)
		}
	}
}

// What the sentinel cannot read does not go out: with any call of a door failing for good, a push and a card with a private text are
// not let through.
func TestNoFaultLetsAPrivateTextOut(t *testing.T) {
	for name, send := range map[string]func(x sio.IO) cli.Answer{
		"a push":                     func(x sio.IO) cli.Answer { return call(t, x, "git push origin work") },
		"a push that names no place": func(x sio.IO) cli.Answer { return call(t, x, "git push") },
		"a card in the shell":        func(x sio.IO) cli.Answer { return call(t, x, "node .flow/flow.html push 7 card.md") },
		"a card": func(x sio.IO) cli.Answer {
			return Guard(t, x, sio.Event{Kind: "pre-tool", Name: "mcp__flow__push", Cwd: "/w/proj", Args: `{"card":"7","file":"card.md"}`})
		},
	} {
		faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
			x, tree, g := sending(t, public, false)
			commit(t, tree, g, "a.md", "by Jane Roe\n", "Fix")
			_ = tree.Seed("card.md", []byte("# A card\nby Jane Roe\n"))
			if a := send(d.Wrap(x)); a.Kind == cli.Done {
				t.Errorf("%s: %s fails, and it goes out: %+v", name, d.Last, a)
			}
		})
	}
}

// F54.d: a line that commits and pushes is refused to a public host, for the sentinel cannot read the commit yet. What it cannot
// follow or read is refused, too.
func TestCommitAndPushInOneLine(t *testing.T) {
	x, tree, g := sending(t, public, false)
	commit(t, tree, g, "a.md", "fine\n", "Fix")
	refusedSend(t, "commit and push", call(t, x, "git commit -qam more && git push origin work"), "second call")
	refusedSend(t, "merge and push", call(t, x, "git merge other; git push"), "second call")
	far := ""
	for i := range 10 + 1 {
		far += "git -C /w/r" + strconv.Itoa(i) + " push origin work; "
	}
	refusedSend(t, "many folders", call(t, x, far), "fewer folders")
	many := ""
	for i := range 40 + 1 {
		many += "git push origin b" + strconv.Itoa(i) + "; "
	}
	refusedSend(t, "many pushes that differ", call(t, x, many), "different pushes")
	if a := call(t, x, strings.Repeat("git push origin work; ", 100)); a.Kind != cli.Done {
		t.Errorf("one push many times: %+v; want it read as one", a)
	}
	refusedSend(t, "a variable", call(t, x, `git push "$REMOTE" work`), "with no variable")
	refusedSend(t, "a folder", call(t, x, `cd "$(mktemp -d)" && git push origin work`), "git -C")
	refusedSend(t, "an address of the call", call(t, x, "git -c remote.origin.pushurl=https://github.com/o/r push origin work"), "no setting of an address")
	commit(t, tree, g, "big.md", strings.Repeat(strings.Repeat("a line of text ", 100)+"\n", 800), "big")
	refusedSend(t, "a big push", call(t, x, "git push origin work"), "more than 1 MB", "se push")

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

// A plain git push goes to the remote of the branch, else to origin, whatever remote comes first by its name.
func TestAPlainPushIsReadForTheRemoteThatGitTakes(t *testing.T) {
	x, tree, g := sending(t, public, false)
	g.InitBare("/w/backup.git")
	if err := g.AddRemote("backup", "/w/backup.git"); err != nil {
		t.Fatal(err)
	}
	commit(t, tree, g, "a.md", "by Jane Roe\n", "Fix")
	refusedSend(t, "to origin", call(t, x, "git push"))
}

// A push from a folder that holds no repository sends nothing, so it passes, and git says why it fails.
func TestPushFromNoRepositoryPasses(t *testing.T) {
	x, _, _ := sending(t, public, false)
	x.VCS = vcs.NewFake(x.Files.(*files.Fake))
	if a := call(t, x, "git push origin main"); a.Kind != cli.Done {
		t.Errorf("%+v", a)
	}
}
