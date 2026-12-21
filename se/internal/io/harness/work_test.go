package harness

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// #2943: the working folders of the session are permissions.additionalDirectories of Claude Code's settings files:
// absolute, relative to the project, or under ~/.
func TestWorkFoldersOfASettingsFile(t *testing.T) {
	b := []byte(`{"permissions": {"allow": ["Bash"], "additionalDirectories": ["/w/flow", "../doc", "~/notes", ""]}}`)
	want := []string{"/w/flow", "/w/doc", "/home/p/notes"}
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
	if got := h.WorkFolders(nil); !slices.Equal(got, []string{"/a", "/b", "/c"}) {
		t.Errorf("%q", got)
	}
}
