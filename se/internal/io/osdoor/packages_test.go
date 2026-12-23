package osdoor

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// gitEnv makes the test binary the git of TestRealPackages, on each system.
const gitEnv = "SE_OS1_GIT"

func TestMain(m *testing.M) {
	if os.Getenv(gitEnv) == "1" {
		fmt.Println("git version 2.43.0")
		os.Exit(0)
	}
	os.Exit(m.Run())
}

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
	self, err := os.Executable() // it answers as git: TestMain
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(gitEnv, "1")
	end := map[bool]string{true: ".exe"}[strings.HasSuffix(self, ".exe")]
	for _, p := range []string{"git", "vale", "lefthook"} { // vale and lefthook are no packages of SE (CR-13 #828, #829)
		if err := os.Symlink(self, filepath.Join(dir, p+end)); err != nil {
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

// F17.a: what apt says of a removal names the programs that need the package.
func TestWhatARemovalTakesAlong(t *testing.T) {
	const out = "NOTE: This is only a simulation!\nThe following packages will be REMOVED:\n  git git-lfs\nRemv git-lfs [3.4.1-1ubuntu0.3]\nRemv git [1:2.43.0-1ubuntu7.3]\n"
	if got := removed(out, "git"); !slices.Equal(got, []string{"git-lfs"}) {
		t.Errorf("%q", got)
	}
	if got := removed("Remv git [1:2.43.0]\n", "git"); len(got) != 0 {
		t.Errorf("git alone: %q", got)
	}
}
