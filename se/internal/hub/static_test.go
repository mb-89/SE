package hub

import (
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/msg"
)

// The bus suite of HUB1.2 (B1 to B10), run with the hub off on a static router (HUB1.3 S-B1 to S-B10).
func TestBusStatic(t *testing.T) {
	busSuite(t, func(t *testing.T) machine {
		return machine{c: clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)), static: NewStatic(clock.Real{})}
	})
}

// S11
func TestOff(t *testing.T) {
	for v, want := range map[string]bool{"1": true, "": false, "0": false, "yes": false} {
		if got := Off(map[string]string{OffEnv: v}); got != want {
			t.Errorf("%s=%q: off %v, want %v", OffEnv, v, got, want)
		}
	}
	if Off(nil) {
		t.Error("no environment switches the hub off")
	}
}

func staticBus(t *testing.T, r *Static, o Options) *Bus {
	t.Helper()
	b, err := OpenStatic(r, clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)), "ws-one", Embedded(), o)
	if err != nil {
		t.Fatalf("OpenStatic: %v", err)
	}
	t.Cleanup(b.Close)
	return b
}

// S12: one router is one process; two routers are two processes.
func TestStaticOneProcess(t *testing.T) {
	r := NewStatic(clock.Real{})
	writer, reader, apart := staticBus(t, r, Options{}), staticBus(t, r, Options{}), staticBus(t, NewStatic(clock.Real{}), Options{})
	if err := portOf(t, writer, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
		t.Fatal(err)
	}
	if v, err := portOf(t, reader, "agent").Read("work/state"); err != nil || !v.Provided {
		t.Errorf("a second bus of the process: %+v %v; want the value, provided", v, err)
	}
	if v, err := portOf(t, apart, "agent").Read("work/state"); err != nil || v.Provided {
		t.Errorf("a bus of another router: %+v %v; want the default", v, err)
	}
}

// S13: a value lives in its writer; a closed writer leaves the default.
func TestStaticCloseDropsValues(t *testing.T) {
	r := NewStatic(clock.Real{})
	writer, reader := staticBus(t, r, Options{}), staticBus(t, r, Options{})
	if err := portOf(t, writer, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	if v, err := portOf(t, reader, "agent").Read("work/state"); err != nil || v.Provided {
		t.Errorf("after the writer closed: %+v %v; want the default, not provided", v, err)
	}
	if err := portOf(t, writer, "work").Write("work/state", one(t, "state/se-status.yaml")); err == nil {
		t.Error("a closed bus writes")
	}
}

// S14: a responder that hangs does not hang the caller.
func TestStaticRequestTimeout(t *testing.T) {
	b := staticBus(t, NewStatic(clock.Real{}), Options{Wait: 20 * time.Millisecond})
	release := make(chan struct{})
	defer close(release)
	stop, err := portOf(t, b, "process").Answer("guard/check", func(msg.Message) ([]msg.Message, error) {
		<-release
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	done := make(chan error, 1)
	go func() {
		_, err := portOf(t, b, "agent").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
		done <- err
	}()
	select {
	case err := <-done:
		refusal(t, err, "guard/check")
	case <-time.After(5 * time.Second):
		t.Fatal("the call hangs with its responder")
	}
}

// S15: a program that a hub-off se starts runs with the hub off too.
func TestStaticChildEnv(t *testing.T) {
	env := staticBus(t, NewStatic(clock.Real{}), Options{}).ChildEnv()
	if env[OffEnv] != "1" || env[WorkspaceEnv] != "ws-one" || env[TokenEnv] != "" || len(env) != 2 {
		t.Errorf("the child env of a static bus: %v", env)
	}
}

// S16: with the hub off, OpenSE starts no hub.
func TestOpenSEOff(t *testing.T) {
	f := NewFake(clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
	top := "/home/p/brake-rig"
	r := NewStatic(clock.Real{})
	b, err := OpenSE(f, f.clock, map[string]string{OffEnv: "1"}, top, Embedded(), Options{Static: r})
	if err != nil {
		t.Fatalf("OpenSE with the hub off: %v", err)
	}
	defer b.Close()
	same, err := OpenSE(nil, f.clock, map[string]string{OffEnv: "1"}, "/home/p/brake-rig", Embedded(), Options{Static: r})
	if err != nil {
		t.Fatal(err)
	}
	defer same.Close()
	if err := portOf(t, b, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
		t.Fatal(err)
	}
	if v, err := portOf(t, same, "agent").Read("work/state"); err != nil || !v.Provided {
		t.Errorf("a second bus of the process with the hub off: %+v %v", v, err)
	}
	if f.Spawns() != 0 || b.Workspace() != Workspace(top) {
		t.Errorf("hub off: %d spawns, workspace %q", f.Spawns(), b.Workspace())
	}
	if env := b.ChildEnv(); env[OffEnv] != "1" {
		t.Errorf("hub off: child env %v", env)
	}
	child, err := OpenSE(nil, f.clock, b.ChildEnv(), "/tmp/worktree", Embedded(), Options{})
	if err != nil || child.Workspace() != Workspace(top) {
		t.Fatalf("a child with the hub off: %v", err)
	}
	child.Close()
}
