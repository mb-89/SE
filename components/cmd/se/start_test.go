package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"kern/v4/cli"
	"kern/v4/git"
	"kern/v4/git/gitfake"
	sestart "se/components/start"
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

// A session's start sets the merge driver of generated files where the project lacks it, as setup
// does, and leaves one someone set as it is (SE#1989): the start-hooks verb the start runs
// (scripts/se_bootstrap.py), on a fresh project.
func TestTheStartSetsAMissingMergeDriverAndKeepsASetOne(t *testing.T) {
	t.Cleanup(git.Use(gitfake.New()))
	ctx := context.Background()
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "se.toml"), []byte("[project]\nversion = \"0.1.0\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := git.Run(ctx, project, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	startHooksOnce.Do(func() { cli.Add(startHooksVerb) })
	driver := func() string {
		out, _ := git.Run(ctx, project, "config", "--get", "merge."+sestart.MergeDriver+".driver")
		return strings.TrimSpace(out)
	}
	run := func() {
		var out, errs bytes.Buffer
		if code := cli.Run("se", []string{"start-hooks", "--se", t.TempDir(), "--root", project}, &out, &errs); code != 0 {
			t.Fatalf("exit code %d, %q %q", code, out.String(), errs.String())
		}
	}
	run()
	if got := driver(); got != sestart.MergeDriverCommand {
		t.Fatalf("a fresh project's start set the merge driver %q", got)
	}
	if _, err := git.Run(ctx, project, "config", "merge."+sestart.MergeDriver+".driver", "custom"); err != nil {
		t.Fatal(err)
	}
	run()
	if got := driver(); got != "custom" {
		t.Fatalf("the start changed a set merge driver to %q", got)
	}
}

// startHooksOnce adds the start-hooks verb to kern's table once per test binary (startVerbs).
var startHooksOnce sync.Once
