package part

import (
	"testing"

	sio "se/internal/io"
	"se/internal/io/doorset"
)

// CK3.3 C-2: the checks part starts the element only in an SE project (se.yaml at the top).
func TestChecksPartOnlyInAProject(t *testing.T) {
	var started []string
	start := Checker(func(top string) (doorset.IO, bool) { return doorset.IO{}, top == "/work/se-project" },
		func(top string, x doorset.IO, h sio.Hub) func() { started = append(started, top); return func() {} })
	start("/work/foreign", nil)()
	start("/work/se-project", nil)()
	if len(started) != 1 || started[0] != "/work/se-project" {
		t.Errorf("started in %v; want only /work/se-project", started)
	}
}
