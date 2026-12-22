package harness

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
)

// Unanswered counts the tool calls in the transcript at path that ran with no answer of SE's hook, from the offset
// from on; next is the offset of the next read. Claude Code lets a call through when an HTTP hook gives no answer, and
// writes that to the transcript: a refused connection as hook_non_blocking_error, a timeout as hook_cancelled. SE is
// then not running, so only this record can tell it later. A line that is not complete waits for the next read.
func Unanswered(path string, from int64) (n int, next int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, from, err
	}
	defer f.Close()
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return 0, from, err
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return 0, from, err
	}
	b = b[:bytes.LastIndexByte(b, '\n')+1]
	for l := range bytes.Lines(b) {
		if bytes.Contains(l, []byte(`"hook_`)) && unanswered(l) {
			n++
		}
	}
	return n, from + int64(len(b)), nil
}

// unanswered says whether the transcript line records a PreToolUse call that SE's local door did not answer.
func unanswered(l []byte) bool {
	var e struct {
		Attachment struct {
			Type, HookEvent, Stderr, Command string
			TimedOut                         bool
		}
	}
	if json.Unmarshal(l, &e) != nil || e.Attachment.HookEvent != "PreToolUse" {
		return false
	}
	switch a := e.Attachment; a.Type {
	case "hook_non_blocking_error": // the record names the address only in the error
		return strings.Contains(a.Stderr, "ECONN") && strings.Contains(a.Stderr, "127.0.0.1:")
	case "hook_cancelled":
		return a.TimedOut && strings.HasSuffix(a.Command, "/hook/claude")
	}
	return false
}
