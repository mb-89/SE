package main

import (
	"os"
	"slices"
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
	write("work", "work/state", kit.Load(t, "state/se-status.yaml")...)
	// The owner of the findings in the daemon derives findings/checks at its start, and may do so after this write.
	var out string
	missing := []string{"links.missing", "items.unreadable"}
	for end := time.Now().Add(10 * time.Second); len(missing) > 0 && time.Now().Before(end); {
		write("checks", "findings/checks", kit.Load(t, "finding/a-link-that-names-no-item.yaml")...)
		write("items", "findings/items", kit.Load(t, "finding/bad-yaml-in-f12.yaml")...)
		out = r.http([]byte(`{"session_id":"s-1","cwd":` + real.JSON(r.proj) + `,"hook_event_name":"SessionStart","source":"compact"}`))
		missing = slices.DeleteFunc([]string{"links.missing", "items.unreadable"}, func(rule string) bool { return strings.Contains(out, rule) })
	}
	if len(missing) > 0 {
		t.Errorf("the restate after a compaction does not name %v of the members: %s", missing, out)
	}
}
