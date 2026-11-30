package delegation

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"se/components/template"
)

// What the filing commands write passes the template it is filed under, read by the Go template
// engine: a routed body, the routed template (with the outside text as data); a body with its
// blockers named, the work template; and a work issue rendered from its fields reads as the
// hand-written one. They held work_tickets.py's routed_body and block in tests/test_templates.py
// until both went to Go.

const workBody = "<!-- se:fleet -->\n\n## Situation\n\nIssues follow a template nothing checks.\n\n## Problem\n\nAn issue without its Problem is filed as it is.\n\n## Goal\n\nOne engine checks the shape of every issue.\n\n## Approach\n\nA TOML file per template, read by one script.\nNot picked: JSON Schema, which holds no headings.\n\n## Package kind\n\nstandard\n\n## Blocked by\n\n<!-- Issues that must be closed first. -->\n\nNone\n\n## User requirement (verbatim)\n\n> make it   \"work\",\n>    please\n\n## Design owner\n\ndocs/design.md \"Templates\".\n\n## Requirements\n\n1. `make install-tools`: installs every tool\n   that the checks run, on a continued line.\n2. Issue tooling in `scripts/work_tickets.py`.\n\n## Acceptance\n\n- [ ] Setup reports every tool.\n- [ ] Tooling has tests.\n\n## Verification\n\n```sh\nuv run pytest\n```\n"

const (
	routing     = "## Requirements\n\n1. A routed requirement.\n\n## Package kind\n\nStandard, small.\n"
	outsideBody = "Please make the example work.\n\n## Steps to reproduce\n\n1. Run it.\n\n## Requirements\n\n1. An outside requirement.\n"
)

