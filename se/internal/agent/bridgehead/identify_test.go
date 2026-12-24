package bridgehead

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/releases"
	"se/internal/testkit/hubkit"
)

// The world of the identity tests (AB1.3): the person's home, the installed SE and its README.
const (
	idHome   = "/h"
	idReadme = "/h/.se/README.md"
	idPlugin = "/h/.claude/skills/se/"
)

// seBand seeds f with SE's plugin and the band's module at user scope (MS1.3), as AB1.1's install writes them.
func seBand(f *fakefiles.Fake) error {
	for p, s := range map[string]string{
		".claude-plugin/plugin.json": `{"name":"se","version":"1.2.3"}`,
		"hooks/hooks.json":           `{"hooks":{},"modules":["./register.tsx"]}`,
		"hooks/register.tsx":         "export default function register() {}\n",
	} {
		if err := f.Seed(idPlugin+p, []byte(s)); err != nil {
			return err
		}
	}
	return nil
}

// idFiles gives a fake files port with SE's README and, with bar, SE's plugin with the band.
func idFiles(t *testing.T, bar bool) *fakefiles.Fake {
	t.Helper()
	f := fakefiles.NewFake(filerules.Rules{Home: idHome, Install: idHome + "/.se", Repo: "/work/proj"})
	if err := f.Seed(idReadme, []byte("# SE\n")); err != nil {
		t.Fatal(err)
	}
	if bar {
		if err := seBand(f); err != nil {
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
		for _, want := range []string{"SE " + releases.This(), idReadme, "/se:help"} {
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
	h := hubkit.New(t, Instance)
	code, out, errs := Run(startEvent("startup"), idEnv("remote"), h.Hub(), idFiles(t, false))
	identified(t, "startup in a cloud session", code, out, errs)
}

// T2: clear and resume identify as startup does; a resume adds the restated state after it (AB4.3).
func TestClearAndResumeIdentify(t *testing.T) {
	h := hubkit.New(t, Instance)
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
	h := hubkit.New(t, Instance)
	for _, entry := range []string{"remote", "cli"} {
		code, out, errs := Run(startEvent("compact"), idEnv(entry), h.Hub(), idFiles(t, false))
		if code != 0 || errs != "" || !strings.HasPrefix(out, "[SE] state after compaction") ||
			strings.Contains(out, "/se:help") || strings.Contains(out, idReadme) {
			t.Errorf("compact (%s): exit %d, stdout %q, stderr %q; want exit 0 and the restate only", entry, code, out, errs)
		}
	}
}

// T4: with no hub, the start still identifies and adds nothing else (DEC-U84).
func TestIdentifyWithNoHub(t *testing.T) {
	code, out, errs := Run(startEvent("startup"), idEnv("remote"), failing{}, idFiles(t, false))
	if a := identified(t, "no hub", code, out, errs); strings.Contains(a.Spec.Context, "critical") {
		t.Errorf("no hub: context %q; want no critical finding", a.Spec.Context)
	}
}

// T9 (card, bar path; MS1.3 B5): where SE's band shows, in the terminal or in a cloud session in the app, the start
// adds nothing, with a hub or without. The notice "This session shows no SE status bar" never comes there.
func TestBarShowsNothingAdded(t *testing.T) {
	h := hubkit.New(t, Instance)
	for _, entry := range []string{"cli", "remote"} {
		for _, src := range []string{"startup", "clear", "resume"} {
			want := ""
			if src == "resume" { // the restated state only (AB4.3)
				want = "[SE] state after resume: not known; remedy: run se once in the project to start SE's elements"
			}
			if code, out, errs := Run(startEvent(src), idEnv(entry), h.Hub(), idFiles(t, true)); code != 0 || out != want || errs != "" {
				t.Errorf("%s %s with SE's band: exit %d, stdout %q, stderr %q; want exit 0 and %q", entry, src, code, out, errs, want)
			}
		}
		if code, out, errs := Run(startEvent("startup"), idEnv(entry), failing{}, idFiles(t, true)); code != 0 || out != "" || errs != "" {
			t.Errorf("%s, band, no hub: exit %d, stdout %q, stderr %q; want a silent pass", entry, code, out, errs)
		}
		// With no band: the first message names SE.
		code, out, errs := Run(startEvent("startup"), idEnv(entry), h.Hub(), idFiles(t, false))
		identified(t, entry+" with no SE band", code, out, errs)
	}
}

// barWorld is the bar path of AB1.3 for the tests of AB1.2: the terminal with SE's band, where a session
// start adds nothing, so their answers stay as AB1.2 wrote them.
func barWorld() *fakefiles.Fake {
	f := fakefiles.NewFake(filerules.Rules{Home: idHome, Install: idHome + "/.se", Repo: "/work/proj"})
	_ = seBand(f)
	_ = f.Seed("se.yaml", []byte("project:\n  name: proj\n")) // an SE project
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

// C13: the start in a project from before the key project: gives the person and the agent one line with the remedy; no
// other project gets it.
func TestAProjectWithNoMarkSaysSo(t *testing.T) {
	for text, want := range map[string]int{"learn.retro_every: 10\n": 1, "": 1, "project:\n  name: x\n": 0, "runme:\n  run: x\n": 0} {
		h := hubkit.New(t, Instance)
		f := barWorld()
		_ = f.Seed("se.yaml", []byte(text))
		_, out, _ := Run(startEvent("startup"), withBar(nil), h.Hub(), f)
		var a hookOut
		_ = json.Unmarshal([]byte(out), &a)
		for _, got := range []string{a.Notice, a.Spec.Context} {
			if strings.Count(got, "no key project:") != want || strings.Count(got, "remedy: ") != want {
				t.Errorf("%q: %q; want the line %d times", text, got, want)
			}
		}
	}
}
