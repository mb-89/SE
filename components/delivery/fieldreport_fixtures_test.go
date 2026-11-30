// se:template se/go-package 1.0.0

package delivery_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"se/components/delegation"
	"se/components/delivery"
	"se/components/template"
)

// The field report's fixtures, as tests/test_work_ticket_issues.py held them for its Python
// original: a work issue, the report that answers it, and a worker's checkout on its branch with
// intake's records, the issue answered by a fake gh.

const (
	frBranch = "feature/example-20261104"
	frURL    = "https://git.example/owner/repo/issues/5"
	frRepo   = "git.example/owner/repo"
	frBody   = "## Goal\n\nMake the example work.\n\n## User requirement (verbatim)\n\n> make it \"work\", please\n\n" +
		"## Design owner\n\ndocs/design.md \"Example\".\n\n## Requirements\n\n1. `make install-tools`: installs every tool.\n" +
		"   Continued line of the first requirement.\n2. Issue tooling in `scripts/work_tickets.py`.\n\n## Acceptance\n\n" +
		"- [ ] Setup reports every tool.\n- [ ] Tooling has tests.\n\n## Verification\n\n```powershell\n## not a heading inside a fence\nuv run pytest\n```\n"
	frEvidence = "| Requirement 1 | complete | `abc1234` | `test`: passed |\n| Requirement 2 | complete | `abc1234` | `test`: passed |\n" +
		"| Acceptance 1 | complete | `abc1234` | `test`: passed |\n| Acceptance 2 | complete | `abc1234` | `test`: passed |"
	frBegin = "<!-- se:field-report -->"
	frEnd   = "<!-- se:field-report:end -->"
	frRow2  = "| Requirement 2 | complete | `abc1234` | `test`: passed |\n"
)

// seRoot is SE's checkout these tests run in, whose pull request template and standing questions
// a field report follows.
func seRoot(t *testing.T) string {
	t.Helper()
	if theSERoot == "" {
		t.Fatal("no SE checkout above the package's folder")
	}
	return theSERoot
}

// theSERoot is SE's checkout, two folders above the package's, as the test binary starts in it.
var theSERoot, _ = filepath.Abs(filepath.Join("..", ".."))

// standingFields are the standing questions of SE's checkout.
func standingFields(t *testing.T) []*template.Field {
	t.Helper()
	own, err := template.LoadFolder(filepath.Join(seRoot(t), template.TemplatesFolder), template.SERepository)
	if err != nil {
		t.Fatal(err)
	}
	return own["standing-questions"].Fields
}

// answeredQuestions are the standing questions as a field report answers them: the first and each
// that "None" cannot answer, then "None" for the rest.
func answeredQuestions(t *testing.T) string {
	var b strings.Builder
	for i, item := range standingFields(t) {
		if !item.InBody() {
			continue
		}
		answer := "None."
		if i == 0 || !item.NoneOK {
			answer = "The tests."
		}
		fmt.Fprintf(&b, "### %s\n\n%s\n", item.Heading, answer)
	}
	return b.String()
}

// completeReport is a field report that follows the template and answers frBody.
func completeReport(t *testing.T) string {
	return frBegin + "\n**Work issue:** #5  **Branch:** `feature/example-20261104`  **Result:** complete\n" +
		"**Tested against `main`:** `abc1234`\n**Branch tip:** `abc1234`\n**Release kind:** minor — adds an example command\n\n" +
		"## User requirement (quoted back)\n\n> make it \"work\", please\n\n## Delivered\n\n" +
		"| Work issue item | Result | Commits | Evidence |\n|---|---|---|---|\n" + frEvidence + "\n\n**Commit groupings:** None\n\n" +
		"## Not delivered\n\nNone\n\n## Removed behaviour, deleted or weakened tests, and authored prose\n\nNone\n\n" +
		"## Review responses\n\nNone\n\n## Decisions\n\n| Decision | Alternatives | Rationale | Confidence |\n|---|---|---|---|\n\n" +
		"## Spec gaps\n\nNone.\n\n## Learnings\n\n| Kind | What | Where |\n|---|---|---|\n" +
		"| learning | A generated page is rebuilt with its source, in the same commit. | `guidance/generated.md` |\n" +
		"| small fix | A stale link to the old settings page. | `docs/settings.md` |\n\n## Tickets for other repositories\n\nNone\n\n" +
		"## Retro\n\n" + answeredQuestions(t) + frEnd + "\n"
}

// withRequirement3 is report with an evidence row for Requirement 3 too.
func withRequirement3(report string) string {
	return strings.Replace(report, frRow2, frRow2+strings.Replace(frRow2, "Requirement 2", "Requirement 3", 1), 1)
}

var questionComment = regexp.MustCompile(`(?m)^(### [^\n]+\n\n)<!-- (\w+): [^\n]*-->$`)

