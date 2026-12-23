// Package golden is the one way to renew a golden file: `se test --update <test>` runs the test with the flag -update,
// and the test then writes what it would compare.
package golden

import (
	"flag"
	"runtime"
	"strings"
	"testing"
)

var _ = flag.Bool("update", false, "write the golden files of the tests that run (se test --update <test>)")

// Renew says whether this run writes the golden files.
func Renew() bool { return flag.Lookup("update").Value.String() == "true" }

// Remedy names the command that renews the golden file of the test t; its test file calls it.
func Remedy(t testing.TB) string {
	_, file, _, _ := runtime.Caller(1)
	name, _, _ := strings.Cut(t.Name(), "/")
	at := 0
	for _, dir := range []string{"/se/internal/", "/se/cmd/", "/se/tests/", "/se/process/", "/se/tools/"} { // the folders of the module
		at = max(at, strings.LastIndex("/"+file, dir))
	}
	return "se test --update " + file[at:] + "::" + name
}
