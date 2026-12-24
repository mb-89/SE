package land

import (
	"strings"
	"testing"

	"se/internal/testsel"
)

// Each way in which a release looks at less than the last one is named; more is no matter.
//
// serves: F15.e
func TestWhatAReleaseChecksLess(t *testing.T) {
	then := func() covers {
		return covers{Covered: testsel.Covered{Ran: []string{"a_test.go::TestA", "a_test.go::TestB"}, Skipped: []string{"c_test.go::TestC"}},
			levels: map[string]string{"chk-1": "error", "chk-2": "warning"}, command: "make check", env: []string{"DB"}}
	}
	for want, change := range map[string]func(c *covers){
		"": func(c *covers) {
			c.Ran, c.levels["chk-2"], c.env = append(c.Ran, "n_test.go::TestN"), "error", nil
		},
		"1 test is skipped or may fail now (a_test.go::TestB)":     func(c *covers) { c.Ran, c.Skipped = c.Ran[:1], append(c.Skipped, "a_test.go::TestB") },
		"1 test is skipped or may fail now (a_test.go::TestB/one)": func(c *covers) { c.Skipped = append(c.Skipped, "a_test.go::TestB/one") },
		"1 test is skipped or may fail now (n_test.go::TestM)":     func(c *covers) { c.Skipped = append(c.Skipped, "n_test.go::TestM") }, // a new one
		"the settings of pytest leave out 2 tests, and 0 then":     func(c *covers) { c.Left = 2 },
		"1 test does not run any more (a_test.go::TestB)":          func(c *covers) { c.Ran = c.Ran[:1] },
		"chk-1 is warning, it was error":                           func(c *covers) { c.levels["chk-1"] = "warning" },
		"chk-2 is off, it was warning":                             func(c *covers) { delete(c.levels, "chk-2") },
		"the test command is gone, it was make check":              func(c *covers) { c.command = "" },
		"the test command is true, it was make check":              func(c *covers) { c.command = "true" },
		"the tests run in the folder itself (release.copy)":        func(c *covers) { c.folder = true },
		"the tests get more variables (release.env): X":            func(c *covers) { c.env = append(c.env, "X") },
	} {
		now := then()
		change(&now)
		if got := strings.Join(lacks(then(), now), "; "); got != want {
			t.Errorf("%q; want %q", got, want)
		}
	}
}
