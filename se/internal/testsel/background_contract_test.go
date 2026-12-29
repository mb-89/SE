package testsel

import (
	"strings"
	"testing"
	"time"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The instance of the background element in the wiring (checks.settings, checks.clock).
const instance = "checks"

// sessionSetting is the fixture of example "a session setting" of settings/effective.
const sessionSetting = "settings/a-session-setting.yaml"

// settings/effective, reads the default: no writer answers; the element reads the default, not provided: off, 5 min, and says it.
func TestContractSettingsReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	v, err := h.Port().Read(SettingsName)
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	if m := ReadMode(v); m.On || m.Quiet != DefaultQuiet || !strings.Contains(m.Note, "not checked: settings/effective is missing") {
		t.Fatalf("on the default: %+v; want off, 5 min, and the note that nobody wrote the settings", m)
	}
	h.Done()
}

// settings/effective, reads example "a session setting" (MSG1 Expects): a session value of another key leaves the
// mode at its defaults.
func TestContractSettingsReadsTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Given(SettingsName, sessionSetting)
	v, err := h.Port().Read(SettingsName)
	if err != nil {
		t.Fatal(err)
	}
	if m := ReadMode(v); m.On || m.Quiet != DefaultQuiet || m.Note != "" {
		t.Fatalf("on the example: %+v", m)
	}
	kit.Expects(t, func(m msg.Message) error {
		ReadMode(sio.Value{Name: SettingsName, Messages: []msg.Message{m}, Provided: true})
		return nil
	}, sessionSetting, "key", "value", "source")
	h.Done()
}

// settings/effective: the example with v: 2 is refused with Q5.
func TestContractSettingsRefusesNewer(t *testing.T) {
	kit.Refused(t, msg.DecodeInto(kit.Newer(t, sessionSetting), &msg.Settings{}))
}

// signal is a programs door whose Detach fails and says so on a channel.
type signal struct {
	failing
	c chan []string
}

func (s signal) Detach(args []string) error {
	s.c <- args
	return s.failing.Detach(args)
}

// Start: on its port as the instance checks, the element looks at each clock/minute with the settings it reads there.
func TestBackgroundStartOnTheHub(t *testing.T) {
	x, tree, p, c := goWorld(t)
	tried := make(chan []string, 4)
	x.Programs = signal{failing{p}, tried}
	reported := make(chan []api.Finding, 4)
	h := fakehub.New(t, instance)
	h.GivenMessages(SettingsName, settingsOf(BackgroundKey, "on", "project").Messages...)
	stop, err := NewBackground(x).Start(h.Port(), func(fs []api.Finding) { reported <- fs })
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"C changed.\") }\n"))
	h.GivenMessages(MinuteName, clock.Message(c.Now()))
	c.Advance(5 * time.Minute)
	h.GivenMessages(MinuteName, clock.Message(c.Now()))
	select {
	case args := <-tried:
		if len(args) != 2 || args[1] != "b/b_test.go::TestB" {
			t.Fatalf("Detach %v", args)
		}
	case <-time.After(5 * time.Second): // a guard only: the watch answers at once
		t.Fatal("no start after 5 quiet minutes")
	}
	if fs := <-reported; len(fs) != 1 || fs[0].Rule != BackgroundRule {
		t.Fatalf("reported %+v", fs)
	}
}

// minuteExample is the fixture of example "09:12" of clock/minute.
const minuteExample = "state/09-12.yaml"

// clock/minute, reads the default: no writer answers; the element reads the default, not provided, and a look on it
// does not fail.
func TestContractMinuteReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	v, err := h.Port().Read(MinuteName)
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	x, _, _, _ := goWorld(t)
	if ids, fs := NewBackground(x).Minute(on); len(ids) != 0 || len(fs) != 0 {
		t.Fatalf("a look with no change: %v %+v", ids, fs)
	}
	h.Done()
}

// clock/minute, reads example "09:12" (MSG1 Expects): the element takes each write as a turn of the minute and relies
// on no field of it.
func TestContractMinuteReadsTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	x, _, _, _ := goWorld(t)
	looked := make(chan struct{}, 4)
	stop, err := h.Port().Watch(MinuteName, func(sio.Value) { looked <- struct{}{} })
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	stopBG, err := NewBackground(x).Start(h.Port(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stopBG()
	h.Given(MinuteName, minuteExample)
	select {
	case <-looked:
	case <-time.After(5 * time.Second): // a guard only
		t.Fatal("the write of the example reached no watcher")
	}
	kit.Expects(t, func(msg.Message) error { return nil }, minuteExample)
	h.Done()
}

// clock/minute: the example with v: 2 is refused with Q5.
func TestContractMinuteRefusesNewer(t *testing.T) {
	kit.Refused(t, msg.DecodeInto(kit.Newer(t, minuteExample), &msg.State{}))
}
