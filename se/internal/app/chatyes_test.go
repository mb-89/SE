package app

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/vc"
)

// agentRow and personRow are rows of the record of the chat c1, as Claude Code writes them. more changes the marks of the second.
func agentRow(text string) string {
	b, _ := json.Marshal(map[string]any{"type": "assistant", "sessionId": "c1", "message": map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}}})
	return string(b)
}

func personRow(text string, more map[string]any) string {
	r := map[string]any{"type": "user", "sessionId": "c1", "promptSource": "typed", "turnOrigin": "human",
		"origin": map[string]any{"kind": "human"}, "message": map[string]any{"content": text}}
	for k, v := range more {
		r[k] = v
	}
	b, _ := json.Marshal(r)
	return string(b)
}

// serves: F61.d, Q9.b
// In a project without issues the person passes a gate in the chat: SE finds their typed yes with the number of exactly this text in the
// record of the session. What an agent, another session or a button wrote passes nothing, and neither does a yes to an older text.
func TestTheYesInTheChatPassesAGate(t *testing.T) {
	start := func(t *testing.T) (gate func() (string, string), chat func(rows ...string), text, yes string, again func() (string, string)) {
		x, write := gates(t, nil, false)
		if err := x.VCS.(*vcs.Fake).SetIdentity("Claude", "noreply@example.com"); err != nil {
			t.Fatal(err)
		}
		overTheGate(t, x, write)
		x.Env["SE_CHAT"] = "c1"
		h := harness.NewFake(nil)
		h.Chats["c1"] = []string{} // the record is there
		x.Harness = h
		gate = func() (string, string) {
			_, out, errs := run(x, "", "gate-5")
			st, err := state.ReadStatus(x)
			if err != nil {
				t.Fatal(err)
			}
			if b := st.Blessed["gate-5"]; st.Gate["gate-5"] == "passed" && (b.Word != vc.ByWords || b.By != "the person in the chat") {
				t.Errorf("the record of the yes: %+v", b)
			}
			return st.Gate["gate-5"], out + errs
		}
		_, out := gate()
		text = out[strings.Index(out, "**What it is.**"):regexp.MustCompile(`type: no \d+`).FindStringIndex(out)[1]]
		yes = regexp.MustCompile(`yes 5\d\d`).FindString(text)
		again = func() (string, string) {
			write("ch5/a/a.md", "another text")
			ends(t, x, "", "5.1", "committed")
			write("ch5/gate-prep/p.md", "handed over again")
			ends(t, x, "", "5.2", "committed")
			write("ch5/gate/r.md", "Two. "+review())
			ends(t, x, "", "gate-5", "committed")
			return gate()
		}
		return gate, func(rows ...string) { h.Chats["c1"] = rows }, text, yes, again
	}
	for name, c := range map[string]struct {
		rows func(text, yes string) []string
		want string
		says string
	}{
		"typed": {func(text, yes string) []string { return []string{agentRow(text), personRow(yes, nil)} }, "passed", ""},
		"typed, with words of the agent before and after": {func(text, yes string) []string {
			return []string{agentRow("The review is done.\n\n" + strings.ReplaceAll(text, "**", "")), personRow("Yes, "+yes[4:]+".", nil), agentRow("I look.")}
		}, "passed", ""},
		"typed, and then something else": {func(text, yes string) []string {
			return []string{agentRow(text), personRow(yes, nil), personRow("go on with chapter 6", nil), personRow("Yes 611", nil)}
		}, "passed", ""},
		"two gates in one answer": {func(text, yes string) []string {
			return []string{agentRow(text), personRow("yes 611, "+yes, nil)}
		}, "passed", ""},
		"a reminder of the agent": {func(text, yes string) []string {
			return []string{agentRow(text), agentRow("gate-5 waits for your " + yes), personRow(yes, nil), agentRow(text)}
		}, "passed", ""},
		"a no": {func(text, yes string) []string {
			return []string{agentRow(text), personRow("No "+yes[4:], nil)}
		}, "not ready", "gate-5: failed, by the person in the chat"},
		"a yes and then a no": {func(text, yes string) []string {
			return []string{agentRow(text), personRow(yes, nil), personRow("no "+yes[4:], nil)}
		}, "not ready", "gate-5: failed"},
		"a no with other words": {func(text, yes string) []string {
			return []string{agentRow(text), personRow("no "+yes[4:]+" is not good yet", nil)}
		}, "open", "has more than yes"},
		"a no of the agent": {func(text, yes string) []string {
			return []string{agentRow(text), agentRow("no " + yes[4:])}
		}, "open", "only the person passes gate-5; remedy"},
		"other words with the number": {func(text, yes string) []string {
			return []string{agentRow(text), personRow(yes+" once the pump is quiet", nil)}
		}, "open", "has more than yes"},
		"a text that lost its first sentence": {func(text, yes string) []string {
			return []string{agentRow(text[len(text)-180:]), personRow(yes, nil)}
		}, "open", "no message of yours in this chat has the text of the gate"},
		"no answer":          {func(text, _ string) []string { return []string{agentRow(text)} }, "open", "only the person passes gate-5; remedy"},
		"no question":        {func(_, yes string) []string { return []string{personRow(yes, nil)} }, "open", "no message of yours in this chat has the text of the gate"},
		"a part of the text": {func(text, yes string) []string { return []string{agentRow(text[len(text)-40:]), personRow(yes, nil)} }, "open", "no message of yours in this chat has the text of the gate"},
		"a yes alone":        {func(text, _ string) []string { return []string{agentRow(text), personRow("yes", nil)} }, "open", "only the person passes gate-5; remedy"},
		"another number": {func(text, _ string) []string {
			return []string{agentRow(text), personRow("yes 9", nil), personRow("yes 09", nil)}
		}, "open", "only the person passes gate-5; remedy"},
		"taken back": {func(text, yes string) []string {
			return []string{agentRow(text), personRow(yes, nil), personRow("no, wait", nil)}
		}, "open", "may take it back"},
		"the agent itself": {func(text, yes string) []string { return []string{agentRow(text), agentRow(yes)} }, "open", "only the person passes gate-5; remedy"},
		"another session": {func(text, yes string) []string {
			return []string{agentRow(text), personRow(yes, map[string]any{"origin": map[string]any{"kind": "peer"}})}
		}, "open", "only the person passes gate-5; remedy"},
		"a scheduled task": {func(text, yes string) []string {
			return []string{agentRow(text), personRow(yes, map[string]any{"scheduledTaskId": "t"})}
		}, "open", "only the person passes gate-5; remedy"},
		"no mark": {func(text, yes string) []string {
			return []string{agentRow(text), personRow(yes, map[string]any{"origin": nil})}
		}, "open", "cannot tell who sent the answer"},
		"a button": {func(text, yes string) []string {
			return []string{agentRow(text), personRow(yes, map[string]any{"textNotTyped": true})}
		}, "open", "tapped or suggested"},
		"another chat": {func(text, yes string) []string {
			return []string{agentRow(text), personRow(yes, map[string]any{"sessionId": "c2"})}
		}, "open", "only the person passes gate-5; remedy"},
		"the number for something else": {func(text, yes string) []string {
			return []string{agentRow(text), agentRow("Shall I delete the old files? Type " + yes), personRow(yes, nil)}
		}, "open", "to something else after the question"},
	} {
		gate, chat, text, yes, _ := start(t)
		chat(c.rows(text, yes)...)
		if got, out := gate(); got != c.want || !strings.Contains(out, c.says) {
			t.Errorf("%s: the gate is %s, want %s: %s", name, got, c.want, out)
		}
	}

	gate, chat, text, yes, again := start(t)
	chat(agentRow(text), personRow(yes, nil))
	if got, out := gate(); got != "passed" {
		t.Fatalf("the first yes: %s", out)
	}
	if got, out := again(); got != "open" || strings.Contains(out, "type: "+yes) {
		t.Errorf("the old yes and a new text: %s, %s", got, out)
	}
}
