package checks

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/state"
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
	w.edit(ids, plantErr()[ids]+"\n// a comment\n") // the first change after the start: what rests on the history is checked again
	if got := strings.Join(w.edit(ids, plantErr()[ids]+"\n// a new comment\n"), " "); got != ids {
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

// ER1.0, new 6.5 sentence: an error out of the shape that stood in the project at the last push is a warning. A new one,
// and one that changed, has the level of the rule. So their number never grows.
func TestErrShapeOldPlaces(t *testing.T) {
	const (
		bare  = "se/internal/plant/bare.go"
		moved = "se/internal/plant/moved.go"
		ids   = "se/internal/plant/ids.go"
		decl  = "se/internal/plant/module.yaml"
		head  = "package plant\n\nimport \"se/internal/cli\"\n\n"
		old   = "var c = cli.Refuse(\"\", \"c\", \"r\")\n"
		fresh = "var d = cli.Refuse(\"\", \"d\", \"r\")\n"
	)
	for name, c := range map[string]struct {
		set  map[string]string // what the work changes; "" removes the file
		look string
		want string // the severities of the findings in look, by line
	}{
		"nothing changed":            {nil, bare, "warning"},
		"other lines above it":       {map[string]string{bare: head + "// A comment.\n\n" + old}, bare, "warning"},
		"in other white space":       {map[string]string{bare: head + "var c = cli.Refuse(\"\",\n\t\"c\", \"r\")\n"}, bare, "warning"},
		"a new one beside it":        {map[string]string{bare: head + old + fresh}, bare, "warning error"},
		"its words changed":          {map[string]string{bare: head + strings.Replace(old, `"c"`, `"other"`, 1)}, bare, "error"},
		"a second one of its words":  {map[string]string{bare: head + old + strings.Replace(old, "var c", "var e", 1)}, bare, "warning error"},
		"it moved to a new file":     {map[string]string{bare: "", moved: head + old}, moved, "warning"},
		"a copy in a new file":       {map[string]string{moved: head + strings.Replace(old, "var c", "var e", 1)}, moved, "error"},
		"the constant changed":       {map[string]string{ids: "package plant\n\nconst Taken = \"plant.gone\"\n"}, "se/internal/plant/p.go", "error"},
		"the manifest lost its ID":   {map[string]string{decl: strings.ReplaceAll(plantErr()[decl], "plant.taken", "plant.other")}, "se/internal/other/o.go", "error"},
		"the person set the level":   {map[string]string{"se.yaml": "rule.err.shape.level: error\n"}, bare, "error"},
		"the manifest is a new file": {map[string]string{decl: "", "se/internal/plant/sub/module.yaml": "template: manifest/1\nelement: sub\n"}, "se/internal/plant/p.go", "error"},
	} {
		x := ruleWorld(t, plantErr())
		if err := x.VCS.CheckoutNew("work"); err != nil {
			t.Fatal(err)
		}
		for _, commit := range []bool{false, true} {
			for p, text := range c.set {
				if text == "" {
					x.Files.(*files.Fake).Delete(p)
				} else if err := x.Files.(*files.Fake).Seed(p, []byte(text)); err != nil {
					t.Fatal(err)
				}
			}
			if commit && c.set != nil {
				if _, err := x.VCS.(*vcs.Fake).CommitAll("work", false); err != nil {
					t.Fatal(err)
				}
			}
			res, err := Paths(x, "", []string{c.look})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range res.of([]string{ErrRule}).Found {
				got = append(got, f.Severity)
			}
			if strings.Join(got, " ") != c.want {
				t.Errorf("%s, committed %v: %q; want %q", name, commit, got, c.want)
			}
		}
	}
}

// An old error out of the shape does not stop a push that changes its file; a new one does.
func TestErrShapeStopsOnlyTheNew(t *testing.T) {
	const bare = "se/internal/plant/bare.go"
	x := ruleWorld(t, plantErr())
	if err := x.VCS.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	// The new one first: SE never looked at this project before, and the place stops the push all the same.
	for _, c := range []struct {
		add  string
		want int
	}{{"var d = cli.Fail(\"\", \"d\", \"r\")\n", 1}, {"// A comment.\n", 0}} {
		add, want := c.add, c.want
		_ = x.Files.(*files.Fake).Seed(bare, []byte(plantErr()[bare]+add))
		if _, err := x.VCS.(*vcs.Fake).CommitAll("work", false); err != nil {
			t.Fatal(err)
		}
		r, err := Blocking(x, []string{bare})
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, f := range r.Blocking {
			if f.Rule == ErrRule {
				n++
			}
		}
		if n != want {
			t.Errorf("%q: %d findings of err.shape stop the push; want %d", add, n, want)
		}
	}
}

// A rule that came after the code has its own line in the history (SE-Looks-From): what stood there is old, though no push
// saw it. The first such line holds, and it moves no look at a changed text.
func TestErrShapeLooksFromItsLine(t *testing.T) {
	const bare = "se/internal/plant/bare.go"
	x := ruleWorld(t, plantErr())
	if err := x.VCS.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	all, _, _ := Line(x)
	add := func(name string) {
		t.Helper()
		b, _ := x.Files.Read(bare)
		_ = x.Files.(*files.Fake).Seed(bare, []byte(string(b)+"var "+name+" = cli.Refuse(\"\", \""+name+"\", \"r\")\n"))
		if _, err := x.VCS.(*vcs.Fake).CommitAll(name, false); err != nil {
			t.Fatal(err)
		}
	}
	line := func() {
		t.Helper()
		if _, err := x.VCS.CommitEmpty("the rule came", sio.Trailers{{Key: state.LookLine, Value: state.HereFor + ErrRule}}); err != nil {
			t.Fatal(err)
		}
	}
	want := func(when, want string) {
		t.Helper()
		res, err := Paths(x, "", []string{bare})
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, f := range res.of([]string{ErrRule}).Found {
			got += f.Severity + " "
		}
		if got != want {
			t.Errorf("%s: %q; want %q", when, got, want)
		}
	}
	add("before")
	want("no line", "warning error ")
	line()
	want("the line", "warning warning ")
	add("after")
	line()
	want("a second line", "warning warning error ")
	if now, _, err := Line(x); err != nil || now != all {
		t.Errorf("the line of the changed texts is %s %v; want %s", now, err, all)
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

// The owner checks an old place again when the history moves on: what it is measured against is another commit then.
func TestErrShapeOldPlacesOfTheOwner(t *testing.T) {
	const bare = "se/internal/plant/bare.go"
	w := newOwned(t, plantErr())
	level := func() (out string) {
		t.Helper()
		o, err := Open(w.x)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range o.Findings {
			if f.Rule == ErrRule {
				out += f.Severity + " "
			}
		}
		return out
	}
	if got := level(); got != "warning " {
		t.Fatalf("at the start: %q", got)
	}
	w.edit(bare, strings.Replace(plantErr()[bare], `"c"`, `"changed"`, 1))
	if got := level(); got != "error " {
		t.Errorf("a changed place: %q", got)
	}
	w.edit(bare, plantErr()[bare])
	if got := level(); got != "warning " {
		t.Errorf("as it was: %q", got)
	}
}
