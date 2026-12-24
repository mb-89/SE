package land

import (
	"slices"
	"testing"

	sio "se/internal/io"
)

// The tests of a release get the usual variables and those that the project names, and no other one.
func TestTheVariablesOfARelease(t *testing.T) {
	x := sio.IO{Env: map[string]string{"PATH": "/bin", "Path": "C:", "HTTPS_PROXY": "p", "https_proxy": "p", "LC_ALL": "C", "SE_REAL": "1", "GOFLAGS": "-v", "PYTEST_PLUGINS": "drops",
		"NODE_OPTIONS": "--test-name-pattern=one", "GOENV": "/x", "DATABASE_URL": "d"}}
	y, left := known(x, names("DATABASE_URL, OTHER"))
	if want := []string{"GOENV", "NODE_OPTIONS", "PYTEST_PLUGINS"}; !slices.Equal(left, want) || len(y.Env) != len(x.Env)-len(want) || y.Env["DATABASE_URL"] != "d" {
		t.Errorf("left out %q, stays %v; want %q", left, y.Env, want)
	}
}
