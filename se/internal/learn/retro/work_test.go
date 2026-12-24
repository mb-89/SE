package retro

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// chatLines builds a transcript in the form of Claude Code, one line per entry, on a clock in seconds.
type chatLines struct {
	lines []string
	ids   int
}

func (c *chatLines) line(kind string, at int, content any) {
	b, _ := json.Marshal(map[string]any{"type": kind, "version": "2.1.3", "timestamp": time.Date(2026, 1, 1, 9, 0, at, 0, time.UTC),
		"message": map[string]any{"role": kind, "content": content}})
	c.lines = append(c.lines, string(b))
}

func (c *chatLines) says(at int) {
	c.line("assistant", at, []any{map[string]any{"type": "text", "text": "ok"}})
}
func (c *chatLines) asks(at int) { c.line("user", at, "go on") }

// run is one shell call from start to end; result is its text, and a text that starts with ! is an error.
func (c *chatLines) run(from, to int, command, result string) {
	c.ids++
	id := fmt.Sprint("t", c.ids)
	c.line("assistant", from, []any{map[string]any{"type": "tool_use", "id": id, "name": "Bash", "input": map[string]string{"command": command}}})
	text, bad := strings.CutPrefix(result, "!")
	c.line("user", to, []any{map[string]any{"type": "tool_result", "tool_use_id": id, "is_error": bad, "content": text}})
}

// F22.b: the parts of a session's time add up to the whole: each moment has one owner, side by side calls too.
func TestReadChatDividesTheTime(t *testing.T) {
	var c chatLines
	c.asks(0)
	c.says(10)                             // 10 s of thinking
	c.run(10, 40, "se test se/a", "pass")  // 30 s
	c.run(40, 40, "git status", "")        // no time
	c.asks(100)                            // 60 s of waiting
	c.run(100, 120, "go vet ./...", "!no") // 20 s
	got := readChat("c1", append(c.lines, "not JSON"), asIs)
	if got.Think != 10*time.Second || got.Wait != 60*time.Second || got.Work() != 60*time.Second {
		t.Errorf("think %s, wait %s, work %s; want 10 s, 60 s, 60 s", got.Think, got.Wait, got.Work())
	}
	if len(got.Calls) != 3 || got.Calls[0].Share != 30*time.Second || !got.Calls[2].Failed || got.Version != "2.1.3" {
		t.Errorf("the calls: %+v", got.Calls)
	}
	if len(got.Bad) != 1 || got.Bad[0] != 10 {
		t.Errorf("the bad lines: %v", got.Bad)
	}
	shares, wait := Shares([]Chat{got})
	if shares[0].What != "se test" || shares[0].Part != 0.5 || wait != 0.5 {
		t.Errorf("shares %+v, wait %v; want se test first with half", shares, wait)
	}
}

// Two calls side by side share their moments: the first one gets them, and nothing counts twice.
func TestReadChatCallsSideBySide(t *testing.T) {
	use := func(id, cmd string) any {
		return map[string]any{"type": "tool_use", "id": id, "name": "Bash", "input": map[string]string{"command": cmd}}
	}
	res := func(id string) any { return map[string]any{"type": "tool_result", "tool_use_id": id, "content": "ok"} }
	var c chatLines
	c.line("assistant", 0, []any{use("a", "make one"), use("b", "make two"), use("lost", "make three")})
	c.line("user", 10, []any{res("a")})
	c.line("user", 30, []any{res("b")})
	got := readChat("c1", c.lines, asIs)
	if got.Calls[0].Share != 10*time.Second || got.Calls[1].Share != 20*time.Second || got.Calls[1].Took != 30*time.Second {
		t.Errorf("%+v", got.Calls)
	}
	if got.Calls[2].Share != 0 || got.Work() != 30*time.Second {
		t.Errorf("a call with no result owns time: %+v", got)
	}
}

// F22.b: a refusal names its rule; an ordinary error is no refusal.
func TestRefusedBy(t *testing.T) {
	for text, want := range map[string]string{
		"PreToolUse:Bash hook error: shell.long-text: a quoted argument holds a line break": "shell.long-text",
		"PreToolUse:Bash hook error: [se-hook]: sentinel.force-push: no force":              "sentinel.force-push",
		"PreToolUse:Edit hook error: the file is owned":                                     "hook: the file is owned",
		"PreToolUse:Bash hook error: [command hook]: se: refused: /x is outside the repository; remedy: write inside; rule.chk-122.level switches the rule to warning or off": "rule.chk-122.level",
		"PreToolUse:Bash hook error: [command hook]: se: refused: hub-005: no hub in this run; remedy: run it again":                                                          "hub-005", // ER1.5: the ID says what refused
		"Permission to use Bash with command rm has been denied.":                                                                                                             Permission,
		"Exit code 1": "",
	} {
		if got, _ := refusedBy(true, text); got != want {
			t.Errorf("%q: %q; want %q", text, got, want)
		}
	}
	if g, _ := refusedBy(false, "Permission to use Bash"); g != "" {
		t.Error("a result that is no error is a refusal")
	}
	if _, why := refusedBy(true, "PreToolUse:Bash hook error: shell.long-text: a line break; remedy: a file\nmore"); why != "a line break; remedy: a file" {
		t.Errorf("the cause: %q", why)
	}
}

