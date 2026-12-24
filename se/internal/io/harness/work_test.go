package harness

import (
	"os"
	"path/filepath"
	"se/internal/io/harness/chatwords"
	"slices"
	"testing"
	"time"
)

// #2943: the working folders of the session are permissions.additionalDirectories of Claude Code's settings files:
// absolute, relative to the project, or under ~/.
func TestWorkFoldersOfASettingsFile(t *testing.T) {
	b := []byte(`{"permissions": {"allow": ["Bash"], "additionalDirectories": ["/w/flow", "../doc", "~/notes", ""]}}`)
	want := []string{filepath.FromSlash("/w/flow"), filepath.FromSlash("/w/doc"), filepath.FromSlash("/home/p/notes")}
	if got := workFolders(b, "/w/proj", "/home/p"); !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	if got := workFolders(b, "/w/proj", ""); !slices.Equal(got, want[:2]) {
		t.Errorf("no home: %q", got)
	}
	if got := workFolders([]byte("not json"), "/w/proj", "/home/p"); got != nil {
		t.Errorf("no JSON: %q", got)
	}
	f := NewFake(nil)
	f.Work = []string{"/w/doc"}
	if got := f.WorkFolders(nil); !slices.Equal(got, f.Work) {
		t.Errorf("fake: %q", got)
	}
}

// #2943: the real adapter reads the project's settings files and the person's.
func TestRealWorkFolders(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	root, config := t.TempDir(), t.TempDir()
	write := func(p, s string) {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, ".claude", "settings.json"), `{"permissions": {"additionalDirectories": ["/a"]}}`)
	write(filepath.Join(root, ".claude", "settings.local.json"), `{"permissions": {"additionalDirectories": ["/b"]}}`)
	write(filepath.Join(config, "settings.json"), `{"permissions": {"additionalDirectories": ["/c"]}}`)
	h := NewReal(root, map[string]string{"CLAUDE_CONFIG_DIR": config})
	top := filepath.VolumeName(root) + string(os.PathSeparator)
	if got := h.WorkFolders(nil); !slices.Equal(got, []string{top + "a", top + "b", top + "c"}) {
		t.Errorf("%q", got)
	}
	if h := NewReal(root, map[string]string{"USERPROFILE": config}); h.Config != filepath.Join(config, ".claude") {
		t.Errorf("Windows sets no HOME: Claude Code's folder is %q; want .claude in USERPROFILE", h.Config)
	}
}

// A retro reads only the transcripts written since the last one: an older file is not opened.
func TestRealTranscriptsLeavesOldFilesClosed(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	since := time.Date(2026, 1, 8, 9, 0, 0, 0, time.UTC)
	r := Real{Root: "/p", Config: t.TempDir()}
	dir := filepath.Join(r.Config, "projects", chatwords.ProjectFolder(r.Root))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, at := range map[string]time.Time{"old": since.Add(-time.Hour), "new": since.Add(time.Hour)} {
		p := filepath.Join(dir, name+".jsonl")
		if err := os.WriteFile(p, []byte(`{"type":"user","timestamp":"2026-01-08T10:00:00Z"}`+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	got, err := r.Transcripts(since, "")
	if err != nil || len(got) != 1 || got["new"] == nil {
		t.Errorf("%v %v; want the chat new alone", got, err)
	}
}
