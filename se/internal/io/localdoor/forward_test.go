package localdoor

import (
	"errors"
	"net/http"
	"os"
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
	hangs   bool          // the hub takes the connection and does not answer
	direct  string        // the answer of a program of its own
	directs []string      // the events that it got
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

func (r *rig) alive(string) error {
	if r.hangs {
		r.clock.Sleep(aliveWait)
		return os.ErrDeadlineExceeded
	}
	return nil
}

func (r *rig) run(harness, in string, env map[string]string) string {
	r.clock = clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	return Forward(World{Harness: harness, Env: env, GOOS: "linux", Home: "/h", Read: r.read, Post: r.post, Alive: r.alive,
		Direct: func(in []byte) string { r.directs = append(r.directs, Event(in)); return r.direct },
		Spawn:  func() error { r.spawned++; return nil }, Shell: func() error { r.shells++; return nil }, Clock: r.clock}, []byte(in))
}

const startEv = `{"session_id":"s-1","cwd":"/w","hook_event_name":"SessionStart","source":"startup"}`
const preToolEv = `{"session_id":"s-1","cwd":"/w","hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}`

// H-1 (card): with no hook.json, a refused connection or no answer, every call passes: no output and no start.
func TestNoDaemonPasses(t *testing.T) {
	cfg := Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes()
	for _, c := range []struct {
		what string
		r    *rig
		in   string
	}{
		{"no hook.json, PreToolUse", &rig{}, preToolEv},
		{"refused, PreToolUse", &rig{config: cfg, err: errors.New("connect: connection refused")}, preToolEv},
		{"an empty pass", &rig{config: cfg, answer: []byte(`{}`)}, preToolEv},
		{"a broken hook.json", &rig{config: []byte(`{`)}, preToolEv},
	} {
		if out := c.r.run("claude", c.in, nil); out != "" || c.r.spawned+len(c.r.directs) != 0 {
			t.Errorf("%s: stdout %q, %d hub starts, %d programs; want nothing", c.what, out, c.r.spawned, len(c.r.directs))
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
	if out := r.run("claude", startEv, nil); !strings.Contains(out, NoAnswer) || r.clock.Now().Sub(r.first) != StartWait {
		t.Errorf("a hub that never answers: stdout %q after %v; want the notice (PS3.7) after %v", out, r.clock.Now().Sub(r.first), StartWait)
	}
}

// HUB1.10: a hub that makes place for the build of this start brings the next one itself: the start waits and starts none.
func TestAStartWaitsForTheHubOfItsBuild(t *testing.T) {
	r := &rig{config: Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes(), err: errBusy,
		answer: []byte(`{"systemMessage":"SE"}`), upAt: time.Second}
	if out := r.run("claude", startEv, nil); out != `{"systemMessage":"SE"}`+"\n" || r.spawned != 0 {
		t.Errorf("stdout %q, %d hub starts; want the answer of the next hub and no start", out, r.spawned)
	}
}

// A hub that hangs still takes the connection, and another one could not start beside it: the start says so after a short
// ask, and not after the time that a slow answer may take. An answer that does not come is not asked for again.
func TestAHubThatHangsCostsTheStartAMoment(t *testing.T) {
	cfg := Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes()
	r := &rig{config: cfg, hangs: true}
	if out := r.run("claude", startEv, nil); !strings.Contains(out, NoAnswer) || r.spawned+r.posts != 0 {
		t.Errorf("a hub that hangs: stdout %q, %d starts, %d posts; want the notice only", out, r.spawned, r.posts)
	}
	r = &rig{config: cfg, err: os.ErrDeadlineExceeded}
	if out := r.run("claude", startEv, nil); !strings.Contains(out, NoAnswer) || r.spawned != 0 || r.posts != 1 {
		t.Errorf("an answer that does not come: stdout %q, %d starts, %d posts; want the notice after one post", out, r.spawned, r.posts)
	}
}

// Where no daemon can come, a program of its own answers the start of a session: the hub is off, or there is no
// hook.json, which the person has to know. Any other event starts nothing (TestNoDaemonPasses).
func TestAStartWithNoDaemonIsAnswered(t *testing.T) {
	cfg := Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes()
	r := &rig{config: cfg, err: errors.New("connect: connection refused"), direct: "the state\n"}
	if out := r.run("claude", startEv, map[string]string{"SE_HUB_OFF": "1"}); out != "the state\n" || r.spawned != 0 || r.posts != 1 {
		t.Errorf("hub off: stdout %q, %d starts, %d posts; want the state, no start, one post", out, r.spawned, r.posts)
	}
	for direct, want := range map[string]string{
		"the state\n": `{"hookSpecificOutput":{"additionalContext":"the state\n` + NoDoor + `","hookEventName":"SessionStart"}}`,
		`{"systemMessage":"m","hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"the state"}}`: `{"hookSpecificOutput":{"additionalContext":"the state\n` +
			NoDoor + `","hookEventName":"SessionStart"},"systemMessage":"m"}`,
		"": `{"hookSpecificOutput":{"additionalContext":"` + NoDoor + `","hookEventName":"SessionStart"}}`,
	} {
		r := &rig{direct: direct}
		if out := r.run("claude", startEv, nil); out != want+"\n" || r.spawned != 0 {
			t.Errorf("no hook.json, with the answer %q: stdout %q, %d starts; want %s", direct, out, r.spawned, want)
		}
	}
	for source, want := range map[string]string{"startup": "SessionStart", "compact": "PreCompact SessionStart", "clear": "PreCompact SessionStart"} {
		r := &rig{} // the event before this start, which writes the handover, reached nobody
		if r.run("claude", strings.Replace(startEv, "startup", source, 1), nil); strings.Join(r.directs, " ") != want {
			t.Errorf("a start after %s: the events %v; want %s", source, r.directs, want)
		}
	}
	r = &rig{err: errors.New("connect: connection refused")} // a daemon of its own folder writes the file
	if r.run("claude", startEv, map[string]string{HubDirEnv: "/run/t"}); r.spawned != 1 {
		t.Errorf("no hook.json yet in the folder of a development SE: %d starts; want 1", r.spawned)
	}
}

// A header holds plain ASCII only: a folder with another letter in its name still reaches the daemon, and a value of the
// harness, which escapes nothing, stays as it is.
func TestAHeaderCarriesAnyValue(t *testing.T) {
	const path = "/home/Jos\u00e9/50%/bin:/bin\n"
	r := &rig{config: Config{Port: 27190, Token: strings.Repeat("ab", 32)}.Bytes()}
	r.run("claude", startEv, map[string]string{"PATH": path})
	got := r.hdr.Get(PathHeader)
	if strings.ContainsFunc(got, func(c rune) bool { return c < ' ' || c > '~' }) || Unescape(got) != path {
		t.Errorf("the header %q gives %q; want plain ASCII that gives %q", got, Unescape(got), path)
	}
	if v := Unescape("100%"); v != "100%" {
		t.Errorf("a value that is not escaped: %q", v)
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
