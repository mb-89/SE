package osdoor

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestVersionOf(t *testing.T) {
	for out, want := range map[string]string{
		"git version 2.43.0\n": "2.43.0", "git version 2.51.0.windows.1": "2.51.0", "1.13.6\n": "1.13.6",
		"git version master": "", "": "",
	} {
		if got := versionOf(out); got != want {
			t.Errorf("%q: %q, want %q", out, got, want)
		}
	}
}

// A package is on the machine when its program answers with a version; a missing program is not in the list.
// Git is the one package SE probes (CR-13 #828, #829).
func TestRealPackages(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho 'git version 2.43.0'\n"
	for _, p := range []string{"git", "vale", "lefthook"} { // vale and lefthook are no packages of SE (CR-13 #828, #829)
		if err := os.WriteFile(filepath.Join(dir, p), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	got, err := Real{}.Packages()
	if err != nil || len(got) != 1 || got["git"] != "2.43.0" {
		t.Fatalf("%v %v", got, err)
	}
}

// winget names a package by its id: Git is Git.Git (C44 use 8). apt names it git.
func TestPackageIDs(t *testing.T) {
	if m, args := sys("windows").manager("git=2.43"); m != "winget" || !slices.Contains(args, "Git.Git") ||
		!slices.Contains(args, "2.43") || slices.Contains(args, "git") {
		t.Errorf("winget install: %s %v", m, args)
	}
	if _, args := sys("windows").remover("git"); !slices.Contains(args, "Git.Git") {
		t.Errorf("winget uninstall: %v", args)
	}
	if _, args := sys("linux").manager("git=2.43"); !slices.Equal(args, []string{"install", "-y", "git=2.43"}) {
		t.Errorf("apt install: %v", args)
	}
}
