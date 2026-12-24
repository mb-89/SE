// Package machinery is the look at SE's own installation, which a session makes at its start and each push makes again.
package machinery

import (
	"strings"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/install"
	sio "se/internal/io"
)

// Check checks SE's own machinery (C25 use 3): the installation against its lockfile and the shell door in each
// harness (C01 installed.verify). It gives the critical lines, said before everything, and the finding chk-043 that
// keeps them, or the closed finding when the check passes.
func Check(x sio.IO) ([]string, api.Finding) {
	causes := install.Verify(x)
	if len(causes) == 0 {
		return nil, api.Closed(rule, "installed SE")
	}
	var lines []string
	for _, c := range causes {
		lines = append(lines, "critical: "+c+"; remedy: RUNME setup repair")
	}
	return lines, api.Finding{Rule: rule, Path: "installed SE", Severity: "critical",
		Cause: strings.Join(causes, "; "), Remedy: "RUNME setup repair"}
}

// rule is SE's rule of its own machinery not in force (C05 chk-043).
const rule = string(errid.SetupBroken)
