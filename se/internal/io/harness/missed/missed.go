// Package missed reads from the transcript of a chat which tool calls the hook of SE did not hear of.
package missed

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"slices"
	"strings"

	"se/internal/io/localdoor/talk"
)

// Read counts the tool calls in the transcript at path that ran with no answer of SE's hook, or with the word of
// the hub that nobody checked them, from the offset from on, and gives the files of the edits whose end SE did not hear of, each once; next is the offset of the next
// read. Claude Code lets a call through when an HTTP hook gives no answer, and writes that to the transcript. SE is then
// not running, so only this record can tell it later. A line that is not complete waits for the next read.
func Read(path string, from int64) (n int, edited []string, next int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, nil, from, err
	}
	defer f.Close()
	read := func(from int64) ([]byte, error) {
		if _, err := f.Seek(from, io.SeekStart); err != nil {
			return nil, err
		}
		b, err := io.ReadAll(f)
		return b[:bytes.LastIndexByte(b, '\n')+1], err
	}
	b, err := read(from)
	if err != nil {
		return 0, nil, from, err
	}
	next = from + int64(len(b))
	calls := map[string]bool{} // the edits whose end SE did not hear of
	for l := range bytes.Lines(b) {
		if !bytes.Contains(l, []byte(`"hook_`)) {
			continue
		}
		switch event, call := unanswered(l); event {
		case "PreToolUse":
			n++
		case "PostToolUse":
			calls[call] = true
		}
	}
	if len(calls) == 0 {
		return n, nil, next, nil
	}
	if from > 0 { // a call can stand before the last read, and its hook after it
		if b, err = read(0); err != nil {
			return 0, nil, from, err
		}
	}
	for l := range bytes.Lines(b) {
		for call, file := range edits(l) {
			if calls[call] && !slices.Contains(edited, file) {
				edited = append(edited, file)
			}
		}
	}
	return n, edited, next, nil
}

// unanswered gives the event and the tool call of a hook that SE's local door did not answer; none when the transcript
// line records no such hook. Each record of Claude Code names what failed in its own way.
func unanswered(l []byte) (event, call string) {
	var e struct {
		Attachment struct {
			Type, HookEvent, Stdout, Stderr, Command, ToolUseID string
			ExitCode                                            int
			TimedOut                                            bool
		}
	}
	if json.Unmarshal(l, &e) != nil {
		return "", ""
	}
	a, missed := e.Attachment, false
	switch a.Type {
	case "hook_non_blocking_error":
		switch said := a.Stderr; {
		case strings.HasPrefix(said, "HTTP "): // the door refused it: "HTTP 413 from <URL>"
			missed = strings.HasSuffix(said, ourRoute)
		case strings.HasPrefix(said, "connect "):
			missed = strings.Contains(said, "127.0.0.1:")
		case a.ExitCode == 0: // the hub ended while it held the call. No address: one of another HTTP hook counts too
			missed = said == "socket hang up" || strings.HasPrefix(said, "read E") || strings.HasPrefix(said, "write E")
		}
	case "hook_success":
		missed = strings.Contains(a.Stdout, talk.Nobody)
	case "hook_cancelled":
		missed = a.TimedOut && strings.HasSuffix(a.Command, ourRoute)
	}
	if !missed {
		return "", ""
	}
	return a.HookEvent, a.ToolUseID
}

// ourRoute ends the URL of SE's hooks.
const ourRoute = "/hook/claude"

// edits gives the files that the tool calls of the transcript line l change, by the call.
func edits(l []byte) map[string]string {
	if !bytes.Contains(l, []byte(`"tool_use"`)) {
		return nil
	}
	var e struct {
		Message struct {
			Content []struct {
				Type, ID string
				Input    struct {
					File string `json:"file_path"`
				}
			}
		}
	}
	_ = json.Unmarshal(l, &e) // a line of another form names no file
	out := map[string]string{}
	for _, c := range e.Message.Content {
		if c.Type == "tool_use" && c.Input.File != "" {
			out[c.ID] = c.Input.File
		}
	}
	return out
}
