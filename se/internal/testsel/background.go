package testsel

// background.go is CK3.3: the owner of the findings, which runs while checks.background is on, and background runs of
// the open tests (F29.d). SE runs an open test by itself only when the
// project allows it (tests.background on) and when none of its inputs changed for tests.quiet minutes, so no run
// competes with active work (the person's note at the send-back). The element looks at each clock/minute: it reads
// the files that differ from HEAD, keeps a hash of each with the minute it last changed, and starts `se test` for
// the open tests of the quiet files whose other inputs are quiet too.

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// The settings of background runs (manifest of Checks) and the names the element reads (the wiring: checks.clock,
// checks.settings).
const (
	BackgroundKey = "tests.background"
	// ChecksKey is the setting of background checks (CK3.3 L6): on by default, so the band's counts show.
	ChecksKey = "checks.background"
	QuietKey  = "tests.quiet"
	// DefaultQuiet is the quiet time when the setting is missing or out of its range.
	DefaultQuiet = 5 * time.Minute
	MinuteName   = "clock/minute"
	SettingsName = "settings/effective"
	// BackgroundRule is the rule of the finding that a background run did not start: SE failed at its own work.
	BackgroundRule = string(errid.SeFailed)
)

// Mode is what the project settings allow: on or off, the quiet time, and a note when a session value was ignored.
type Mode struct {
	On     bool // tests.background: open tests run when quiet
	Checks bool // checks.background: the owner of the findings runs (CK3.3 L6)
	Quiet  time.Duration
	Note   string
}

// ReadMode reads tests.background and tests.quiet from a value of settings/effective. Only a project or a default
// source counts (F29.d names the project settings); a session value is ignored with a note. With no writer the defaults
// apply, and the note says so.
func ReadMode(settings sio.Value) Mode {
	m := Mode{Quiet: DefaultQuiet, Checks: true}
	var notes []string
	if err := settings.Need(""); err != nil {
		notes = append(notes, "background runs are at their default: "+err.Error())
	}
	for _, x := range settings.Messages {
		s, ok := x.(*msg.Settings)
		if !ok || s.Key != BackgroundKey && s.Key != QuietKey && s.Key != ChecksKey {
			continue
		}
		if s.Source == "session" {
			notes = append(notes, s.Key+" is a project setting; the session value is ignored")
			continue
		}
		switch s.Key {
		case BackgroundKey:
			m.On = fmt.Sprint(s.Value) == "on"
		case ChecksKey:
			m.Checks = fmt.Sprint(s.Value) != "off"
		case QuietKey:
			if n, err := strconv.Atoi(fmt.Sprint(s.Value)); err == nil && n >= 1 && n <= 120 {
				m.Quiet = time.Duration(n) * time.Minute
			}
		}
	}
	m.Note = strings.Join(notes, "; ")
	return m
}

// Line is what the agent sees after an edit that opened tests: one line, or "" for none.
func (m Mode) Line(open int) string {
	if open == 0 {
		return ""
	}
	line := ""
	if m.On {
		line = fmt.Sprintf("tests: %d open, run in the background when quiet for %d min", open, int(m.Quiet.Minutes()))
	}
	return strings.Trim(line+"\n"+m.Note, "\n")
}

// touch is what the element knows of one changed file: the hash of its content and when that content was first seen.
type touch struct {
	hash string
	at   time.Time
}

// Background is the element of background runs. It keeps in memory the changed files it has seen and, per test,
// the state of the inputs at its last start.
type Background struct {
	// Checks starts the owner of the findings (checks.Own), or stops it, as the project settings say. nil: no owner.
	Checks  func(on bool)
	x       sio.IO
	mu      sync.Mutex
	seen    map[string]touch
	started map[string]string
}

// NewBackground gives the element on the I/O modules x (Git, Files, Programs, Clock).
func NewBackground(x sio.IO) *Background {
	return &Background{x: x, seen: map[string]touch{}, started: map[string]string{}}
}

