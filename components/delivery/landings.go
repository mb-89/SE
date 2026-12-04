// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"fmt"
	"io"
	"strings"

	"se/components/start"
)

// The SE landings check with (docs/start.md "The SE landings check with"): `deliver` and
// `field-report --check` ask it before GitHub or writes and refuse in a session whose SE is older than the newest SE
// release, the one every landing checks with, naming both versions and the one line that brings
// it current, before they read GitHub or push anything (work_tickets.py `landings_se`, which `push`
// still asks through `se landings-se`). The comparison is components/start's `LandingOf`, asked in
// this process.

// landingOf compares the SE at se with its newest release; a test replaces it (UseLanding).
var landingOf = func(ctx context.Context, se, root string) start.Landing {
	return start.LandingOf(ctx, start.Real(), se, root, "")
}

// landingsSE refuses command where the SE that runs it is older than the newest release; where
// that release cannot be read it says so on stderr and refuses nothing.
func landingsSE(ctx context.Context, stderr io.Writer, root, command string) error {
	landing := landingOf(ctx, SE(), root)
	line := landing.Line()
	if landing.Older() {
		return refuse("%s: %s", command, line)
	}
	if strings.Contains(line, "not compared") {
		fmt.Fprintf(stderr, "%s: %s\n", command, line)
	}
	return nil
}
