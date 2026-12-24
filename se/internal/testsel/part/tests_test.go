package part

import (
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/testsel"
)

// What a tool prints on several lines is one line of the report of a release.
func TestAWarningOfTheSuiteIsOneLine(t *testing.T) {
	a := Told(testsel.Outcome{Notes: []cli.Note{{Cause: "go tests not run: go list: first\n\tsecond", Remedy: "repair it"}}})
	if len(a.Warnings) != 1 || strings.Contains(a.Warnings[0].Cause, "\n") || !strings.Contains(a.Warnings[0].Cause, "first") {
		t.Errorf("%+v", a.Warnings)
	}
}