func seCatalog(t *testing.T) template.Catalog {
	t.Helper()
	se, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	c, err := seTemplates(se)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func refusedRules(found []template.Finding) []string {
	var rules []string
	for _, f := range found {
		if f.Severity == "refuse" {
			rules = append(rules, f.Field+": "+f.Rule)
		}
	}
	return rules
}

func TestARoutedBodyPassesTheRoutedTemplateAndTheOutsideTextStaysData(t *testing.T) {
	routed := seCatalog(t)["routed"]
	for _, enveloped := range []bool{false, true} {
		outside := outsideBody
		if enveloped {
			outside, _ = Envelope(outsideBody, "an outside issue", "NONE")
		}
		body := routedBody(outside, "Proposal: make it work", routing, "feat")
		doc := template.Parse(routed, body, nil)
		if rules := refusedRules(template.Check(routed, doc, nil)); len(rules) > 0 {
			t.Fatalf("enveloped %v: the routed template refuses %v", enveloped, rules)
		}
		want := template.Object{{Key: "routed_from", Value: "Proposal: make it work"},
			{Key: "requirements", Value: []any{"A routed requirement."}}, {Key: "package_kind", Value: "Standard, small."}}
		if !reflect.DeepEqual(doc.Fields, want) {
			t.Fatalf("enveloped %v: fields %#v", enveloped, doc.Fields)
		}
		for _, p := range doc.Parts {
			if (p.Kind == "field" || p.Kind == "unknown") && strings.Contains(p.Heading, "Steps to reproduce") {
				t.Fatalf("the outside text's heading %q reads as a routed field", p.Heading)
			}
		}
	}
	bare := routedBody(outsideBody, "Proposal: make it work", "## Requirements\n\n1. A routed requirement.\n", "feat")
	if !strings.Contains(bare, "### Package kind\n\nfeat") {
		t.Fatalf("a routing without a Package kind states none: %q", bare)
	}
	if rules := refusedRules(template.Check(routed, template.Parse(routed, bare, nil), nil)); len(rules) > 0 {
		t.Fatalf("the routed template refuses the default type: %v", rules)
	}
}

func TestABodyWithItsBlockersNamedPassesTheWorkTemplate(t *testing.T) {
	work := seCatalog(t)["work"]
	t.Chdir(filepath.Join("..", "..")) // the engine's rule dangling reads SE's scripts from its root
	once := blockedBody(workBody, 12)
	if !strings.Contains(once, "## Blocked by\n\nNone\n#12\n") {
		t.Fatalf("once: %q", once)
	}
	twice := blockedBody(blockedBody(strings.Replace(workBody, "None\n", "#3\n", 1), 4), 5)
	if !strings.Contains(twice, "## Blocked by\n\n#3\n#4\n#5\n") {
		t.Fatalf("twice: %q", twice)
	}
	if again := blockedBody(twice, 4); again != twice {
		t.Fatalf("a blocker named already is named again: %q", again)
	}
	title := "feat/templates-20261116"
	for _, body := range []string{once, twice} {
		if rules := refusedRules(template.Check(work, template.Parse(work, body, &title), nil)); len(rules) > 0 {
			t.Fatalf("the work template refuses %v in %q", rules, body)
		}
	}
	if got := template.Parse(work, twice, nil).Fields.Value("blocked_by"); !reflect.DeepEqual(got, []any{"#3", "#4", "#5"}) {
		t.Fatalf("blocked_by reads %#v", got)
	}
}

const handWritten = "## Situation\n\nS.\n\n## Problem\n\nP.\n\n## Goal\n\nG.\n\n## Approach\n\nA.\nNot picked: B.\n\n## Blocked by\n\n#7\n#9\n\n## Design owner\n\ndocs/x.md.\n\n## Requirements\n\n1. First.\n2. Second.\n\n## Acceptance\n\n- [ ] It works.\n\n## Verification\n\n```sh\nuv run pytest\n```\n"

func TestAWorkIssueRenderedFromFieldsReadsAsTheHandWrittenOne(t *testing.T) {
	work := seCatalog(t)["work"]
	rendered, err := template.RenderFields(work, template.Object{
		{Key: "situation", Value: "S."}, {Key: "problem", Value: "P."}, {Key: "goal", Value: "G."},
		{Key: "approach", Value: "A.\nNot picked: B."}, {Key: "blocked_by", Value: []any{"#7", "#9"}},
		{Key: "design_owner", Value: "docs/x.md."}, {Key: "requirements", Value: []any{"First.", "Second."}},
		{Key: "acceptance", Value: []any{template.Object{{Key: "done", Value: false}, {Key: "text", Value: "It works."}}}},
		{Key: "verification", Value: "uv run pytest"}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(requirementItems(rendered), requirementItems(handWritten)) {
		t.Fatalf("requirements: %v, hand-written %v", requirementItems(rendered), requirementItems(handWritten))
	}
	issue := func(body string) Issue {
		return Issue{Number: 1, Title: "feat/x-20261116", URL: "https://example.com/1", Body: body}
	}
	if got, want := plannedTickets(issue(rendered)), plannedTickets(issue(handWritten)); !reflect.DeepEqual(got, want) {
		t.Fatalf("tickets differ:\n%v\nhand-written\n%v", got, want)
	}
}

// Every body the starts send selects its template and passes it, as tests/test_templates.py's
// contract held the Python original's senders: the Started comment (claim, start), the answer to
// it (unclaim), the separate part's comment (start --separate) and the work issue's own body with
// its beat line set (start) or removed (unclaim), under its own labels.
func TestEveryBodyTheStartsSendSelectsItsTemplateAndPasses(t *testing.T) {
	catalog := seCatalog(t)
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	t.Chdir(se) // the engine's rule dangling reads SE's scripts from its root
	env := Env{SE: se}
	started, err := env.startedComment("feat-templates", "0123456789abcdef0123456789abcdef01234567")
	if err != nil {
		t.Fatal(err)
	}
	undone, err := interfaceMessage(se, "claim-undone", O("started", "https://github.com/alice/se/issues/5#issuecomment-1", "branch", "feat-templates"))
	if err != nil {
		t.Fatal(err)
	}
	beaten := withBeat(workBody, time.Date(2026, 11, 23, 8, 30, 0, 0, time.UTC))
	for _, c := range []struct {
		action, body, template string
		labels                 []string
	}{
		{"comment.create", started, "", nil},
		{"comment.create", undone + "\n", "", nil},
		{"comment.create", separateComment([]shared{{3, "other-work", []string{"scripts/work_tickets.py"}}}, "its own command"), "", nil},
		{"issue.edit", beaten, "work", []string{"work", "ready"}},
		{"issue.edit", withoutBeat(beaten), "work", []string{"work", "ready"}},
	} {
		chosen, found, err := template.Verdict(catalog, c.action, c.body, nil, template.Where{Labels: c.labels})
		if err != nil {
			t.Fatal(err)
		}
		name := ""
		if chosen != nil {
			name = chosen.Name
		}
		if name != c.template || len(refusedRules(found)) > 0 {
			t.Errorf("%s %q: template %q (want %q), refused %v", c.action, c.body, name, c.template, refusedRules(found))
		}
	}
}
