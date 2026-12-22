package localdoor

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
)

// rig is the forwarder's world: hook.json (or none), the daemon's answer (or an error) and the spawn of the hub.
type rig struct {
	config  []byte
	answer  []byte
	err     error
	url     string
	hdr     http.Header
	body    []byte
	spawned int
	shells  int // how often the forwarder put se on the PATH
	posts   int
	clock   *clock.Fake
	slow    time.Duration // how long a post waits for its answer
	upAt    time.Duration // when the daemon answers, from the first post on (0: never)
	first   time.Time
}

func (r *rig) read(p string) ([]byte, error) {
	if r.config == nil || p != "/h/.config/se/hook.json" {
		return nil, errors.New("no file " + p)
	}
	return r.config, nil
}

func (r *rig) post(url string, hdr http.Header, body []byte) ([]byte, error) {
	r.url, r.hdr, r.body = url, hdr, body
	if r.posts++; r.posts == 1 {
		r.first = r.clock.Now()
	}
	r.clock.Sleep(r.slow)
	if r.upAt > 0 && r.clock.Now().Sub(r.first) >= r.upAt {
		return r.answer, nil
	}
	return r.answer, r.err
}

func (r *rig) run(harness, in string, env map[string]string) string {
	r.clock = clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	return Forward(World{Harness: harness, Env: env, GOOS: "linux", Home: "/h", Read: r.read, Post: r.post,
		Spawn: func() error { r.spawned++; return nil }, Shell: func() error { r.shells++; return nil }, Clock: r.clock}, []byte(in))
}

const startEv = `{"session_id":"s-1","cwd":"/w","hook_event_name":"SessionStart","source":"startup"}`
const preToolEv = `{"session_id":"s-1","cwd":"/w","hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}`

// H-1 (card): with no hook.json, a refused connection or no answer, every call passes: no output; a SessionStart
// with no answer and a hook.json starts the hub, and only it.
func TestNoDaemonPasses(t *testing.T) {
	cfg := Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes()
	for _, c := range []struct {
		what    string
		r       *rig
		in      string
		spawned int
	}{
		{"no hook.json, PreToolUse", &rig{}, preToolEv, 0},
		{"no hook.json, SessionStart", &rig{}, startEv, 0},
		{"refused, PreToolUse", &rig{config: cfg, err: errors.New("connect: connection refused")}, preToolEv, 0},
		{"an empty pass", &rig{config: cfg, answer: []byte(`{}`)}, preToolEv, 0},
		{"a broken hook.json", &rig{config: []byte(`{`)}, preToolEv, 0},
	} {
		if out := c.r.run("claude", c.in, nil); out != "" || c.r.spawned != c.spawned {
			t.Errorf("%s: stdout %q, %d hub starts; want no output and %d", c.what, out, c.r.spawned, c.spawned)
		}
	}
}

// The forwarder posts stdin as it is to the door's hook route with the token and the role, package and entry
// point headers, and prints the daemon's answer.
func TestForwardPosts(t *testing.T) {
	r := &rig{config: Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes(),
		answer: []byte(`{"systemMessage":"SE"}`)}
	out := r.run("copilot", startEv, map[string]string{"SE_ROLE": "worker", "SE_PACKAGE": "AB1.5", "CLAUDE_CODE_ENTRYPOINT": "cli",
		"AI_AGENT": "claude-code_2-1-354_harness", "PATH": "/bin", "CLAUDE_ENV_FILE": "/h/env.sh", "HOME": "/h"})
	if out != `{"systemMessage":"SE"}`+"\n" {
		t.Errorf("stdout %q; want the answer and a line end", out)
	}
	if r.url != "http://127.0.0.1:27190/hook/copilot" || string(r.body) != startEv {
		t.Errorf("posted %q to %s", r.body, r.url)
	}
	for k, v := range map[string]string{"Authorization": "Bearer " + strings.Repeat("ab", 32), "Content-Type": "application/json",
		"X-SE-Role": "worker", "X-SE-Package": "AB1.5", "X-SE-Entrypoint": "cli",
		"X-SE-Agent": "claude-code_2-1-354_harness", "X-SE-Path": "/bin", "X-SE-Env-File": "/h/env.sh"} {
		if got := r.hdr.Get(k); got != v {
			t.Errorf("header %s %q; want %q", k, got, v)
		}
	}
	if r.spawned+r.shells != 0 {
		t.Error("an answered SessionStart started the hub, or did the daemon's work")
	}
}

// A SessionStart with no daemon starts the hub and posts again until its door answers, so the first message of the
// session still names SE. It waits as long as a slow first start may take, and a post that waits does not add to it.
func TestStartWaitsForTheHub(t *testing.T) {
	r := &rig{config: Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes(),
		err: errors.New("connect: connection refused"), answer: []byte(`{"systemMessage":"SE"}`), upAt: StartWait - 100*time.Millisecond}
	if out := r.run("claude", startEv, nil); out != `{"systemMessage":"SE"}`+"\n" || r.spawned != 1 {
		t.Errorf("stdout %q, %d hub starts; want the answer and 1 start", out, r.spawned)
	}
	r = &rig{config: r.config, err: errors.New("connect: connection refused")}
	if out := r.run("claude", startEv, map[string]string{"SE_HUB_OFF": "1"}); out != "" || r.spawned != 0 || r.posts != 1 {
		t.Errorf("hub off: stdout %q, %d starts, %d posts; want none, no start, one post", out, r.spawned, r.posts)
	}
	r = &rig{config: r.config, err: errors.New("connect: connection refused")}
	if out := r.run("claude", startEv, nil); !strings.Contains(out, NoAnswer) || r.clock.Now().Sub(r.first) != StartWait {
		t.Errorf("a hub that never answers: stdout %q after %v; want the notice (PS3.7) after %v", out, r.clock.Now().Sub(r.first), StartWait)
	}
	r = &rig{config: r.config, err: errors.New("no answer"), slow: Wait("SessionStart")}
	if out := r.run("claude", startEv, nil); !strings.Contains(out, NoAnswer) || r.posts != 2 {
		t.Errorf("a hub that takes each post: stdout %q after %d posts; want the notice after 2, for the second took more than the wait", out, r.posts)
	}
}

// T6b (PS3.7, the integrator at bless): a SessionStart that gets no answer, after the hub was started, tells the
// agent once that SE does not answer and what that means. Every call still passes (DEC-U84).
func TestHubDownSaysSo(t *testing.T) {
	r := &rig{config: Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes(), err: errors.New("connect: connection refused")}
	out := r.run("claude", startEv, nil)
	if r.spawned != 1 || r.shells != 1 || !strings.Contains(out, `"hookEventName":"SessionStart"`) || !strings.Contains(out, NoAnswer) {
		t.Errorf("SessionStart with no hub: stdout %q, %d hub starts, %d times se on the PATH; want one start, the notice, and the se it names",
			out, r.spawned, r.shells)
	}
	if out := r.run("claude", preToolEv, nil); out != "" {
		t.Errorf("PreToolUse with no hub: stdout %q; want a silent pass", out)
	}
}
