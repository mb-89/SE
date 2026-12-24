package docpath

import (
	"reflect"
	"testing"
)

// The place that an error of CUE names: a list has numbers, a definition in front is no place, and CUE puts quotes around a name that is
// no word. A key that has quotes of its own keeps them.
func TestThePlaceOfAnError(t *testing.T) {
	doc := map[string]any{"rows": []any{map[string]any{"always-lit": 1.0, `"own"`: 2.0}}, "0": "a key"}
	for _, c := range []struct{ names, want []any }{
		{[]any{"#Pugh", "rows", "0", `"always-lit"`}, []any{"rows", 0, "always-lit"}},
		{[]any{"rows", "0", `"own"`}, []any{"rows", 0, `"own"`}},
		{[]any{"rows", "7", "new"}, []any{"rows", 7, "new"}},
		{[]any{"0"}, []any{"0"}},
	} {
		var names []string
		for _, n := range c.names {
			names = append(names, n.(string))
		}
		if got := Blamed(doc, names); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v: %v; want %v", names, got, c.want)
		}
	}
	p := []any{"a/b", 0, "~"}
	if ptr := Pointer(p); ptr != "/a~1b/0/~0" || !reflect.DeepEqual(Tokens(ptr), []string{"a/b", "0", "~"}) {
		t.Errorf("the pointer %s has the names %v", ptr, Tokens(ptr))
	}
}
