// se:template se/go-package 1.0.0

package jsonorder

import (
	"encoding/json"
	"reflect"
	"testing"
)

type pair struct {
	key   string
	value any
}

func TestDecodeKeepsEachObjectsKeysInOrderAndRefusesWhatIsNoOneValue(t *testing.T) {
	newObject := func() []pair { return nil }
	set := func(o []pair, key string, value any) []pair { return append(o, pair{key, value}) }
	got, err := Decode(`{"b": 1, "a": [true, null, "x", {"z": 2.5}]}`, newObject, set)
	if err != nil {
		t.Fatal(err)
	}
	want := []pair{{"b", json.Number("1")}, {"a", []any{true, nil, "x", []pair{{"z", json.Number("2.5")}}}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded %#v", got)
	}
	for _, text := range []string{`{"a": 1} 2`, `{"a"`, `]`} {
		if _, err := Decode(text, newObject, set); err == nil {
			t.Errorf("%q decodes", text)
		}
	}
}
