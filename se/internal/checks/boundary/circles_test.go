package boundary

import (
	"strings"
	"testing"

	"se/internal/msg"
)

// file gives a Go file that imports the packages.
func file(imports ...string) string {
	s := "package p\n\n"
	for _, i := range imports {
		s += "import _ \"" + i + "\"\n"
	}
	return s
}

// round is a circle over a package below a folder: a needs b, b needs c, and c needs a.
func round() map[string]string {
	return map[string]string{
		"internal/a/a.go":      file("fmt", "se/internal/b"),
		"internal/a/part/p.go": file("se/internal/b", "se/internal/a"),
		"internal/b/b.go":      file("se/internal/c/deep"),
		"internal/b/more.go":   file("se/internal/c"),
		"internal/c/deep/c.go": file("strings", "se/internal/a"),
		"internal/c/c.go":      file("se/internal/d"),
		"internal/d/d.go":      file("fmt"),
	}
}

func circles(t *testing.T, files map[string]string, known ...Link) []msg.Finding {
	t.Helper()
	fs, err := Circles(tree(files), known)
	if err != nil {
		t.Fatalf("Circles: %v", err)
	}
	return fs
}

// Q17.d (MOD2): an import that closes a circle of folders is an error at its line, with the way round and what to do.
func TestAnImportThatClosesACircle(t *testing.T) {
	f := one(t, circles(t, round()), "internal/c/deep/c.go", 4)
	if !strings.Contains(f.Cause, "internal/c -> internal/a -> internal/b -> internal/c") || !strings.Contains(f.Remedy, "required argument") {
		t.Errorf("cause %q, remedy %q", f.Cause, f.Remedy)
	}
}

// Two circles with no link in common are two findings, and one link that ends two circles is named before a link with fewer imports.
func TestEachCircleIsNamed(t *testing.T) {
	files := round()
	files["internal/x/x.go"], files["internal/y/y.go"] = file("se/internal/y"), file("se/internal/x")
	if fs := circles(t, files); len(fs) != 2 {
		t.Errorf("%d findings, want 2: %+v", len(fs), fs)
	}
	files = round() // d closes a second circle through b -> c, which c -> a does not open
	files["internal/d/d.go"] = file("se/internal/b")
	if f := one(t, circles(t, files), "internal/b/b.go", 3); !strings.Contains(f.Cause, "imports from internal/c") {
		t.Errorf("cause %q", f.Cause)
	}
}

// A known link counts as gone. One that is gone, or that closes no circle any more, comes off the list.
func TestTheKnownLinksOnlyShrink(t *testing.T) {
	last := Link{"internal/c", "internal/a"}
	none(t, "a known link", circles(t, round(), last))
	files := round()
	files["internal/c/deep/c.go"] = file("strings")
	for what, l := range map[string]Link{"it is gone": last, "it closes none": {"internal/a", "internal/b"}} {
		if fs := circles(t, files, l); len(fs) != 1 || !strings.Contains(fs[0].Remedy, "take "+l.String()+" off the list") {
			t.Errorf("%s: %+v; want one finding", what, fs)
		}
	}
}

// Test support and test files stand in no circle, and a package that needs one below its own folder closes none.
func TestNoCircleOfTests(t *testing.T) {
	none(t, "tests", circles(t, map[string]string{
		"internal/a/a.go":          file("se/internal/a/part"),
		"internal/a/part/p.go":     file("se/internal/b"),
		"internal/b/b_test.go":     file("se/internal/a"),
		"internal/testkit/kit.go":  file("se/internal/a"),
		"internal/b/testdata/x.go": file("se/internal/a"),
		"tests/x.go":               file("se/internal/testkit"),
	}))
}
