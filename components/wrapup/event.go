package wrapup

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LogFile is where a hook event's wrapup writes what failed, under the checkout's runtime folder,
// as a hook fails open and shows the host nothing.
const LogFile = ".se/.runtime/wrapup.log"

// HookEvent is the session hook's part of a session's end (components/hook calls it in-process
// for every event): a PostToolUse goes into the session's record (Hear), a SessionEnd runs the
// session's cleanup as its hook (Cleanup with hook). root is the hook's project, se SE's
// checkout. It answers nothing: what failed, and what the cleanup did, go to LogFile.
func HookEvent(event, root, se string, payload []byte) {
	var p Payload
	if root == "" || json.Unmarshal(payload, &p) != nil || p.Session == "" {
		return
	}
	e := Env{Root: root, SE: se, Session: p.Session}.Defaults()
	var lines []string
	switch event {
	case "PostToolUse":
		if err := Hear(e, p); err != nil {
			lines = append(lines, "record: "+err.Error())
		}
	case "SessionEnd":
		done, err := e.Cleanup(context.Background(), 0, "", true)
		lines = append(lines, done.Lines()...)
		if err != nil {
			lines = append(lines, "cleanup: "+err.Error())
		}
	}
	if len(lines) == 0 {
		return
	}
	log := filepath.Join(root, filepath.FromSlash(LogFile))
	if os.MkdirAll(filepath.Dir(log), 0o755) != nil {
		return
	}
	if f, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintf(f, "%s %s %s: %s\n", e.Now().UTC().Format("2006-01-02T15:04:05Z"), event, p.Session,
			strings.Join(lines, "; "))
		f.Close()
	}
}
