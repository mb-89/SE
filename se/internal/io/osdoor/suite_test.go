package osdoor

import (
	"strings"
	"testing"
)

// The runtime suite (C44 use 9) on the fake: every use passes on both systems; a failed install names C44.u7.
// serves: IF10
func TestSuite(t *testing.T) {
	for _, name := range []string{"linux", "windows"} {
		if failed := Suite(NewFake(name)); len(failed) > 0 {
			t.Fatalf("%s: %v", name, failed)
		}
	}
	f := NewFake("windows")
	f.Fail = []string{"install " + SuitePackage}
	failed := Suite(f)
	if len(failed) != 1 || !strings.HasPrefix(failed[0], "C44.u7: ") || !strings.Contains(failed[0], "Unable to locate package git") {
		t.Fatalf("%v", failed)
	}
	f = NewFake("linux")
	f.Version = ""
	if failed := Suite(f); len(failed) != 1 || !strings.HasPrefix(failed[0], "C44.u1: ") {
		t.Fatalf("a fake with no version: %v", failed)
	}
}
