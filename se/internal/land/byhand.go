package land

import (
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/vcport"
)

// Beyond says why se push cannot do the git push of line, which writes the default branch: it pushes to one remote. ""
// where it can. The sentinel then lets the push by hand through, for the agent has no other way.
func Beyond(g vcport.VersionControl, line string) string {
	main, remote, err := g.DefaultBranch()
	if err != nil {
		return ""
	}
	rs, err := g.Remotes()
	if err != nil || len(rs) == 0 {
		return ""
	}
	if remote == "" {
		return main + " follows none of the remotes, so se push has none"
	}
	words := strings.Fields(line)
	own := slices.IndexFunc(rs, func(r sio.Remote) bool { return r.Name == remote })
	for _, r := range rs {
		if slices.Contains(words, r.Name) && r.Name != remote && (own < 0 || r.URL != rs[own].URL) {
			return "to " + r.Name + ", and se push goes to " + remote
		}
	}
	return ""
}
