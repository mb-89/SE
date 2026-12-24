package late

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/state"
)

// F37.c: the suspects are exactly the items that rest on the change, also over many steps and in a loop. A change of a part
// (F1.a) reaches what rests on that part or on the whole.
func TestSuspectsAreExactlyTheItemsThatTraceToTheChange(t *testing.T) {
	all := []state.Item{{ID: "S1"}, {ID: "S2"}, {ID: "F1", Traces: []string{"S1"}}, {ID: "F2", Traces: []string{"S2"}},
		{ID: "D1", Traces: []string{"F1.a", "D2"}}, {ID: "D2", Traces: []string{"F1.b", "D1"}}, {ID: "D3", Traces: []string{"F1"}},
		{ID: "a.go", Traces: []string{"D3"}}, {ID: "a_test.go::TestA", Traces: []string{"a.go"}}, {ID: "DEC-8", Traces: nil},
		{ID: "DEC-8e", Traces: nil}, {ID: "D4", Traces: []string{"DEC-8e"}}}
	keys := func(m map[string]bool) string { return strings.Join(slices.Sorted(maps.Keys(m)), " ") }
	for _, c := range []struct{ changed, rework, check string }{
		{"S1", "F1", "D1 D2 D3 a.go a_test.go::TestA"},
		{"F1", "D1 D2 D3", "a.go a_test.go::TestA"},
		{"F1.a", "D1 D3", "D2 a.go a_test.go::TestA"},
		{"F1b", "D2 D3", "D1 a.go a_test.go::TestA"},
		{"S1 F1", "D1 D2 D3", "a.go a_test.go::TestA"},
		{"D1", "D2", ""},
		{"DEC-8", "", ""},
		{"DEC-8e", "D4", ""},
		{"X9", "", ""},
	} {
		if r, k := Suspects(strings.Fields(c.changed), all); keys(r) != c.rework || keys(k) != c.check {
			t.Errorf("%s: rework %q, check %q; want %q, %q", c.changed, keys(r), keys(k), c.rework, c.check)
		}
	}
}