// fillEvidenceRows is report, as field-report --draft writes it, with its evidence rows, its
// Release kind's reason and its standing questions filled in.
func fillEvidenceRows(t *testing.T, report string) string {
	open := map[string]bool{}
	for _, item := range standingFields(t) {
		open[item.Name] = !item.NoneOK
	}
	answered := questionComment.ReplaceAllStringFunc(report, func(m string) string {
		parts := questionComment.FindStringSubmatch(m)
		if open[parts[2]] {
			return parts[1] + "The tests."
		}
		return parts[1] + "None."
	})
	return strings.ReplaceAll(strings.ReplaceAll(answered, "|---|---|---|---|", "|---|---|---|---|\n"+frEvidence), "<reason>", "adds an example command")
}

// fakeIssue is the work issue as the fake gh answers it now.
type fakeIssue struct {
	body     string
	comments []map[string]any
	labels   []any // its labels' names; nil: work
	title    string
}

// labelList is the issue's labels as GitHub answers them.
func (i *fakeIssue) labelList() []any {
	names := i.labels
	if names == nil {
		names = []any{"work"}
	}
	var list []any
	for _, name := range names {
		list = append(list, map[string]any{"name": name})
	}
	return list
}

// name is the issue's title, frBranch where it sets none.
func (i *fakeIssue) name() string {
	if i.title == "" {
		return frBranch
	}
	return i.title
}

func (i *fakeIssue) comment(id, body string) {
	i.comments = append(i.comments, map[string]any{"id": id, "user": map[string]any{"login": "dispatcher"}, "body": body,
		"created_at": "2026-11-04T11:00:00Z", "html_url": frURL + "#issuecomment-" + id})
}

// worker is a worker's checkout on frBranch, a commit beyond main, with SE's checkout the one these
// tests run in.
func worker(t *testing.T, seToml string) *fixture {
	t.Helper()
	t.Setenv("SE_ROOT", seRoot(t))
	f := newFixture(t, seToml)
	f.git("checkout", "-q", "-b", frBranch)
	f.commit(map[string]string{"work.txt": "work"}, "Work")
	return f
}

// answering signs gh in and answers its reads of work issue 5 from issue.
func (f *fixture) answering(issue *fakeIssue) {
	f.signedIn()
	f.runs.on(gh("api"), func(p delivery.Program) delivery.Done {
		path := apiPath(p)
		switch {
		case path == "repos/owner/repo/issues/5":
			data, _ := json.Marshal(map[string]any{"number": 5, "title": issue.name(), "body": issue.body, "html_url": frURL,
				"updated_at": "2026-11-04T10:00:00Z", "comments": len(issue.comments), "labels": issue.labelList()})
			return answered(string(data))
		case strings.HasPrefix(path, "repos/owner/repo/issues/5/comments"):
			data, _ := json.Marshal(issue.comments)
			return answered(string(data))
		}
		f.t.Errorf("no fake answers gh %v", p.Argv)
		return delivery.Done{Code: 1, Stderr: "HTTP 404"}
	})
}

// intake records issue as intake does: its snapshot, its comments and its body as read.
func (f *fixture) intake(issue *fakeIssue) {
	f.t.Helper()
	comments := []any{}
	newest := ""
	for _, c := range issue.comments {
		comments = append(comments, delegation.O("id", c["id"], "author", "dispatcher", "createdAt", c["created_at"], "url", c["html_url"], "body", c["body"]))
		newest = fmt.Sprint(c["id"])
	}
	var labels []any
	for _, label := range issue.labelList() {
		labels = append(labels, delegation.O("name", label.(map[string]any)["name"]))
	}
	record := delegation.O("repo", frRepo, "number", 5, "url", frURL, "title", issue.name(), "body", issue.body,
		"updatedAt", "2026-11-04T10:00:00Z", "labels", labels, "comments", comments)
	work := filepath.Join(f.root, ".se", "work")
	write(f.t, filepath.Join(work, "issue.json"), delegation.Dumps(record, true)+"\n")
	f.commentsRead(len(comments), newest)
	f.bodyRead(issue.body)
}

func (f *fixture) commentsRead(count int, newest string) {
	data, _ := json.Marshal(map[string]any{"count": count, "newest": newest})
	write(f.t, filepath.Join(f.root, ".se", "work", "comments-read.json"), string(data)+"\n")
}

func (f *fixture) bodyRead(body string) {
	data, _ := json.Marshal(map[string]any{"sha256": delegation.BodyHash(body)})
	write(f.t, filepath.Join(f.root, ".se", "work", "body-read.json"), string(data)+"\n")
}

// check runs `se delivery field-report --check file` in the worker's checkout, with args.
func (f *fixture) check(file string, args ...string) (int, string, string) {
	f.t.Helper()
	return f.run(append([]string{"field-report", "--check", file, "--worktree", f.root}, args...)...)
}

// draft runs `se delivery field-report --draft file` in the worker's checkout, with args.
func (f *fixture) draft(file string, args ...string) (int, string, string) {
	f.t.Helper()
	return f.run(append([]string{"field-report", "--draft", file, "--worktree", f.root}, args...)...)
}

// read is the text of the file at path.
func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// short is a commit of the checkout as `git rev-parse --short` names it.
func (f *fixture) short(rev string) string { return f.git("rev-parse", "--short", rev) }
