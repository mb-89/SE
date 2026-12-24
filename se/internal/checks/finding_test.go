package checks

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/checks/boundary"
	"se/internal/checks/store"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
)

// idForm is the id rule K2: <rule>@<path>, then :<line> or #<part>; or <rule> alone.
var idForm = regexp.MustCompile(`^[a-z0-9.-]+(@[^@:#\s]+(:[1-9][0-9]*|#[^\s@]+)?)?$`)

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
	rules := mapsKeys(store.Levels())
	slices.Sort(rules)
	for _, rule := range rules {
		if _, ok := store.Expectation(rule); !ok || store.Levels()[rule] == "off" { // a rule of another element, which shapes its findings itself
			continue
		}
		f, err := store.Shape(store.Finding{Rule: rule, Path: "docs/a.md", Line: 3, Severity: store.Levels()[rule],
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
	check := kit.Checker(t)
	for name, fs := range everyFinding(t) {
		for i := range fs {
			f := fs[i]
			if err := check(&f); err != nil {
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
	return "finding/a-design-input-without-for-the-person.yaml"
}

// T2: each rule that reads files has an expectation; an unknown rule and a closed finding are refused.
func TestEveryRuleHasAnExpectation(t *testing.T) {
	n := 0
	for _, r := range fileRules(nil) {
		for _, id := range r.ids() {
			if e, ok := store.Expectation(id); !ok || strings.TrimSpace(e) == "" {
				t.Errorf("the rule %s has no expectation", id)
			}
			n++
		}
	}
	if n < 10 {
		t.Errorf("%d rules of files", n)
	}
	_, err := store.Shape(store.Finding{Rule: "zzz-999", Path: "a", Severity: "error", Cause: "c", Remedy: "r"})
	kit.Refused(t, err)
	if _, err := store.Shape(store.Finding{Rule: "chk-030", Path: "a"}); err == nil {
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
		{"chk-002", "docs/plan.md", 14, "", "chk-002@docs/plan.md:14"},
		{"design-input.section", "prelim/design-input/X1.md", 0, "story", "design-input.section@prelim/design-input/X1.md#story"},
		{"items.template", "docs/F12.md", 0, "", "items.template@docs/F12.md"},
		{"chk-041", "", 0, "", "chk-041"},
		{"chk-002", "docs/plan.md", 14, "f99", "chk-002@docs/plan.md#f99"},
	} {
		if got := store.ID(c.rule, c.p, c.line, c.part); got != c.want {
			t.Errorf("ID(%q, %q, %d, %q) = %q; want %q", c.rule, c.p, c.line, c.part, got, c.want)
		}
	}
	f := store.New("chk-002", "error", "docs/plan.md", 14, "", "c", "e", "r")
	if f.ID != "chk-002@docs/plan.md:14" || f.Link != "se help chk-002" || kit.Check(t, &f) != nil {
		t.Errorf("New: %+v %v", f, kit.Check(t, &f))
	}
}

// T5: a write refuses a finding out of the shape and two findings with one id; nothing is written.
func TestAWriteRefusesABrokenFinding(t *testing.T) {
	good := store.New("chk-002", "error", "docs/plan.md", 14, "", "c", "e", "r")
	noExpectation := good
	noExpectation.ID, noExpectation.Expectation = "chk-002@docs/plan.md:15", ""
	for name, fs := range map[string][]msg.Finding{
		"no expectation":  {good, noExpectation},
		"two with one id": {good, good},
	} {
		h := hubkit.New(t, "sentinel")
		kit.Refused(t, publish(h.Port(), fs))
		if v := h.Read(store.FindingsName); v.Provided {
			t.Errorf("%s: findings/sentinel is written", name)
		}
	}
}

// MS1.1: two pairs of findings with one rule and one cause, on two lines, give four ids. The second of each pair
// gets a part from a hash; the two parts must differ, or the set is refused (live: chk-031 in board-export/work.md).
func TestShapeAllKeepsEachIDOnce(t *testing.T) {
	cause := "SE.Sentences: Write shorter sentences: at most 25 words (ASD-STE100)."
	var fs []store.Finding
	for _, line := range []int{10, 10, 20, 20} {
		fs = append(fs, store.Finding{Rule: "chk-031", Severity: "warning", Path: "board-export/work.md", Line: line, Cause: cause})
	}
	out, err := store.ShapeAll(fs)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range out {
		if seen[f.ID] {
			t.Errorf("the id %s twice in %d findings", f.ID, len(out))
		}
		seen[f.ID] = true
	}
	if len(out) != 4 {
		t.Errorf("%d findings; want 4", len(out))
	}
}
