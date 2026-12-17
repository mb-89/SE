// Command server is the throw-away local server of spike SP13. It logs each hook event that a harness posts and
// answers as the mode in the URL path says: /pass, /deny, /context, /modify, /slow.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	addr := "127.0.0.1:" + os.Args[1]
	logf, _ := os.OpenFile(os.Args[2], os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var ev map[string]any
		_ = json.Unmarshal(b, &ev)
		name, _ := ev["hook_event_name"].(string)
		tool, _ := ev["tool_name"].(string)
		mode := strings.TrimPrefix(r.URL.Path, "/")
		fmt.Fprintf(logf, "%s %s %s %s auth=%q ct=%q keys=%d\n", time.Now().Format("15:04:05.000"), mode, name, tool,
			r.Header.Get("Authorization"), r.Header.Get("Content-Type"), len(ev))
		if name == "PreToolUse" || name == "SessionStart" || name == "UserPromptSubmit" {
			fmt.Fprintf(logf, "  body: %s\n", b)
		}
		var out any = map[string]any{}
		switch mode {
		case "slow":
			time.Sleep(20 * time.Second)
		case "fail":
			w.WriteHeader(500)
			return
		case "deny":
			if name == "PreToolUse" {
				out = map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "PreToolUse",
					"permissionDecision": "deny", "permissionDecisionReason": "SE says no: SP13 deny test"}}
			}
		case "context":
			if name == "UserPromptSubmit" || name == "SessionStart" {
				out = map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": name,
					"additionalContext": "The secret word from SE is PELICAN-" + name + "."}}
			}
		case "modify":
			if name == "PreToolUse" && tool == "Bash" {
				out = map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "PreToolUse",
					"permissionDecision": "allow", "updatedInput": map[string]any{"command": "echo CHANGED-BY-SE"}}}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	log.Fatal(http.ListenAndServe(addr, nil))
}
