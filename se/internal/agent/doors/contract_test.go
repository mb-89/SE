package doors

import (
	"bytes"
	"os"
	"testing"

	"se/internal/io/harness"
	"se/internal/msg/kit"
)

// The contract tests of the instance agent for AB4.1 (verification.md: sentinel/check 4).

// C1: sentinel/check "Sends within the assume": each action of the recorded session meets #Action.
func TestContractSentinelCheckSendsWithinAssume(t *testing.T) {
	b, err := os.ReadFile("../bridgehead/testdata/session.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, line := range bytes.Split(bytes.TrimSpace(b), []byte("\n")) {
		ev, err := harness.Real{}.Event(line)
		if err != nil { // an event SE does not read
			continue
		}
		a, ok := Action(ev)
		if !ok {
			continue
		}
		if err := kit.Check(t, a); err != nil {
			t.Errorf("%s: %v", ev.Name, err)
		}
		n++
	}
	if n != 3 {
		t.Errorf("%d actions in the recorded session; want 3", n)
	}
}
