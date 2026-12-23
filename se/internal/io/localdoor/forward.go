package localdoor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
)

// The thin hook forwarder (AB1.5 H10, DEC-U84): it posts a hook event as it is to the local door and gives the
// daemon's answer. It holds no rule, no contract and no hub client. With no answer it gives nothing: the call
// passes. A SessionStart with no answer starts the hub (H11), unless SE's hub is off (SE_HUB_OFF=1, HUB1.3). A
// SessionStart that still has no answer tells the agent so (PS3.7). Where no daemon can come, a program of its own
// answers the start (Direct).

// Wait is how long the harness waits for the answer to a hook event. A call or a prompt of the agent waits for SE no
// longer than 2 s (H10). The hooks of a session's end share 1.5 s. An event that is rare, or whose answer the agent
// needs, has the time that git and the checks need on a slow machine. For an edit and a compaction it is shorter, as the
// harness waits all of it for a hub that hangs: their work goes on after it, and the next start waits for that. A typed
// command is rare too, and the person waits for its answer: /se:new makes a repository, with nine starts of git.
func Wait(event string) time.Duration {
	switch event {
	case "SessionStart":
		return 30 * time.Second
	case "PostToolUse":
		return 12 * time.Second
	case "PreCompact", "UserPromptExpansion":
		return 10 * time.Second
	case "SessionEnd":
		return time.Second
	}
	return HookWait
}

// World is what the forwarder needs of the machine.
type World struct {
	Harness    string
	Env        map[string]string
	GOOS, Home string
	Read       func(path string) ([]byte, error)
	Post       func(url string, hdr http.Header, body []byte) ([]byte, error)
	Alive      func(url string) error // nil: the door answers. A SessionStart may wait long, so it asks first
	Spawn      func() error           // starts the hub daemon, detached
	Direct     func(in []byte) string // the answer of a program of its own to the event in
	Shell      func() error           // puts se on the PATH of the agent's shell, as the daemon does at a start; nil: nothing does
	Build      func() string          // the build of SE that starts the session (BuildHeader); nil: the hub is not asked for it
	Clock      sio.Clock
}

// StartWait is how long a SessionStart waits for the hub that it started. Nearly each hub stands by then. On a busy
// machine one takes longer (hub.startWait), but the person waits for this hook: it says NoAnswer, and the hub comes.
const StartWait = 4 * time.Second

// HookWait is how long each other hook waits for a hub that starts.
const HookWait = 2 * time.Second

// pause is the time between two posts of a SessionStart that waits.
const pause = 50 * time.Millisecond

// The headers of a hook that carry the harness's variables (H5 and H10): the role and package of a session that SE
// started, the entry point and the version of Claude Code, and, for a session start, the PATH of the session and the
// file that sets it for the agent's shell. Claude Code's HTTP hooks fill the first two; the forwarder fills all.
const (
	RoleHeader       = "X-SE-Role"
	PackageHeader    = "X-SE-Package"
	EntrypointHeader = "X-SE-Entrypoint"
	AgentHeader      = "X-SE-Agent"
	PathHeader       = "X-SE-Path"
	EnvFileHeader    = "X-SE-Env-File"
)

// BuildHeader carries the build of the se beside the forwarder at a session start, as hub.Build in JSON: a hub of an older
// build makes place before the session begins. No other hook has it: the harness sends those itself.
const BuildHeader = "X-SE-Build"

// Headers maps each header to the variable it carries.
func Headers() map[string]string {
	return map[string]string{RoleHeader: "SE_ROLE", PackageHeader: "SE_PACKAGE", EntrypointHeader: "CLAUDE_CODE_ENTRYPOINT",
		AgentHeader: "AI_AGENT", PathHeader: "PATH", EnvFileHeader: "CLAUDE_ENV_FILE"}
}

// Forward posts the event in and gives what to print: the daemon's answer, or nothing when there is none.
func Forward(w World, in []byte) string {
	answer, err := ask(w, in)
	if err != nil && isStart(in) {
		var slow net.Error
		switch {
		case w.Env["SE_HUB_OFF"] == "1": // on purpose (HUB1.3): no daemon wrote the handover, and none says the state
			return direct(w, in)
		case errors.Is(err, errNoConfig) && w.Env[HubDirEnv] == "": // a daemon would open no door
			return withNotice(direct(w, in), NoDoor)
		case errors.As(err, &slow) && slow.Timeout(): // the hub hangs: another one could not start
		case errors.Is(err, errBusy) || w.Spawn() == nil: // busy: the next hub comes by itself
			// Nothing starts the daemon but this: start it, and give it a moment, so the session's first message
			// still names SE. A failed start passes too: the next SessionStart tries again.
			for end := w.Clock.Now().Add(StartWait); err != nil && w.Clock.Now().Before(end); {
				w.Clock.Sleep(pause)
				answer, err = ask(w, in)
			}
		}
	}
	if err != nil {
		if !isStart(in) {
			return ""
		}
		_ = w.Shell() // the notice names a command of se; with no file for the PATH the person sees that it is missing
		return withNotice("", NoAnswer)
	}
	answer = bytes.TrimSpace(answer)
	if len(answer) == 0 || string(answer) == "{}" {
		return ""
	}
	return string(answer) + "\n"
}

