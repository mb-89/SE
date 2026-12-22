package main

import (
	"os"
	"strings"
	"testing"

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
	write("work", "work/state", kit.Load(t, "state/se-status.yaml")...)
	write("checks", "findings/checks", kit.Load(t, "finding/a-link-that-names-no-item.yaml")...)
	write("items", "findings/items", kit.Load(t, "finding/bad-yaml-in-f12.yaml")...)
	out := r.http([]byte(`{"session_id":"s-1","cwd":` + real.JSON(r.proj) + `,"hook_event_name":"SessionStart","source":"compact"}`))
	for _, rule := range []string{"links.missing", "items.unreadable"} {
		if !strings.Contains(out, rule) {
			t.Errorf("the restate after a compaction does not name %s of its member: %s", rule, out)
		}
	}
}
