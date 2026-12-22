package guard

import (
	"strings"
	"testing"
	"time"

	"se/internal/issues"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// IF6.b: the guard counts what each chat asks GitHub, and se github names the chat with the most first. A command that is
// refused asked nothing.
func TestCallsNameTheCaller(t *testing.T) {
	at := time.Date(2026, 12, 21, 14, 2, 0, 0, time.UTC)
	h := fakehub.New(t, Instance)
	h.Given(SettingsName, "settings/all-defaults-from-manifests.yaml")
	e, err := New(h.Port(), session)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := e.Counting(issues.NewMeter(func() time.Time { return at })).Serve()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	does := func(chat, tool string, args ...string) {
		a := action("agent", "hook", tool, args...)
		a.Session, a.Cwd = chat, "/w/"+chat
		verdict(t, h, a)
	}
	does("quiet", "bash", "gh api repos/o/r/issues/7 && git push origin work")
	does("quiet", "bash", "gh issue close 7") // refused
	does("quiet", "bash", "ls")
	does("busy", "bash", "while true; do gh api repos/o/r/pulls; sleep 1; done")
	does("busy", "bash", "for n in 1 2 3; do gh api repos/o/r/issues/$n; done")
	does("busy", "mcp__github__list_issues")
	ms, err := h.Ask(CallsName, &msg.Request{Kind: CallsName, Args: map[string]any{}, Actor: "person"})
	if err != nil || len(ms) != 1 {
		t.Fatalf("%v %v", ms, err)
	}
	got := ms[0].(*msg.Answer).Text
	want := `GitHub, last hour: 4 calls; 2 of them in a loop or for all pages, so GitHub got more; rate not reported
  chat busy in /w/busy: 3 calls; 2 of them in a loop or for all pages, so GitHub got more (gh 2, mcp 1)
  chat quiet in /w/quiet: 1 call (gh 1)
`
	if !strings.HasPrefix(got, want) {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
