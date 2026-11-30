package timeline

import (
	"os"
	"path/filepath"
	"testing"
)

// dumps and loads answer as Python's json module, recorded from it.
func TestJSONIsWrittenAsPythonsJsonModuleWritesIt(t *testing.T) {
	floats := []any{0.0, negativeZero(), 1e16, 1e15, 0.0001, 1e-05, 1.5, 123.456, 1e22, 5e-324, 2.5e-5, 1.7976931348623157e308}
	if got := dumps(floats, compactASCII); got != "[0.0, -0.0, 1e+16, 1000000000000000.0, 0.0001, 1e-05, 1.5, 123.456, 1e+22, 5e-324, 2.5e-05, 1.7976931348623157e+308]" {
		t.Errorf("floats: %s", got)
	}
	tree, err := loads([]byte(`{"a":1,"b":-0,"a":3, "c": 1E2, "d": [], "e": {}}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := dumps(tree, indented); got != "{\n \"a\": 3,\n \"b\": 0,\n \"c\": 100.0,\n \"d\": [],\n \"e\": {}\n}" {
		t.Errorf("indented: %s", got)
	}
	text := "\x7f é 😀 \x01 \t"
	if got := dumps(text, compact); got != "\"\x7f é 😀 \\u0001 \\t\"" {
		t.Errorf("compact: %s", got)
	}
	if got := dumps(text, compactASCII); got != `"\u007f \u00e9 \ud83d\ude00 \u0001 \t"` {
		t.Errorf("ascii: %s", got)
	}
	if got := dumps(object("<", "&>"), compact); got != `{"<": "&>"}` {
		t.Errorf("no HTML escapes: %s", got)
	}
}

func negativeZero() float64 {
	zero := 0.0
	return -zero
}

// obs's core configuration is written as timeline.py wrote it (testdata/python/core-config.json).
func TestTheCoreConfigurationIsTheOneTimelinePyWrote(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("testdata", "python", "core-config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := dumps(coreConfig, compactASCII); got != string(want) {
		t.Errorf("%s", got)
	}
}
