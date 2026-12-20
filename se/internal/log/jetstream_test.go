package log

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// LOG1.4 G1 to G4 on a fake hub machine with a hub that stops and starts again: the log and the notes are on the
// hub's streams, not in files.

// appendOn appends one line of session s with text through the element on a fake hub.
func appendOn(t *testing.T, h *fakehub.Hub, s, text string) {
	t.Helper()
	e := example(t)
	e.Session, e.Text, e.Step, e.Tokens = s, text, "", nil
	if _, err := h.Ask(Name, e); err != nil {
		t.Fatalf("append %s %s: %v", s, text, err)
	}
}

func texts(t *testing.T, a []msg.Message) []string {
	t.Helper()
	var out []string
	for _, e := range logs(t, a) {
		out = append(out, e.Text)
	}
	return out
}

func readOf(t *testing.T, h *fakehub.Hub, s string) []string {
	t.Helper()
	ask := readAskOf(t)
	ask.Args = map[string]any{"session": s}
	return texts(t, askOK(t, h, ask))
}

// servedOn gives the Log element on a fake hub over the stream of the rig.
func servedOn(t *testing.T, st *store) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, "log")
	stop, err := New(st, clock.NewFake(at)).Serve(h.Port())
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h
}

// G1: two sessions append in turn; each read gives only its lines, in order.
func TestTwoSessionsKeepTheirLines(t *testing.T) {
	h, _, _ := served(t)
	for _, c := range [][2]string{{"s-1", "a1"}, {"s-2", "b1"}, {"s-1", "a2"}, {"s-2", "b2"}, {"s-1", "a3"}} {
		appendOn(t, h, c[0], c[1])
	}
	if got := readOf(t, h, "s-1"); strings.Join(got, " ") != "a1 a2 a3" {
		t.Errorf("s-1: %v", got)
	}
	if got := readOf(t, h, "s-2"); strings.Join(got, " ") != "b1 b2" {
		t.Errorf("s-2: %v", got)
	}
}

// G2: lines appended before a hub stop are read after the hub started again, and new lines follow them.
func TestReplayAfterARestart(t *testing.T) {
	r := newRig(t)
	h := servedOn(t, r.stream())
	appendOn(t, h, "s-1", "before 1")
	appendOn(t, h, "s-1", "before 2")
	appendOn(t, h, "s-2", "other")
	r.restart()
	h2 := servedOn(t, r.stream())
	if got := readOf(t, h2, "s-1"); strings.Join(got, "|") != "before 1|before 2" {
		t.Errorf("s-1 after the restart: %v", got)
	}
	appendOn(t, h2, "s-1", "after")
	if got := readOf(t, h2, "s-1"); strings.Join(got, "|") != "before 1|before 2|after" {
		t.Errorf("s-1 after an append: %v", got)
	}
	if got := readOf(t, h2, "s-2"); strings.Join(got, "|") != "other" {
		t.Errorf("s-2 after the restart: %v", got)
	}
}

// G3: no log file and no note file is written; the state folder stays as it was.
func TestNoFileIsWritten(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("HOME", state)
	r := newRig(t)
	h := servedOn(t, r.stream())
	appendOn(t, h, "s-1", "a line")
	n := notesOn(t, r.notes())
	if _, err := note(t, n, "keep"); err != nil {
		t.Fatal(err)
	}
	var files []string
	_ = filepath.WalkDir(state, func(p string, d os.DirEntry, err error) error {
		if err == nil && p != state {
			files = append(files, p)
		}
		return nil
	})
	if len(files) != 0 {
		t.Errorf("files written under the state folder: %v", files)
	}
}

// G7: the lines read are the lines of today: time, source, kind, text, step and tokens as appended.
func TestReadGivesTheSameLinesAfterARestart(t *testing.T) {
	r := newRig(t)
	st := r.stream()
	l := New(st, clock.NewFake(at))
	e := example(t)
	if _, err := l.Append(e); err != nil {
		t.Fatal(err)
	}
	want := Line(at.UTC().Format(TimeFormat), e)
	r.restart()
	st = r.stream()
	if f := strings.TrimSuffix(st.File(e.Session), "\n"); f != want {
		t.Errorf("the entry after the restart:\n%q\nwant\n%q", f, want)
	}
	ls, err := New(st, clock.NewFake(at.Add(time.Hour))).Lines(e.Session)
	if err != nil || len(ls.Entries) != 1 || ls.Entries[0].Text != e.Text {
		t.Errorf("Lines: %+v %v", ls, err)
	}
}
