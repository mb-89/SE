package main

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"se/internal/localdoor"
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
	posts   int
	// upAfter: the daemon answers from this post on (0: never)
	upAfter int
}

func (r *rig) read(p string) ([]byte, error) {
	if r.config == nil || p != "/h/.config/se/hook.json" {
		return nil, errors.New("no file " + p)
	}
	return r.config, nil
}

func (r *rig) post(url string, hdr http.Header, body []byte) ([]byte, error) {
	r.url, r.hdr, r.body = url, hdr, body
	r.posts++
	if r.upAfter > 0 && r.posts >= r.upAfter {
		return r.answer, nil
	}
	return r.answer, r.err
}

func (r *rig) run(harness, in string, env map[string]string) string {
	return forward(world{harness: harness, env: env, goos: "linux", home: "/h", read: r.read, post: r.post,
		spawn: func() error { r.spawned++; return nil }, pause: func() {}}, []byte(in))
}

const start = `{"session_id":"s-1","cwd":"/w","hook_event_name":"SessionStart","source":"startup"}`
const preTool = `{"session_id":"s-1","cwd":"/w","hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}`

// H-1 (card): with no hook.json, a refused connection or no answer, every call passes: no output; a SessionStart
// with no answer and a hook.json starts the hub, and only it.
func TestNoDaemonPasses(t *testing.T) {
	cfg := localdoor.Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes()
	for _, c := range []struct {
		what    string
		r       *rig
		in      string
		spawned int
	}{
		{"no hook.json, PreToolUse", &rig{}, preTool, 0},
		{"no hook.json, SessionStart", &rig{}, start, 0},
		{"refused, PreToolUse", &rig{config: cfg, err: errors.New("connect: connection refused")}, preTool, 0},
		{"refused, SessionStart", &rig{config: cfg, err: errors.New("connect: connection refused")}, start, 1},
		{"an empty pass", &rig{config: cfg, answer: []byte(`{}`)}, preTool, 0},
		{"a broken hook.json", &rig{config: []byte(`{`)}, preTool, 0},
	} {
		if out := c.r.run("claude", c.in, nil); out != "" || c.r.spawned != c.spawned {
			t.Errorf("%s: stdout %q, %d hub starts; want no output and %d", c.what, out, c.r.spawned, c.spawned)
		}
	}
}

// The forwarder posts stdin as it is to the door's hook route with the token and the role, package and entry
// point headers, and prints the daemon's answer.
func TestForwardPosts(t *testing.T) {
	r := &rig{config: localdoor.Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes(),
		answer: []byte(`{"systemMessage":"SE"}`)}
	out := r.run("copilot", start, map[string]string{"SE_ROLE": "worker", "SE_PACKAGE": "AB1.5", "CLAUDE_CODE_ENTRYPOINT": "cli"})
	if out != `{"systemMessage":"SE"}`+"\n" {
		t.Errorf("stdout %q; want the answer and a line end", out)
	}
	if r.url != "http://127.0.0.1:27190/hook/copilot" || string(r.body) != start {
		t.Errorf("posted %q to %s", r.body, r.url)
	}
	for k, v := range map[string]string{"Authorization": "Bearer " + strings.Repeat("ab", 32), "Content-Type": "application/json",
		"X-SE-Role": "worker", "X-SE-Package": "AB1.5", "X-SE-Entrypoint": "cli"} {
		if got := r.hdr.Get(k); got != v {
			t.Errorf("header %s %q; want %q", k, got, v)
		}
	}
	if r.spawned != 0 {
		t.Error("an answered SessionStart started the hub")
	}
}

// A SessionStart with no daemon starts the hub and posts again until its door answers, so the first message of the
// session still names SE.
func TestStartWaitsForTheHub(t *testing.T) {
	r := &rig{config: localdoor.Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes(),
		err: errors.New("connect: connection refused"), answer: []byte(`{"systemMessage":"SE"}`), upAfter: 4}
	if out := r.run("claude", start, nil); out != `{"systemMessage":"SE"}`+"\n" || r.spawned != 1 || r.posts != 4 {
		t.Errorf("stdout %q, %d hub starts, %d posts; want the answer, 1 start, 4 posts", out, r.spawned, r.posts)
	}
	r = &rig{config: r.config, err: errors.New("connect: connection refused")}
	if out := r.run("claude", start, map[string]string{"SE_HUB_OFF": "1"}); out != "" || r.spawned != 0 || r.posts != 1 {
		t.Errorf("hub off: stdout %q, %d starts, %d posts; want none, no start, one post", out, r.spawned, r.posts)
	}
	r = &rig{config: r.config, err: errors.New("connect: connection refused")}
	if out := r.run("claude", start, nil); out != "" || r.posts != 1+tries {
		t.Errorf("a hub that never answers: stdout %q, %d posts; want none and %d", out, r.posts, 1+tries)
	}
}
