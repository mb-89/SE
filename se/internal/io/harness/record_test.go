package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Lines reads on where the read before ended, leaves a line that is not complete, and of a long record it gives the end.
func TestLinesOfARecord(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.jsonl")
	put := func(s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var got []string
	var at []int64
	read := func(from int64) (int64, error) {
		got, at = nil, nil
		return Lines(p, from, func(a int64, l string) { got, at = append(got, l), append(at, a) })
	}
	put("one\ntwo\nthr")
	next, err := read(-1)
	if err != nil || !slices.Equal(at, []int64{0, 4}) || !slices.Equal(got, []string{"one", "two"}) || next != 8 {
		t.Fatalf("%q %d %v; want the two complete lines", got, next, err)
	}
	put("one\ntwo\nthree\n")
	if _, err := read(next); err != nil || !slices.Equal(got, []string{"three"}) {
		t.Errorf("%q; want what came after", got)
	}
	put(strings.Repeat("x", recordTail) + "\nlast\n")
	if _, err := read(-1); err != nil || !slices.Equal(got, []string{"last"}) || at[0] != recordTail+1 {
		t.Errorf("%d lines; want the end with no part of a line", len(got))
	}
	if _, err := Lines(p+"x", -1, nil); err == nil {
		t.Error("a record that is not there gives no error")
	}
}

// The folder of a session is the one that its first rows name, and before there are rows the one where the hook runs. The
// shell's folder of later says nothing, and neither does a folder whose name the record's folder does not have.
func TestTheFolderOfASession(t *testing.T) {
	home := t.TempDir()
	top := filepath.Join(home, "a-b")
	record := filepath.Join(home, "projects", ProjectFolder(top), "s.jsonl")
	for cwd, want := range map[string]string{top: top, filepath.Join(top, "SE"): "", "": "", "a/b": ""} {
		if got := SessionFolder(record, cwd); got != want {
			t.Errorf("with no record, from %q: %q; want %q", cwd, got, want)
		}
	}
	for first, want := range map[string]string{top: top, filepath.Join(home, "other"): ""} {
		row, _ := json.Marshal(map[string]string{"type": "user", "cwd": first})
		if err := os.MkdirAll(filepath.Dir(record), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(record, []byte("{}\n"+string(row)+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := SessionFolder(record, filepath.Join(home, "a", "b")); got != want { // it has the same name there
			t.Errorf("the record starts in %q: %q; want %q", first, got, want)
		}
	}
}
