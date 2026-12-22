package bridgehead

import (
	"se/internal/agent/start"
	sio "se/internal/io"
)

// Run is RunAt on h, with fs to read the files of the identity at a session start (AB1.3).
func Run(stdin []byte, env map[string]string, h sio.Hub, fs start.Reader) (int, string, string) {
	return RunAt(stdin, env, Place{Hub: h, Files: fs})
}
