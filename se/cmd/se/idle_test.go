package main

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"se/internal/hub/core"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"se/internal/guard/program"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/testkit/hubkit"
)

// idleRoom is what the runtime itself may take in the hour.
const idleRoom = 100

// oneBus is one bus as the hub of a workspace.
type oneBus struct{ b *hub.Bus }

func (h oneBus) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h oneBus) Close()                             {}

// busy says which parts still work in a project that is open while nobody uses them, why, and for how many allocations in an hour at
// most. A part that is not here does nothing at all: no timer, no read, no word on the hub. The list only gets shorter.
func busy() map[string]struct {
	most uint64
	why  string
} {
	return map[string]struct {
		most uint64
		why  string
	}{
		"agent":    {150_000, "the status band looks each minute: for the age of what it shows, and for a project that went"},
		"clock":    {50_000, "it writes the minute, which the checks and the work wait for"},
		"settings": {8_000, "it looks at the settings files each minute, for a system that follows no files"},
		"checks":   {6_000, "it asks again each minute for the item index, which is not here"},
		"learn":    {30_000, "it asks again for the store of the notes, which is not here"},
	}
}

// serves: Q17.f
// A module that is started and that nobody uses does nothing. Each part runs alone in a project that is open, for an hour of a clock that
// jumps from one timer to the next. What wakes in this hour takes memory, and that is counted.
func TestAModuleThatNobodyUsesDoesNothing(t *testing.T) {
	all := func() map[string]module.Part {
		parts := hostParts(core.Build{})
		for n, p := range program.Parts(nil) {
			parts[n+" (guard)"] = p
		}
		return parts
	}
	t.Setenv(sio.HubDirEnv, t.TempDir()) // what SE keeps goes there
	contracts := hubkit.Contracts(t)
	for _, name := range slices.Sorted(maps.Keys(all())) {
		t.Run(name, func(t *testing.T) {
			top := t.TempDir()
			if err := os.WriteFile(filepath.Join(top, "se.yaml"), []byte("project:\n  name: proj\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			for p, text := range map[string]string{"HEAD": "ref: refs/heads/main\n", "config": "", "objects/x": "", "refs/x": ""} {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(top, ".git", p)), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(top, ".git", p), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			env := map[string]string{"HOME": t.TempDir(), sio.HubDirEnv: t.TempDir()}
			synctest.Test(t, func(t *testing.T) {
				b, err := hub.OpenStatic(hub.NewStatic(clock.Real{}), clock.Real{}, "proj-0000abcd", contracts, hub.Options{Wait: time.Second})
				if err != nil {
					t.Fatal(err)
				}
				var stops []func()
				h := module.Host{Workspace: func(string) (sio.Hub, bool) { return oneBus{b}, true }, Touch: func() {}, Finding: func(msg.Finding) {}, Clear: func(string) {},
					Session: func(string, bool) {}, Env: env,
					Each: func(start func(string, sio.Hub) func()) {
						if s := start(top, oneBus{b}); s != nil {
							stops = append(stops, s)
						}
					},
					Last: func(func() (func(), error)) {}, Hand: func(string, []byte, time.Duration) ([]byte, error) { return []byte("{}"), nil }, Take: func(func([]byte) []byte) error { return nil }}
				stop, err := all()[name](h)
				if err != nil {
					t.Fatal(err)
				}
				time.Sleep(10 * time.Minute)
				synctest.Wait()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				time.Sleep(time.Hour)
				synctest.Wait()
				runtime.ReadMemStats(&z)
				got, x := z.Mallocs-a.Mallocs, busy()[name]
				switch {
				case got > x.most+idleRoom:
					t.Errorf("%s works for nobody: %d allocations in an hour; want %d at most. Let it wait for a word of the hub, with no timer", name, got, x.most)
				case x.why != "" && got <= idleRoom:
					t.Errorf("%s is idle now: take it off the list busy", name)
				}
				stop()
				for _, s := range stops {
					s()
				}
				b.Close()
			})
		})
	}
}
