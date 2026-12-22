package processfiles_test

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/process"
)

// chapters1to7 loads the kickoff and chapters 1 to 7: the inputs of 5.1 to 5.5 name steps of chapter 4.
func chapters1to7(t *testing.T) []process.Use {
	return loadChapters(t, "chapters/1-4/", "chapters/5-8/")
}

var titleLine = regexp.MustCompile(`^\| ([567]\.\d+) (.+) \| Step model: `)

// boardTitles gives the title of each step model table of chapters 5 to 7, by step id.
func boardTitles(text string) map[string]string {
	out := map[string]string{}
	for _, l := range strings.Split(text, "\n") {
		if m := titleLine.FindStringSubmatch(l); m != nil {
			out[m[1]] = m[2]
		}
	}
	return out
}

// C-1 (the card): chapters 5 to 7 resolve with no finding; uses 5.0 to 7.4 are there, each step with the board's title
// as its name and a model, each kickoff a #Kickoff use of its chapter.
func TestChapters5to8Resolve(t *testing.T) {
	uses := chapters1to7(t)
	titles := boardTitles(export(t))
	if len(titles) != 18 {
		t.Fatalf("the export gave %d step models in chapters 5 to 7, want 18", len(titles))
	}
	var got []string
	byID := map[string]process.Use{}
	for _, u := range uses {
		byID[u.ID] = u
		if c := u.ID[0]; c >= '5' && c <= '7' {
			got = append(got, u.ID)
		}
	}
	want := []string{"5.0", "5.1", "5.2", "5.3", "5.4", "5.5", "5.6", "6.0", "6.1", "6.2", "6.3", "6.4", "6.5", "6.6",
		"6.7", "6.8", "7.0", "7.1", "7.2", "7.3", "7.4"}
	slices.Sort(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("uses of chapters 5 to 7 = %v, want %v", got, want)
	}
	for _, id := range want {
		u := byID[id]
		if !slices.Contains(u.Tags, "chapter-"+id[:1]) {
			t.Errorf("%s: tags %v lack its chapter", id, u.Tags)
		}
		if strings.HasSuffix(id, ".0") {
			if u.Step != "Kickoff" || u.Kind != "step" || u.Model != nil || u.With["chapter"] != int64(id[0]-'0') && u.With["chapter"] != float64(id[0]-'0') && u.With["chapter"] != int(id[0]-'0') {
				t.Errorf("%s: step %q, kind %q, with %v, model %v; want a kickoff of its chapter", id, u.Step, u.Kind, u.With, u.Model)
			}
			continue
		}
		if u.Name != titles[id] || u.Kind != "step" || u.Model == nil || u.Repeatable || u.Template != "" {
			t.Errorf("%s: name %q (want %q), kind %q, repeatable %v, template %q, model %v", id, u.Name, titles[id],
				u.Kind, u.Repeatable, u.Template, u.Model != nil)
		}
	}
}

// C-2 (the card): each row of each step model table of 5.x to 7.x is, line by line, in the matching field of exactly
// one use's model (or in each of the steps whose table holds the same row); no use of 5 to 7 has a model the export lacks.
func TestStepModelRowsInOneStep5to8(t *testing.T) {
	uses := chapters1to7(t)
	tables := boardModels(t, export(t), 5, 7)
	if len(tables) != 18 {
		t.Fatalf("the export gave %d tables, want 18", len(tables))
	}
	for id, rows := range tables {
		for f, want := range rows {
			var in []string
			for _, u := range uses {
				if u.Model != nil && reflect.DeepEqual(fields(u.Model)[f], want) {
					in = append(in, u.ID)
				}
			}
			// A row of the same words may stand in several steps ("Skip: Never."): the same steps as in the export.
			var same []string
			for id2, rows2 := range tables {
				if reflect.DeepEqual(rows2[f], want) {
					same = append(same, id2)
				}
			}
			slices.Sort(in)
			slices.Sort(same)
			if !reflect.DeepEqual(in, same) {
				t.Errorf("row %s of %s is in uses %v, want %v", f, id, in, same)
			}
		}
	}
	for _, u := range uses {
		if u.Model == nil || u.ID[0] < '5' {
			continue
		}
		rows, ok := tables[u.ID]
		if !ok {
			t.Errorf("use %s has a step model the export lacks", u.ID)
		} else if len(fields(u.Model)) != len(rows) {
			t.Errorf("use %s has %d rows, the export %d", u.ID, len(fields(u.Model)), len(rows))
		}
	}
}

var supplierSteps = regexp.MustCompile(`^(\d+\.\d+)(?: and (\d+\.\d+))?[: ]`)

// C-3 (C6): each use's inputs are its kickoff and the step ids that start its supplier lines, in their order.
func TestSupplierStepsAreInputs5to8(t *testing.T) {
	n := 0
	for _, u := range chapters1to7(t) {
		if u.Model == nil || u.ID[0] < '5' {
			continue
		}
		want := []string{u.ID[:1] + ".0"}
		for _, s := range u.Model.Suppliers {
			if m := supplierSteps.FindStringSubmatch(s); m != nil {
				for _, id := range m[1:] {
					if id != "" && !slices.Contains(want, id) {
						want = append(want, id)
					}
				}
			}
		}
		n += len(want) - 1
		if !reflect.DeepEqual(u.Inputs, want) {
			t.Errorf("%s: inputs %v, want %v", u.ID, u.Inputs, want)
		}
	}
	if n == 0 {
		t.Fatal("no supplier names a step")
	}
}

// C-4 (C7): no owned path of a use of chapters 1 to 7 is a prefix of another's.
func TestOwnsDisjoint5to8(t *testing.T) {
	uses := chapters1to7(t)
	if len(uses) < 39 {
		t.Fatalf("%d uses, want at least 39", len(uses))
	}
	for _, a := range uses {
		if len(a.Owns) == 0 {
			t.Errorf("%s owns nothing", a.ID)
		}
		for _, b := range uses {
			for _, pa := range a.Owns {
				for _, pb := range b.Owns {
					if a.ID != b.ID && strings.HasPrefix(pa, pb) {
						t.Errorf("%s owns %s, inside %s's %s", a.ID, pa, b.ID, pb)
					}
				}
			}
		}
	}
}
