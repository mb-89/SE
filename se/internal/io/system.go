package io

import (
	"encoding/json"
	"time"
)

// Clock (C40). Every wait and every timing of SE goes through it, so a test with the fake never waits.
type Clock interface {
	Now() time.Time
	// Sleep waits d (the fake: moves its time by d at once).
	Sleep(d time.Duration)
	// After gives a channel that receives the time once d has passed (the fake: once its time has moved by d).
	After(d time.Duration) <-chan time.Time
	// Reference runs the reference task of the bench (C31 use 3, CR-4: fixed work for the processor, about 2 s on a
	// normal machine) and gives the time it took (the fake: does no work, moves its time by a set time).
	Reference() time.Duration
}

// Watcher (IT1.2) is the file watcher door: it reports the paths that change under a root while SE runs.
type Watcher interface {
	// Changes gives each change: a path relative to the root (with /), or Lost when events were lost. The channel
	// closes at Close.
	Changes() <-chan Change
	// Mark sends a Change with Mark n, 1 or more, after each change that was made before the call: a reader that got it
	// knows them all.
	Mark(n uint64) error
	// Here says whether the path of the root still leads to the folder that the watcher follows. A folder that was deleted
	// and made again, or moved, is another one: its changes do not come, and the channel closes, now or never.
	Here() bool
	// Close stops the watcher.
	Close() error
}

// Change is one event of a Watcher. Lost: the watcher lost events (an overflow or an error); the reader rescans.
type Change struct {
	Path string
	Lost bool
	Err  error  // why events were lost, with Lost
	Mark uint64 // not a change: the mark of a call of Mark
}

// OS (C44): the OS door. Everything that depends on the operating system: paths and separators, starting a process
// and its shell, environment variables, file locks and modes, line endings, the system package manager. Every other
// module and every element is OS-neutral and calls the OS door for these (CR-12 M1).
type OS interface {
	// Name gives the operating system and its version: ("linux", "Ubuntu 24.04") or ("windows", "11 24H2").
	Name() (name, version string, err error)
	// Join joins path parts with the separator of the system; Abs gives the absolute path.
	Join(parts ...string) (string, error)
	Abs(p string) (string, error)
	// Start runs a program with its arguments, variables and folder, through the shell of the system.
	Start(program string, args []string, env map[string]string, dir string) (Result, error)
	// Env gives the value of a variable; ok is false when it is not set.
	Env(key string) (value string, ok bool, err error)
	// Lock takes a file lock on the path until unlock is called; Mode sets the file mode of the path.
	Lock(path string) (unlock func(), err error)
	Mode(path string, mode uint32) error
	// Lines splits text into lines, without the line ending of the system.
	Lines(b []byte) ([]string, error)
	// Install installs a package through the system package manager (winget on Windows, apt on Linux); "git=2.43"
	// names the version. No package manager: the Refused error of NoManager.
	Install(pkg string) error
	// Remove removes a package through the system package manager.
	Remove(pkg string) error
	// Users gives the other programs that a removal of the package would take along, because they need it. A package
	// manager that keeps no such list (winget) gives none.
	Users(pkg string) ([]string, error)
	// Packages gives the packages on the machine with their versions.
	Packages() (map[string]string, error)
}

// NoManager is the cause of a package operation on a machine with no system package manager (C44 error 1).
const NoManager = "no system package manager found (winget or apt)"

// Releases is the source of SE's releases and of the package versions they require (C22).
type Releases interface {
	// SE gives the SE releases on offer, oldest first.
	SE() ([]string, error)
	// Package gives the newest version of the package on offer: the version an SE release requires.
	Package(name string) (string, error)
	// Program gives a program of the release on offer: se (CR-13 #812), se-hub (MOD2) or se-hook (AB1.2).
	Program(name string) ([]byte, error)
}

// Asker reads an issue as GitHub has it now, with no sign-in, no saved answer and no other program in between: what it gives is
// what anybody sees there. A repository that is not public answers nothing.
type Asker interface {
	// Open gives nil where GitHub answers for the repository "owner/name".
	Open(repo string) error
	// Issue gives the issue with all its comments, oldest first.
	Issue(repo string, number int) (AskedIssue, error)
}

// AskedIssue is such an issue: its text, and each comment as GitHub gives it (JSON).
type AskedIssue struct {
	Body     string
	Comments []json.RawMessage
}

// WingetID gives winget's id of a package SE names (C44 use 8): Git is Git.Git. apt takes SE's name as it is.
func WingetID(pkg string) string {
	if id, ok := map[string]string{"git": "Git.Git"}[pkg]; ok {
		return id
	}
	return pkg
}
