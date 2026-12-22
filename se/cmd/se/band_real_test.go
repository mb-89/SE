package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"se/internal/agent/statusbar"
	"se/internal/io/clock"
	"se/internal/io/localdoor"
	"se/internal/testkit/real"
)

// SE_REAL=1: the feed of an idle project names the door that says that the hub runs, and nobody writes it while nothing
// changes. It goes and comes with the project. When the hub is gone, nobody answers at that door: the band then shows it (statusbar/mod/band.test.tsx).
func TestRealTheBandLearnsOfTheHubWithNoWrite(t *testing.T) {
	r := newFaultRig(t)
	r.commit()
	feed := filepath.Join(r.proj, filepath.FromSlash(statusbar.File))
	alive := func() bool {
		b, _ := os.ReadFile(feed)
		var f statusbar.Feed
		if json.Unmarshal(b, &f) != nil || f.Door == 0 {
			return false
		}
		res, err := http.Get("http://127.0.0.1:" + strconv.Itoa(f.Door) + localdoor.Alive)
		if err != nil {
			return false
		}
		_ = res.Body.Close()
		return res.StatusCode == http.StatusNoContent
	}
	r.until("the feed names a door that answers", 20*time.Second, alive)
	marker := filepath.Join(r.proj, "se.yaml")
	text, err := os.ReadFile(marker)
	if err == nil {
		err = os.Remove(marker)
	}
	if err != nil {
		t.Fatal(err)
	}
	r.until("the project left SE, and its feed goes", 15*time.Second, func() bool { _, err := os.Stat(feed); return err != nil })
	if err := os.WriteFile(marker, text, 0o600); err != nil {
		t.Fatal(err)
	}
	r.until("the project came back, and has its feed", 15*time.Second, alive)
	written := func() time.Time {
		fi, err := os.Stat(feed)
		if err != nil {
			t.Fatal(err)
		}
		return fi.ModTime()
	}
	last, quiet := written(), false
	for range idleSoon { // the first looks see the work of the start
		clock.Real{}.Sleep(2 * idleFor)
		now := written()
		if quiet = now.Equal(last); quiet {
			break
		}
		last = now
	}
	if !quiet {
		t.Errorf("nothing changes, and the feed is written each %v", 2*idleFor)
	}
	real.StopHub(r.pid())
	if alive() {
		t.Error("the hub is gone, and its door still answers")
	}
	if !written().Equal(last) {
		t.Error("the hub wrote the feed when it left")
	}
}
