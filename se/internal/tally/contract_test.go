// serves: F10.a

package tally

import (
	"encoding/json"
	"testing"

	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
)

const instance = "work"

// TestContractQueueReadsTheDefault: no writer of work/packages answers; Q is "?", and the reader does not fail.
//
// Contract: CT.work.work/packages.4
func TestContractQueueReadsTheDefault(t *testing.T) {
	h := hubkit.New(t, instance)
	v, err := h.Port().Read("work/packages")
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	if q, err := Queue(v); err != nil || q != "?" {
		t.Errorf("Q = %v %v, want ?", q, err)
	}
}

// TestContractQueueReadsTheExamples: the reader takes the examples of work/packages (MSG1 Expects).
//
// Contract: CT.work.work/packages.5
// Contract: CT.work.work/packages.6
func TestContractQueueReadsTheExamples(t *testing.T) {
	read := func(m msg.Message) error {
		q, err := Queue(sio.Value{Name: "work/packages", Messages: []msg.Message{m}, Provided: true})
		if err == nil && q != 0 && q != 1 {
			t.Errorf("Q = %v", q)
		}
		return err
	}
	kit.Expects(t, read, "package/wp-12-output-waiting.yaml", "state")
	kit.Expects(t, read, "package/three-waiting.yaml", "state")
}

// TestContractQueueRefusesNewer: a package of a newer major version is refused with Q5.
//
// Contract: CT.work.work/packages.7
func TestContractQueueRefusesNewer(t *testing.T) {
	var p msg.Package
	if err := json.Unmarshal(kit.Newer(t, "package/wp-12-output-waiting.yaml"), &p); err != nil {
		t.Fatal(err)
	}
	_, err := Queue(sio.Value{Name: "work/packages", Messages: []msg.Message{&p}, Provided: true})
	kit.Refused(t, err)
}
