// Package main is the SP10 bench: it compares three ways for SE to use Git on the calls of the Version control
// port (VC1). Throw-away spike code; the note beside it holds the result.
package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"sort"
	"strings"
)

// VC is the part of the Version control port the bench measures.
type VC interface {
	Name() string
	Branch() (string, error)
	Head(ref string) (string, error)
	Log(ref string) ([]string, error)
	Show(ref, path string) ([]byte, error)
	Files(ref string) ([]string, error)
	Changed() ([]string, error)
	Branches() ([]string, error)
	Commit(msg string, paths []string) (string, error)
	Checkout(branch string) error
	FastForward(target string) error
	Merge(other string) error
	Fetch(remote string) error
	PushWithLease(remote, branch, expected string) error
	Close() error
}

// author is the fixed identity of every commit of the bench.
var authorEnv = []string{
	"GIT_AUTHOR_NAME=Bench", "GIT_AUTHOR_EMAIL=bench@example.invalid",
	"GIT_COMMITTER_NAME=Bench", "GIT_COMMITTER_EMAIL=bench@example.invalid",
	// the container's global config signs each commit (about 40 ms); go-git never signs, so the bench turns it off
	"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=commit.gpgsign", "GIT_CONFIG_VALUE_0=false",
}

// git runs one git process in dir and counts it.
func git(dir string, stdin []byte, args ...string) (string, error) {
	procs++
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	c.Env = append(c.Environ(), authorEnv...)
	if stdin != nil {
		c.Stdin = bytes.NewReader(stdin)
	}
	var o, e bytes.Buffer
	c.Stdout, c.Stderr = &o, &e
	if err := c.Run(); err != nil {
		return o.String(), fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(e.String()))
	}
	return o.String(), nil
}

// procs counts the git processes the bench started since the last reset.
var procs int

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimRight(l, "\r"); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func sorted(s []string) []string { sort.Strings(s); return s }
