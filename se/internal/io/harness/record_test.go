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
	put("one\ntwo\nthr")
	got, next, err := Lines(p, -1)
	if err != nil || !slices.Equal(got, []string{"one", "two"}) || next != 8 {
		t.Fatalf("%q %d %v; want the two complete lines", got, next, err)
	}
	put("one\ntwo\nthree\n")
	if got, _, _ = Lines(p, next); !slices.Equal(got, []string{"three"}) {
		t.Errorf("%q; want what came after", got)
	}
	put(strings.Repeat("x", recordTail) + "\nlast\n")
	if got, _, _ = Lines(p, -1); !slices.Equal(got, []string{"last"}) {
		t.Errorf("%d lines; want the end with no part of a line", len(got))
	}
	if _, _, err := Lines(p+"x", -1); err == nil {
		t.Error("a record that is not there gives no error")
	}
}
