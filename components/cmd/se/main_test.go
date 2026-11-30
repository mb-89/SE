package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"se/components/checks"
	"strings"
	"testing"
	"time"

	"kern/v4/bus"
	"kern/v4/components/clock"
	"kern/v4/components/github"
	"kern/v4/components/session"
	"kern/v4/host"
	"kern/v4/index"
	"se/components/fleet"
	"se/components/origin"
	"se/components/overhaul"
	"se/components/queue"
	"se/components/render"
	retrodue "se/components/retro-due"
	"se/components/template"
)

// toolUse is a PostToolUse payload as a cloud session's hook hands it, with
// the GitHub tool's answer as its text.
func toolUse(tool string, input map[string]any, answer any) []byte {
	text, _ := json.Marshal(answer)
	quoted, _ := json.Marshal(string(text))
	in, _ := json.Marshal(input)
	return []byte(fmt.Sprintf(`{"session_id": "s1", "hook_event_name": "PostToolUse", "tool_name": %q, "tool_input": %s,
		"tool_use_id": "toolu_1", "tool_response": [{"type": "text", "text": %s}]}`, tool, in, quoted))
}

// fakeOrigin has origin read a main pushed now and the tracker alice/SE
// for the test, and puts origin's own readers back once it ends.
func fakeOrigin(t *testing.T) {
	read, tracker := origin.Read, origin.Tracker
	t.Cleanup(func() { origin.Read, origin.Tracker = read, tracker })
	origin.Read = func(string) (map[string]time.Time, error) {
		return map[string]time.Time{"main": time.Now()}, nil
	}
	origin.Tracker = func(string) string { return "alice/SE" }
}

// SE's wiring starts with kern's GitHub component and SE's own, and through
// the real core a session's GitHub tool answers land as snapshots, from
// which fleet/findings and retro-due/due derive at once, read by a client.
func TestSEsWiringDerivesTheFleetAndTheRetroFromTheNames(t *testing.T) {
	// SE's one wiring is the checkout's root wiring.toml, which the `se` binary serves (../../..
	// from this package). It places SE's four Python command groups beside these Go components;
	// this test exercises the Go derivations alone, so it keeps the Go instances (no placement
	// command) and drops the placed Python ones and the hooks that need them.
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "wiring.toml"))
	if err != nil {
		t.Fatal(err)
	}
	w, err := index.ParseWiring(data)
	if err != nil {
		t.Fatal(err)
	}
	var goInstances []index.Instance
	kept := map[string]bool{}
	for _, in := range w.Instances {
		if len(in.Command) == 0 {
			goInstances = append(goInstances, in)
			kept[in.Name] = true
		}
	}
	// The placed groups' wires go with them: a streamed group's step port (integration.step).
	var wires []index.Wire
	for _, wire := range w.Wires {
		if inst, _, _ := strings.Cut(wire.Port, "."); kept[inst] {
			wires = append(wires, wire)
		}
	}
	w.Instances, w.Wires, w.Hooks = goInstances, wires, nil
	fakeOrigin(t)
	// kern's zero Options reach nothing (kern 3): no token, proxy or cloud
	// session, so the GitHub component takes the relay; and no clock, so
	// the clock runs no loop, github.second stays unwritten and no refresh
	// runs while a case reads the snapshots its tool answers land.
	g := github.New(github.Options{})
	c, err := host.Serve(host.Options{Root: t.TempDir(), Wiring: w,
		Components: []*index.Component{clock.New(clock.Options{}).Component, g.Component, origin.Component, fleet.Component, retrodue.Component, template.Component, template.TemplatesComponent, queue.Component, overhaul.Component, render.Component}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Stop("the case ends"); <-c.Ended() })
	s, _ := c.Standing()
	post := func(n int, answer map[string]any) {
		t.Helper()
		in := map[string]any{"method": "get", "owner": "alice", "repo": "SE", "issue_number": n}
		if _, err := host.Post(host.Wall{}, s.Root, "PostToolUse", toolUse("mcp__github__issue_read", in, answer), 10*time.Second); err != nil {
			t.Fatal(err)
		}
	}
	post(1, map[string]any{"number": 1, "title": "feat/a", "state": "open", "labels": []string{"work", "in-progress"}})
	post(2, map[string]any{"number": 2, "title": "decide", "state": "open", "labels": []string{"se-person"}})
	post(3, map[string]any{"number": 3, "title": "feat/c", "state": "open", "body": "## Blocked by\n\n#2\n"})

	nc, err := bus.Dial(s.Bus, bus.Client, s.Users[bus.Client])
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	get := func(name string, v any) {
		t.Helper()
		m, err := nc.Request(bus.Get+bus.Subject(name), nil, 10*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Value    json.RawMessage `json:"value"`
			Provided bool            `json:"provided"`
			Error    string          `json:"error"`
		}
		if err := json.Unmarshal(m.Data, &got); err != nil || got.Error != "" || !got.Provided {
			t.Fatalf("get %s answers %s, and wants a provided value", name, m.Data)
		}
		if err := json.Unmarshal(got.Value, v); err != nil {
			t.Fatal(err)
		}
	}
	var found fleet.Findings
	get("fleet/findings", &found)
	kinds := map[string]int{}
	for _, f := range found.Findings {
		kinds[f.Kind] = f.Issue
	}
	if found.Issues != 3 || found.Branches != 1 || kinds["no branch"] != 1 || kinds["waiting on the person"] != 2 {
		t.Fatalf("fleet/findings is %+v, and wants 3 issues read, #1 without a branch, #2 waiting on the person", found)
	}
	var due retrodue.Due
	get("retro-due/due", &due)
	if due.Issues != 3 || due.Landed != 0 || due.Due || due.DueAfter != 20 || due.OverhaulAfter != 3 {
		t.Fatalf("retro-due/due is %+v, and wants 3 issues read, none landed, the built-in due after 20 and 3 retros", due)
	}
}

