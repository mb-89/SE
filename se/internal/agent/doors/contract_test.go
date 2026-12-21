package doors

import (
	"bytes"
	"os"
	"testing"

	"se/internal/io/harness"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of the instance agent for AB4.1 (verification.md: guard/check 4).

// C1: guard/check "Sends within the assume": each action of the recorded session meets #Action.
func TestContractGuardCheckSendsWithinAssume(t *testing.T) {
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

// C2: guard/check, example "a force push by the agent": the call is refused and Ask does not fail.
func TestContractGuardCheckForcePush(t *testing.T) {
	h := fakehub.New(t, "agent")
	v := kit.Load(t, "verdict/a-force-push-refused.yaml")[0].(*msg.Verdict)
	h.Script(fakehub.Call{Name: "guard/check", Reply: reply(v)})
	a, ok := Ask(h.Port(), pre(t, "Bash", map[string]any{"command": "git push --force origin main"}))
	if !ok || !a.Refuse || a.Remedy != v.Remedy {
		t.Errorf("answer %+v, %v; want a refusal with the verdict's remedy", a, ok)
	}
	h.Done()
}

// refused checks that the refusal r of guard/check reaches the answer unchanged.
func refused(t *testing.T, r msg.Refusal) {
	t.Helper()
	h := fakehub.New(t, "agent")
	h.Script(fakehub.Call{Name: "guard/check", Reply: refusal(r)})
	a, ok := Ask(h.Port(), pre(t, "Bash", map[string]any{"command": "git push"}))
	if !ok || !a.Refuse || a.Reason != r.Cause+"; expected: "+r.Expectation || a.Remedy != r.Remedy {
		t.Errorf("answer %+v, %v; want the cause, expectation and remedy of the refusal", a, ok)
	}
	h.Done()
}

// C3: guard/check, error "an unknown actor or a missing proof".
func TestContractGuardCheckUnknownActor(t *testing.T) {
	refused(t, msg.Refusal{Cause: "the actor robot is unknown", Expectation: "the actor is a person, an agent or a worker",
		Remedy: "send the action with a known actor"})
}

// C4: guard/check, error "a missing proof".
func TestContractGuardCheckMissingProof(t *testing.T) {
	refused(t, msg.Refusal{Cause: "a reserved act without the proof of a person",
		Expectation: "a reserved act carries a page button, a shell prompt or a typed command",
		Remedy:      "press the button on the page, or answer the shell prompt"})
}
