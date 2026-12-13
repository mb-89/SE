package registry_test

import (
	"errors"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/registry"
)

// The tests of RG1.5: every operation over one second reports progress (Q15). Time comes from the fake clock;
// no test sleeps.

var t0 = time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

// takes gives an operation that moves the fake clock by d, as an operation of d would.
func takes(c *clock.Fake, d time.Duration) func() error {
	return func() error { c.Advance(d); return nil }
}

// P1 (card): a two-second operation reports progress at least once, at 1 s.
func TestTwoSecondsReportProgress(t *testing.T) {
	c := clock.NewFake(t0)
	var got []time.Duration
	if err := registry.Progress(c, func(d time.Duration) { got = append(got, d) }, takes(c, 2*time.Second)); err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 || got[0] < time.Second || got[0] > 2*time.Second {
		t.Errorf("reports %v; want at least one, at 1 s", got)
	}
}

// P2: an operation under a second reports nothing.
func TestShortOperationIsQuiet(t *testing.T) {
	c := clock.NewFake(t0)
	var got []time.Duration
	if err := registry.Progress(c, func(d time.Duration) { got = append(got, d) }, takes(c, 500*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("reports %v; want none", got)
	}
}

// P3: an operation of three minutes reports at 1 s and then each minute; no gap is over a minute.
func TestLongOperationReportsEachMinute(t *testing.T) {
	c := clock.NewFake(t0)
	started, release, reports := make(chan struct{}), make(chan struct{}), make(chan time.Duration)
	done := make(chan error)
	go func() {
		done <- registry.Progress(c, func(d time.Duration) { reports <- d }, func() error {
			close(started)
			<-release
			return nil
		})
	}()
	<-started
	var got []time.Duration
	for _, step := range []time.Duration{time.Second, 59 * time.Second, time.Minute, time.Minute} {
		c.Advance(step)
		got = append(got, <-reports)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	want := []time.Duration{time.Second, time.Minute, 2 * time.Minute, 3 * time.Minute}
	if len(got) != len(want) {
		t.Fatalf("reports %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("reports %v, want %v", got, want)
			break
		}
	}
}

// P4: with no clock the operation runs and its error comes back; nothing is reported.
func TestNoClockNoReport(t *testing.T) {
	bad := errors.New("broken")
	ran := false
	err := registry.Progress(nil, func(time.Duration) { t.Error("a report with no clock") }, func() error { ran = true; return bad })
	if !ran || !errors.Is(err, bad) {
		t.Errorf("ran %v, err %v; want the operation's error", ran, err)
	}
}
