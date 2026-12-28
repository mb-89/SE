package tests

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/tests/contracts"
	"se/tests/red"
	"se/tests/runner"
)

// se: reads cases/*.json cases/i2/*.json

// repoDisk reads the repository from its root: the contract sources and the Go tests that claim cases.
var repoDisk = files.Real{Root: "../.."}

// generated gives the cases generated from the stories and the integration tests (AT1.2).
func generated(t *testing.T) []Case {
	var gen []Case
	for _, c := range load(t, runner.Mode{Wave: -1}) {
		if strings.HasPrefix(c.Source, "stories/") || strings.HasPrefix(c.Source, "ch6/i2/") {
			gen = append(gen, c)
		}
	}
	return gen
}

// TestRedRun is the red run (AT1.3, F57.b): it sorts every case into green, red or pending, runs each red generated
// case in the memory world in red mode, and fails on each error: a case that no package turned green and that
// passes, or fails for another reason than "not implemented" or "no responder". With -v it logs the report;
// SE_RED_REPORT=<file> also writes it to that file. The red loop of TestGeneratedCases lives here.
func TestRedRun(t *testing.T) {
	s, err := contracts.Load(repoDisk)
	if err != nil {
		t.Fatal(err)
	}
	cl, err := contracts.ScanClaims(repoDisk, "se/internal")
	if err != nil {
		t.Fatal(err)
	}
	cs := red.Cases{Generated: generated(t), Contract: append(contracts.Generate(s), contracts.Relies(s)...)}
	res := red.Run(cs, cl, func(c Case) (*runner.State, *runner.State, runner.Result) {
		var r Run
		if err := json.Unmarshal(c.Run, &r); err != nil {
			t.Fatalf("%s: run: %v", c.ID, err)
		}
		w := newMemory(t)
		before := w.state()
		res := w.run(t, &c, r)
		return before, w.state(), res
	})
	report := red.Report(res)
	t.Log("\n" + report)
	if f := os.Getenv("SE_RED_REPORT"); f != "" {
		if err := os.WriteFile(f, []byte(report), 0o644); err != nil {
			t.Error(err)
		}
	}
	for _, e := range res.Errors {
		t.Errorf("%s (%s): %s", e.ID, e.Source, e.Why)
	}
	// WQ1.2 finding 5: the callers of next/get that do not exist yet are pending, not red
	pending := map[string]bool{}
	for _, it := range res.Pending {
		pending[it.ID] = true
	}
	for _, who := range []string{"agent", "shell"} {
		for _, n := range []string{"1", "2", "3"} {
			if id := "CT." + who + ".next/get." + n; !pending[id] {
				t.Errorf("%s is not pending; want pending (the work side claims every CT.work.next/get case)", id)
			}
		}
	}
}
