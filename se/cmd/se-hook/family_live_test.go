package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/real"
)

// R1 (MOD1.4, SE_REAL=1): the live path of the family findings/*. Two writers write their members on the real
// daemon's hub; the SessionStart after a compaction, posted to the daemon's door as Claude Code's HTTP hook does,
// restates the findings of both through the agent's one port findings/*.
func TestRealFamilyOnTheLivePath(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real daemon: SE_REAL=1")
	}
	r := newRealRig(t)
	write := func(inst, name string, ms ...msg.Message) {
		t.Helper()
		p, err := r.client.Port(inst)
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Write(name, ms...); err != nil {
			t.Fatalf("%s writes %s: %v", inst, name, err)
		}
	}
	// The daemon has its own owner of the findings, which writes what it finds as the project opens: the values of the
	// test go in again until that owner is quiet.
	var out, missing string
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		write("work", "work/state", kit.Load(t, "state/se-status.yaml")...)
		write("checks", "findings/checks", kit.Load(t, "finding/a-link-that-names-no-item.yaml")...)
		write("items", "findings/items", kit.Load(t, "finding/bad-yaml-in-f12.yaml")...)
		out = r.http([]byte(`{"session_id":"s-1","cwd":` + real.JSON(r.proj) + `,"hook_event_name":"SessionStart","source":"compact"}`))
		missing = ""
		for _, rule := range []string{"links.missing", "items.unreadable"} {
			if !strings.Contains(out, rule) {
				missing = rule
			}
		}
		if missing == "" || time.Now().After(end) {
			break
		}
	}
	if missing != "" {
		t.Errorf("the restate after a compaction does not name %s of its member: %s", missing, out)
	}
}
