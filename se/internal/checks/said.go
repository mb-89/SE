package checks

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	"se/internal/checks/store"
	"se/internal/errid"
)

// Said is what each chat heard of the findings after its edits. A chat hears a finding with its cause and its remedy once. While the
// finding stays open, a later edit of the file brings its rule alone, so that nobody takes the silence for a repair. When it
// was gone in between, it is told whole again. A finding that says the same of each code file, for the project lacks
// something, is told once and no more: who edits a file cannot repair it there. The zero value is ready.
type Said struct {
	mu    sync.Mutex
	chats map[string]*heard
}

// heard is what one chat heard: by file the findings of its last edit, and those of the project.
type heard struct {
	files   map[string][]string
	project map[string]bool
}

// saidMost is how many chats Said keeps: a daemon runs for weeks. A chat that goes hears its findings once more.
const saidMost = 64

// Forget takes what the chat heard: its agent lost it (a compaction, a clear), or the chat begins.
func (s *Said) Forget(chat string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.chats, chat)
}

// sift gives the findings of the changed file p that the chat did not hear yet, and one line on the others; "" for none.
func (s *Said) sift(chat, p string, found []store.Finding) (fresh []store.Finding, open string) {
	if s == nil || chat == "" {
		return found, ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.chats[chat]
	if h == nil {
		if s.chats == nil || len(s.chats) >= saidMost {
			s.chats = map[string]*heard{}
		}
		h = &heard{files: map[string][]string{}, project: map[string]bool{}}
		s.chats[chat] = h
	}
	before, now, rules := h.files[p], []string{}, map[string]int{}
	for _, f := range found {
		if of := ofProject(f); of != "" {
			if !h.project[of] {
				h.project[of] = true
				fresh = append(fresh, f)
			}
			continue
		}
		key := strings.Join([]string{f.Rule, f.Path, f.Severity, f.Cause}, "\x00") // not the line: an edit above moves it
		now = append(now, key)
		if slices.Contains(before, key) {
			rules[f.Rule]++
			continue
		}
		fresh = append(fresh, f)
	}
	h.files[p] = now
	if len(rules) == 0 {
		return fresh, ""
	}
	var is []string
	for _, r := range slices.Sorted(maps.Keys(rules)) {
		is = append(is, fmt.Sprintf("%d of %s", rules[r], r))
	}
	return fresh, fmt.Sprintf("still open after this change: %s; se findings --open names each", strings.Join(is, ", "))
}

// ofProject gives what a finding says of the project and not of its file: the project holds no item, or not the one that a code file
// serves. "" for any other finding: a document that names a wrong item is repaired there.
func ofProject(f store.Finding) string {
	if f.Rule != string(errid.TraceNothing) {
		return ""
	}
	if f.Remedy == noItem {
		return f.Rule
	}
	if _, gone, ok := strings.Cut(f.Cause, " (no item "); ok && path.Ext(f.Path) != ".md" {
		return f.Rule + " " + gone
	}
	return ""
}
