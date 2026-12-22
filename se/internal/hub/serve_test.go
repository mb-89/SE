package hub

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
)

// served runs Serve in this process with d in the folder dir, and gives its machine, its done channel and its end.
func served(t *testing.T, dir string, idle time.Duration, d Doors, parts ...Part) (Real, chan struct{}, chan error) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	done, end := make(chan struct{}), make(chan error, 1)
	r := Real{Dir: dir, Doors: d}
	go func() { end <- Serve(dir, idle, done, d, "", parts...) }()
	if err := waitFor(func() bool { _, err := r.Standing(); return err == nil }); err != nil {
		t.Fatalf("the hub does not stand: %v", err)
	}
	return r, done, end
}

func ended(t *testing.T, end chan error) error {
	t.Helper()
	select {
	case err := <-end:
		return err
	case <-time.After(10 * time.Second): // a hang guard only
		t.Fatal("the hub does not end")
		return nil
	}
}

// The values of a project come over each time a new build takes over, also when nobody used the project in between.
func TestRealValuesComeOverTwice(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	d := realDoors()
	d.Left = &Left{}
	var build atomic.Value
	build.Store("1")
	d.Program = func() string { return build.Load().(string) }
	r, _, end := served(t, dir, 200*time.Millisecond, d)
	b, err := Open(r, d.Clock, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if err := portOf(t, b, "clock").Write(clock.Name, clock.Message(d.Clock.Now())); err != nil {
		t.Fatal(err)
	}
	for _, next := range []string{"2", "3"} {
		build.Store(next)
		if err := ended(t, end); !errors.Is(err, ErrReplaced) {
			t.Fatalf("the hub ended with %v; want a handover", err)
		}
		_, _, end = served(t, dir, 200*time.Millisecond, d)
	}
	if v, err := portOf(t, b, "checks").Read(clock.Name); err != nil || !v.Provided {
		t.Errorf("after two handovers: %+v %v; want the value of the first hub", v, err)
	}
	b.Close()
	_ = ended(t, end)
}

// A hub that comes after a crash does not know the open sessions, so it holds on as if one were open.
func TestRealAHubAfterACrashHoldsOn(t *testing.T) {
	for why, holds := range map[string]bool{"": false, "it crashed": true} {
		d := realDoors()
		d.Env = map[string]string{WhyEnv: why}
		_, done, end := served(t, filepath.Join(t.TempDir(), "run"), 200*time.Millisecond, d)
		select {
		case <-end:
			if holds {
				t.Error("the hub after a crash ended idle")
			}
		case <-time.After(time.Second):
			if !holds {
				t.Error("an idle hub with no session holds on")
			}
		}
		close(done)
	}
}

// A part that was stuck and came back is no reason to end the hub: its finding becomes a warning. The first look
// finds the tries of this minute used up; without a new look, the hub would end once they are free.
func TestRealAPartThatCameBackIsLeftAlone(t *testing.T) {
	d := realDoors()
	free := strconv.FormatInt(time.Now().Add(5*time.Second-faultWindow).Unix(), 10)
	d.Env = map[string]string{againEnv: free + "," + free + "," + free}
	bus := make(chan sio.Hub, 1)
	_, done, end := served(t, filepath.Join(t.TempDir(), "run"), 10*time.Second, d, func(h Host) (func(), error) {
		hb, _ := h.Workspace("/w/a")
		bus <- hb
		return func() {}, nil
	})
	hb := <-bus
	port := func(instance string) sio.HubPort {
		p, err := hb.Port(instance)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if _, err := port("process").Answer("guard/check", func(msg.Message) ([]msg.Message, error) {
		time.Sleep(3500 * time.Millisecond) // the guard is stuck after 3 s
		return nil, errors.New("late")
	}); err != nil {
		t.Fatal(err)
	}
	_, _ = port("agent").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
	stuckAs := func(severity string) func() bool {
		return func() bool {
			v, err := port("work").Read("findings/*")
			return err == nil && len(v.Messages) == 1 && v.Messages[0].(*msg.Finding).Severity == severity
		}
	}
	for _, severity := range []string{"critical", "warning"} {
		if err := waitFor(stuckAs(severity)); err != nil {
			t.Errorf("no %s finding of the stuck part", severity)
		}
	}
	select {
	case err := <-end:
		t.Errorf("the hub ended with %v; want it to go on", err)
	case <-time.After(4 * time.Second):
		close(done)
	}
}
