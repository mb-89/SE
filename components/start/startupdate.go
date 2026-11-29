package start

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// The update at the session's start (docs/start.md "Start and refresh"): bootstrap.sh's first
// step for every session, whatever its agent, so none starts on a stale checkout or an old SE and
// none has to run the update itself. The hook runs before the agent gets control and needs no
// permission of the session's, which may refuse /se:update.

// StartUpdateFile is where the start writes the update's whole answer where it hands over
// sections of the upgrade guide, under the project's runtime folder (SE's root's without one).
const StartUpdateFile = ".se/.runtime/start-update.md"

// startPrefix opens each line the start hands the session of its update.
const startPrefix = "Update at start: "

// StartUpdate runs Update for the session's start and answers the lines for the session and
// whether SE's checkout moved, so the start runs again from the moved tree. The update's header is
// left out; where it hands over sections of the upgrade guide, its whole answer is written to
// StartUpdateFile and one line names it. It fails open: a stop or a failure is a line, and the
// start goes on with what is in place.
func StartUpdate(ctx context.Context, w World, req Request) ([]string, bool) {
	req = resolvedRequest(w, req)
	before, _, _ := CheckoutVersion(req.SE)
	lines, _ := Update(ctx, w, req)
	after, _, _ := CheckoutVersion(req.SE)
	return startLines(req, lines), after != before
}

// startLines is what the session gets of the update's lines: each prefixed, the header left out,
// the guide's sections replaced by the file that holds them.
func startLines(req Request, lines []string) []string {
	var out []string
	for i, line := range lines {
		if i == 0 && strings.HasPrefix(line, "SE update of ") {
			continue
		}
		if strings.HasPrefix(line, "Upgrade guide: follow ") {
			out = append(out, startPrefix+strings.TrimSuffix(line, ":")+": they are in "+
				filepath.ToSlash(writeStartUpdate(req, lines)))
			break
		}
		if line != "" {
			out = append(out, startPrefix+line)
		}
	}
	return out
}

// writeStartUpdate writes the update's whole answer to StartUpdateFile of the project, else of
// SE's root; the path, or the reason it could not be written.
func writeStartUpdate(req Request, lines []string) string {
	base := req.Root
	if base == "" {
		base = req.SE
	}
	path := filepath.Join(base, filepath.FromSlash(StartUpdateFile))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "no file: " + err.Error()
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		return "no file: " + err.Error()
	}
	return path
}