// F22.b, F22.d: a command that ran three times in the same words is a repeat; the same count over two chats is none.
func TestRepeats(t *testing.T) {
	var a, b chatLines
	for i := range 3 {
		a.run(i*10, i*10+5, "go vet ./...", "!bad")
	}
	a.run(40, 41, "git status", "")
	b.run(0, 1, "git status", "")
	b.run(2, 3, "git status", "")
	same, _ := Repeats([]Chat{readChat("a", a.lines, asIs), readChat("b", b.lines, asIs)}, 3)
	if len(same) != 1 || same[0].Text != "go vet ./..." || same[0].Runs != 3 || same[0].Failed != 3 {
		t.Errorf("%+v", same)
	}
}

// F22.b: the overrides and the unread calls come from the operation log. A refusal of the agent's call stands in the
// session log, too: it counts once.
func TestGuards(t *testing.T) {
	at := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	op := OpLines([]string{"# format: op-log/1",
		"2025-12-31T09:00:00Z\tcli\tse old\trefused",
		"2026-01-01T09:00:00Z\tcli\tse push\trefused",
		"2026-01-01T09:00:01Z\thook\tBash: rm x\trefused\tmodule=git\tentry=rm",
		"2026-01-01T09:00:02Z\thook\tBash: git push -f\tallowed\tsentinel.force-push off: a forced push",
		"2026-01-01T09:00:03Z\thook\tBash: awk\tallowed\tunguarded: awk, the sentinel cannot see what it writes",
	}, at)
	var c chatLines
	c.run(0, 1, "rm x", "!PreToolUse:Bash hook error: git.rm: no")
	refusals, overrides, unseen := Rules([]Chat{readChat("c", c.lines, asIs)}, op)
	if len(refusals) != 2 || total(refusals) != 2 || refusals[0].Name != "git.rm" || refusals[1].Name != "se push" {
		t.Errorf("refusals %+v", refusals)
	}
	if len(overrides) != 1 || overrides[0].Name != "sentinel.force-push" || len(unseen) != 1 || unseen[0].Name != "awk" {
		t.Errorf("overrides %+v, unseen %+v", overrides, unseen)
	}
	if refusals, _, _ = Rules(nil, op); total(refusals) != 2 {
		t.Errorf("with no session log, the operation log shows the hook's refusals: %+v", refusals)
	}
}

// F22.b, CK3.5: what the refusals of a rule cost, and whether they changed what the agent did. A rule whose refused
// calls run later all the same costs more than it saves; the retro says so, and leaves the rule on.
func TestWorths(t *testing.T) {
	no := func(rule string) string { return "!PreToolUse:Bash hook error: " + rule + ": no" }
	var a, b chatLines
	a.run(0, 1, "go test ./a", no("tests.direct")) // 1 s of its own, and 9 s until the next call
	a.run(10, 11, "go test ./a", no("tests.direct"))
	a.run(20, 21, "se test a", "ok")
	for i := range 3 { // the same words run after each refusal
		b.run(i*100, i*100, "cp x y", no("files.outside"))
		b.run(i*100+30, i*100+31, "cp x y", "ok")
	}
	b.run(400, 401, "rm -rf /x", "!Permission to use Bash with command rm has been denied.")
	b.run(402, 402, "last one", no("tests.direct")) // nothing after it: no time is lost
	chats := []Chat{readChat("a", a.lines, asIs), readChat("b", b.lines, asIs)}
	want := []Worth{{Name: "files.outside", Refusals: 3, Same: 3, Lost: 90 * time.Second}, {Name: "tests.direct", Refusals: 3, Again: 1, Lost: 20 * time.Second}}
	got := Worths(chats)
	if !slices.Equal(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	if !got[0].Costs() || got[1].Costs() || (Worth{Refusals: 2, Same: 2}).Costs() {
		t.Error("only the rule whose refused calls ran later costs more than it saves, from three refusals on")
	}
	r := Report{Chats: chats, Notes: -1, Overhaul: &Overhaul{OverBudget: []string{"a_test.go: TestA is over its budget: 12, at most 10"}}}
	v := Vault(r)
	for page, says := range map[string][]string{
		"what-we-change.md": {"## rules that cost more than they save", "3 of 3 refused calls ran later in the same words; 1 min 30 s lost", "leave it on",
			"## Budgets that are exceeded", "TestA is over its budget: 12, at most 10"},
		"rules.md": {"## What the refusals cost", "| `files.outside` | 3 | 1 min 30 s | 3 | 0 |"},
	} {
		for _, s := range says {
			if !strings.Contains(v[page], s) {
				t.Errorf("%s does not say %q:\n%s", page, s, v[page])
			}
		}
	}
}

func TestPercentAndTook(t *testing.T) {
	for p, want := range map[float64]string{0: "0 %", 0.0004: "under 0.1 %", 0.016: "1.6 %", 0.0996: "10 %", 1: "100 %"} {
		if got := percent(p); got != want {
			t.Errorf("%v: %q; want %q", p, got, want)
		}
	}
	for d, want := range map[time.Duration]string{0: "under 1 s", 43 * time.Second: "43 s", 200 * time.Second: "3 min 20 s", 2 * time.Hour: "2 h 0 min"} {
		if got := took(d); got != want {
			t.Errorf("%s: %q; want %q", d, got, want)
		}
	}
}

// asIs cleans nothing.
func asIs(text string) string { return text }
