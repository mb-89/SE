// se:template se/go-package 1.0.0
// Package testdoor is the Go side of the test door's dead-man switch (docs/tests.md "The test
// door"): every test package of SE's components calls Require from an init in its door_test.go,
// and its tests run only where `work_tickets.py suite` started them. The suite names the checkout
// it tests in SE_TEST_DOOR; a `go test` started by hand has no such name and stops before its first
// test, with the remedy. CI runs its platform legs directly and is let through (GITHUB_ACTIONS).
//
// The variable holds the checkout, which stays the same from run to run, so Go's test cache keeps
// its results.
package testdoor

import (
	"fmt"
	"os"
	"path/filepath"
)

// Variable names the checkout the test door runs the tests of.
const Variable = "SE_TEST_DOOR"

// Remedy is what a test run outside the door says.
const Remedy = "SE's tests run only through the test door: `uv run python scripts/work_tickets.py suite --worktree .` " +
	"runs the tests your change reaches (docs/tests.md \"The test door\"); `go test` and `pytest` started by hand stop here. " +
	"A runner older than the door opens none: update it first (`uv run python scripts/se_start.py update` in its checkout)."

// Open says whether the door opened this run for the checkout holding dir: SE_TEST_DOOR, a path
// list, names that checkout (the first folder up holding an se.toml), or the run is CI's. A suite
// started inside a door run adds its checkout to the list, so the outer door stays open.
func Open(dir string, env func(string) string) bool {
	if env("GITHUB_ACTIONS") == "true" {
		return true
	}
	root := Checkout(dir)
	if root == "" {
		return false
	}
	b, err := os.Stat(root)
	if err != nil {
		return false
	}
	for _, named := range filepath.SplitList(env(Variable)) {
		if a, err := os.Stat(named); err == nil && os.SameFile(a, b) {
			return true
		}
	}
	return false
}

// Checkout is the first folder up from dir that holds an se.toml, "" where none does.
func Checkout(dir string) string {
	for {
		if st, err := os.Stat(filepath.Join(dir, "se.toml")); err == nil && st.Mode().IsRegular() {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			return ""
		}
		dir = up
	}
}

// Require stops the test binary with the remedy unless the door is open for its package's
// checkout; a test binary runs in its package's folder.
func Require() {
	dir, err := os.Getwd()
	if err == nil && Open(dir, os.Getenv) {
		return
	}
	fmt.Fprintln(os.Stderr, Remedy)
	os.Exit(2)
}