// Minute is one look, at a turn of the minute. It gives the test ids it started, and the findings of a run that did
// not start. With the mode off, it only forgets what it saw.
func (b *Background) Minute(m Mode) ([]string, []api.Finding) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Checks != nil {
		b.Checks(m.Checks)
	}
	if !m.On {
		clear(b.seen)
		return nil, nil
	}
	changed, err := b.x.VCS.Changed("HEAD")
	if err != nil {
		return nil, nil // no repository or no commit: nothing is open
	}
	now := b.x.Clock.Now()
	var quiet, busy []string
	gos := slices.DeleteFunc(slices.Clone(changed), func(p string) bool { return language(p) != "go" })
	b.look(changed, gos, now)
	for _, p := range gos {
		if now.Sub(b.seen[p].at) >= m.Quiet {
			quiet = append(quiet, p)
		} else {
			busy = append(busy, p)
		}
	}
	if len(quiet) == 0 {
		return nil, nil
	}
	ids, err := b.open(quiet)
	var held []string
	if err == nil && len(busy) > 0 {
		held, err = b.open(busy)
	}
	if err != nil { // silence would look like no open test
		return nil, []api.Finding{{Rule: BackgroundRule, Severity: "warning", Path: "se test",
			Cause: "the open tests did not start in the background (" + err.Error() + ")", Remedy: "se test"}}
	}
	if len(busy) > 0 {
		ids = slices.DeleteFunc(ids, func(id string) bool { return slices.Contains(held, id) })
	}
	state := stateOf(b.seen)
	ids = slices.DeleteFunc(ids, func(id string) bool { return b.started[id] == state })
	if len(ids) == 0 {
		return nil, nil
	}
	if err := b.x.Programs.Detach(append([]string{"test"}, ids...)); err != nil {
		return nil, []api.Finding{{Rule: BackgroundRule, Severity: "warning", Path: "se test", // se test closes it, when it answers
			Cause:  "tests did not start in the background (" + err.Error() + ")",
			Remedy: "se test"}}
	}
	for _, id := range ids {
		b.started[id] = state
	}
	return ids, nil
}

// hash gives the hash of the content of the file p; a file that is gone has the hash "gone".
func (b *Background) hash(p string) string {
	data, err := b.x.Files.Read(p)
	if err != nil {
		return "gone"
	}
	return hash(data)
}

// open gives the ids of the open tests that the files ps affect: no pass kept for their inputs now.
func (b *Background) open(ps []string) ([]string, error) {
	var r ran
	err := unbroken(func() (err error) {
		r, err = goTests(b.x, selection{changed: ps, fresh: true, work: true, dry: true, passed: passed(b.x.Files)})
		return err
	})
	if errors.As(err, new(unlisted)) || errors.As(err, new(noStart)) { // the tree is in the middle of an edit, or there is no go
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, t := range r.tests {
		if t.Result == "pending" {
			ids = append(ids, t.ID)
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids), nil
}

// look forgets the files seen that are no longer changed, and notes for each of ps its content and when that content
// was first seen.
func (b *Background) look(changed, ps []string, now time.Time) {
	for p := range b.seen {
		if !slices.Contains(changed, p) {
			delete(b.seen, p)
		}
	}
	for _, p := range ps {
		if h := b.hash(p); b.seen[p].hash != h { // a file not seen yet has no hash
			b.seen[p] = touch{hash: h, at: now}
		}
	}
}

// stateOf is one hash of the changed files seen, with their hashes: the state of the inputs.
func stateOf(seen map[string]touch) string {
	var b strings.Builder
	for _, p := range slices.Sorted(maps.Keys(seen)) {
		fmt.Fprintf(&b, "%s %s\n", p, seen[p].hash)
	}
	return hash([]byte(b.String()))
}

// Start runs the element on its port (instance checks): at the start and at each clock/minute it reads
// settings/effective and makes one look. Findings of a run that did not start go to report. It gives the stop function.
func (b *Background) Start(p sio.HubPort, report func([]api.Finding)) (func(), error) {
	look := func(sio.Value) {
		settings, err := p.Read(SettingsName)
		if err != nil {
			return
		}
		if _, fs := b.Minute(ReadMode(settings)); len(fs) > 0 && report != nil {
			report(fs)
		}
	}
	stop, err := p.Watch(MinuteName, look)
	if err != nil {
		return nil, err
	}
	look(sio.Value{})
	return func() {
		stop()
		if b.Checks != nil {
			b.mu.Lock()
			defer b.mu.Unlock()
			b.Checks(false)
		}
	}, nil
}
