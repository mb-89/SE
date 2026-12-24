package sentinel_test

import (
	"encoding/json"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// An agent can clean up what it made in its scratch folder, also a whole project of SE: in a project of the temp folder
// that is not the session's own a removal is free. A write there, and a removal in the session's own project or in a
// project outside the temp folder, stay judged.
func TestAScratchProjectCanBeRemoved(t *testing.T) {
	for _, c := range []struct{ top, cwd, line, want string }{
		{"/tmp/se/made", "/w/proj", "rm -rf /tmp/se/made", "allow"},
		{"/tmp/se/made", "/w/proj", "rm -rf /tmp/se/made/*", "allow"},
		{"/tmp/se/made", "/w/proj", "rm -rf /tmp/se/made/.se /tmp/se/made/se.yaml", "allow"},
		{"/tmp/se/made", "/w/proj", "cd /tmp/se/made && git clean -fdx", "allow"},
		{"/tmp/se/made", "/w/proj", "find /tmp/se/made -delete", "allow"},
		{"/tmp/se/made", "/w/proj", "echo x > /tmp/se/made/se.yaml", "refuse C04"},
		{"/tmp/se/made", "/w/proj", "rm -rf /tmp/se/made/.se && cp x /tmp/se/made/se.yaml", "refuse C04"},
		{"/tmp/se/made", "/tmp/se/made", "rm -rf /tmp/se/made", "refuse C04"},
		{"/tmp/se/made", "/tmp/se/made/docs", "rm -rf ..", "refuse C04"},
		{"/w/other", "/w/proj", "rm -rf /w/other", "refuse C04"},
	} {
		tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local,
			Repo: c.top, Temp: "/tmp/se", Home: "/home/p"})
		if err := tree.Seed("se.yaml", nested()); err != nil {
			t.Fatal(err)
		}
		g := vcs.NewFake(tree)
		g.Init("main")
		x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
			Env: map[string]string{"HOME": "/home/p"}, Dir: c.cwd}
		args, _ := json.Marshal(map[string]string{"command": c.line})
		if got := kind(Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: c.cwd, Args: string(args)})); got != c.want {
			t.Errorf("%s from %s: %s, want %s", c.line, c.cwd, got, c.want)
		}
	}
	// a session in no project of SE: the project that holds the file judges
	x, tree := outsideWorld(t, "{}\n")
	tree.Delete("se.yaml")
	tree.Repos = map[string]bool{"/tmp/se/made": true, "/w/other": true}
	for line, want := range map[string]string{"rm -rf /tmp/se/made/.se": "allow", "rm /tmp/se/made/se.yaml": "allow",
		"echo x > /tmp/se/made/se.yaml": "refuse C04", "rm /w/other/se.yaml": "refuse C04"} {
		args, _ := json.Marshal(map[string]string{"command": line})
		if got := kind(Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})); got != want {
			t.Errorf("in no project: %s: %s, want %s", line, got, want)
		}
	}
}
