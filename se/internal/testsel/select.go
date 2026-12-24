package testsel

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// Ask is what the caller asks for (CK3.1 S9): every test (All), or the named ones. A name is a test id
// ("<file>::<Test>"), a test file, or a folder: its tests and the tests below it. An ask with no names is all. Of
// All, only the tests that the change touches run; with Every, and for a name, the change does not matter.
type Ask struct {
	All, Every bool
	Names      []string
	Tests      []string            // the names of tests: of the tests that Names wants, only these
	Cases      map[string][]string // the name of a test -> its cases that are asked for, each as it was written: "/one"
}

// fileOf gives the file in the id of a test.
func fileOf(id string) string {
	file, _, _ := strings.Cut(id, "::")
	return file
}

// AskAll is the ask for every test: only the touched ones run.
func AskAll() Ask { return Ask{All: true} }

// named says whether the ask names what shall run: a file, a folder or a test, also one by its bare name.
func (a Ask) named() bool { return len(a.Names)+len(a.Tests) > 0 }

// Wants says whether the ask names the test id.
func (a Ask) Wants(id string) bool {
	file, name, _ := strings.Cut(id, "::")
	if len(a.Tests) > 0 && !slices.Contains(a.Tests, name) {
		return false
	}
	if a.All || len(a.Names) == 0 {
		return true
	}
	for _, n := range a.Names {
		if n == id {
			return true
		}
		if strings.Contains(n, "::") {
			continue
		}
		n = path.Clean(n)
		if n == "." || n == file || strings.HasPrefix(file, n+"/") {
			return true
		}
	}
	return false
}

// String names the ask for the head line of se test: "all", or the names.
func (a Ask) String() string {
	if a.All || !a.named() {
		return "all"
	}
	names := slices.Clone(a.Names)
	for _, t := range a.Tests {
		names = append(names, t+strings.Join(a.Cases[t], " "+t))
	}
	return strings.Join(names, " ")
}

// The reasons a known test did not run (CK3.1 S10), in the order se test lists them.
const (
	ReasonNotAsked   = "not asked"
	ReasonNotTouched = "not touched by the change"
	ReasonSuiteOnly  = "suite-only: it runs in the release suite"
	ReasonPassed     = "passed before on the same files"
	ReasonContract   = "stopped at a passing contract"
)

// reasons are the reasons in the order se test lists them.
func reasons() []string {
	return []string{ReasonNotTouched, ReasonNotAsked, ReasonSuiteOnly, ReasonPassed, ReasonContract}
}

// leaves is the selection rule (CK3.1 S9, S10): a known test runs when the ask names it AND it is touched, and it is no
// suite-only test that this run leaves out. It gives the reason that takes the test out; "" for none. A test that is neither asked nor
// touched is "not asked".
func (a Ask) leaves(id string, touched, suiteOnly bool) string {
	switch {
	case !a.Wants(id):
		return ReasonNotAsked
	case !touched:
		return ReasonNotTouched
	case suiteOnly:
		return ReasonSuiteOnly
	}
	return ""
}

// leftLines gives one line per reason with the count of the tests it left out: "2 not run: not touched by the
// change".
func leftLines(left map[string]string) []string {
	n := map[string]int{}
	for _, r := range left {
		n[r]++
	}
	var out []string
	for _, r := range reasons() {
		if n[r] > 0 {
			out = append(out, fmt.Sprintf("%d not run: %s", n[r], r))
		}
	}
	return out
}
