package harness

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"

	"se/internal/io/localdoor"
)

// Unanswered counts the tool calls in the transcript at path that ran with no answer of SE's hook, or with the word of
// the hub that nobody checked them, from the offset from on, and gives the files of the edits whose end SE did not hear of, each once; next is the offset of the next
// read. Claude Code lets a call through when an HTTP hook gives no answer, and writes that to the transcript. SE is then
// not running, so only this record can tell it later. A line that is not complete waits for the next read.
func Unanswered(path string, from int64) (n int, edited []string, next int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, nil, from, err
	}
	defer f.Close()
	// each gives fn every whole line from an offset on, one at a time: the transcript of a long session is larger than what this program needs.
	each := func(from int64, fn func(l []byte)) (next int64, err error) {
		if _, err := f.Seek(from, io.SeekStart); err != nil {
			return from, err
		}
		var l []byte
		for r := bufio.NewReaderSize(f, 1<<16); ; {
			part, err := r.ReadSlice('\n')
			l = append(l, part...)
			switch {
			case errors.Is(err, bufio.ErrBufferFull):
				continue
			case errors.Is(err, io.EOF):
				return from, nil
			case err != nil:
				return from, err
			}
			fn(l)
			from, l = from+int64(len(l)), l[:0]
		}
	}
	calls := map[string]bool{} // the edits whose end SE did not hear of
	next, err = each(from, func(l []byte) {
		if !bytes.Contains(l, []byte(`"hook_`)) {
			return
		}
		switch event, call := unanswered(l); event {
		case "PreToolUse":
			n++
		case "PostToolUse":
			calls[call] = true
		}
	})
	if err != nil {
		return 0, nil, from, err
	}
	if len(calls) == 0 {
		return n, nil, next, nil
	}
	if _, err := each(0, func(l []byte) { // a call can stand before the last read, and its hook after it
		for call, file := range edits(l) {
			if calls[call] && !slices.Contains(edited, file) {
				edited = append(edited, file)
			}
		}
	}); err != nil {
		return 0, nil, from, err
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
		missed = strings.Contains(a.Stdout, localdoor.Nobody)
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
