package plugin

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"

	"se/internal/resolve"
	"se/internal/testkit/golden"
)

// eventEntries gives each event's entries of a hooks.json as a sorted list of JSON lines: the order of one
// event's hooks has no meaning, as Claude Code runs them side by side (MOD1.7 P2).
func eventEntries(t *testing.T, b []byte) map[string][]string {
	t.Helper()
	var doc struct {
		Hooks map[string][]struct {
			Matcher string            `json:"matcher"`
			Hooks   []json.RawMessage `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for ev, groups := range doc.Hooks {
		for _, g := range groups {
			for _, h := range g.Hooks {
				out[ev] = append(out[ev], g.Matcher+" "+string(h))
			}
		}
		sort.Strings(out[ev])
	}
	return out
}

// T1 of MOD1.7 (card): the generated hooks.json holds, per event, the entries of the golden file, first written
// before the hook rows moved into the modules.
func TestHooksJSONHoldsTodaysRows(t *testing.T) {
	b, err := HooksFile(Hooks(resolve.BuiltinTable().Hooks, "/i", ""), Door{Port: 27190, Token: strings.Repeat("ab", 32)})
	if err != nil {
		t.Fatal(err)
	}
	if golden.Renew() {
		if err := os.WriteFile("testdata/hooks.golden.json", b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile("testdata/hooks.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	g, w := eventEntries(t, b), eventEntries(t, want)
	if len(w) < 7 {
		t.Fatalf("%d events in the golden file", len(w))
	}
	gb, _ := json.Marshal(g)
	wb, _ := json.Marshal(w)
	if string(gb) != string(wb) {
		t.Errorf("hooks.json per event; remedy: %s\n got  %s\n want %s", golden.Remedy(t), gb, wb)
	}
}

// T2 of MOD1.7 (card): a module with a new hooks: entry gives a hooks.json with that row; plugin.go names no duty.
func TestNewDutyNeedsNoPluginChange(t *testing.T) {
	m, err := resolve.Parse("se/internal/x/module.yaml", []byte("template: manifest/1\nelement: x\nshort: xxx\nhooks:\n"+
		"  - {event: Setup, command: \"{install}/bin/x notify\"}\n"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := HooksFile(Hooks(append(resolve.BuiltinTable().Hooks, m.Hooks...), "/i", ""), Door{Port: 27190, Token: strings.Repeat("ab", 32)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"/i/bin/x notify"`) {
		t.Errorf("the new duty is not in hooks.json:\n%s", b)
	}
	src, err := os.ReadFile("plugin.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, duty := range []string{"se-hook", "--se", "bin/se hook"} { // the events are Claude Code's words; the duties are not
		if strings.Contains(string(src), duty) {
			t.Errorf("plugin.go names the duty %s; want it in a module's hooks:", duty)
		}
	}
}