// direct answers a SessionStart with a program of its own. The start after a compaction or a clear reads the handover,
// and no daemon heard the event before it. The project is as it was then, so another program writes the handover first.
func direct(w World, in []byte) string {
	m := map[string]any{}
	if json.Unmarshal(in, &m) == nil && (m["source"] == "compact" || m["source"] == "clear") {
		m["hook_event_name"] = "PreCompact"
		b, _ := json.Marshal(m)
		w.Direct(b)
	}
	return w.Direct(in)
}

// NoAnswer is the notice of a SessionStart that no daemon answers in time (PS3.7): every call passes (DEC-U84) until one
// does. A slow hub can still come, so the notice speaks of now.
const NoAnswer = "SE does not answer yet: until it does, the sentinel checks no tool call; " +
	"remedy: run se status, which starts SE; if it is refused, RUNME setup repair"

// NoDoor is the notice of a SessionStart with no hook.json, which holds the port and the token of the hooks.
const NoDoor = "the hooks of SE reach nothing, for hook.json is missing: the sentinel checks no tool call; remedy: RUNME setup repair"

// withNotice gives the answer out to a SessionStart, a JSON object or a plain text, with the notice for the agent.
func withNotice(out, notice string) string {
	m := map[string]any{}
	if json.Unmarshal([]byte(out), &m) != nil {
		m = map[string]any{"hookSpecificOutput": map[string]any{"additionalContext": out}}
	}
	spec, _ := m["hookSpecificOutput"].(map[string]any)
	context, _ := spec["additionalContext"].(string)
	m["hookSpecificOutput"] = map[string]any{"hookEventName": "SessionStart", "additionalContext": strings.TrimSpace(strings.TrimSpace(context) + "\n" + notice)}
	b, _ := json.Marshal(m)
	return string(b) + "\n"
}

// errNoConfig: there is no hook.json, so no daemon can answer.
var errNoConfig = errors.New("no hook.json")

// ask posts in to the door of hook.json.
func ask(w World, in []byte) ([]byte, error) {
	b, err := w.Read(ConfigPath(w.Env, w.GOOS, w.Home))
	if err != nil {
		return nil, errNoConfig
	}
	c, err := Decode(b)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	h.Set("Authorization", "Bearer "+c.Token)
	h.Set("Content-Type", "application/json")
	for hd, v := range Headers() {
		for k, s := range w.Env {
			if s != "" && (k == v || w.GOOS == "windows" && strings.EqualFold(k, v)) { // Windows writes Path
				h.Set(hd, escape(s))
			}
		}
	}
	url := "http://127.0.0.1:" + strconv.Itoa(c.Port) + "/hook/" + w.Harness
	if isStart(in) {
		if w.Build != nil {
			h.Set(BuildHeader, escape(w.Build()))
		}
		if err := w.Alive(url); err != nil {
			return nil, err
		}
	}
	return w.Post(url, h, in)
}

// escape gives the value of a variable as a header can carry it: a byte that is no plain ASCII, and "%", as %XX.
func escape(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c < ' ' || c > '~' || c == '%' {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// Unescape gives the value that a header of a hook carries. The harness writes a value as it is.
func Unescape(s string) string {
	if v, err := url.PathUnescape(s); err == nil {
		return v
	}
	return s
}

// Event gives the name of the hook event in; "" when it is none.
func Event(in []byte) string {
	var m struct {
		Hook string `json:"hook_event_name"`
	}
	_ = json.Unmarshal(in, &m)
	return m.Hook
}

// isStart says whether in is a SessionStart.
func isStart(in []byte) bool { return Event(in) == "SessionStart" }

// newClient gives the client of the post: to the loopback address only, never through a proxy, at most wait.
func newClient(wait time.Duration) *http.Client {
	return &http.Client{Timeout: wait, Transport: &http.Transport{Proxy: nil,
		DialContext: (&net.Dialer{Timeout: wait}).DialContext}}
}

// errBusy: the hub makes place for a newer build.
var errBusy = errors.New("the hub makes place for another one")

// post is the real post with the client: a reply other than 200 is no answer.
func post(client *http.Client, url string, hdr http.Header, body []byte) ([]byte, error) {
	r, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header = hdr
	res, err := client.Do(r)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusServiceUnavailable {
		return nil, errBusy
	}
	if res.StatusCode != http.StatusOK {
		return nil, errors.New("the door replied " + res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, MaxBody))
}

// aliveWait is how long the door may take to refuse a request that is no post.
const aliveWait = 2 * time.Second

// alive says whether a door answers at url: a hub that hangs still takes the connection.
func alive(url string) error {
	res, err := newClient(aliveWait).Get(url)
	if err != nil {
		return err
	}
	return res.Body.Close()
}

// RealWorld gives the forwarder's world on this machine for the harness, with the environment env, spawn, which
// starts the hub daemon, direct, which runs the hook in a program of its own, and shell, which puts se on the PATH of the
// agent's shell.
func RealWorld(harness string, env map[string]string, spawn func() error, direct func(in []byte) string, shell func() error) World {
	home, _ := os.UserHomeDir()
	return World{Harness: harness, Env: env, GOOS: runtime.GOOS, Home: home, Read: os.ReadFile, Alive: alive, Spawn: spawn, Direct: direct, Shell: shell,
		Post: func(url string, hdr http.Header, body []byte) ([]byte, error) {
			return post(newClient(Wait(Event(body))), url, hdr, body)
		}, Clock: clock.Real{}}
}
