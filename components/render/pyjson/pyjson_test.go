package pyjson

import "testing"

func TestDumpsWritesAsPythonsJSONDumps(t *testing.T) {
	value, err := Decode(`{"b": [1, 2.50, 1e20, -0, "é<&>"], "a": {}, "b": "last", "c": true, "d": null}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		options Options
		want    string
	}{
		{Options{}, `{"b": "last", "a": {}, "c": true, "d": null}`},
		{Options{ASCII: true, SortKeys: true}, `{"a": {}, "b": "last", "c": true, "d": null}`},
		{Options{Indent: 1}, "{\n \"b\": \"last\",\n \"a\": {},\n \"c\": true,\n \"d\": null\n}"},
	} {
		if got := Dumps(value, c.options); got != c.want {
			t.Errorf("%+v: %q", c.options, got)
		}
	}
	list, _ := Decode(`[1, 2.50, 1e20, -0, 1.5e-7, "é<&>\n"]`)
	if got := Dumps(list, Options{ASCII: true}); got != `[1, 2.5, 1e+20, 0, 1.5e-07, "\u00e9<&>\n"]` {
		t.Fatalf("%q", got)
	}
	if got := Compact(list); got != `[1, 2.5, 1e+20, 0, 1.5e-07, "é<&>\n"]` {
		t.Fatalf("%q", got)
	}
}

func TestDecodeRefusesWhatIsNoOneJSONValue(t *testing.T) {
	for _, text := range []string{"{", "[] []", "{not json}", "\xff"} {
		if _, err := Decode(text); err == nil {
			t.Errorf("%q decodes", text)
		}
	}
}

func TestSetKeepsAKeysPlaceAndSetDefaultAnswersWhatStands(t *testing.T) {
	o := Object{{Key: "a", Value: 1}, {Key: "b", Value: 2}}
	o.Set("a", 3)
	o.Set("c", 4)
	if got := Compact(o); got != `{"a": 3, "b": 2, "c": 4}` || o.SetDefault("b", 9) != 2 || o.Value("z") != nil {
		t.Fatal(got)
	}
}
