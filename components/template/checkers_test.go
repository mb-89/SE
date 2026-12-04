package template

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kern/v4/index"
)

// Each of SE's adapters SE#1683 left to Python is judged in Go (the retro and the overhaul are
// fielded templates since SE#1678): the verb check passes the text
// its writer writes and refuses a broken one with its checker's own refusal.
func TestTheVerbCheckJudgesEachOfSEsAdapters(t *testing.T) {
	startComponent(t)
	block := "```yaml\n%s\n```\n"
	review := `{"pull": 7, "verdict": "pass", "head": "0123456789abcdef0123456789abcdef01234567", "landed": true, "acceptance": [{"item": "It works.", "evidence": "tests pass"}], "findings": [], "clean": ["the code"]}`
	subject := "Integrate plain-issue-titles"
	cases := []struct {
		template, passes, refused, refusal string
		title                              *string
	}{
		{"field-report", fieldReport(t, "**Result:** complete"), fieldReport(t, "**Result:** done"), "Result must be exactly complete or partial", nil},
		{"merge-message", "A body.\n\nRelease-kind: minor\n", "A body.\n", "it states no kind", &subject},
		{"review", "<!-- se:review -->\n" + sprintf(block, review), "<!-- se:review -->\n" + sprintf(block, strings.Replace(review, `"pass"`, `"decline"`, 1)), "A decline needs the evidence", nil},
	}
	for _, c := range cases {
		for _, body := range []string{c.passes, c.refused} {
			request := map[string]any{"template": c.template, "body": body}
			if c.title != nil {
				request["title"] = *c.title
			}
			answer, err := Component.Serve(context.Background(), "check", request)
			if err != nil {
				t.Fatalf("%s: check failed: %v", c.template, err)
			}
			var checked Checked
			if err := index.Recode(answer, &checked); err != nil {
				t.Fatal(err)
			}
			if body == c.passes && checked.Refused {
				t.Errorf("%s: the text its writer writes is refused: %+v", c.template, checked.Findings)
			}
			if body == c.refused && (!checked.Refused || !strings.Contains(asJSON(checked.Findings), c.refusal)) {
				t.Errorf("%s: a broken text is not refused for %q: %+v", c.template, c.refusal, checked.Findings)
			}
		}
	}
}

// obs-html, 4 Dec: a description GitHub stored with CRLF line endings passed the check, and its
// Branch tip went unread. Whatever its line endings, a report the check accepts names its tip.
func TestAReportTheCheckAcceptsNamesItsBranchTipWhateverItsLineEndings(t *testing.T) {
	startComponent(t)
	lf := fieldReport(t, "**Result:** complete")
	for _, body := range []string{lf, strings.ReplaceAll(lf, "\n", "\r\n")} {
		answer, err := Component.Serve(context.Background(), "check", map[string]any{"template": "field-report", "body": body})
		if err != nil {
			t.Fatal(err)
		}
		var checked Checked
		if err := index.Recode(answer, &checked); err != nil {
			t.Fatal(err)
		}
		if checked.Refused {
			t.Errorf("the check refuses a report (CRLF %v): %+v", strings.Contains(body, "\r"), checked.Findings)
		}
		if tip := BranchTip(body); tip != "abcdef1" {
			t.Errorf("Branch tip of a report (CRLF %v) = %q, want abcdef1", strings.Contains(body, "\r"), tip)
		}
	}
}

// An adapter written wrong for its checker fails the check, naming the checker, as the Python
// engine's TemplateError does; it never passes.
func TestAnAdapterWrittenWrongFailsTheCheck(t *testing.T) {
	note := "---\nname: report\nversion: 1.0.0\nkind: document\ntags: [\"test\"]\nreader: fleet\nsays: A report.\nchecker: work_tickets:field_report_problems\napplies:\n  actions: [\"comment.create\"]\nadapter:\n  with:\n    issue_body: \"x\"\n---\n"
	catalog, err := loadFixture(map[string]string{"report.md": note})
	if err != nil {
		t.Fatal(err)
	}
	report := catalog["report"]
	_, err = CheckText(report, Parse(report, "Text.\n", nil), nil)
	if err == nil || !strings.Contains(err.Error(), "templates/report.md: work_tickets:field_report_problems failed (NotImplementedError") {
		t.Fatalf("an adapter that hands the field report's checker an issue body did not fail the check: %v", err)
	}
}

func sprintf(format, value string) string { return strings.Replace(format, "%s", value, 1) }

func fieldReport(t *testing.T, result string) string {
	return "<!-- se:field-report -->\n**Work issue:** #12  **Branch:** `b`  " + result + `
**Tested against ` + "`main`" + `:** ` + "`0123456`" + `
**Branch tip:** ` + "`abcdef1`" + `
**Release kind:** patch — a fix

## User requirement (quoted back)

> It.

## Delivered

| Work issue item | Result | Commits | Evidence |
|---|---|---|---|
| 1 | done | a | b |

**Commit groupings:** None

## Not delivered

None

## Removed behaviour, deleted or weakened tests, and authored prose

None

## Review responses

None

## Decisions

None

## Spec gaps

None

## Learnings

None

## Tickets for other repositories

None

## Retro

` + questions(t) + `
<!-- se:field-report:end -->
`
}

// questions is the standing questions answered, one "###" section each: "None." where a question
// takes it, else one plain answer (templates/standing-questions.md 2.0.0 refuses "None." for its
// tooling questions).
func questions(t *testing.T) string {
	t.Helper()
	block, err := standingQuestionsAt(FieldReportCheck{SE: seCheckout()}, "")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, item := range block.Fields {
		answer := "None."
		if !item.NoneOK && item.Required {
			answer = "The focused tests, about a minute, as the suite built first."
		}
		b.WriteString("### " + item.Heading + "\n\n" + answer + "\n\n")
	}
	return b.String()
}

// A project's own pull request template decides its field report, except where --templates names a
// folder: then the template of the checkout holding it, SE's for SE's templates.
func TestTemplatesNamingSEsFolderBringSEsPullRequestTemplate(t *testing.T) {
	se := seCheckout()
	project := t.TempDir()
	own := filepath.Join(project, filepath.FromSlash(PullTemplate))
	if err := os.MkdirAll(filepath.Dir(own), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(own, []byte("<!-- se:field-report -->\nthe project's own\n<!-- /se:field-report -->\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if home := (FieldReportCheck{SE: se, Root: project}).pullHome(); home != project {
		t.Fatalf("without --templates the report follows %s, not the project's own", home)
	}
	named := FieldReportCheck{SE: se, Root: project, Templates: filepath.Join(se, TemplatesFolder)}
	if home := named.pullHome(); filepath.Clean(home) != filepath.Clean(se) {
		t.Fatalf("--templates naming SE's folder follows %s, not SE's %s", home, se)
	}
}
