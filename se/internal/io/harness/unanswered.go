package harness

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"slices"
	"strings"
)

// Unanswered counts the tool calls in the transcript at path that ran with no answer of SE's hook, from the offset
// from on, and gives the files of the edits whose end SE did not hear of, each once; next is the offset of the next read. Claude Code lets a call through when an HTTP hook gives no answer, and
// writes that to the transcript: a refused connection as hook_non_blocking_error, a timeout as hook_cancelled. SE is
// then not running, so only this record can tell it later. A line that is not complete waits for the next read.
func Unanswered(path string, from int64) (n int, edited []string, next int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, nil, from, err
	}
	defer f.Close()
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return 0, nil, from, err
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return 0, nil, from, err
	}
	b = b[:bytes.LastIndexByte(b, '\n')+1]
	for l := range bytes.Lines(b) {
		if !bytes.Contains(l, []byte(`"hook_`)) {
			continue
		}
		switch event, call := unanswered(l); event {
		case "PreToolUse":
			n++
		case "PostToolUse":
			if p := editedBy(b, call); p != "" && !slices.Contains(edited, p) {
				edited = append(edited, p)
			}
		}
	}
	return n, edited, from + int64(len(b)), nil
}

// unanswered gives the event and the tool call of a hook that SE's local door did not answer; none when the transcript
// line records no such hook.
func unanswered(l []byte) (event, call string) {
	var e struct {
		Attachment struct {
			Type, HookEvent, Stderr, Command, ToolUseID string
			TimedOut                                    bool
		}
	}
	if json.Unmarshal(l, &e) != nil {
		return "", ""
	}
	a, missed := e.Attachment, false
	switch a.Type {
	case "hook_non_blocking_error": // the record names the address only in the error
		missed = strings.Contains(a.Stderr, "ECONN") && strings.Contains(a.Stderr, "127.0.0.1:")
	case "hook_cancelled":
		missed = a.TimedOut && strings.HasSuffix(a.Command, "/hook/claude")
	}
	if !missed {
		return "", ""
	}
	return a.HookEvent, a.ToolUseID
}

// editedBy gives the file that the tool call changed, as the lines b of its transcript say; "" for a call of no file.
func editedBy(b []byte, call string) string {
	for l := range bytes.Lines(b) {
		if !bytes.Contains(l, []byte(call)) || !bytes.Contains(l, []byte(`"tool_use"`)) {
			continue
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
		for _, c := range e.Message.Content {
			if c.Type == "tool_use" && c.ID == call {
				return c.Input.File
			}
		}
	}
	return ""
}
