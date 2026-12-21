// Package golden is the one way to renew a golden file: `se test --update <test>` runs the test with the flag -update,
// and the test then writes what it would compare.
package golden

import (
	"flag"
	"runtime"
	"strings"
	"testing"
)

const name = "update" // the flag

// The flag must exist before the test binary parses its flags. The flag package keeps its value: this package has none.
var _ = flag.Bool(name, false, "write the golden files of the tests that run (se test --update <test>)")

// Renew says whether this run writes the golden files.
func Renew() bool { return flag.Lookup(name).Value.String() == "true" }

// Remedy names the command that renews the golden file of the test t; its test file calls it.
func Remedy(t testing.TB) string {
	_, file, _, _ := runtime.Caller(1)
	name, _, _ := strings.Cut(t.Name(), "/")
	return "se test --update " + file[strings.LastIndex("/"+file, "/se/internal/"):] + "::" + name
}
