// Package real is what the tests of the real modules need from the machine. A test whose tool is missing skips itself
// with the install line, and se test names it as not run.
package real

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/port"
	"se/internal/io/programs"
)

// Obs gives the folder of the page style for a test that builds pages with obs and obs-html (SE_REAL=1), or skips t:
// without SE_REAL=1, a tool, or the style. tools are the further programs the test runs.
func Obs(t testing.TB, tools ...string) (style string) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	env := map[string]string{}
	for _, k := range []string{"PATH", "HOME", "USERPROFILE", port.ObsStyleEnv} {
		env[k] = os.Getenv(k)
	}
	for _, p := range append([]string{"obs-document", "obs-html"}, tools...) {
		if !(programs.Real{}).OnPath(p, env) {
			t.Skipf("%s is not installed; remedy: %s", p, sio.GetObs)
		}
	}
	if style = sio.ObsStyle(env); !holds(style, "style.css") {
		t.Skipf("%s holds no style; remedy: %s", style, sio.GetObs)
	}
	// a test that runs a program of obs itself finds the ones that the pages run
	t.Setenv("PATH", port.ObsBin(env)+string(filepath.ListSeparator)+os.Getenv("PATH"))
	return style
}

func holds(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// NoNetwork gives the variables with which a program and its children reach no host. A test that installs SE takes them: the
// setup then brings no obs, says so in a warning, and installs all else (DEC-U92).
func NoNetwork() (env []string) {
	for _, k := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY"} {
		env = append(env, k+"="+programs.NoRoute, strings.ToLower(k)+"="+programs.NoRoute)
	}
	return append(env, "NO_PROXY=", "no_proxy=")
}
