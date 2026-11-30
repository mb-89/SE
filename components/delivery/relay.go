// se:template se/go-package 1.0.0

package delivery

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"se/components/start"
)

// kern's GitHub relay, as scripts/se_relay.py reads it: where kern serves the checkout with its
// GitHub component on the relay backend, every GitHub tool answer the session receives lands in
// kern's snapshot names (`github/<family>/<owner>.<repo>.<number>`) with the time it was read, and a
// command reads a snapshot as it reads a file the session saved; where none stands, or the one
// standing is older than relayMaxAge, the refusal names the tool call to run. Where kern does not
// serve the checkout, runs its GitHub component on another backend, or SE_KERN is off, there is no
// relay and the command keeps its file-based hand-off.

// relayMaxAge is the oldest snapshot a command reads (se_relay.py MAX_AGE_SECONDS).
const relayMaxAge = 600 * time.Second

// relayFamilies are the snapshot families and the GitHub tool call that reads each: its tool,
// method and number key (se_relay.py FAMILIES).
var relayFamilies = map[string][3]string{
	"issues":   {"issue_read", "get", "issue_number"},
	"pulls":    {"pull_request_read", "get", "pullNumber"},
	"comments": {"issue_read", "get_comments", "issue_number"},
	"checks":   {"pull_request_read", "get_check_runs", "pullNumber"},
}

// Relay is kern's GitHub relay for one checkout: AnswerFile writes the snapshot of one read, the
// GitHub tool's answer unchanged, to the file it answers, or refuses naming the tool call to run.
type Relay interface {
	AnswerFile(family, owner, repo string, number int, what string) (string, error)
}

// relayFor is kern's relay for root, nil where kern does not serve it with the relay backend; a
// test sets it.
var relayFor = func(ctx context.Context, root string) Relay {
	if strings.EqualFold(os.Getenv("SE_KERN"), "off") {
		return nil
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil
	}
	served := kernRoot(abs)
	if served == "" {
		return nil
	}
	if backend, _ := start.CoreNames(ctx, served, []string{"github/backend"})["github/backend"].(string); backend != "relay" {
		return nil
	}
	return coreRelay{ctx: ctx, root: root, served: served, now: time.Now}
}

// kernRoot is the checkout kern serves for dir: the nearest folder up that holds .git
// (se_components.py `kern_root`).
func kernRoot(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
}

// coreRelay is the relay of the core that serves a checkout.
type coreRelay struct {
	ctx          context.Context
	root, served string
	now          func() time.Time
}

// relayKey is a snapshot's key: <owner>.<repo>.<number> in lower case (kern's github.Key).
func relayKey(owner, repo string, number int) string {
	return fmt.Sprintf("%s.%s.%d", strings.ToLower(owner), strings.ToLower(repo), number)
}

// toolCall is the GitHub tool call that reads a family's snapshot, as the session runs it.
func toolCall(family, owner, repo string, number int) string {
	f := relayFamilies[family]
	input := map[string]any{"method": f[1], "owner": owner, "repo": repo, f[2]: number}
	keys := []string{f[2], "method", "owner", "repo"}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		value, _ := json.Marshal(input[k])
		parts[i] = fmt.Sprintf("%q: %s", k, value)
	}
	return f[0] + " {" + strings.Join(parts, ", ") + "}"
}

func (r coreRelay) AnswerFile(family, owner, repo string, number int, what string) (string, error) {
	name := "github/" + family + "/" + relayKey(owner, repo, number)
	found, _ := start.CoreNames(r.ctx, r.served, []string{name})[name].(map[string]any)
	call := toolCall(family, owner, repo, number)
	data, has := found["data"]
	if !has {
		return "", refuse("kern's relay holds no %s of %s/%s#%d: read it with the GitHub tool %s, then run this command again (its answer reaches kern through the PostToolUse hook)",
			what, owner, repo, number, call)
	}
	readAt, _ := found["read"].(string)
	read, err := time.Parse(time.RFC3339Nano, readAt)
	if err != nil || r.now().Sub(read) > relayMaxAge {
		return "", refuse("kern's relay holds the %s of %s/%s#%d as read %s, over %d minutes ago: read it again with the GitHub tool %s, then run this command again",
			what, owner, repo, number, pyStr(found["read"]), int(relayMaxAge/time.Minute), call)
	}
	path := filepath.Join(r.root, ".se", ".runtime", "relay", family+"-"+relayKey(owner, repo, number)+".json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", " ")
	if err := encoder.Encode(data); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, b.Bytes(), 0o644)
}
