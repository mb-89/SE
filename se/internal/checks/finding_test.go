package checks

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/checks/boundary"
	"se/internal/checks/designinput"
	"se/internal/checks/designoutput"
	"se/internal/hub/fakehub"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// idForm is the id rule K2: <rule>@<path>, then :<line> or #<part>; or <rule> alone.
var idForm = regexp.MustCompile(`^[a-z0-9.-]+(@[^@:#\s]+(:[1-9][0-9]*|#[a-z0-9.-]+)?)?$`)

// plantedGit is a Go file outside the Git boundary that runs git.
const plantedGit = `package plant

import "os/exec"

func f() {
	_ = exec.Command("git", "status")
}
`

// everyFinding runs each check that exists on a planted sample, and shapes one finding of each old rule.
func everyFinding(t *testing.T) map[string][]msg.Finding {
	t.Helper()
	out := map[string][]msg.Finding{}
	b, err := boundary.Git(fstest.MapFS{"internal/plant/p.go": {Data: []byte(plantedGit)}}, nil)
	if err != nil {
		t.Fatalf("boundary.Git: %v", err)
	}
	out["VC1.3 boundary"] = b
	out["DI1.1 design input"] = designinput.CheckFile("prelim/design-input/X1.md", []byte("---\nid: X1\n---\n# X1\n"))
	out["DI1.2 design output"] = designoutput.CheckFile("docs/packages/X1-output.md", []byte("# X1\n\n"+designoutput.Heading+"\n"))
	rules := mapsKeys(levels())
	slices.Sort(rules)
	for _, rule := range rules {
		f, err := Shape(Finding{Rule: rule, Path: "docs/a.md", Line: 3, Severity: levels()[rule],
			Cause: "a planted cause of " + rule, Remedy: "a planted remedy of " + rule})
		if err != nil {
			t.Errorf("Shape of %s: %v", rule, err)
			continue
		}
		out["old "+rule] = append(out["old "+rule], f)
	}
	for name, fs := range out {
		if len(fs) == 0 {
			t.Errorf("%s: the planted sample gives no finding", name)
		}
	}
	return out
}

func mapsKeys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// T1 (card): each existing check emits the one shape.
func TestEveryCheckEmitsTheShape(t *testing.T) {
	for name, fs := range everyFinding(t) {
		for i := range fs {
			f := fs[i]
			if err := f.Check(); err != nil {
				t.Errorf("%s: %v", name, err)
			}
			for part, v := range map[string]string{"cause": f.Cause, "expectation": f.Expectation, "remedy": f.Remedy} {
				if strings.TrimSpace(v) == "" {
					t.Errorf("%s: %s has no %s", name, f.ID, part)
				}
			}
			if f.Link != "se help "+f.Rule {
				t.Errorf("%s: link %q; want se help %s", name, f.Link, f.Rule)
			}
			if !idForm.MatchString(f.ID) || !strings.HasPrefix(f.ID, f.Rule) {
				t.Errorf("%s: the id %q is not <rule>@<path>[:line|#part]", name, f.ID)
			}
			kit.Sends(t, &f, fixtureOf(f))
		}
	}
}

// fixtureOf gives the recorded finding to check f against: one with a line, or one without.
func fixtureOf(f msg.Finding) string {
	if f.Line > 0 {
		return "finding/a-link-that-names-no-item.yaml"
	}
	return "finding/a-design-input-without-a-story.yaml"
}

// T2: each old rule has an expectation; an unknown rule and a closed finding are refused.
func TestEveryOldRuleHasAnExpectation(t *testing.T) {
	if len(levels()) != 17 {
		t.Errorf("%d old rules; the design input counts 17", len(levels()))
	}
	for rule := range levels() {
		if e, ok := Expectation(rule); !ok || strings.TrimSpace(e) == "" {
			t.Errorf("the rule %s has no expectation", rule)
		}
	}
	_, err := Shape(Finding{Rule: "zzz-999", Path: "a", Severity: "error", Cause: "c", Remedy: "r"})
	kit.Refused(t, err)
	if _, err := Shape(Finding{Rule: "doc-001", Path: "a"}); err == nil {
		t.Errorf("a closed finding (no cause) is shaped")
	}
}

// T3: the id rule.
func TestIDRule(t *testing.T) {
	for _, c := range []struct {
		rule, p string
		line    int
		part    string
		want    string
	}{
		{"links.missing", "docs/plan.md", 14, "", "links.missing@docs/plan.md:14"},
		{"design-input.section", "prelim/design-input/X1.md", 0, "story", "design-input.section@prelim/design-input/X1.md#story"},
		{"items.template", "docs/F12.md", 0, "", "items.template@docs/F12.md"},
		{"se-006", "", 0, "", "se-006"},
		{"links.missing", "docs/plan.md", 14, "f99", "links.missing@docs/plan.md#f99"},
	} {
		if got := ID(c.rule, c.p, c.line, c.part); got != c.want {
			t.Errorf("ID(%q, %q, %d, %q) = %q; want %q", c.rule, c.p, c.line, c.part, got, c.want)
		}
	}
	f := New("links.missing", "error", "docs/plan.md", 14, "", "c", "e", "r")
	if f.ID != "links.missing@docs/plan.md:14" || f.Link != "se help links.missing" || f.Check() != nil {
		t.Errorf("New: %+v %v", f, f.Check())
	}
}

// T4: the level of a rule from settings/effective.
func TestLevelFromSettings(t *testing.T) {
	v := sio.Value{Name: "settings/effective", Provided: true, Messages: []msg.Message{
		&msg.Settings{Key: "finding.no-example", Value: "warn", Origin: "session", By: "person"},
		&msg.Settings{Key: "finding.doc-001", Value: "off", Origin: "project", By: "person"},
		&msg.Settings{Key: "finding.des-004", Value: "critical", Origin: "project", By: "person"},
	}}
	for _, c := range []struct {
		rule, reported, want string
		on                   bool
	}{
		{"no-example", "error", "warning", true},
		{"doc-001", "warning", "", false},
		{"des-004", "error", "critical", true},
		{"trc-001", "warning", "warning", true},
	} {
		got, on := Level(v, c.rule, c.reported)
		if got != c.want || on != c.on {
			t.Errorf("Level(%s, %s) = %q %v; want %q %v", c.rule, c.reported, got, on, c.want, c.on)
		}
	}
}

// T5: Publish refuses a finding out of the shape and two findings with one id; nothing is written.
func TestPublishRefusesABrokenFinding(t *testing.T) {
	good := New("links.missing", "error", "docs/plan.md", 14, "", "c", "e", "r")
	noExpectation := good
	noExpectation.ID, noExpectation.Expectation = "links.missing@docs/plan.md:15", ""
	for name, fs := range map[string][]msg.Finding{
		"no expectation":  {good, noExpectation},
		"two with one id": {good, good},
	} {
		h := fakehub.New(t, "checks")
		kit.Refused(t, Publish(h.Port(), fs))
		if v := h.Read(FindingsName); v.Provided {
			t.Errorf("%s: findings/checks is written", name)
		}
	}
}
