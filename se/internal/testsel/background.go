package testsel

// background.go is CK3.3: background runs of the open tests (F29.d). SE runs an open test by itself only when the
// project allows it (tests.background on) and when none of its inputs changed for tests.quiet minutes, so no run
// competes with active work (the person's note at the send-back). The element looks at each clock/minute: it reads
// the files that differ from HEAD, keeps a hash of each with the minute it last changed, and starts `se test` for
// the open tests of the quiet files whose other inputs are quiet too.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
)

// The settings of background runs (manifest of Checks) and the names the element reads (wiring.yaml: checks.clock,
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
	BackgroundRule = "se-006"
)

// Mode is what the project settings allow: on or off, the quiet time, and a note when a session value was ignored.
type Mode struct {
	On     bool // tests.background: open tests run when quiet
	Checks bool // checks.background: the checks run when quiet (CK3.3 L6)
	Quiet  time.Duration
	Note   string
}

// ReadMode reads tests.background and tests.quiet from a value of settings/effective. Only a project or a default
// source counts (F29.d names the project settings); a session value is ignored with a note.
func ReadMode(settings sio.Value) Mode {
	m := Mode{Quiet: DefaultQuiet, Checks: true}
	var notes []string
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

// modeOf gives the mode of a value of settings/effective. While no writer answers it (the settings element does not
// run in this process), the two keys come from the project file se.yaml, read with the parser of the settings
// element, and the rest stays at the defaults.
func modeOf(x sio.IO, v sio.Value) Mode {
	if v.Provided || x.Files == nil {
		return ReadMode(v)
	}
	data, err := x.Files.Read(settings.ProjectFile)
	if err != nil {
		return ReadMode(sio.Value{})
	}
	project, _ := settings.ParseProject(data)
	var ms []msg.Message
	for _, k := range []string{BackgroundKey, QuietKey, ChecksKey} {
		if e, ok := project[k]; ok {
			ms = append(ms, &msg.Settings{Type: "settings", V: 1, Key: k, Value: e.Value, Source: "project", By: e.By, Why: e.Why})
		}
	}
	return ReadMode(sio.Value{Name: SettingsName, Messages: ms, Provided: true})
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
	// Check runs `se <args>` and waits for its end: the background checks (CK3.3). nil: no checks run.
	Check   func(args []string) error
	x       sio.IO
	mu      sync.Mutex
	seen    map[string]touch
	started map[string]string

	// The background checks (CK3.3 L3 to L5): the changed files as the checks see them, the hash of each file at
	// its last check, whether the first check of the whole tree is done and what it started on, and a run that goes.
	cseen    map[string]touch
	checked  map[string]string
	first    bool
	firstKey string
	checking bool
	runs     sync.WaitGroup
}

// NewBackground gives the element on the I/O modules x (Git, Files, Programs, Clock).
func NewBackground(x sio.IO) *Background {
	return &Background{x: x, seen: map[string]touch{}, started: map[string]string{}, cseen: map[string]touch{},
		checked: map[string]string{}}
}

// Minute is one look, at a turn of the minute. It gives the test ids it started, and the findings of a run that did
// not start. With the mode off, it only forgets what it saw.
func (b *Background) Minute(m Mode) ([]string, []api.Finding) {
	b.mu.Lock()
	defer b.mu.Unlock()
	changed, err := b.x.VCS.Changed("HEAD")
	if err != nil {
		return nil, nil // no repository or no commit: nothing is open
	}
	now := b.x.Clock.Now()
	if m.Checks && b.Check != nil {
		b.checks(changed, now, m.Quiet)
	}
	if !m.On {
		clear(b.seen)
		return nil, nil
	}
	var quiet, busy []string
	for p := range b.seen {
		if !slices.Contains(changed, p) {
			delete(b.seen, p)
		}
	}
	for _, p := range changed {
		if language(p) != "go" {
			continue
		}
		h := b.hash(p)
		t, ok := b.seen[p]
		if !ok || t.hash != h {
			t = touch{hash: h, at: now}
			b.seen[p] = t
		}
		if now.Sub(t.at) >= m.Quiet {
			quiet = append(quiet, p)
		} else {
			busy = append(busy, p)
		}
	}
	if len(quiet) == 0 {
		return nil, nil
	}
	ids := b.open(quiet)
	if len(busy) > 0 {
		held := b.open(busy)
		ids = slices.DeleteFunc(ids, func(id string) bool { return slices.Contains(held, id) })
	}
	state := b.state()
	ids = slices.DeleteFunc(ids, func(id string) bool { return b.started[id] == state })
	if len(ids) == 0 {
		return nil, nil
	}
	if err := b.x.Programs.Detach(append([]string{"test"}, ids...)); err != nil {
		return nil, []api.Finding{{Rule: BackgroundRule, Severity: "warning", Path: "se.yaml",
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
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

// open gives the ids of the open tests that the files ps affect: no pass kept for their inputs now.
func (b *Background) open(ps []string) []string {
	r, err := goTests(b.x, selection{changed: ps, fresh: true, work: true, dry: true, passed: passed(b.x.Files)})
	if err != nil {
		return nil
	}
	var ids []string
	for _, t := range r.tests {
		if t.Result == "pending" && !slices.Contains(ids, t.ID) {
			ids = append(ids, t.ID)
		}
	}
	sort.Strings(ids)
	return ids
}

// state is one hash of the changed files the element sees, with their hashes: the state of the inputs.
func (b *Background) state() string {
	ps := make([]string, 0, len(b.seen))
	for p := range b.seen {
		ps = append(ps, p)
	}
	sort.Strings(ps)
	h := sha256.New()
	for _, p := range ps {
		fmt.Fprintf(h, "%s %s\n", p, b.seen[p].hash)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Start runs the element on its port (instance checks): at each clock/minute it reads settings/effective and makes
// one look. Findings of a run that did not start go to report. It gives the stop function.
func (b *Background) Start(p sio.HubPort, report func([]api.Finding)) (func(), error) {
	return p.Watch(MinuteName, func(sio.Value) {
		settings, err := p.Read(SettingsName)
		if err != nil {
			return
		}
		if _, fs := b.Minute(modeOf(b.x, settings)); len(fs) > 0 && report != nil {
			report(fs)
		}
	})
}

// checks is the checks' part of a look (CK3.3 L3 to L5). The first check runs `se check --all` once every changed
// file is quiet, once for one commit and one state of the changed files. After it, the quiet files changed since their
// last check get `se check <paths>`. One run at a time: while a run goes, a look starts nothing. Nothing runs while
// a file is busy: the person's rule.
func (b *Background) checks(changed []string, now time.Time, quiet time.Duration) {
	for p := range b.cseen {
		if !slices.Contains(changed, p) {
			delete(b.cseen, p)
		}
	}
	all, due := true, map[string]string{}
	for _, p := range changed {
		h := b.hash(p)
		t, ok := b.cseen[p]
		if !ok || t.hash != h {
			t = touch{hash: h, at: now}
			b.cseen[p] = t
		}
		switch {
		case now.Sub(t.at) < quiet:
			all = false
		case b.checked[p] != h:
			due[p] = h
		}
	}
	if b.checking {
		return
	}
	if !b.first {
		key := b.head() + " " + b.checkState()
		if !all || key == b.firstKey {
			return
		}
		b.firstKey = key
		snap := map[string]string{}
		for p, t := range b.cseen {
			snap[p] = t.hash
		}
		b.run([]string{"check", "--all"}, snap, true)
		return
	}
	if len(due) == 0 {
		return
	}
	ps := slices.Sorted(maps.Keys(due))
	b.run(append([]string{"check"}, ps...), due, false)
}

// run starts one check run and notes, at its end, the hashes it checked; a failed run notes nothing, so the next
// quiet minute tries again. It is called with b.mu held.
func (b *Background) run(args []string, hashes map[string]string, whole bool) {
	b.checking = true
	b.runs.Add(1)
	go func() {
		defer b.runs.Done()
		err := b.Check(args)
		b.mu.Lock()
		defer b.mu.Unlock()
		b.checking = false
		if err != nil {
			return
		}
		maps.Copy(b.checked, hashes)
		b.first = b.first || whole
	}()
}

// wait waits for the check runs the element started (tests).
func (b *Background) wait() { b.runs.Wait() }

// head gives the head commit, or "" with none.
func (b *Background) head() string {
	log, err := b.x.VCS.Log("HEAD")
	if err != nil || len(log) == 0 {
		return ""
	}
	return log[0].ID
}

// checkState is one hash of the changed files the checks see, with their hashes.
func (b *Background) checkState() string {
	h := sha256.New()
	for _, p := range slices.Sorted(maps.Keys(b.cseen)) {
		fmt.Fprintf(h, "%s %s\n", p, b.cseen[p].hash)
	}
	return hex.EncodeToString(h.Sum(nil))
}
