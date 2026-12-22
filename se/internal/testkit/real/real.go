// Package real is what the tests of the real modules need from the machine. A test whose tool is missing skips itself
// with the install line, and se test names it as not run.
package real

import (
	"os"
	"testing"

	"se/internal/io/programs"
)

const obs = `uv tool install "git+https://github.com/mb-89/obs-html@claude/se-ui-provisional" --with-executables-from obs; ` +
	`git clone -b claude/se-ui-provisional https://github.com/mb-89/obs-html-style-generic and set SE_OBS_STYLE to it`

// Obs gives the folder of the page style for a test that builds pages with obs and obs-html (SE_REAL=1), or skips t:
// without SE_REAL=1, a tool, or the style. tools are the further programs the test runs.
func Obs(t testing.TB, tools ...string) (style string) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	for _, p := range append([]string{"obs-document", "obs-html"}, tools...) {
		if !(programs.Real{}).OnPath(p, map[string]string{"PATH": os.Getenv("PATH")}) {
			t.Skipf("%s is not installed; remedy: %s", p, obs)
		}
	}
	if style = os.Getenv("SE_OBS_STYLE"); style == "" {
		t.Skipf("SE_OBS_STYLE is not set; remedy: %s", obs)
	}
	return style
}
