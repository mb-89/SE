package designinput

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/templates"
)

// samplePath is where the sample sits; testdata/input.md is a design input with a design output, in today's shape
// (a copy of PS2.6's fixture).
const samplePath = "ch7/i2/design-input/XX1.md"

func set(t *testing.T) *templates.Set {
	t.Helper()
	s, found := templates.Load(templates.Default())
	if len(found) > 0 {
		t.Fatalf("the default templates give findings: %v", found)
	}
	return s
}

func sample(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "input.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func planted(t *testing.T, old, new string) []byte {
	t.Helper()
	s := sample(t)
	if !strings.Contains(s, old) {
		t.Fatalf("the sample has no %q", old)
	}
	return []byte(strings.Replace(s, old, new, 1))
}

func findingIDs(fs []msg.Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.ID)
	}
	return out
}

// D-1: today's design input with its design output checks clean.
func TestSampleIsClean(t *testing.T) {
	if fs := CheckFile(set(t), samplePath, []byte(sample(t))); len(fs) > 0 {
		t.Errorf("the sample: %v", findingIDs(fs))
	}
}

// D-2: a missing section is named by the template, with the remedy to add it. The list of sections is the
// template's, not this package's (PS2.6 finding, DEC-U52).
func TestPlantedMissingSection(t *testing.T) {
	fs := CheckFile(set(t), samplePath, planted(t, "\n## Interfaces\n", "\n## Ways in\n"))
	id := "design-input.field-missing@" + samplePath + "#body.sections.Interfaces"
	if !slices.Contains(findingIDs(fs), id) {
		t.Fatalf("findings %v; want %s", findingIDs(fs), id)
	}
	for _, f := range fs {
		if f.ID == id && f.Remedy != "add the section \"## Interfaces\" to "+samplePath {
			t.Errorf("the remedy: %q", f.Remedy)
		}
	}
}

// D-3 (DEC-U68): a missing estimate is an error.
func TestPlantedMissingField(t *testing.T) {
	fs := CheckFile(set(t), samplePath, planted(t, "estimate_min: 120\n", ""))
	if want := []string{"design-input.field-missing@" + samplePath + "#estimate_min"}; !slices.Equal(findingIDs(fs), want) {
		t.Errorf("findings %v; want %v", findingIDs(fs), want)
	}
}

// D-4: the design output is part of the check: a missing time split is named (DEC-U71).
func TestPlantedOutputWithoutTime(t *testing.T) {
	fs := CheckFile(set(t), samplePath, planted(t, "### Time\n", "### Times\n"))
	if !slices.Contains(findingIDs(fs), "design-input.field-missing@"+samplePath+"#body.sections.Design-output.sections.Time") {
		t.Errorf("findings %v; want the missing Time of the design output", findingIDs(fs))
	}
}

// D-5
func TestNotADesignInput(t *testing.T) {
	it := kit.Load(t, "item/a-hand-edit-of-f12.yaml")[0].(*msg.Item)
	if Applies(it) {
		t.Errorf("a requirement is taken as a design input")
	}
	if fs := Check(set(t), it); len(fs) != 0 {
		t.Errorf("a requirement gives findings: %+v", fs)
	}
	it = Parse("ch7/i2/packages/XX1.md", planted(t, "estimate_min: 120\n", "estimate_min: 120\ntemplate: design-input/1\n"))
	if !Applies(it) {
		t.Errorf("an item of the template design-input/1 is not taken as a design input")
	}
}

// D-6: each finding meets the finding type and the kit.
func TestFindingsMeetTheType(t *testing.T) {
	b := planted(t, "estimate_min: 120\n", "estimate_min: 0\ncolor: red\n")
	b = []byte(strings.Replace(string(b), "\n## Tests\n", "\n## Checks\n", 1))
	fs := CheckFile(set(t), samplePath, b)
	if len(fs) != 3 {
		t.Fatalf("got %d findings, want 3: %v", len(fs), findingIDs(fs))
	}
	ids := map[string]bool{}
	check := kit.Checker(t)
	for i := range fs {
		f := fs[i]
		if err := check(&f); err != nil {
			t.Errorf("%s: %v", f.ID, err)
		}
		if f.Severity != "error" || f.Cause == "" || f.Expectation == "" || f.Remedy == "" ||
			!strings.HasPrefix(f.Link, "se help ") {
			t.Errorf("not in the Q5 shape: %+v", f)
		}
		if ids[f.ID] {
			t.Errorf("two findings with the id %s", f.ID)
		}
		ids[f.ID] = true
		kit.Sends(t, &f, "finding/a-design-input-without-for-the-person.yaml")
	}
}
