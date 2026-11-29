package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kern/v4/cli"
)

// runComponent runs `se component <lead> <args>` as the command line parses it.
func runComponent(t *testing.T, lead string, args ...string) (int, string, string) {
	t.Helper()
	fs := flag.NewFlagSet("component", flag.ContinueOnError)
	componentVerb.Flags(fs)
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	code := componentVerb.Run(&cli.Call{Name: "se", Verb: "component", Lead: lead, Flags: fs, Stdout: &out, Stderr: &errs})
	return code, out.String(), errs.String()
}

// `se component add <name> --root <checkout>` scaffolds from SE's template, the flags after the
// name as before it; a refusal says so on stderr and exits 1, a wrong lead exits 2.
func TestSeComponentAddRunsOnTheCommandLine(t *testing.T) {
	se, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	code, out, errs := runComponent(t, "add", "probe", "--root", root, "--se", se)
	if code != 0 || !strings.Contains(out, "Scaffolded the ad hoc component probe") {
		t.Fatalf("add: %d %q %q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(root, ".se", "components", "probe", "component.toml")); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := runComponent(t, "add", "--root", root, "--se", se, "Bad"); code != 1 || !strings.HasPrefix(errs, "se component add:") {
		t.Fatalf("a bad name: %d %q", code, errs)
	}
	if code, _, _ := runComponent(t, "remove", "probe"); code != 2 {
		t.Fatalf("remove: %d", code)
	}
}
