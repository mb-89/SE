package checks

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"se/internal/hub/fakehub"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// The contract tests of the monitors as the instance checks (verification.md, CK1.3: vc/read 2). vc/write is not
// called (M7): its three rows are skipped.

// assumeVcRead is the assume of vc/read: args close({op, ref?, path?}), each a text.
func assumeVcRead(a *msg.Request) error {
	if a.Kind != "vc/read" || a.Actor == "" || a.Session == "" {
		return fmt.Errorf("kind %q, actor %q, session %q", a.Kind, a.Actor, a.Session)
	}
	for k, v := range a.Args {
		if s, ok := v.(string); !ok || s == "" || !slices.Contains([]string{"op", "ref", "path"}, k) {
			return fmt.Errorf("arg %s = %v", k, v)
		}
	}
	if op, _ := a.Args["op"].(string); !slices.Contains([]string{"log", "show", "files", "changed", "remotes"}, op) {
		return fmt.Errorf("op %v", a.Args["op"])
	}
	return nil
}

// C-1: every vc/read ask of the monitors meets assume.
func TestContractVcReadSendsWithinAssume(t *testing.T) {
	r, ch := ported()
	h := newHost()
	h.ask("w", Inputs{Port: r, Changed: ch, ResultsKnown: true})
	r.commit("c2", map[string]string{"src/b.go": "// traces: gitio\npackage src\n"})
	h.ask("w", Inputs{Port: r})
	if len(r.asks) == 0 {
		t.Fatal("no vc/read ask")
	}
	for _, a := range r.asks {
		if err := assumeVcRead(a); err != nil {
			t.Errorf("vc/read ask %v is outside assume: %v", a.Args, err)
		}
		kit.Sends(t, a, "request/vc-read-the-remotes.yaml")
	}
}

// C-2: the answer of example "the remotes" does not fail the run: no head, so no tree rule runs, and no finding.
func TestContractVcReadTakesTheRemotes(t *testing.T) {
	h := fakehub.New(t, "checks")
	remotes, _ := json.Marshal(map[string]any{"answer": kit.Load(t, "item/the-remotes.yaml")[0]})
	h.Script(fakehub.Call{Name: "vc/read", Reply: remotes})
	out, side := Run(Inputs{Port: h.Port(), Session: "s-41"}, Sidecar{Head: "c0"})
	if side.Head != "c0" || len(out.Findings) != 0 {
		t.Fatalf("on the answer \"the remotes\": %+v, sidecar %+v", out, side)
	}
	if _, ok := find(out.Findings, "checks.monitor@vc/read"); ok {
		t.Fatalf("the answer failed the run: %v", findingIDs(out.Findings))
	}
	h.Done()
}
