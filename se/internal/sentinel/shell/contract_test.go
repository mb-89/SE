package shell

import (
	"testing"

	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
)

// The reader of install/record, restored for PS3.1: sentinel/check calls FromInstall (cleanup1 had removed it while
// no production code called it).

// instance is the module of the wiring that holds the sentinel rules.
const instance = "sentinel"

// C1, install/record: no writer answers; the reader gets the default, not provided, and does not fail.
func TestContractInstallReadsTheDefault(t *testing.T) {
	h := hubkit.New(t, instance)
	v, err := h.Port().Read("install/record")
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	r, err := FromInstall(v)
	if err != nil {
		t.Fatalf("FromInstall on the default: %v", err)
	}
	if got := check(r, call("pwsh", "git status")); got == nil || !got.Allow {
		t.Errorf("with the default record a plain call is refused: %+v", got)
	}
	h.Done()
}

// C2, install/record: the reader takes example "an update is out" (MSG1 Expects), given through the hub.
func TestContractInstallReadsTheExample(t *testing.T) {
	h := hubkit.New(t, instance)
	h.Given("install/record", "item/an-update-is-out.yaml")
	v, err := h.Port().Read("install/record")
	if err != nil || !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("Read: %+v %v", v, err)
	}
	r, err := FromInstall(v)
	if err != nil || r.Pwsh != "7.4.6" {
		t.Errorf("FromInstall: %+v %v; want pwsh 7.4.6", r, err)
	}
	kit.Expects(t, func(m msg.Message) error {
		_, err := FromInstall(sio.Value{Name: "install/record", Messages: []msg.Message{m}, Provided: true})
		return err
	}, "item/an-update-is-out.yaml", "fields")
	h.Done()
}

// C3, install/record: the example message with v: 2 is refused with Q5.
func TestContractInstallRefusesNewer(t *testing.T) {
	_, err := ReadInstallRaw(kit.Newer(t, "item/an-update-is-out.yaml"))
	kit.Refused(t, err)
}
