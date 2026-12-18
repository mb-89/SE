package main

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"se/internal/app"
	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/vcs"
)

// VC2.6 T5: with no daemon (the hub off), se id gives an ID from its own process: it runs the vc part itself.
func TestNoDaemonStillTakes(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	env := map[string]string{hub.OffEnv: "1", "HOME": t.TempDir()}
	var opened []*vcs.Real
	defer func() {
		for _, g := range opened {
			_ = g.Close()
		}
	}()
	var out, errs strings.Builder
	code := app.Run([]string{"id", "RSK"}, strings.NewReader(""), &out, &errs,
		modules(dir, env, &opened, hub.NewStatic(clock.Real{})))
	if code != 0 || !regexp.MustCompile(`^RSK-[0-9A-Z]{5}\n$`).MatchString(out.String()) {
		t.Fatalf("se id RSK with the hub off: %d %q %q", code, out.String(), errs.String())
	}
}
