package state

import (
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
)

// serves: F61.i
// A line that says none is an answer only where the process takes it. Elsewhere SE says that none is no answer, and not that the line is missing.
func TestALineThatSaysNone(t *testing.T) {
	for none, want := range map[bool]string{true: "", false: `o/ says none, which is no answer here, in the line "Worked: ..."`} {
		f := files.NewFake(files.Rules{})
		if err := f.Seed("o/a.md", []byte("There is no old system of ours.\n\nWorked: none\n")); err != nil {
			t.Fatal(err)
		}
		lack, err := Missing([]msg.Hold{{In: "o/", Lines: []msg.Named{{Name: "Worked", Says: "what worked", None: none}}}}, f)
		if got := strings.Join(lack, "; "); err != nil || want == "" && got != "" || !strings.Contains(got, want) {
			t.Errorf("none is an answer %v: %q, %v; want %q", none, got, err, want)
		}
	}
}

// serves: F61.i
// Where the process asks for items with fields, a table with a column for each field says the same as a list. What a cell leaves out is missing, as in
// a list, and another step that has to name each of them finds the names in the first column.
func TestATableSaysWhatAListSays(t *testing.T) {
	short := func(name string) msg.Named { return msg.Named{Name: name, Says: "it", Short: true} }
	named := msg.Hold{In: "c/", Named: &msg.HoldNamed{Says: "each criterion", Labels: []msg.Named{{Name: "Definition", Says: "what it means"}, short("Weight")}}}
	items := msg.Hold{In: "c/", Items: &msg.HoldItems{Prefix: "O", Says: "each option", Labels: []msg.Named{short("Source"), short("Evidence")}}}
	for name, c := range map[string]struct {
		hold       msg.Hold
		text, lack string // lack "": nothing is missing
	}{
		"criteria":            {named, "# Criteria\n\n| Name | **Definition** | Ratings | Weight (band) |\n|---|---|---|---|\n| Speed | it starts sooner for the user | H | 5 |\n| Cost | it needs less money each month | M | 3 |\n", ""},
		"a criterion lacks":   {named, "| Name | Definition | Weight |\n|---|---|---|\n| Speed | it starts sooner for the user | 5 |\n| Cost | it needs less money each month | |\n", `"Cost" of c/: "Weight:" says too little`},
		"a column lacks":      {named, "| Name | Definition | Source |\n|---|---|---|\n| Speed | it starts sooner for the user | V1 |\n", "c/ has none"},
		"options":             {items, "| ID | What it does | Source | Evidence |\n|---|---|---|---|\n| O1 | it asks a hub for all | [the paper](b.md) | shipped |\n| **O2** | it asks each part itself | V2 | idea |\n", ""},
		"an option lacks":     {items, "| ID | What it does | Source | Evidence |\n|---|---|---|---|\n| O1 | it asks a hub for all | | shipped |\n", `O1 of c/: "Source:" says too little`},
		"a table beside":      {items, "| Finder | Count |\n|---|---|\n| TRIZ | 3 |\n\n- O1: it asks a hub for all. Source: V1. Evidence: shipped.\n", ""},
		"the list, as before": {named, "## Speed\n\nDefinition: it starts sooner for the user\nWeight: 5\n", ""},
	} {
		f := files.NewFake(files.Rules{})
		if err := f.Seed("c/a.md", []byte(c.text)); err != nil {
			t.Fatal(err)
		}
		lack, err := Missing([]msg.Hold{c.hold}, f)
		if got := strings.Join(lack, "; "); err != nil || c.lack == "" && got != "" || !strings.Contains(got, c.lack) {
			t.Errorf("%s: %q, %v; want %q", name, got, err, c.lack)
		}
	}
	f := files.NewFake(files.Rules{})
	for p, s := range map[string]string{"c/a.md": "| Name | Definition | Weight |\n|---|---|---|\n| Speed | it starts sooner for the user | 5 |\n| Cost | it needs less money | 3 |\n", "m/m.md": "The matrix marks speed.\n"} {
		if err := f.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	if lack, err := Missing([]msg.Hold{{In: "m/", Titles: []msg.HoldTitle{{By: "Definition", From: "c/"}}}}, f); err != nil || !strings.Contains(strings.Join(lack, "; "), `does not name "Cost" of c/`) {
		t.Errorf("the names of a table: %q, %v", lack, err)
	}
}
