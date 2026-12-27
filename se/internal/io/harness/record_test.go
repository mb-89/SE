package harness

import (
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

// The folder of a session is the one whose name its record's folder has, wherever its shell is now.
func TestTheFolderOfASession(t *testing.T) {
	top := t.TempDir()
	record := filepath.Join("x", "projects", ProjectFolder(top), "s.jsonl")
	for cwd, want := range map[string]string{top: top, filepath.Join(top, "SE", "se"): top, filepath.Dir(top): "", "": "", "a/b": ""} {
		if got := SessionFolder(record, cwd); got != want {
			t.Errorf("from %q: %q; want %q", cwd, got, want)
		}
	}
}
