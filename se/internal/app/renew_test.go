package app

import (
	"testing"

	sio "se/internal/io"
	"se/internal/io/programs"
)

// The start of a cloud session starts the renewal of SE in the background; a clear, a compaction and a person's own
// computer do not.
func TestTheStartOfACloudSessionRenewsSE(t *testing.T) {
	for _, c := range []struct {
		source, remote string
		want           int
	}{{"startup", "true", 1}, {"resume", "true", 1}, {"clear", "true", 0}, {"compact", "true", 0}, {"startup", "", 0}} {
		x, tree := world(t, true)
		x.Install, x.Env = "installed", map[string]string{"CLAUDE_CODE_REMOTE": c.remote}
		if err := tree.Seed("installed/cloud/setup.sh", []byte("exit 0\n")); err != nil {
			t.Fatal(err)
		}
		new(Desk).Answer(x, sio.Event{Kind: "session-start", Dialect: "claude", Chat: "c1", Raw: []byte(`{"source":"` + c.source + `"}`)})
		if got := x.Programs.(*programs.Fake).Detached; len(got) != c.want || c.want == 1 && (len(got[0]) != 1 || got[0][0] != "renew") {
			t.Errorf("%s, remote %q: SE started %v", c.source, c.remote, got)
		}
	}
}
