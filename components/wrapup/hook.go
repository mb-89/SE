package wrapup

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Payload is the part of a host's PostToolUse hook JSON the record reads.
type Payload struct {
	Session  string          `json:"session_id"`
	Cwd      string          `json:"cwd"`
	Tool     string          `json:"tool_name"`
	Input    map[string]any  `json:"tool_input"`
	Response json.RawMessage `json:"tool_response"`
}

var (
	issueURL    = regexp.MustCompile(`/issues/(\d+)`)
	pullURL     = regexp.MustCompile(`/pull/(\d+)`)
	numberField = regexp.MustCompile(`"number"\s*:\s*(\d+)`)
	sessionID   = regexp.MustCompile(`session_[A-Za-z0-9]+`)
	landed      = regexp.MustCompile(`(?m)^landed #(\d+): `)
	repoFlag    = regexp.MustCompile(`--repo[ =]["']?([\w.-]+/[\w.-]+)`)
	ghIssue     = regexp.MustCompile(`(?:^|[\s;&|(])gh issue (close|comment|create)\b(?: +(\d+))?`)
	filing      = regexp.MustCompile(`(?:work_tickets\.py|se issues) (file|file-drafts|backlog file)\b`)
	commenting  = regexp.MustCompile(`(?:work_tickets\.py|se issues) (escalate|mark)\b.*--issue[ =](\d+)`)
)

// texts are the string values of a tool's response, a JSON string, object or list at any
// depth (a shell's stdout and stderr, a GitHub tool's text), in order; a response that is no
// JSON is its own text.
func texts(raw json.RawMessage) []string {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return []string{string(raw)}
	}
	var out []string
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case string:
			out = append(out, x)
		case []any:
			for _, item := range x {
				walk(item)
			}
		case map[string]any:
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				walk(x[k])
			}
		}
	}
	walk(v)
	return out
}

// tool is a tool name's last part: `issue_write` of `mcp__github__issue_write` or of
// `github/issue_write`.
func tool(name string) string {
	if i := strings.LastIndex(name, "__"); i >= 0 {
		return name[i+2:]
	}
	if i := strings.LastIndexAny(name, "/"); i >= 0 {
		return name[i+1:]
	}
	return name
}

func text(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func number(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case string:
		i, _ := strconv.Atoi(n)
		return i
	}
	return 0
}

func first(re *regexp.Regexp, s string) int {
	if m := re.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

// Events are what one tool call did that the record keeps: the issues it closed, filed and
// commented on, through a GitHub tool or a shell command (gh, SE's filing commands as `se issues`
// or `work_tickets.py` spells them, an
// integrator's landing report `landed #<n>:`), and the sessions it created.
func Events(p Payload) ([]Event, []string) {
	response := strings.Join(texts(p.Response), "\n")
	repo := text(p.Input["owner"]) + "/" + text(p.Input["repo"])
	if repo == "/" {
		repo = ""
	}
	at := func(did string, n int) []Event {
		if n <= 0 {
			return nil
		}
		return []Event{{Did: did, Ref: Ref{Repo: repo, Number: n}}}
	}
	switch tool(p.Tool) {
	case "issue_write":
		if text(p.Input["method"]) == "create" {
			n := first(numberField, response)
			if n == 0 {
				n = first(issueURL, response)
			}
			return at(Filed, n), nil
		}
		if strings.EqualFold(text(p.Input["state"]), "closed") {
			return at(Closed, number(p.Input["issue_number"])), nil
		}
	case "add_issue_comment":
		return at(Commented, number(p.Input["issue_number"])), nil
	case "create_pull_request":
		return at(Filed, first(pullURL, response)), nil
	case "create_session":
		for _, id := range sessionID.FindAllString(response, -1) {
			if id != "session_id" {
				return nil, []string{id}
			}
		}
		return nil, nil
	case "Bash", "bash", "shell", "powershell":
		return shellEvents(text(p.Input["command"]), response), nil
	}
	return nil, nil
}

func shellEvents(command, response string) []Event {
	repo := ""
	if m := repoFlag.FindStringSubmatch(command); m != nil {
		repo = m[1]
	}
	var out []Event
	add := func(did string, n int) {
		if n > 0 {
			out = append(out, Event{Did: did, Ref: Ref{Repo: repo, Number: n}})
		}
	}
	for _, m := range ghIssue.FindAllStringSubmatch(command, -1) {
		n, _ := strconv.Atoi(m[2])
		switch m[1] {
		case "close":
			add(Closed, n)
		case "comment":
			add(Commented, n)
		case "create":
			add(Filed, first(issueURL, response))
		}
	}
	if filing.MatchString(command) {
		for _, m := range issueURL.FindAllStringSubmatch(response, -1) {
			n, _ := strconv.Atoi(m[1])
			add(Filed, n)
		}
	}
	if m := commenting.FindStringSubmatch(command); m != nil {
		n, _ := strconv.Atoi(m[2])
		add(Commented, n)
	}
	for _, m := range landed.FindAllStringSubmatch(response, -1) {
		n, _ := strconv.Atoi(m[1])
		add(Closed, n)
	}
	return out
}

// Hear records what one PostToolUse payload did in its session's record; a call that did
// nothing the record keeps writes nothing.
func Hear(e Env, p Payload) error {
	events, sessions := Events(p)
	if len(events) == 0 && len(sessions) == 0 {
		return nil
	}
	r, err := e.Load()
	if err != nil {
		return err
	}
	r.Events = append(r.Events, events...)
	r.Sessions = append(r.Sessions, sessions...)
	return e.Save(r)
}
