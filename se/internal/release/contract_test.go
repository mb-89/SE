package release

import (
	"encoding/json"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of CK5.1 as the instance checks: release/start refuses a newer ask; the reader of
// release/status (the port phase, R4) takes the default, the example and refuses a newer major version. The three
// examples of release/start also hold the release suite (CK5.2); they are claimed there.

// TestContractStartRefusesNewer: the first example's ask with v: 2 is refused with Q5.
//
// Contract: CT.checks.release/start.4
func TestContractStartRefusesNewer(t *testing.T) {
	h, _ := start(t)
	b, err := json.Marshal(map[string]any{"type": "request", "v": msg.Version("request") + 1, "kind": StartName,
		"args": map[string]any{}, "actor": "person", "proof": "typed command", "session": "s-41"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.AskRaw(StartName, b)
	kit.Refused(t, err)
}

// TestContractPhaseReadsTheDefault: no writer answers; the phase is none, and a start is not refused.
//
// Contract: CT.checks.release/status.3
func TestContractPhaseReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, Instance)
	v, err := h.Port().Read(StatusName)
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	if p, err := ReadPhase(v); err != nil || p != "" {
		t.Errorf("the phase %q %v; want none", p, err)
	}
}

// TestContractPhaseReadsTheExample: the reader takes example "a failing release" (MSG1 Expects).
//
// Contract: CT.checks.release/status.4
func TestContractPhaseReadsTheExample(t *testing.T) {
	read := func(m msg.Message) error {
		_, err := ReadPhase(sio.Value{Name: StatusName, Messages: []msg.Message{m}, Provided: true})
		return err
	}
	kit.Expects(t, read, "state/a-failing-release.yaml", "values")
}

// TestContractPhaseRefusesNewer: a release state of a newer major version is refused with Q5.
//
// Contract: CT.checks.release/status.5
func TestContractPhaseRefusesNewer(t *testing.T) {
	var s msg.State
	if err := json.Unmarshal(kit.Newer(t, "state/a-failing-release.yaml"), &s); err != nil {
		t.Fatal(err)
	}
	_, err := ReadPhase(sio.Value{Name: StatusName, Messages: []msg.Message{&s}, Provided: true})
	kit.Refused(t, err)
}
