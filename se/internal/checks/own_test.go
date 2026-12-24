package checks

import (
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// SE is an SE project like any other: its own trace, and nothing in its code that asks whether the project is SE.

// repository is the top of this copy of SE.
const repository = "../../.."

// inOwn calls fn with each file of SE whose path has says yes to, but those of hidden folders and of other programs.
func inOwn(t *testing.T, has func(p string) bool, fn func(p string, b []byte)) {
	t.Helper()
	top := os.DirFS(repository)
	err := fs.WalkDir(top, ".", func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && p != "." && (strings.HasPrefix(d.Name(), ".") || slices.Contains([]string{"node_modules", "vendor"}, d.Name())):
			return fs.SkipDir
		case d.IsDir() || !has(p):
			return nil
		}
		b, err := fs.ReadFile(top, p)
		fn(p, b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// noTestYet are the requirements of SE that no test names, each with its reason. Take a line off once a test does. ch6/i2/untestable-requirements.md
// says for each what a test could check.
func noTestYet() map[string]string {
	return map[string]string{
		"C11": "SE calculates no value of a document any more",
		"F55": "SE has no benchmark any more",
		"F58": "the flow tool makes the streams, and its tests are in the repository of se-flow",
		"F63": "SE has no named values any more",
		"IF7": "SE has no benchmark any more",
		"Q1":  "an analysis of benchmark runs, and SE has no benchmark any more",
		"Q22": "no rewrite target names a package now",
	}
}

// The trace of SE itself: each requirement has a test, or it is named above with its reason. A requirement that the cases
// serve is linked to them.
// serves: F31.b
func TestTheTraceOfSE(t *testing.T) {
	var all []Node
	inOwn(t, hasNodes, func(p string, b []byte) { all = append(all, nodesOf(p, b, nil)...) })
	vs, _ := verdicts(newGraph(all), nil)
	for _, id := range []string{"F1", "F10", "Q5"} {
		if i := slices.IndexFunc(vs, func(v ReqVerdict) bool { return v.Req.ID == id }); i < 0 ||
			!slices.ContainsFunc(vs[i].Tests, func(s string) bool { return strings.HasPrefix(s, "se/tests/cases/") && CaseOf(s) != "" }) {
			t.Errorf("%s has no case of se/tests/cases", id)
		}
	}
	open := noTestYet()
	for _, v := range vs {
		switch _, known := open[v.Req.ID]; {
		case v.State == StateNoTest && !known:
			t.Errorf("%s has no test (%s:%d): add the line serves: %s above the test that checks it", v.Req.ID, v.Req.Path, v.Req.Line, v.Req.ID)
		case v.State == StateNoTest:
			delete(open, v.Req.ID)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(open)) {
		t.Errorf("%s has a test, or is no requirement any more: take it off noTestYet", id)
	}
}

// ownPaths are the files of SE's code that name a path of SE's own repository, each with its reason. Only testsel asks with it
// whether the project is SE, which C12 does not allow: the setting guard.tests.direct in se.yaml could say the same.
func ownPaths() map[string]string {
	return map[string]string{
		"se/internal/checks/boundary/imports.go":  "a rule on the code of SE, which only a test of SE runs",
		"se/internal/checks/errshape/errshape.go": "a rule on the code of SE, which only a test of SE runs",
		"se/internal/checks/datalang/datalang.go": "the name of a built-in file in an error",
		"se/internal/msg/msg.go":                  "the name of a built-in file in an error",
		"se/internal/process/guidance.go":         "the name of a built-in file in an error",
		"se/internal/process/model.go":            "the name of a built-in file in an error",
		"se/internal/resolve/manifest.go":         "the name of a built-in file in an error",
		"se/internal/resolve/module.go":           "the name of a built-in file in an error",
		"se/internal/state/model.go":              "the name of a built-in file in an error",
		"se/internal/testkit/real/build.go":       "a test tool, which builds the programs of SE",
		"se/internal/testkit/real/named/named.go": "a test tool, which finds the tests of SE by the test kit that they use",
		"se/internal/testsel/canrun.go":           "it asks whether the project is SE",
	}
}

// ownPath is a path of SE's own repository, or its name on GitHub, in a text of the code.
var ownPath = regexp.MustCompile("[\"`](?:se/(?:internal|cmd|tests|tools|process|std)/|(?i:mb-89/se)[\"`/#])")

// anImport is a line of an import.
var anImport = regexp.MustCompile(`^\s*(?:import\s+)?(?:[\w.]+\s+)?"se/[^"]*"\s*(?://.*)?$`)

// SE has the marker file of a project, and no code asks for its own repository: no path of it stands in the code, but those
// that ownPaths explains.
// serves: C12
func TestNoCodeAsksForItsOwnRepository(t *testing.T) {
	if _, err := os.Stat(repository + "/se.yaml"); err != nil {
		t.Error(err)
	}
	open := ownPaths()
	seen := map[string]bool{}
	inOwn(t, func(p string) bool {
		return path.Ext(p) == ".go" && !strings.HasSuffix(p, "_test.go") && (strings.HasPrefix(p, "se/internal/") || strings.HasPrefix(p, "se/cmd/"))
	}, func(p string, b []byte) {
		for i, l := range strings.Split(string(b), "\n") {
			if code, _, _ := strings.Cut(l, "\t// "); !ownPath.MatchString(code) || anImport.MatchString(l) || strings.HasPrefix(strings.TrimSpace(l), "//") {
				continue
			}
			if seen[p] = true; open[p] == "" {
				t.Errorf("%s:%d names a path of SE's own repository: %s", p, i+1, strings.TrimSpace(l))
			}
		}
	})
	for p := range open {
		if !seen[p] {
			t.Errorf("%s names no path of SE any more: take it off ownPaths", p)
		}
	}
}
