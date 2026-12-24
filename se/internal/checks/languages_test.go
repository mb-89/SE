package checks

import (
	"strings"
	"testing"
)

// A project that names its languages gets a finding for a file of another one, for the build file of another tool, and for a Go
// file that needs a C compiler. A project that names none gets no finding.
func TestTheLanguagesOfAProject(t *testing.T) {
	files := map[string]string{"a.go": "// traces: X\npackage a\n", "b.go": "package a\n\n// #include <a.h>\nimport \"C\"\n", "c.py": "x = 1\n", "d.rs": "fn main() {}\n",
		"e/CMakeLists.txt": "project(e)\n", "testdata/f.rs": "fn main() {}\n",
		"g.go": "package a\n\nimport \"C\" // cgo\n", "h.go": "package a\n\nimport (\n\t\"C\" /* cgo */\n)\n", "i/Cargo.toml": "[package]\n", "j.h": "int j;\n",
		"k/build.gradle.kts": "plugins {}\n"}
	of := func(set, p string) string {
		all := map[string]string{"se.yaml": "components: {se: {config: {sentinel: {checks.languages: \"" + set + "\"}}}}\n"}
		for k, v := range files {
			all[k] = v
		}
		res, err := Paths(ruleWorld(t, all), "", []string{p})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range res.Found {
			if f.Rule == "chk-109" {
				return f.Cause
			}
		}
		return ""
	}
	for _, c := range []struct{ set, p, want string }{{"go", "g.go", "C compiler"}, {"go", "h.go", "C compiler"}, {"go", "i/Cargo.toml", "needs rust"},
		{"c++", "j.h", ""}, {"c", "j.h", ""}, {"go", "j.h", "needs c or c++"}, {"kotlin", "k/build.gradle.kts", ""}, {"java", "k/build.gradle.kts", ""},
		{"go", "k/build.gradle.kts", "needs java or kotlin"}, {"c, go", "g.go", ""}} {
		if got := of(c.set, c.p); (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s in a project of %s: %q; want %q", c.p, c.set, got, c.want)
		}
	}
	for p, want := range map[string]string{"a.go": "", "c.py": "", "testdata/f.rs": "", "b.go": `imports "C", which needs a C compiler`,
		"d.rs": "d.rs needs rust, and the languages of this project are go, python", "e/CMakeLists.txt": "needs c"} {
		if got := of("Go, python", p); (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("%s: %q; want %q", p, got, want)
		}
		if got := of("", p); got != "" {
			t.Errorf("%s in a project that names no language: %q", p, got)
		}
	}
}
