package testsel

import (
	"slices"
	"testing"

	"se/internal/testkit/fakehub"
)

// CK3.3 L6: each look says whether the owner of the findings runs, as the project settings say; the tests follow
// tests.background.
func TestChecksFollowTheSetting(t *testing.T) {
	w := newBG(t)
	var said []bool
	w.b.Checks = func(on bool) { said = append(said, on) }
	w.b.Minute(ReadMode(settingsOf()))
	w.minutes(ReadMode(settingsOf(ChecksKey, "off", "project", BackgroundKey, "on", "project")), 0, 7, map[int][]string{0: {"c/c.go"}})
	if len(said) != 8 || !said[0] || slices.Contains(said[1:], true) || len(w.p.Detached) != 1 {
		t.Fatalf("the owner was told %v, test runs %v; want on by default, then off, and the open test run", said, w.p.Detached)
	}
}

// CK3.3 L6: the owner starts with the element, before the first minute, and stops with it.
func TestChecksStartAtOnce(t *testing.T) {
	x, _, _, _ := goWorld(t)
	b := NewBackground(x)
	var said []bool
	b.Checks = func(on bool) { said = append(said, on) }
	stop, err := b.Start(fakehub.New(t, instance).Port(), nil)
	if err != nil {
		t.Fatal(err)
	}
	stop()
	if len(said) < 2 || !said[0] || said[len(said)-1] {
		t.Fatalf("the owner was told %v; want on at the start and off at the stop", said)
	}
}
