// Package itemindex runs the item index of a test's project in memory, as the daemon runs it for a real one: it
// answers items/ids, items/get and items/query on a bus, over the test's files and its Git.
package itemindex

import (
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/statedir"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/vc"
)

// Serve answers vc/read, when no other part does, and the requests of items on h, over the files f and the Git g. It
// watches no files: each ask reads what Git says changed.
func Serve(t testing.TB, h sio.Hub, f sio.Files, g sio.VersionControl) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	vp, err := h.Port(vc.ModuleName)
	must(err)
	if stop, err := vp.Answer("vc/read", func(ask msg.Message) ([]msg.Message, error) {
		data, err := msg.Encode(ask)
		if err != nil {
			return nil, err
		}
		m, err := vc.Serve(g, data)
		if err != nil {
			return nil, err
		}
		return []msg.Message{m}, nil
	}); err == nil {
		t.Cleanup(stop)
	}
	p, err := h.Port(items.ModuleName)
	must(err)
	stop, err := items.Keep(items.KeepOptions{Options: items.Options{Port: p, Tree: f, Store: statedir.NewFake(), Root: "/r"},
		Clock: clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))})
	must(err)
	t.Cleanup(stop)
}
