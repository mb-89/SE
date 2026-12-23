package state

import (
	"strings"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/install"
	sio "se/internal/io"
)

// Machinery checks SE's own machinery (C25 use 3): the installation against its lockfile and the shell door in each
// harness (C01 installed.verify). It gives the critical lines, said before everything, and the finding chk-043 that
// keeps them, or the closed finding when the check passes.
func Machinery(x sio.IO) ([]string, api.Finding) {
	causes := install.Verify(x)
	if len(causes) == 0 {
		return nil, api.Closed(machineryRule, "installed SE")
	}
	var lines []string
	for _, c := range causes {
		lines = append(lines, "critical: "+c+"; remedy: RUNME setup repair")
	}
	return lines, api.Finding{Rule: machineryRule, Path: "installed SE", Severity: "critical",
		Cause: strings.Join(causes, "; "), Remedy: "RUNME setup repair"}
}

// machineryRule is SE's rule of its own machinery not in force (C05 chk-043).
const machineryRule = string(errid.SetupBroken)