// SE's tracked wiring places no instance of the session record, so the `se`
// binary carries it switched off: through the real core, with the component
// carried and its folder under a temporary root, posted events leave no folder.
func TestSEsTrackedWiringLeavesTheSessionRecordOff(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "wiring.toml"))
	if err != nil {
		t.Fatal(err)
	}
	w, err := index.ParseWiring(data)
	if err != nil {
		t.Fatal(err)
	}
	var goInstances []index.Instance
	kept := map[string]bool{}
	for _, in := range w.Instances {
		if in.Component == session.Name {
			t.Fatalf("SE's wiring.toml places instance %s of the session record, and wants none", in.Name)
		}
		if len(in.Command) == 0 {
			goInstances = append(goInstances, in)
			kept[in.Name] = true
		}
	}
	var wires []index.Wire
	for _, wire := range w.Wires {
		if inst, _, _ := strings.Cut(wire.Port, "."); kept[inst] {
			wires = append(wires, wire)
		}
	}
	w.Instances, w.Wires, w.Hooks = goInstances, wires, nil
	fakeOrigin(t)
	root := t.TempDir()
	dir := filepath.Join(root, session.Dir)
	g := github.New(github.Options{})
	rec := session.New(session.Options{Dir: dir})
	c, err := host.Serve(host.Options{Root: root, Wiring: w,
		Components: []*index.Component{clock.New(clock.Options{}).Component, g.Component, origin.Component, fleet.Component, retrodue.Component, template.Component, template.TemplatesComponent, queue.Component, overhaul.Component, render.Component, rec.Component}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Stop("the case ends"); <-c.Ended() })
	s, _ := c.Standing()
	for _, event := range []string{"SessionStart", "PostToolUse", "Stop"} {
		if _, err := host.Post(host.Wall{}, s.Root, event, []byte(`{"session_id": "s1"}`), 10*time.Second); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("SE's tracked wiring made the session folder (%v), and wants none", err)
	}
}

func TestTheHygienesCodeCheckIsTheOverhauls(t *testing.T) {
	if checks.CodeCheck == nil {
		t.Fatal("se hygiene's check code has no code check: set checks.CodeCheck to overhaul.CodeCheck")
	}
}
