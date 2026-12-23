// Package route is the way of every command of SE through the hub (MOD2). The program se is a Caller: it sends its words, its
// folder and its environment as shell/run, writes what comes back, and gives its standard input when the command asks for it.
// The module host runs the command (Runs), beside the parts of the modules, so what a command needs loads once for all.
package route

import (
	"encoding/base64"
	"time"

	"se/internal/msg"
)

// Name is the request that runs a command.
const Name = "shell/run"

const (
	// Hold is how long a step waits for something to say. It is short enough that a step ends before its caller gives up.
	Hold = 10 * time.Second
	// Limit is how long the caller waits for one step.
	Limit = 40 * time.Second
	// away is how long a command goes on when nobody asks for its next step: the caller was killed, or the machine slept.
	away = 2 * time.Minute
	// piece is the most that one step carries of one stream; a command that writes faster waits for its caller.
	piece = 1 << 20
	// Cut is the exit code of a command that the caller ended, as a shell gives it for Ctrl-C.
	Cut = 130
)

// What a step needs of the caller.
const (
	needsInput   = "input"
	needsProgram = "program"
)

// ask gives the ask with args.
func ask(args map[string]any) *msg.Request {
	return &msg.Request{Kind: Name, Actor: "person", Args: args}
}

func pack(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

func unpack(s string) []byte { b, _ := base64.StdEncoding.DecodeString(s); return b }
