package checks

import (
	"strings"
	"testing"

	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/resolve"
)

// plantErr are two errors, one that the module registers and one that nobody does, and a door in a file of its own.
func plantErr() map[string]string {
	const head = "package plant\n\nimport (\n\t\"se/internal/cli\"\n\t\"se/internal/errid\"\n)\n\n"
	return map[string]string{
		"se/internal/plant/module.yaml": "template: manifest/1\nelement: plant\nshort: pla\ncode: [internal/plant]\n" +
			"rules:\n  - {id: pla-001, name: plant.taken, description: d, remedy: r, level: error, fixed: f}\n",
		"se/internal/plant/door.go":       head + "func no(id errid.ID, cause string) cli.Answer { return cli.Refuse(id, cause, \"r\") }\n",
		"se/internal/plant/p.go":          head + "var a = no(errid.PlantTaken, \"\")\n",
		"se/internal/plant/p_test.go":     head + "var b = cli.Refuse(errid.ID{}, \"c\", \"\")\n",
		"se/internal/plant/bare.go":       head + "var c = cli.Refuse(errid.PlantNew, \"c\", \"r\")\n",
		"se/internal/plant/testdata/x.go": head + "var c = cli.Refuse(errid.ID{}, \"c\", \"r\")\n",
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
	if store.Levels()[ErrRule] != "error" {
		t.Errorf("the level %q", store.Levels()[ErrRule])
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
	for p, want := range map[string]string{"se/internal/plant/p.go": "", "se/internal/plant/door.go": "", "se/internal/plant/p_test.go": "",
		"se/internal/plant/testdata/x.go": "", "se/internal/plant/bare.go": "chk-023:no module registers the error errid.PlantNew"} {
		if got := errsOf([]string{rulesOf(t, x, p)}); got != want {
			t.Errorf("%s: %q; want %q", p, got, want)
		}
	}
	if res, err := Edited(x, "", []string{"se/internal/plant/bare.go"}); err != nil || len(res.of([]string{ErrRule}).Found) != 0 {
		t.Errorf("after a tool call: %+v %v", res, err)
	}
}

// The owner follows what the findings of err.shape rest on: the doors of a package and the errors of a manifest. An edit that
// leaves the doors alone checks its own file only.
func TestErrShapeFollowsItsIDs(t *testing.T) {
	w := newOwned(t, plantErr())
	const door, manifest = "se/internal/plant/door.go", "se/internal/plant/module.yaml"
	if got := errsOf(w.open()); strings.Count(got, ErrRule) != 1 {
		t.Fatalf("at the start: %q", got)
	}
	if got := strings.Join(w.edit(door, plantErr()[door]+"\n// a comment\n"), " "); got != door {
		t.Errorf("an edit with the same door checks %s", got)
	}
	w.edit(door, strings.ReplaceAll(plantErr()[door], "cause", "remedy"))
	if got := errsOf(w.open()); strings.Count(got, ErrRule) != 2 || !strings.Contains(got, "p.go") {
		t.Errorf("the door takes a remedy now: %q", got)
	}
	w.edit(manifest, strings.ReplaceAll(plantErr()[manifest], "plant.taken", "plant.new"))
	if got := errsOf(w.open()); strings.Count(got, ErrRule) != 2 || strings.Contains(got, "bare.go") {
		t.Errorf("the manifest registers the other one: %q", got)
	}
}

// Many findings of one rule are told by severity: an error does not hide behind the warnings of the old places.
func TestGroupedTellsTheErrors(t *testing.T) {
	var fs []store.Finding
	for i := range maxListed + 1 {
		fs = append(fs, store.Finding{Rule: ErrRule, Severity: "warning", Path: "a" + trace.Itoa(i) + ".go"})
	}
	got := grouped(append(fs, store.Finding{Rule: ErrRule, Severity: "error", Path: "b.go"}))
	if !strings.Contains(got, trace.Itoa(maxListed+1)+" chk-023 warning") || !strings.Contains(got, "1 chk-023 error") {
		t.Errorf("%s", got)
	}
}
