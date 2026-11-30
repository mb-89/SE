package main

import (
	"bytes"
	"sync"
	"testing"

	"kern/v4/cli"
)

// The start's checks and moves are verbs of the se binary: each names SE's root with --se, and
// refuses without it, exit code 2, before it reads or moves anything.
// startVerbs adds the verbs the start's tests run to kern's table once per
// test binary: cli.Add refuses a verb it holds, as a second run (-count) would add it.
var startVerbs sync.Once

func TestTheChecksAndMovesRefuseWithoutSEsRoot(t *testing.T) {
	verbs := []cli.Verb{startCheckVerb, refreshVerb, bootVerb, updateVerb, landingsSEVerb}
	startVerbs.Do(func() {
		for _, verb := range verbs {
			cli.Add(verb)
		}
	})
	for _, verb := range verbs {
		var out, errs bytes.Buffer
		if code := cli.Run("se", []string{verb.Name, "--root", t.TempDir()}, &out, &errs); code != 2 || out.Len() > 0 ||
			errs.String() != "se "+verb.Name+": --se names SE's checkout\n" {
			t.Fatalf("%s: exit code %d, %q %q", verb.Name, code, out.String(), errs.String())
		}
	}
}
