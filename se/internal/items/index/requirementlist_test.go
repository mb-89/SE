package index

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/items"
	"se/internal/msg"
)

// pumps is a project with four requirements, a note and a planted page.
func pumps() map[string]string {
	return map[string]string{
		"requirements/F1.md": "---\nid: F1\ntitle: Pump\ntemplate: requirement\nkind: functional\nphases: ['4', 5a]\ntraces: [UC1, Efficiency]\n---\n",
		"requirements/F2.md": "---\nid: F2\ntitle: Stop\ntemplate: requirement\nkind: functional\nphases: [5a]\nstate: backlogged\n" +
			"facets:\n  - letter: a\n    name: Fast\n    text: it stops\n    traces: [Guardrails]\n---\n",
		"requirements/F10.md": "---\nid: F10\ntitle: Start\ntemplate: se-std/item/requirement@1.0.0\nkind: functional\nphases: ['6']\n---\n",
		"requirements/Q1.md":  "---\nid: Q1\ntitle: Quiet\ntemplate: requirement\nkind: quality\nphases: ['6']\ntraces: [Efficiency]\n---\n",
		"x/testdata/F1.md":    "---\nid: F1\ntitle: Planted\ntemplate: requirement\nkind: quality\n---\n",
		"notes/n.md":          "---\nid: N1\ntitle: A quality note\ntemplate: note\nkind: quality\n---\n",
	}
}

func askRequirements(args map[string]any) *msg.Request {
	return &msg.Request{Kind: items.RequirementsName, Args: args, Actor: "person"}
}

// The contract example: the list has the count, then one line each.
func TestContractItemsRequirements(t *testing.T) {
	s := newServer(t, requirements(), false)
	ms, err := s.hub.AskAs(cli.ModuleName, items.RequirementsName, contract(t, items.RequirementsName, "examples", "the interface requirements as a list"))
	if err != nil || len(ms) != 1 || cli.Show(ms[0]) != "2 of 3 requirements\nIF4\nQ21" {
		t.Fatalf("%v %v", ms, err)
	}
	s.noCalls()
}

// serves: IF4.e
// A requirement is found by its kind, its phase and the value that it serves, also when only a facet names the value. The
// list is in the order of the IDs, F2 before F10.
func TestRequirementsByFilter(t *testing.T) {
	s := newServer(t, pumps(), false)
	show := func(args map[string]any) string {
		t.Helper()
		ms, err := s.hub.AskAs(cli.ModuleName, items.RequirementsName, askRequirements(args))
		if err != nil || len(ms) != 1 {
			t.Fatalf("%v: %v %v", args, ms, err)
		}
		return cli.Show(ms[0])
	}
	if got := show(nil); got != "4 requirements\nF1 Pump\nF2 Stop (in the backlog)\nF10 Start\nQ1 Quiet" {
		t.Errorf("no filter: %q", got)
	}
	for filter, want := range map[string]string{
		"kind: quality":      "1 of 4 requirements\nQ1 Quiet",
		"phases: 4":          "1 of 4 requirements\nF1 Pump",
		"traces: efficiency": "2 of 4 requirements\nF1 Pump\nQ1 Quiet",
		"traces: Guardrails": "1 of 4 requirements\nF2 Stop (in the backlog)", // only its facet names it
		"kind: functional not traces: Guardrails": "2 of 4 requirements\nF1 Pump\nF10 Start",
		"traces: Efficiency phases: 6":            "1 of 4 requirements\nQ1 Quiet",
		"phase: 6":                                "0 of 4 requirements; a filter names a field of the page: facets, id, kind, phases, state, template, title, traces",
	} {
		if got := show(map[string]any{"filter": filter}); got != want {
			t.Errorf("%q: %q\nwant %q", filter, got, want)
		}
	}

	var got []struct {
		Path   string
		Fields map[string]any
	}
	text := show(map[string]any{"filter": "traces: Guardrails", "json": true})
	if err := json.Unmarshal([]byte(text), &got); err != nil || len(got) != 1 || got[0].Path != "requirements/F2.md" || got[0].Fields["facets"] == nil {
		t.Errorf("json: %v %s", err, text)
	}
	if got := show(map[string]any{"filter": "phases: 9", "json": true}); got != "[]" {
		t.Errorf("json with no match: %q; want an empty list", got)
	}
	if _, err := s.hub.AskAs(cli.ModuleName, items.RequirementsName, askRequirements(map[string]any{"filter": "(kind: quality"})); err == nil || !strings.Contains(err.Error(), "cannot be read") {
		t.Errorf("a broken filter: %v", err)
	}
	if ms, err := newServer(t, map[string]string{"notes/plain.md": "x\n"}, false).hub.AskAs(cli.ModuleName, items.RequirementsName, askRequirements(nil)); err != nil || !strings.Contains(cli.Show(ms[0]), "no page has the template requirement") {
		t.Errorf("a project without such a page: %v %v", ms, err)
	}
}
