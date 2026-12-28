package install

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/agent/plugin"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/resolve"
)

// PS3.8 T8 (IF1.b): the old guard stays away. No hook entry names pre.sh, or another shell script; the release has no file in hooks/ or
// checks/, and an installation gets none. A tool call goes to the local door alone.
func TestNoPreSh(t *testing.T) {
	calls := 0
	for _, h := range plugin.Hooks(resolve.BuiltinTable().Hooks, "/h/.se", "") {
		if strings.Contains(h.Command, ".sh") {
			t.Errorf("the hook on %s runs a script: %s", h.Event, h.Command)
		}
		if h.Event == "PreToolUse" {
			if calls++; !h.HTTP || h.Command != "" {
				t.Errorf("a tool call starts a program: %+v; want the local door alone", h)
			}
		}
	}
	if calls != 1 {
		t.Errorf("%d hook entries on a tool call; want 1", calls)
	}
	x, _ := machine(t)
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	there := slices.Collect(maps.Keys(x.Files.(*files.Fake).Snapshot()))
	if len(there) == 0 {
		t.Fatal("the installation is empty: this test looks at nothing")
	}
	for _, p := range slices.Concat(owned(sio.IO{}, "se"), there) {
		p = strings.TrimPrefix(p, "/h/.se/")
		if strings.HasPrefix(p, "hooks/") || strings.HasPrefix(p, "checks/") || strings.HasSuffix(p, "pre.sh") {
			t.Errorf("a file of the old guard: %s", p)
		}
	}
}
