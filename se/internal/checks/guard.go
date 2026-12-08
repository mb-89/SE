package checks

import (
	"encoding/json"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
)

// Guard answers a tool call before it runs (C29). Built so far: a push that skips the landing checks is refused
// (A8). Every other call is not built yet.
func Guard(ev sio.Event) cli.Answer {
	var in struct {
		Command string `json:"command"`
	}
	if ev.Name == "Bash" && json.Unmarshal([]byte(ev.Args), &in) == nil {
		w := strings.Fields(in.Command)
		if slices.Contains(w, "git") && slices.Contains(w, "push") && slices.Contains(w, "--no-verify") {
			return cli.Refuse("--no-verify skips the landing checks (A8)", "se land")
		}
	}
	return cli.Stub
}
