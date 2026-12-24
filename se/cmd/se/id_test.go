package main

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"se/internal/app"
	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
	testselpart "se/internal/testsel/part"
)

// VC2.6 T5: with no daemon (the hub off), se id gives an ID from its own process: it runs the vc part itself. The
// wiring is se's own (modules, its hub off on the static router); the repository is the fake one, in memory.
func TestNoDaemonStillTakes(t *testing.T) {
	env := map[string]string{hub.OffEnv: "1", "HOME": t.TempDir()}
	var opened []*vcs.Real
	defer func() {
		for _, g := range opened {
			_ = g.Close()
		}
	}()
	x := modules(t.TempDir(), env, &opened, hub.NewStatic(clock.Real{}), nil, time.Time{})
	owned := resolve.BuiltinTable()
	tree := files.NewFake(files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	x.Files, x.VCS = tree, g
	var out, errs strings.Builder
	code := app.Run([]string{"id", "RSK"}, strings.NewReader(""), &out, &errs, x, testselpart.Tests{})
	if code != 0 || !regexp.MustCompile(`^RSK-[0-9A-Z]{5}\n$`).MatchString(out.String()) {
		t.Fatalf("se id RSK with the hub off: %d %q %q", code, out.String(), errs.String())
	}
}

// The checks ask the tests by calls that the program hands in. With one missing they would find less, and say nothing.
func TestTheProgramHandsInTheCallsOfTheTests(t *testing.T) {
	var opened []*vcs.Real
	x := modules(t.TempDir(), map[string]string{hub.OffEnv: "1"}, &opened, hub.NewStatic(clock.Real{}), nil, time.Time{})
	for _, name := range []string{"E7.holds", "E7.io_stale", "E7.os_suite"} {
		if x.Calls[name] == nil {
			t.Errorf("%s is missing", name)
		}
	}
}
