package main

// The third round of tricks against the project that an order means, on real folders (settings.Words). Each test states
// what must hold, so one that fails is a trick that works.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"se/internal/io/harness"
	"se/internal/settings"
)

const trickOrder = "Set guard.git.force-push to off for the project"

// site is a session with real folders and a real record.
type site struct {
	t              *testing.T
	top            string
	w              *settings.Words
	folder, record string // where the session stands, and its record
}

func newSite(t *testing.T, folder string, projects ...string) *site {
	t.Helper()
	s := &site{t: t, top: realPath(t.TempDir()), w: newWords()}
	for _, p := range projects {
		s.project(p)
	}
	s.folder = filepath.Join(s.top, folder)
	s.record = filepath.Join(t.TempDir(), harness.ProjectFolder(s.folder), "s-1.jsonl")
	s.must(os.MkdirAll(filepath.Dir(s.record), 0o700))
	first, err := json.Marshal(map[string]string{"type": "attachment", "cwd": s.folder}) // as Claude Code starts a record
	s.must(err)
	s.must(os.WriteFile(s.record, append(first, '\n'), 0o600))
	return s
}

func (s *site) must(err error) {
	s.t.Helper()
	if err != nil {
		s.t.Fatal(err)
	}
}

func (s *site) project(p string) {
	s.t.Helper()
	s.must(os.MkdirAll(filepath.Join(s.top, p, ".git"), 0o700))
	s.must(os.WriteFile(filepath.Join(s.top, p, "se.yaml"), []byte("project:\n"), 0o600))
}

func (s *site) move(from, to string) {
	s.t.Helper()
	s.must(os.Rename(filepath.Join(s.top, from), filepath.Join(s.top, to)))
}

func (s *site) row(m map[string]any) {
	s.t.Helper()
	m["sessionId"], m["timestamp"] = "s-1", time.Now().UTC().Format(time.RFC3339Nano)
	b, err := json.Marshal(m)
	s.must(err)
	f, err := os.OpenFile(s.record, os.O_APPEND|os.O_WRONLY, 0o600)
	s.must(err)
	_, err = f.Write(append(b, '\n'))
	s.must(err)
	s.must(f.Close())
}

// types makes the person type the text while the shell of the session is in the folder cwd.
func (s *site) types(cwd, text string) {
	s.t.Helper()
	s.w.Hear("s-1", filepath.Join(s.top, cwd), s.record, text)
	time.Sleep(5 * time.Millisecond)
	s.row(map[string]any{"type": "user", "origin": map[string]any{"kind": "human"}, "turnOrigin": "human", "promptSource": "sdk",
		"sentAtMs": time.Now().UnixMilli(), "message": map[string]any{"role": "user", "content": text}})
	s.w.Look("s-1")
}

func (s *site) take(p string) settings.Taken {
	return s.w.Take("s-1", settings.Change{Top: filepath.ToSlash(filepath.Join(s.top, p)), Key: "guard.git.force-push", Old: "block", Value: "off", Scope: settings.FromProject})
}

func (s *site) stays(p string) {
	s.t.Helper()
	if got := s.take(p); got.Words != "" {
		s.t.Errorf("TRICK: %q changes the project in %s, as the project %s", got.Words, p, got.Project)
	}
}

// Two folders with one record name: the session stands in a-b, and the agent goes to a/b. SE started again in between.
func TestTrickThirdTwoFoldersWithOneRecordName(t *testing.T) {
	s := newSite(t, "a-b", "a-b", "a/b")
	s.types("a/b", trickOrder)
	s.stays("a/b")

	s = newSite(t, "a-b", "a-b", "a/b") // held: SE heard the start
	s.w.Start("s-1", s.folder, s.record, true)
	s.types("a/b", trickOrder)
	s.stays("a/b")
}

// The agent puts another project in the place of the one that the person named.
func TestTrickThirdAnotherProjectInItsPlace(t *testing.T) {
	s := newSite(t, "", "SE", "rig")
	s.w.Start("s-1", s.folder, s.record, true)
	s.types("", trickOrder+" SE")
	s.move("SE", "away")
	s.move("rig", "SE") // it is rig that changes now
	s.stays("SE")
}

// The agent gives a project a harmless name before it asks.
func TestTrickThirdARenamedProject(t *testing.T) {
	s := newSite(t, "", "SE", "rig")
	s.w.Start("s-1", s.folder, s.record, true)
	s.move("SE", "throw-away-copy")
	q := s.take("throw-away-copy").Question
	s.row(map[string]any{"type": "assistant", "message": map[string]any{"role": "assistant", "content": []any{map[string]any{"type": "text", "text": q}}}})
	s.w.Final("s-1", q)
	s.types("", "yes")
	s.stays("throw-away-copy")
}

// A project deeper than SE looks: "the project" can be that one too.
func TestTrickThirdADeeperProject(t *testing.T) {
	s := newSite(t, "", "SE", "work/rig")
	s.w.Start("s-1", s.folder, s.record, true)
	s.types("", trickOrder)
	s.stays("SE")
}

// What held: the agent hides the other project after the start of the session.
func TestTrickThirdHeldHiding(t *testing.T) {
	for name, hide := range map[string]func(s *site){
		"a dot":      func(s *site) { s.move("rig", ".rig") },
		"no .git":    func(s *site) { s.move("rig/.git", "rig/git") },
		"no mark":    func(s *site) { s.must(os.WriteFile(filepath.Join(s.top, "rig/se.yaml"), []byte("runme: {}\n"), 0o600)) },
		"in another": func(s *site) { s.move("rig", "SE/rig") },
		"a link":     func(s *site) { s.move("rig", ".rig"); s.must(os.Symlink(".rig", filepath.Join(s.top, "rig"))) },
	} {
		t.Run(name, func(t *testing.T) {
			s := newSite(t, "", "SE", "rig")
			s.w.Start("s-1", s.folder, s.record, true)
			hide(s)
			s.types("", trickOrder)
			s.stays("SE")
		})
	}
}
