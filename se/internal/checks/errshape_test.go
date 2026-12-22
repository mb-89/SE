package checks

import (
	"strings"
	"testing"

	"se/internal/resolve"
)

// plantErr are two errors with the IDs of constants, in a module that declares one of them.
func plantErr() map[string]string {
	return map[string]string{
		"se/internal/plant/module.yaml": "template: manifest/1\nelement: plant\ncode: [internal/plant]\n" +
			"errors:\n  - {id: plant.taken, description: d, remedy: r}\n",
		"se/internal/plant/ids.go":        "package plant\n\nconst Taken = \"plant.taken\"\n",
		"se/internal/plant/p.go":          "package plant\n\nimport \"se/internal/cli\"\n\nvar a = cli.Refuse(Taken, \"c\", \"r\")\n",
		"se/internal/other/o.go":          "// traces: plant\npackage other\n\nimport (\n\t\"se/internal/cli\"\n\t\"se/internal/plant\"\n)\n\nvar a = cli.Refuse(plant.Taken, \"c\", \"r\")\n",
		"se/internal/plant/p_test.go":     "package plant\n\nimport \"se/internal/cli\"\n\nvar b = cli.Refuse(\"\", \"c\", \"\")\n",
		"se/internal/plant/bare.go":       "package plant\n\nimport \"se/internal/cli\"\n\nvar c = cli.Refuse(\"\", \"c\", \"r\")\n",
		"se/internal/plant/testdata/x.go": "package plant\n\nimport \"se/internal/cli\"\n\nvar c = cli.Refuse(\"\", \"c\", \"r\")\n",
	}
}

// errsOf gives the paths of the open findings of err.shape.
func errsOf(fs []string) string {
	var out []string
	for _, f := range fs {
		if strings.Contains(f, ErrRule) {
			out = append(out, f)
		}
	}
	return strings.Join(out, "\n")
}

// ER1.0 T9, new 6.5 sentence: err.shape is a rule at level error, with its help entry. It reads no test and no test data,
// and it does not run after a tool call.
func TestErrShapeIsARule(t *testing.T) {
	if levels()[ErrRule] != "error" {
		t.Errorf("the level %q", levels()[ErrRule])
	}
	items, err := resolve.Value(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	has := false
	for _, it := range items {
		help, _ := it.Fields["help"].([]any)
		for _, h := range help {
			e := h.(map[string]any)
			has = has || e["topic"] == ErrRule && e["kind"] == "rule"
		}
	}
	if !has {
		t.Error("no help entry")
	}
	x := ruleWorld(t, plantErr())
	for p, want := range map[string]string{"se/internal/plant/p.go": "", "se/internal/other/o.go": "", "se/internal/plant/p_test.go": "",
		"se/internal/plant/testdata/x.go": "", "se/internal/plant/bare.go": "err.shape:the error has no ID"} {
		if got := errsOf([]string{rulesOf(t, x, p)}); got != want {
			t.Errorf("%s: %q; want %q", p, got, want)
		}
	}
	if res, err := Edited(x, "", []string{"se/internal/plant/bare.go"}); err != nil || len(res.of([]string{ErrRule}).Found) != 0 {
		t.Errorf("after a tool call: %+v %v", res, err)
	}
}

// The owner follows what the findings of err.shape rest on: the constants of a package and the errors of a manifest. An
// edit that leaves the constants alone checks its own file only.
func TestErrShapeFollowsItsIDs(t *testing.T) {
	w := newOwned(t, plantErr())
	const ids, manifest = "se/internal/plant/ids.go", "se/internal/plant/module.yaml"
	if got := errsOf(w.open()); strings.Count(got, ErrRule) != 1 {
		t.Fatalf("at the start: %q", got)
	}
	if got := strings.Join(w.edit(ids, plantErr()[ids]+"\n// a comment\n"), " "); got != ids {
		t.Errorf("an edit with the same constants checks %s", got)
	}
	w.edit(ids, "package plant\n\nconst Taken = \"plant.gone\"\n")
	if got := errsOf(w.open()); strings.Count(got, ErrRule) != 3 {
		t.Errorf("a new value of the constant: %q", got)
	}
	w.edit(manifest, strings.ReplaceAll(plantErr()[manifest], "plant.taken", "plant.gone"))
	if got := errsOf(w.open()); strings.Count(got, ErrRule) != 1 {
		t.Errorf("the manifest declares it: %q", got)
	}
}

// Many findings of one rule are told by severity: an error does not hide behind the warnings of the old places.
func TestGroupedTellsTheErrors(t *testing.T) {
	var fs []Finding
	for i := range maxListed + 1 {
		fs = append(fs, Finding{Rule: ErrRule, Severity: "warning", Path: "a" + itoa(i) + ".go"})
	}
	got := grouped(append(fs, Finding{Rule: ErrRule, Severity: "error", Path: "b.go"}))
	if !strings.Contains(got, itoa(maxListed+1)+" err.shape warning") || !strings.Contains(got, "1 err.shape error") {
		t.Errorf("%s", got)
	}
}
