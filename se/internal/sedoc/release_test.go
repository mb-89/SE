package sedoc

import (
	"testing"

	"se/std"
)

// TPL1.39 (F8.f, F44.d): the valid records of a release are clean, one of them with missed tests, and each invalid one
// gives its error.
func TestReleaseRecordExamples(t *testing.T) {
	tp, err := Load(std.FS, "release")
	if err != nil {
		t.Fatal(err)
	}
	if len(tp.Valid) != 2 {
		t.Errorf("%d valid examples", len(tp.Valid))
	}
	for name, v := range tp.Valid {
		if errs := tp.Check(v, Complete); len(errs) > 0 {
			t.Errorf("%s: %+v", name, errs)
		}
	}
	invalidExamples(t, tp)
}

// LN2.4 (F22.e): the documents of a retro in the examples are clean, and a wrong answer gives its error.
func TestRetroDocumentExamples(t *testing.T) {
	tp, err := Load(std.FS, "retro")
	if err != nil {
		t.Fatal(err)
	}
	if len(tp.Valid) != 2 {
		t.Errorf("%d valid examples", len(tp.Valid))
	}
	for name, v := range tp.Valid {
		if errs := tp.Check(v, Complete); len(errs) > 0 {
			t.Errorf("%s: %+v", name, errs)
		}
	}
	invalidExamples(t, tp)
}
