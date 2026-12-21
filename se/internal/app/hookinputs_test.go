package app

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/msg"
)

// hookInputs are the inputs of the hooks that run around each tool call: the only values of the hub that a hook may
// read. Each entry says why the hook needs it. The cost of a hook is paid on every tool call, so a value that grows
// with the project is not an input of a hook: its owner computes it once, and the hook sends the owner its change.
func hookInputs() map[string]string {
	return map[string]string{
		checks.FaultsName: "SE's own open faults: the hook closes the fault that is gone, and the log names its gap",
	}
}

// readsHub is a hub that notes the name of each value its ports read.
type readsHub struct {
	sio.Hub
	mu    sync.Mutex
	names map[string]int
}

func (h *readsHub) Port(instance string) (sio.HubPort, error) {
	p, err := h.Hub.Port(instance)
	if p == nil || err != nil {
		return p, err
	}
	return readsPort{p, h}, nil
}

type readsPort struct {
	sio.HubPort
	h *readsHub
}

func (p readsPort) Read(name string, groups ...string) (sio.Value, error) {
	p.h.note(name)
	return p.HubPort.Read(name, groups...)
}

func (p readsPort) Change(name string, groups []string, fn func([]msg.Message) ([]msg.Message, error)) error {
	p.h.note(name)
	return p.HubPort.Change(name, groups, fn)
}

func (h *readsHub) note(name string) {
	h.mu.Lock()
	h.names[name]++
	h.mu.Unlock()
}

// A hook reads its declared inputs only (hookInputs). Before this test, each pre-tool hook read every open finding of
// the project once per line of the op log: 15 s of a processor in SE's own repository.
func TestAHookReadsItsInputsOnly(t *testing.T) {
	for _, c := range []struct{ event, tool, input string }{
		{"PreToolUse", "Bash", `{"command": "for i in 1 2; do ls; done"}`},    // a line the guard cannot read: it logs
		{"PreToolUse", "Bash", `{"command": "git push --force origin main"}`}, // a line it refuses
		{"PreToolUse", "Write", `{"file_path": "docs/a.md", "content": "x"}`}, // a write
		{"PreToolUse", "SomeTool", `{}`},                                      // a tool it does not know
		{"PostToolUse", "Bash", `{"command": "ls"}`},                          // after a command
	} {
		x, _ := world(t, true)
		h := &readsHub{Hub: x.Hub, names: map[string]int{}}
		x.Hub = h
		ev, _ := json.Marshal(map[string]any{"hook_event_name": c.event, "session_id": "s", "tool_name": c.tool,
			"tool_input": json.RawMessage(c.input)})
		run(x, string(ev), "hook", c.event)
		for _, name := range slices.Sorted(maps.Keys(h.names)) {
			if _, ok := hookInputs()[name]; !ok {
				t.Errorf("%s of %s %s reads %s %d times; a hook reads %s only: send the owner of %s the change instead",
					c.event, c.tool, c.input, name, h.names[name],
					strings.Join(slices.Sorted(maps.Keys(hookInputs())), ", "), name)
			}
		}
	}
}
