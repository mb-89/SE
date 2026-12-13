package shell

import (
	"testing"

	"se/internal/hub/fakehub"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// instance is the instance of wiring.yaml that holds the guard rules.
const instance = "process"

// C1, install/record: no writer answers; the reader gets the default, not provided, and does not fail.
func TestContractInstallReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	v, err := h.Port().Read("install/record")
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	r, err := FromInstall(v)
	if err != nil {
		t.Fatalf("FromInstall on the default: %v", err)
	}
	if got := r.Check(call("pwsh", "git status")); got == nil || !got.Allow {
		t.Errorf("with the default record a plain call is refused: %+v", got)
	}
	h.Done()
}

// C2, install/record: the reader takes example "an update is out" (MSG1 Expects), given through the hub.
func TestContractInstallReadsTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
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

// C4, items/changed: no writer answers; the reader gets the empty default, not provided, and does not fail.
func TestContractChangedReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	v, err := h.Port().Read("items/changed")
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	if err := Changed(v); err != nil {
		t.Errorf("Changed on the default: %v", err)
	}
	h.Done()
}

// C5, items/changed: the reader takes example "a hand edit of F12" (MSG1 Expects).
func TestContractChangedReadsTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Given("items/changed", "item/a-hand-edit-of-f12.yaml")
	v, err := h.Port().Read("items/changed")
	if err != nil || !v.Provided {
		t.Fatalf("Read: %+v %v", v, err)
	}
	if err := Changed(v); err != nil {
		t.Errorf("Changed: %v", err)
	}
	kit.Expects(t, func(m msg.Message) error {
		return Changed(sio.Value{Name: "items/changed", Messages: []msg.Message{m}, Provided: true})
	}, "item/a-hand-edit-of-f12.yaml")
	h.Done()
}

// C6, items/changed: the example message with v: 2 is refused with Q5.
func TestContractChangedRefusesNewer(t *testing.T) {
	kit.Refused(t, ReadChangedRaw(kit.Newer(t, "item/a-hand-edit-of-f12.yaml")))
}
