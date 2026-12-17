// Command se-hook is the thin hook forwarder of AB1.5 (DEC-U84, H10): it reads the hook event on standard input,
// posts it as it is to SE's local door, and prints the daemon's answer. It holds no rule, no contract and no hub
// client. With no answer it prints nothing and exits 0: the call passes. Claude Code runs it only on SessionStart,
// which has no HTTP hook; Copilot runs it on each event. A SessionStart with no answer starts the hub (H11).
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"se/internal/io/detach"
	"se/internal/localdoor"
)

// wait is how long the forwarder waits for the daemon (H10).
const wait = 2 * time.Second

// world is what the forwarder needs of the machine.
type world struct {
	harness    string
	env        map[string]string
	goos, home string
	read       func(path string) ([]byte, error)
	post       func(url string, hdr http.Header, body []byte) ([]byte, error)
	spawn      func() error // starts the hub daemon, detached
	pause      func()       // waits a little between two tries of a SessionStart
}

// tries is how often a SessionStart is posted again after the hub was started: the daemon needs a moment before
// its door listens (pause each time, 1.5 s in all).
const tries = 30

// headers maps each header the daemon reads to the variable it carries (bridgehead's RoleHeader and the others).
func headers() map[string]string {
	return map[string]string{"X-SE-Role": "SE_ROLE", "X-SE-Package": "SE_PACKAGE", "X-SE-Entrypoint": "CLAUDE_CODE_ENTRYPOINT"}
}

// forward posts the event in and gives what to print: the daemon's answer, or nothing when there is none.
func forward(w world, in []byte) string {
	answer, err := ask(w, in)
	if err != nil && isStart(in) && !errors.Is(err, errNoConfig) && w.env["SE_HUB_OFF"] != "1" {
		// Nothing starts the daemon but this: start it, and give it a moment, so the session's first message
		// still names SE. A failed start passes too: the next SessionStart tries again.
		if w.spawn() == nil {
			for range tries {
				w.pause()
				if answer, err = ask(w, in); err == nil {
					break
				}
			}
		}
	}
	if err != nil {
		return ""
	}
	answer = bytes.TrimSpace(answer)
	if len(answer) == 0 || string(answer) == "{}" {
		return ""
	}
	return string(answer) + "\n"
}

// errNoConfig: there is no hook.json, so no daemon can answer: SE is not installed for a harness.
var errNoConfig = errors.New("no hook.json")

// ask posts in to the door of hook.json.
func ask(w world, in []byte) ([]byte, error) {
	b, err := w.read(localdoor.ConfigPath(w.env, w.goos, w.home))
	if err != nil {
		return nil, errNoConfig
	}
	c, err := localdoor.Decode(b)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	h.Set("Authorization", "Bearer "+c.Token)
	h.Set("Content-Type", "application/json")
	for hd, v := range headers() {
		if s := w.env[v]; s != "" {
			h.Set(hd, s)
		}
	}
	return w.post("http://127.0.0.1:"+strconv.Itoa(c.Port)+"/hook/"+w.harness, h, in)
}

// isStart says whether in is a SessionStart.
func isStart(in []byte) bool {
	var m struct {
		Hook string `json:"hook_event_name"`
	}
	return json.Unmarshal(in, &m) == nil && m.Hook == "SessionStart"
}

// newClient gives the client of the post: to the loopback address only, never through a proxy, at most wait.
func newClient() *http.Client {
	return &http.Client{Timeout: wait, Transport: &http.Transport{Proxy: nil,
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
	if res.StatusCode != http.StatusOK {
		return nil, errors.New("the door replied " + res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, localdoor.MaxBody))
}

// spawn starts `se hub` from the se program beside se-hook, detached, as se starts it (AB1.2 A8).
func spawn() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	exe := filepath.Join(filepath.Dir(self), "se")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	return detach.Start(exe, "hub")
}

func main() {
	harness := "claude"
	for i, a := range os.Args[1:] {
		if a == "--harness" && i+2 < len(os.Args) {
			harness = os.Args[i+2]
		}
	}
	in, _ := io.ReadAll(io.LimitReader(os.Stdin, localdoor.MaxBody)) // an unreadable input passes
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	home, _ := os.UserHomeDir()
	os.Stdout.WriteString(forward(world{harness: harness, env: env, goos: runtime.GOOS, home: home,
		read: os.ReadFile, spawn: spawn, post: func(url string, hdr http.Header, body []byte) ([]byte, error) {
			return post(newClient(), url, hdr, body)
		}, pause: func() { time.Sleep(50 * time.Millisecond) }}, in))
}
