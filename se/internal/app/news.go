package app

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/learn/spoken"
	"se/internal/settings"
	"se/internal/state"
)

// News is what SE found while no call of a session ran: a finding of a background check, and a setting that somebody else changed. It
// waits, and the next answer to the agent takes it along (F51.a). It wakes nobody, and it stops nothing.
type News struct {
	mu    sync.Mutex
	chats map[string]*heard
	told  int  // the number of the last change of a setting that a session heard of
	first bool // told is read
}

// heard is what one session knows.
type heard struct {
	open    map[string]bool           // the open findings; nil: SE did not know them yet
	counts  string                    // the numbers of the findings at the last look
	changes int                       // the last change of a setting
	mine    map[string]checks.Finding // the open findings that the log has for this session
}

// Spoken writes lines to the log of what SE said, with the time of now. A line that does not get there is lost: no hook fails for it.
func Spoken(x sio.IO, lines []spoken.Line) {
	for _, l := range lines {
		l.At = x.Clock.Now().UTC().Format(time.RFC3339)
		_ = x.Files.Append(spoken.Path, l.Text(), learn.ModuleName)
	}
}

// maxNews is how many lines one answer takes along.
const maxNews = 5

// Take gives the lines for the next answer in the chat, at most maxNews and the errors first, and counts them as told. edited is the
// file that this call changed, "" for none: the answer tells its findings itself. A session that comes new knows what is open,
// for its start says it, and hears of the changes that no session heard of.
func (n *News) Take(x sio.IO, chat, edited string, turn int) []string {
	if chat == "" || x.Files == nil || state.Mode(x) != "SE" {
		return nil
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	changes, last := settings.Since(x.Files, 0)
	if !n.first {
		n.told, n.first = last, true
	}
	if n.chats == nil {
		n.chats = map[string]*heard{}
	}
	h := n.chats[chat]
	if h == nil {
		h = &heard{changes: n.told}
		n.chats[chat] = h
	}
	lines := n.findings(x, h, chat, edited, turn)
	for _, c := range changes {
		if c.No > h.changes && (c.By == "hand" || c.By == "agent" && c.Session != chat) && (c.In == settings.ProjectFile || c.In == settings.ChatFile(chat)) {
			lines = append(lines, "warning: "+c.Said())
		}
	}
	h.changes, n.told = last, max(n.told, last)
	if more := len(lines) - maxNews; more > 0 {
		lines = append(lines[:maxNews:maxNews], fmt.Sprintf("and %d more: se findings --open", more))
	}
	if len(lines) > 0 {
		lines = append([]string{"SE found this meanwhile; it stops nothing now:"}, lines...)
	}
	return lines
}

// findings gives the findings that opened since the last look of the session, the errors first.
func (n *News) findings(x sio.IO, h *heard, chat, edited string, turn int) (lines []string) {
	counts, known := checks.Counts(x)
	if !known || counts == h.counts && h.open != nil {
		return nil
	}
	o, err := checks.Open(x)
	if err != nil || !o.Known {
		return nil
	}
	was := h.open
	h.counts, h.open = counts, map[string]bool{}
	var fresh []checks.Finding
	var log []spoken.Line
	if h.mine == nil {
		h.mine = map[string]checks.Finding{}
	}
	note := func(kind string, f checks.Finding, how string) {
		log = append(log, spoken.Line{Session: chat, Kind: kind, Rule: f.Rule, Thing: f.Path, Severity: f.Severity, Turn: turn, How: how})
	}
	for _, f := range o.Findings {
		key := strings.Join([]string{f.Rule, f.Path, f.Cause}, "\x00")
		h.open[key] = true
		if was != nil && !was[key] && f.Severity != "info" && !checks.ToldElsewhere(f) {
			h.mine[key] = f
			note(spoken.Finding, f, "")
			if f.Path != edited { // else the answer of the call tells it
				fresh = append(fresh, f)
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(h.mine)) {
		if f := h.mine[key]; !h.open[key] {
			how := spoken.Fixed
			if checks.IsOff(x, chat, f.Rule) {
				how = spoken.Off
			}
			note(spoken.Closed, f, how)
			delete(h.mine, key)
		}
	}
	Spoken(x, log)
	rank := func(f checks.Finding) int { return -slices.Index(settings.Levels(), f.Severity) }
	slices.SortStableFunc(fresh, func(a, b checks.Finding) int { return rank(a) - rank(b) })
	for _, f := range fresh {
		at := f.Path
		if f.Line > 0 {
			at = fmt.Sprintf("%s:%d", at, f.Line)
		}
		lines = append(lines, fmt.Sprintf("%s: %s in %s: %s; remedy: %s", f.Severity, f.Rule, at, f.Cause, f.Remedy))
	}
	return lines
}

// Forget drops what the session knew, at its end.
func (n *News) Forget(chat string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	delete(n.chats, chat)
}
