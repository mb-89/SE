package bridgehead

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"se/internal/agent/start"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/voice"
)

// talk is a chat with SE, whose module voice answers with the level of the rule chk-011.
type talk struct {
	t *testing.T
	b Bridge
}

func newTalk(t *testing.T, level string, fs start.Reader) *talk {
	h, bus := static(t, Wait)
	p, err := bus.Port(voice.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := voice.Serve(p); err != nil {
		t.Fatal(err)
	}
	set, err := bus.Port("settings")
	if err == nil {
		err = set.Write(voice.SettingsName, &msg.Settings{Key: "rule.chk-011.level", Value: level, Source: "project", By: "person"})
	}
	if err != nil {
		t.Fatal(err)
	}
	return &talk{t, Bridge{Env: idEnv(""), Turns: &Turns{}, At: func(string) (Place, bool) { return Place{Hub: h, Files: fs}, true }}}
}

func (k *talk) send(event string, more map[string]any) string {
	m := map[string]any{"session_id": "s-1", "cwd": "/work/proj", "hook_event_name": event}
	for n, v := range more {
		m[n] = v
	}
	b, _ := json.Marshal(m)
	return string(k.b.Route("claude", b, http.Header{}.Get))
}

func (k *talk) prompt(text string) string {
	return k.send("UserPromptSubmit", map[string]any{"prompt": text})
}
func (k *talk) end(text string) string {
	return k.send("Stop", map[string]any{"last_assistant_message": text, "stop_hook_active": false})
}

const faulty = "The page utilizes a cache."

// A warning stops nothing: the next prompt brings it to the agent, once.
// serves: F32.h
func TestAWarningComesWithTheNextPromptOnce(t *testing.T) {
	k := newTalk(t, "warning", barWorld())
	k.prompt("go on")
	if got := k.end(faulty); got != "{}" {
		t.Errorf("the end of the turn: %s; want no word, for each one makes the agent go on", got)
	}
	got := k.prompt("thanks")
	if !strings.Contains(got, "chk-011") || !strings.Contains(got, "additionalContext") || strings.Contains(got, `"decision"`) {
		t.Errorf("the next prompt: %s; want the hint as context", got)
	}
	if got := k.prompt("and now?"); strings.Contains(got, "chk-011") {
		t.Errorf("the prompt after that: %s; want no hint", got)
	}
}

// A good message takes the hint of the one before it away, and each chat has its own.
// serves: F32.h
func TestAGoodMessageLeavesNoHint(t *testing.T) {
	k := newTalk(t, "warning", barWorld())
	k.end(faulty)
	k.end("The page has a cache.")
	if got := k.prompt("next"); strings.Contains(got, "chk-011") {
		t.Errorf("%s; want no hint", got)
	}
	k.end(faulty)
	if got := k.send("UserPromptSubmit", map[string]any{"session_id": "s-2", "prompt": "hello"}); strings.Contains(got, "chk-011") {
		t.Errorf("another chat: %s; want no hint", got)
	}
}

// At off nothing comes.
// serves: F32.h
func TestARuleThatIsOffSaysNothing(t *testing.T) {
	k := newTalk(t, "off", barWorld())
	if got := k.end(faulty) + k.prompt("next"); strings.Contains(got, "chk-011") {
		t.Errorf("%s; want no word", got)
	}
}

// At error the agent writes the message again, two times at most: then the message stands, and the next prompt brings the hint.
// serves: F32.h
func TestAnErrorIsWrittenAgainAndNeverForEver(t *testing.T) {
	for _, level := range []string{"error", "critical", "block"} {
		k := newTalk(t, level, barWorld())
		k.prompt("go on")
		for n := range maxAgain {
			if got := k.end(faulty); !strings.Contains(got, `"decision":"block"`) || !strings.Contains(got, "chk-011") {
				t.Fatalf("%s, message %d: %s; want it written again", level, n+1, got)
			}
		}
		if got := k.end(faulty); got != "{}" {
			t.Errorf("%s, the last message: %s; want it to stand", level, got)
		}
		if got := k.prompt("next"); !strings.Contains(got, "chk-011") {
			t.Errorf("%s, the next prompt: %s; want the hint", level, got)
		}
		if got := k.end(faulty); !strings.Contains(got, `"decision":"block"`) {
			t.Errorf("%s, the next turn: %s; want a new count", level, got)
		}
	}
}

// SE reads no message in a project that is not its own, and none with no hub; a chat with no message has no word.
// serves: F32.h
func TestAForeignProjectIsLeftAlone(t *testing.T) {
	k := newTalk(t, "error", files.NewFake(files.Rules{Repo: "/work/proj"}))
	if got := k.end(faulty) + k.prompt("next"); strings.Contains(got, "chk-011") {
		t.Errorf("a foreign project: %s; want no word", got)
	}
	k = newTalk(t, "error", barWorld())
	if got := k.end(" "); got != "{}" {
		t.Errorf("no message: %s", got)
	}
	k.b.At = func(string) (Place, bool) { return Place{Files: barWorld()}, true }
	if got := k.end(faulty); got != "{}" {
		t.Errorf("no hub: %s; want no word", got)
	}
}

// The person used the number, so the agent may use it alone. SE keeps no words of a chat.
// serves: F32.h
func TestTheNumbersOfThePersonAreKnown(t *testing.T) {
	k := newTalk(t, "warning", barWorld())
	k.prompt("take #12, which is a secret")
	k.end("#12 is next. It is #13.")
	if got := fmt.Sprintf("%+v", *k.b.Turns.of["s-1"]); strings.Contains(got, "secret") {
		t.Errorf("SE keeps %s; want no word of the prompt", got)
	}
	if got := k.prompt("next"); strings.Contains(got, "without #12") || !strings.Contains(got, "without #13") {
		t.Errorf("%s; want a hint on #13 alone", got)
	}
}

// A daemon runs for weeks: it keeps a bounded number of chats, and none that ended.
// serves: F32.h
func TestTheTurnsAreBounded(t *testing.T) {
	k := newTalk(t, "warning", barWorld())
	for n := range 3 * turnsMost {
		k.send("UserPromptSubmit", map[string]any{"session_id": fmt.Sprint("s-", n), "prompt": "x"})
	}
	if n := len(k.b.Turns.of); n > turnsMost {
		t.Errorf("%d chats; want at most %d", n, turnsMost)
	}
	k.prompt("x")
	k.send("SessionEnd", map[string]any{"reason": "exit"})
	if k.b.Turns.of["s-1"] != nil {
		t.Error("SE keeps a chat that ended")
	}
}
