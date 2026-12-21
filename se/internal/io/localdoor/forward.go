package localdoor

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"time"

	"se/internal/io/clock"
)

// The thin hook forwarder (AB1.5 H10, DEC-U84): it posts a hook event as it is to the local door and gives the
// daemon's answer. It holds no rule, no contract and no hub client. With no answer it gives nothing: the call
// passes. A SessionStart with no answer starts the hub (H11), unless SE's hub is off (SE_HUB_OFF=1, HUB1.3). A
// SessionStart that still has no answer tells the agent that SE is not running (PS3.7).

// wait is how long the forwarder waits for the daemon (H10).
const wait = 2 * time.Second

// World is what the forwarder needs of the machine.
type World struct {
	Harness    string
	Env        map[string]string
	GOOS, Home string
	Read       func(path string) ([]byte, error)
	Post       func(url string, hdr http.Header, body []byte) ([]byte, error)
	Spawn      func() error // starts the hub daemon, detached
	Pause      func()       // waits a little between two tries of a SessionStart
}

// tries is how often a SessionStart is posted again after the hub was started: the daemon needs a moment before
// its door listens (pause each time, 1.5 s in all).
const Tries = 30

// headers maps each header the daemon reads to the variable it carries (bridgehead's RoleHeader and the others).
func headers() map[string]string {
	return map[string]string{"X-SE-Role": "SE_ROLE", "X-SE-Package": "SE_PACKAGE", "X-SE-Entrypoint": "CLAUDE_CODE_ENTRYPOINT"}
}

// Forward posts the event in and gives what to print: the daemon's answer, or nothing when there is none.
func Forward(w World, in []byte) string {
	answer, err := ask(w, in)
	if err != nil && isStart(in) && !errors.Is(err, errNoConfig) && w.Env["SE_HUB_OFF"] != "1" {
		// Nothing starts the daemon but this: start it, and give it a moment, so the session's first message
		// still names SE. A failed start passes too: the next SessionStart tries again.
		if w.Spawn() == nil {
			for range Tries {
				w.Pause()
				if answer, err = ask(w, in); err == nil {
					break
				}
			}
		}
	}
	if err != nil {
		// SE is installed, but no daemon answers: say so once. With the hub off on purpose (HUB1.3) it says nothing.
		if isStart(in) && !errors.Is(err, errNoConfig) && w.Env["SE_HUB_OFF"] != "1" {
			b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]string{
				"hookEventName": "SessionStart", "additionalContext": NotRunning}})
			return string(b) + "\n"
		}
		return ""
	}
	answer = bytes.TrimSpace(answer)
	if len(answer) == 0 || string(answer) == "{}" {
		return ""
	}
	return string(answer) + "\n"
}

// NotRunning is the notice of a SessionStart that no daemon answers (PS3.7): every call passes (DEC-U84).
const NotRunning = "SE is not running: the sentinel does not check tool calls in this session; remedy: RUNME setup repair"

// errNoConfig: there is no hook.json, so no daemon can answer: SE is not installed for a harness.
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
	for hd, v := range headers() {
		if s := w.Env[v]; s != "" {
			h.Set(hd, s)
		}
	}
	return w.Post("http://127.0.0.1:"+strconv.Itoa(c.Port)+"/hook/"+w.Harness, h, in)
}

// isStart says whether in is a SessionStart.
func isStart(in []byte) bool {
	var m struct {
		Hook string `json:"hook_event_name"`
	}
	return json.Unmarshal(in, &m) == nil && m.Hook == "SessionStart"
}

// ErrDown is Post's error when no door with that token listens: the post reached no one.
var ErrDown = errors.New("no door answers")

// Post posts body on route of the door at port and gives the answer, within limit: a client of the resident.
func Post(port int, token, route string, body []byte, limit time.Duration) ([]byte, error) {
	h := http.Header{}
	h.Set("Authorization", "Bearer "+token)
	h.Set("Content-Type", "application/json")
	b, err := post(newClient(limit), "http://"+addr(port)+"/"+route, h, body)
	var op *net.OpError
	if errors.As(err, &op) && op.Op == "dial" || errors.Is(err, errToken) {
		return nil, ErrDown
	}
	return b, err
}

// errToken is the error of a post with a token that the door does not know: another resident took the port.
var errToken = errors.New("the door does not know the token")

// newClient gives the client of the post: to the loopback address only, never through a proxy, at most wait.
func newClient(wait time.Duration) *http.Client {
	return &http.Client{Timeout: wait, Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true,
		DialContext: (&net.Dialer{Timeout: wait}).DialContext}}
}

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
	if res.StatusCode == http.StatusUnauthorized {
		return nil, errToken
	}
	if res.StatusCode != http.StatusOK {
		return nil, errors.New("the door replied " + res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, MaxBody))
}

// RealWorld gives the forwarder's world on this machine for the harness, with the environment env and spawn, which
// starts the hub daemon.
func RealWorld(harness string, env map[string]string, spawn func() error) World {
	home, _ := os.UserHomeDir()
	return World{Harness: harness, Env: env, GOOS: runtime.GOOS, Home: home, Read: os.ReadFile, Spawn: spawn,
		Post: func(url string, hdr http.Header, body []byte) ([]byte, error) {
			return post(newClient(wait), url, hdr, body)
		}, Pause: func() { clock.Real{}.Sleep(50 * time.Millisecond) }}
}
