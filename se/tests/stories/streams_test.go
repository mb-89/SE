package stories

import "testing"

// Story 12: the link to the cockpit, which is se-flow's page (DEC-U90), and what a link to a feature in the backlog does to the
// findings.
func TestStory12RunTheBuildInStreams(t *testing.T) {
	t.Parallel()
	m := installed(t)
	dir := folder(t, m, "rig")
	for _, args := range [][]string{{"se", "new", "rig"}, {"git", "remote", "add", "origin", "https://github.com/mb-89/rig.git"}} {
		if out, code := m.Run(t, dir, "", args...); code != 0 {
			t.Fatalf("%v: %d\n%s", args, code, out)
		}
	}
	Walk(t, m, dir, "story-12-run-the-build-in-streams")
}
