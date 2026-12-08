// Package io holds the contracts of SE's I/O modules (E10, C36 to C40): the only code that reaches the outside world
// (C8). Each contract is a Go interface. fake.go holds the fakes (built in chapter 7, with the tests); the real modules
// come in chapter 8 and must pass the same contract suites (C9).
package io

import (
	"errors"
	"time"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrNotImplemented = errors.New("not implemented")
)

// Files (C36). A write names the element that asks; the module checks the owned paths (C02).
type Files interface {
	Read(path string) ([]byte, error)
	Write(path string, data []byte, by string) error
	List(dir string) ([]string, error)
}

// Commit is one commit as Git (C37) reports it.
type Commit struct {
	ID       string
	Message  string
	Trailers map[string]string
	Files    []string
}

// Git (C37).
type Git interface {
	Commit(message string, trailers map[string]string) (string, error)
	Log(ref string) ([]Commit, error)
	Changed(base string) ([]string, error)
	Branch() (string, error)
	WorktreeAdd(name string) (string, error)
	Push(remote, ref string) error
}

// Result of a program run (C38).
type Result struct {
	Exit           int
	Stdout, Stderr string
}

// Programs (C38): one adapter per program behind it.
type Programs interface {
	Run(name string, args []string, stdin string) (Result, error)
}

// Event is a hook event in SE's own terms (C39).
type Event struct {
	Dialect string // "claude" or "copilot"
	Kind    string // "typed-command", "prompt", "pre-tool", "post-tool", "session-start", "pre-compact", "unknown"
	Chat    string
	Name    string // command name for a typed command; tool name for a tool event
	Args    string // command arguments, or the tool input as JSON
	Raw     []byte
}

// Answer to a hook event.
type Answer struct {
	Refuse         bool
	Reason, Remedy string
	Context        string // findings passed to the agent
}

// Harness (C39): one adapter per dialect.
type Harness interface {
	Event(stdin []byte) (Event, error)
	Answer(a Answer) (exit int, stdout, stderr string)
	Transcript(chat string) ([]string, error)
}

// Clock (C40).
type Clock interface{ Now() time.Time }

// IO is what `se` main hands each element: the real modules in use, the fakes in a test.
type IO struct {
	Files    Files
	Git      Git
	Programs Programs
	Harness  Harness
	Clock    Clock
	Env      map[string]string // the process environment SE reads (SE_CHAT_ID, SE_CALLER)
}
