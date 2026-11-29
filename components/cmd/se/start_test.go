package main

import (
	"bytes"
	"testing"

	"kern/v4/cli"
)

// The start's checks and moves are verbs of the se binary: each names SE's root with --se, and
// refuses without it, exit code 2, before it reads or moves anything.
func TestTheChecksAndMovesRefuseWithoutSEsRoot(t *testing.T) {
	for _, verb := range []cli.Verb{startCheckVerb, refreshVerb, bootVerb, updateVerb} {
		cli.Add(verb)
		var out, errs bytes.Buffer
		if code := cli.Run("se", []string{verb.Name, "--root", t.TempDir()}, &out, &errs); code != 2 || out.Len() > 0 ||
			errs.String() != "se "+verb.Name+": --se names SE's checkout\n" {
			t.Fatalf("%s: exit code %d, %q %q", verb.Name, code, out.String(), errs.String())
		}
	}
}
