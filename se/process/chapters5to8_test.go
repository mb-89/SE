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

// C-1 (the card): chapters 5 to 7 resolve with no finding; uses 5.0 to 7.4 are there, each step with a
// name and a model, each kickoff a #Kickoff use of its chapter.
func TestChapters5to8Resolve(t *testing.T) {
	uses := chapters1to7(t)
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
		if u.Name == "" || u.Kind != "step" || u.Model == nil || u.Repeatable || u.Template != "" {
			t.Errorf("%s: name %q, kind %q, repeatable %v, template %q, model %v", id, u.Name,
				u.Kind, u.Repeatable, u.Template, u.Model != nil)
		}
	}
}

var supplierSteps = regexp.MustCompile(`^(\d+\.\d+)(?: and (\d+\.\d+))?[: ]`)

// chapterSuppliers are the steps behind a supplier line that names a whole chapter: "Chapter 3: the requirements".
var chapterSuppliers = map[string][]string{"6.1": {"2.1", "2.3", "3.2", "3.3"}, "6.5": {"3.2", "3.3"}}

// C-3 (C6): each use's inputs are its kickoff and the step ids that start its supplier lines. chapterSuppliers has the others.
func TestSupplierStepsAreInputs5to8(t *testing.T) {
	n := 0
	for _, u := range chapters1to7(t) {
		if u.Model == nil || u.ID[0] < '5' {
			continue
		}
		want := []string{u.ID[:1] + ".0"}
		for _, s := range u.Model.Suppliers {
			m := supplierSteps.FindStringSubmatch(s)
			for _, by := range [][]string{{"Chapter 3: the requirements, each", "3.2", "3.3"}, {"RAID register: open", "3.4"}, {"The RAID register", "3.4"},
				{"What exists today: its elements", "1.2"}} { // a supplier that names no step
				if u.ID[0] == '5' && strings.HasPrefix(s, by[0]) {
					m = by
				}
			}
			for _, id := range m[min(1, len(m)):] {
				if id != "" && !slices.Contains(want, id) {
					want = append(want, id)
				}
			}
		}
		want = append(want, chapterSuppliers[u.ID]...)
		if u.ID == "5.6" { // it asks for each function of 4.1
			want = append(want, "4.1")
		}
		n += len(want) - 1
		slices.Sort(want)
		slices.Sort(u.Inputs)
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
