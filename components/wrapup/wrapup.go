// Package wrapup is every session's own end: its local notes, its field report and its
// cleanup, the same three verbs for each kind of session (worker, integrator, se, retro,
// reviewer). The work model's "Notes, reports and cleanup" owns the rules; this package runs
// them.
//
//   - Notes (`se note`) are local: they live under the checkout's `.se/sessions/<session>/`,
//     which git ignores, as they can hold private text. They are never committed.
//   - The report (`se report`) is the one way to bring something to the retro: a worker's is its
//     pull request's description (`work_tickets.py deliver` writes it), every other kind's is a
//     comment, the template `session-report`, on the last issue the session closed, else (an SE,
//     retro or reviewer session) on the last it filed or commented on. The public check runs on
//     the text first, as it runs on a pull request's description.
//   - The cleanup (`se cleanup`) is the session's destructor: it writes the report, then removes
//     what the session left (local branches merged into the integration branch, clean linked
//     worktrees on such branches, its notes) and names each child session to archive. The
//     session hook (components/hook) runs it at SessionEnd, in-process (HookEvent); a session that ends without it,
//     such as a reclaimed container, is left to the stale-claim sweep.
//   - The record: the session hook records at each PostToolUse (HookEvent), in the same folder,
//     the issues a session closed, filed and commented on and the sessions it created, which the
//     report and the cleanup read.
//
// Where Go lacks an implementation of its own, it asks SE's Python through the process door
// (start.Run): the public check (scripts/public_check.py) and a worker's delivery
// (scripts/work_tickets.py deliver). GitHub is reached through gh where it is usable, else the
// step is printed for the session's GitHub tools.
package wrapup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	publiccheck "se/components/public-check"
	"strings"
	"time"

	"kern/v4/git"
	"se/components/start"
)

// Kinds are the kinds of session, each with notes, a report and a cleanup.
var Kinds = []string{"worker", "integrator", "se", "retro", "reviewer"}

// Folder is where a checkout keeps its sessions' notes and records, under `.se/`, which git
// ignores.
const Folder = ".se/sessions"

// Git runs one git command in dir through kern's git door; tests answer it themselves.
type Git func(ctx context.Context, dir string, args ...string) (string, error)

// Env is what every verb runs against: the checkout, SE's checkout, the session and its kind,
// and the doors.
type Env struct {
	Root    string // the session's checkout
	SE      string // SE's checkout, whose scripts the verbs ask where Go has no implementation
	Session string // the host's session id
	Kind    string // one of Kinds; "" reads it (Kind)
	Run     start.Run
	// PublicCheck runs the public check a report passes before it is posted, the Go component's
	// own Main where nil (components/public-check); a test stands in for it.
	PublicCheck func(o *publiccheck.Options, out io.Writer) int
	Git         Git
	Now         func() time.Time
	Out         io.Writer
}

// Defaults fills what a caller left empty: the doors, the clock, the session from the host's
// environment and SE's checkout from the plugin's.
func (e Env) Defaults() Env {
	if e.Run == nil {
		e.Run = start.Program
	}
	if e.Git == nil {
		e.Git = git.Run
	}
	if e.Now == nil {
		e.Now = time.Now
	}
	if e.Out == nil {
		e.Out = io.Discard
	}
	if e.Session == "" {
		e.Session = os.Getenv("CLAUDE_CODE_SESSION_ID")
	}
	if e.Session == "" {
		e.Session = "local"
	}
	if e.SE == "" {
		e.SE = os.Getenv("CLAUDE_PLUGIN_ROOT")
	}
	if e.SE == "" {
		if home, err := os.UserHomeDir(); err == nil {
			e.SE = filepath.Join(home, ".claude", "skills", "se")
		}
	}
	return e
}

// Dir is the session's folder under the checkout.
func (e Env) Dir() string { return filepath.Join(e.Root, filepath.FromSlash(Folder), safe(e.Session)) }

// safe is a session id as one folder name: every rune but a letter, a digit, `-` and `_` a `-`.
func safe(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, name)
}

// Ref is an issue or pull request of a repository, `<owner>/<repository>`.
type Ref struct {
	Repo   string `json:"repo,omitempty"`
	Number int    `json:"number"`
}

func (r Ref) String() string {
	if r.Repo == "" {
		return fmt.Sprintf("#%d", r.Number)
	}
	return fmt.Sprintf("%s#%d", r.Repo, r.Number)
}

// What a session did to an issue, as its record names it.
const (
	Closed    = "closed"
	Filed     = "filed"
	Commented = "commented"
)

// Event is one thing the session did to an issue or pull request.
type Event struct {
	Did string `json:"did"` // Closed, Filed or Commented
	Ref
}

// Record is what the session did that its report and cleanup read: its kind where it was given,
// what it did to issues, oldest first, and the sessions it created.
type Record struct {
	Kind     string   `json:"kind,omitempty"`
	Events   []Event  `json:"events,omitempty"`
	Sessions []string `json:"sessions,omitempty"`
}

// Last is the newest event that did one of did, and whether there is one.
func (r Record) Last(did ...string) (Ref, bool) {
	for i := len(r.Events) - 1; i >= 0; i-- {
		for _, d := range did {
			if r.Events[i].Did == d {
				return r.Events[i].Ref, true
			}
		}
	}
	return Ref{}, false
}

func (e Env) recordPath() string { return filepath.Join(e.Dir(), "record.json") }

// Load reads the session's record; an empty one where none is written.
func (e Env) Load() (Record, error) {
	var r Record
	data, err := os.ReadFile(e.recordPath())
	if errors.Is(err, os.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf("the session's record %s is no JSON: %w", e.recordPath(), err)
	}
	return r, nil
}

// Save writes the session's record.
func (e Env) Save(r Record) error {
	if err := os.MkdirAll(e.Dir(), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(e.recordPath(), append(data, '\n'), 0o644)
}

// KindOf is the session's kind: the one given, else the one its record holds, else worker where
// the checkout records a work issue (`.se/work/issue.json`), else se.
func (e Env) KindOf() (string, error) {
	if e.Kind != "" {
		for _, k := range Kinds {
			if k == e.Kind {
				return k, nil
			}
		}
		return "", fmt.Errorf("the kind %q is none of %s", e.Kind, strings.Join(Kinds, ", "))
	}
	r, err := e.Load()
	if err != nil {
		return "", err
	}
	if r.Kind != "" {
		return r.Kind, nil
	}
	if _, err := os.Stat(filepath.Join(e.Root, ".se", "work", "issue.json")); err == nil {
		return "worker", nil
	}
	return "se", nil
}

// remember writes a given kind into the record, so a later hook knows it.
func (e Env) remember() error {
	if e.Kind == "" {
		return nil
	}
	if _, err := e.KindOf(); err != nil {
		return err
	}
	r, err := e.Load()
	if err != nil || r.Kind == e.Kind {
		return err
	}
	r.Kind = e.Kind
	return e.Save(r)
}
