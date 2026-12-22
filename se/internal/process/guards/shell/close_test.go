package shell

import "testing"

// A line closes an issue by hand with gh issue close, or with a write of the state closed to the issue's path through
// gh api or curl. A read, a comment and a text that only speaks of it close nothing.
func TestCloses(t *testing.T) {
	r := Rules{Read: files(map[string]string{"close.graphql": "mutation { closeIssue(input: {issueId: 7}) { issue { id } } }",
		"close.json": `{"query": "mutation { closeIssue(input: {issueId: 7}) { issue { id } } }"}`, "done.json": `{"state" : "closed"}`, "note.json": `{"body":"{\"state\": \"closed\"}"}`})}
	for _, c := range []struct {
		line string
		hit  bool
	}{
		{"gh issue close 7", true},
		{"gh issue close 7 -R o/r --comment 'not needed'", true},
		{"gh issue -R o/r close 7", true},
		{"gh issue --repo=o/r close 7", true},
		{"gh.exe issue close 7", true},
		{"GH_TOKEN=x timeout 9 gh issue close 7", true},
		{"for n in 1 2; do gh issue close $n; done", true},
		{"gh api -X PATCH repos/o/r/issues/7 -f state=closed", true},
		{"gh api --method PATCH /repos/o/r/issues/7 -F state=closed -f state_reason=completed", true},
		{"gh api -X PATCH repos/{owner}/{repo}/issues/7 --raw-field=state=closed", true},
		{"gh api -XPATCH repos/o/r/issues/7 -fstate=closed", true},
		{"gh api -X PATCH repos/$R/issues/$n -f state=closed", true},
		{"gh api -X PATCH repos/o/r/issues/7 --input done.json", true},
		{"gh api -X PATCH repos/o/r/issues/7 --input=done.json", true},
		{"gh api -X PATCH repos/o/r/issues/7 --input - <<'EOF'\n{\"state\":\"closed\"}\nEOF", true},
		{`curl -X PATCH https://api.github.com/repos/o/r/issues/7 -d '{"state":"closed"}'`, true},
		{`curl -X PATCH -d@done.json https://api.github.com/repos/o/r/issues/7`, true},
		{`curl -X PATCH --data=@done.json https://api.github.com/repos/o/r/issues/7`, true},

		{`gh api graphql -f query='mutation { closeIssue(input: {issueId: "I_7"}) { issue { id } } }'`, true},
		{`gh api graphql -f query='mutation($i: ID!) { updateIssue(input: {id: $i, state: CLOSED}) { issue { id } } }' -f i=I_7`, true},
		{`gh api graphql -f query='mutation($s: IssueState) { updateIssue(input: {id: "I_7", state: $s}) { issue { id } } }' -f s=CLOSED`, true},
		{"gh api graphql -F query=@close.graphql", true},
		{"gh api graphql --input close.json", true},
		{"gh api graphql --input - <<'EOF'\n{\"query\": \"mutation { closeIssue(input: {issueId: 7}) { issue { id } } }\"}\nEOF", true},
		{`curl https://api.github.com/graphql -d '{"query": "mutation { closeIssue(input: {issueId: 7}) { issue { id } } }"}'`, true},
		{`gh api graphql -f query='{ repository(owner: "o", name: "r") { issues(states: CLOSED, first: 9) { nodes { id } } } }'`, false},
		{`gh api graphql -f query='mutation { updateIssue(input: {id: "I_7", state: OPEN}) { issue { id } } }'`, false},
		{"grep -rn 'closeIssue(' graphql", false},

		{"gh issue view 7", false},
		{"gh issue comment 7 --body close", false},
		{"gh issue list --state closed", false},
		{"gh issue reopen 7", false},
		{"gh pr close 7", false},
		{"gh api repos/o/r/issues/7", false},
		{"gh api 'repos/o/r/issues?state=closed'", false},
		{"gh api -X GET repos/o/r/issues -f state=closed", false},
		{"gh api -X PATCH repos/o/r/issues/7 -f state=open", false},
		{"gh api -X PATCH repos/o/r/issues/7 --input note.json", false},
		{"gh api -X PATCH repos/o/r/issues/7 --input missing.json", false},
		{`gh api -X PATCH repos/o/r/issues/7 -f 'body={"state":"closed"}'`, false},
		{"gh api repos/o/r/issues/7/comments -f body=state=closed", false},
		{"echo gh issue close 7", false},
		{"gh", false},
		{"gh issue", false},
		{"node flow.html push 7 card.md", false},
	} {
		runs, err := Runs(c.line, false, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.line, err)
		}
		hit := false
		for _, x := range runs {
			hit = hit || r.Closes(x.Words, x.Line)
		}
		if hit != c.hit {
			t.Errorf("%q closes an issue: %v; want %v", c.line, hit, c.hit)
		}
	}
	if (Rules{}).Closes([]string{"gh", "api", "repos/o/r/issues/7", "--input", "done.json"}, "") {
		t.Error("with no reader, a file is not judged")
	}
}
