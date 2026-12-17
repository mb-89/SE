package checks

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"se/internal/guard"
	"se/internal/registry"
)

// T5 (PS3.7): no entry of the old shell block lists matches a command that a sentinel rule matches, so one rule
// decides each action (S7).
func TestOldListsLeaveSentinelRules(t *testing.T) {
	ms, err := registry.Load(registry.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	_, patterns := guard.Join(ms)
	for _, m := range shellModules() {
		b, err := os.ReadFile("../install/release/checks/" + m + ".yaml")
		if err != nil {
			t.Fatal(err)
		}
		var l struct{ Entry []entry }
		if err := yaml.Unmarshal(b, &l); err != nil {
			t.Fatal(err)
		}
		for _, e := range l.Entry {
			if strings.Contains(e.Match, "{") { // a branch rule: it stands only on that branch (PS3.4 ports it)
				continue
			}
			for _, p := range patterns {
				args := strings.Fields(strings.ReplaceAll(p.Match, "*", "x"))
				if ok, _, _ := match(e.Match, args, nil); ok {
					t.Errorf("checks/%s.yaml entry %q matches %q of sentinel rule %s", m, e.Match, p.Match, p.Rule)
				}
			}
		}
	}
}
