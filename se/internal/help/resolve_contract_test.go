package help

import (
	"testing"

	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
)

// sessionSetting is the fixture of example "a session setting" of settings/effective.
const sessionSetting = "settings/a-session-setting.yaml"

// whereFrom asks help where the value of key comes from.
func whereFrom(t *testing.T, h *hubkit.Hub, key string) *msg.Answer {
	t.Helper()
	ms, err := h.Ask(Name, &msg.Request{Kind: Name, Args: map[string]any{"question": "where does " + key + " come from?"},
		Actor: "person", Proof: "typed command"})
	if err != nil || len(ms) != 1 {
		t.Fatalf("Ask: %v %v", ms, err)
	}
	a, ok := ms[0].(*msg.Answer)
	if !ok {
		t.Fatalf("the answer is a %T", ms[0])
	}
	return a
}

// C12, settings/effective: no writer answers; help reads the default, marked not provided, and does not fail.
func TestContractSettingsReadsTheDefault(t *testing.T) {
	h := hubkit.New(t, instance)
	v, err := h.Port().Read(SettingsName)
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	if ss, err := SettingsOf(v, ""); err != nil || len(ss) == 0 {
		t.Fatalf("SettingsOf the default: %d settings, %v", len(ss), err)
	}
	stop, err := Serve(h.Port(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if a := whereFrom(t, h, "rule.prc-016.level"); a.Text != "rule.prc-016.level: block, source: default" {
		t.Errorf("on the default: %q", a.Text)
	}
	h.Done()
}

// C13, settings/effective: help reads example "a session setting" (MSG1 Expects), given through the hub.
func TestContractSettingsReadsTheExample(t *testing.T) {
	h := hubkit.New(t, instance)
	h.Given(SettingsName, sessionSetting)
	stop, err := Serve(h.Port(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if a := whereFrom(t, h, "rule.chk-001.level"); a.Text != "rule.chk-001.level: warning, source: chat" {
		t.Errorf("on the example: %q", a.Text)
	}
	kit.Expects(t, func(m msg.Message) error {
		_, err := SettingsOf(sio.Value{Name: SettingsName, Messages: []msg.Message{m}, Provided: true}, "")
		return err
	}, sessionSetting, "key", "value", "source")
	h.Done()
}

// C14, settings/effective: the example with v: 2 is refused with Q5.
func TestContractSettingsRefusesNewer(t *testing.T) {
	_, err := ReadSettings(kit.Newer(t, sessionSetting))
	kit.Refused(t, err)
}
