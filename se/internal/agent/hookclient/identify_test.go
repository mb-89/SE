package hookclient

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/testkit/fakehub"
)

// The world of the identity tests (AB1.3): the person's home, the installed SE and its README.
const (
	idHome   = "/h"
	idReadme = "/h/.se/README.md"
	idUser   = "/h/.claude/settings.json"
	seStatus = `{"statusLine":{"type":"command","command":"/h/.se/bin/se status --bar"}}`
)

// idFiles gives a fake files port with SE's README and, with bar, SE's status line in the user settings.
func idFiles(t *testing.T, bar bool) *files.Fake {
	t.Helper()
	f := files.NewFake(files.Rules{Home: idHome, Install: idHome + "/.se", Repo: "/work/proj"})
	if err := f.Seed(idReadme, []byte("# SE\n")); err != nil {
		t.Fatal(err)
	}
	if bar {
		if err := f.Seed(idUser, []byte(seStatus)); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// idEnv gives the environment of a session started from the entry point entry.
func idEnv(entry string) map[string]string {
	return map[string]string{"HOME": idHome, "CLAUDE_CODE_ENTRYPOINT": entry}
}

// startEvent gives a SessionStart of the source.
func startEvent(source string) []byte {
	return []byte(`{"session_id":"s-1","cwd":"/work/proj","hook_event_name":"SessionStart","source":"` + source + `"}`)
}

// hookOut is the JSON answer of a SessionStart.
type hookOut struct {
	Notice string `json:"systemMessage"`
	Spec   struct {
		Event   string `json:"hookEventName"`
		Context string `json:"additionalContext"`
	} `json:"hookSpecificOutput"`
}

// identified fails t unless the answer is exit 0 with the notice and the context, each naming SE, the version and
// the README; it gives the answer.
func identified(t *testing.T, what string, code int, out, errs string) hookOut {
	t.Helper()
	var a hookOut
	if err := json.Unmarshal([]byte(out), &a); err != nil {
		t.Errorf("%s: stdout %q is no hook JSON: %v", what, out, err)
	}
	for _, s := range []struct{ name, text string }{{"systemMessage", a.Notice}, {"context", a.Spec.Context}} {
		for _, want := range []string{"SE " + releases.This, idReadme, "/se:help"} {
			if !strings.Contains(s.text, want) {
				t.Errorf("%s: %s %q; want %q in it", what, s.name, s.text, want)
			}
		}
	}
	if code != 0 || errs != "" || a.Spec.Event != "SessionStart" {
		t.Errorf("%s: exit %d, stderr %q, event %q; want exit 0, no stderr, SessionStart", what, code, errs, a.Spec.Event)
	}
	return a
}

// T1 (card, no-bar path): a cloud session's start names SE, its version and its documentation, for the person and
// for the agent.
func TestStartupNamesSEAndDocs(t *testing.T) {
	h := fakehub.New(t, Instance)
	code, out, errs := Run(startEvent("startup"), idEnv("remote"), h.Hub(), idFiles(t, true))
	identified(t, "startup in a cloud session", code, out, errs)
}

// T2: clear and resume identify as startup does; a resume adds the restated state after it (AB4.3).
func TestClearAndResumeIdentify(t *testing.T) {
	h := fakehub.New(t, Instance)
	code, out, errs := Run(startEvent("startup"), idEnv("remote"), h.Hub(), idFiles(t, false))
	first := identified(t, "startup", code, out, errs)
	for _, src := range []string{"clear", "resume"} {
		code, out, errs := Run(startEvent(src), idEnv("remote"), h.Hub(), idFiles(t, false))
		a := identified(t, src, code, out, errs)
		want := first.Spec.Context
		if src == "resume" {
			want += "\n[SE] state after resume: not known; remedy: run se once in the project to start SE's elements"
		}
		if a.Notice != first.Notice || a.Spec.Context != want {
			t.Errorf("%s: answer %+v; want the answer of startup %+v (and the restate after a resume)", src, a, first)
		}
	}
}

// T3: a SessionStart after a compaction adds no identity, on either path; only the restated state (AB4.3).
func TestCompactIsSilent(t *testing.T) {
	h := fakehub.New(t, Instance)
	for _, entry := range []string{"remote", "cli"} {
		code, out, errs := Run(startEvent("compact"), idEnv(entry), h.Hub(), idFiles(t, false))
		if code != 0 || errs != "" || !strings.HasPrefix(out, "[SE] state after compaction") ||
			strings.Contains(out, "/se:help") || strings.Contains(out, idReadme) {
			t.Errorf("compact (%s): exit %d, stdout %q, stderr %q; want exit 0 and the restate only", entry, code, out, errs)
		}
	}
}

// T4: with no hub, the start still identifies and carries AB1.2's critical finding.
func TestIdentifyWithNoHub(t *testing.T) {
	code, out, errs := Run(startEvent("startup"), idEnv("remote"), failing{}, idFiles(t, true))
	a := identified(t, "no hub", code, out, errs)
	if !strings.Contains(a.Spec.Context, "critical") || !strings.Contains(a.Spec.Context, "remedy") {
		t.Errorf("no hub: context %q; want the critical finding with its remedy too", a.Spec.Context)
	}
}

// T9 (card, bar path): in the terminal with SE's status line, the start adds nothing; with no hub, only the
// critical finding.
func TestBarShowsNothingAdded(t *testing.T) {
	h := fakehub.New(t, Instance)
	for _, src := range []string{"startup", "clear", "resume"} {
		want := ""
		if src == "resume" { // the restated state only (AB4.3)
			want = "[SE] state after resume: not known; remedy: run se once in the project to start SE's elements"
		}
		if code, out, errs := Run(startEvent(src), idEnv("cli"), h.Hub(), idFiles(t, true)); code != 0 || out != want || errs != "" {
			t.Errorf("%s with SE's bar: exit %d, stdout %q, stderr %q; want exit 0 and %q", src, code, out, errs, want)
		}
	}
	code, out, errs := Run(startEvent("startup"), idEnv("cli"), failing{}, idFiles(t, true))
	critical(t, "bar, no hub", code, out, errs, false)
	if strings.Contains(out, "/se:help") || strings.Contains(out, idReadme) {
		t.Errorf("bar, no hub: stdout %q; want the critical finding only, no identity", out)
	}
	// The terminal without SE's status line: the first message names SE.
	code, out, errs = Run(startEvent("startup"), idEnv("cli"), h.Hub(), idFiles(t, false))
	identified(t, "terminal with no SE status line", code, out, errs)
}

// barWorld is the bar path of AB1.3 for the tests of AB1.2: the terminal with SE's status line, where a session
// start adds nothing, so their answers stay as AB1.2 wrote them.
func barWorld() *files.Fake {
	f := files.NewFake(files.Rules{Home: idHome, Install: idHome + "/.se", Repo: "/work/proj"})
	_ = f.Seed(idUser, []byte(seStatus))
	return f
}

// withBar gives env with the terminal's entry point and the home of barWorld.
func withBar(env map[string]string) map[string]string {
	out := idEnv("cli")
	for k, v := range env {
		out[k] = v
	}
	return out
}
