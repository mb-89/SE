package bridgehead

import (
	"testing"

	sio "se/internal/io"
)

// Two projects of one call let it pass: the agent reads what each of them says, and the call gets its new input once.
func TestTheAnswerOfTwoProjects(t *testing.T) {
	const x = `{"command":"x"}`
	one, two := sio.Answer{Context: "one", Input: x}, sio.Answer{Context: "two", Input: x, Notice: "m"}
	silent := sio.Answer{Input: x}
	a := `{"hookSpecificOutput":{"additionalContext":"one","hookEventName":"PreToolUse","updatedInput":{"command":"x"}}}`
	b := `{"hookSpecificOutput":{"additionalContext":"two","hookEventName":"PreToolUse","updatedInput":{"command":"x"}},"systemMessage":"m"}`
	for _, w := range []struct {
		a, b sio.Answer
		want string
	}{
		{sio.Answer{}, two, b}, {one, sio.Answer{}, a}, {one, one, a}, {one, silent, a}, {silent, one, a},
		{one, two, `{"hookSpecificOutput":{"additionalContext":"one\ntwo","hookEventName":"PreToolUse","updatedInput":{"command":"x"}},"systemMessage":"m"}`},
		{sio.Answer{Context: "one"}, silent, a}, {silent, sio.Answer{Context: "one"}, a}, // only one of them has the input
	} {
		if got := string(httpForm("PreToolUse", with(w.a, w.b))); got != w.want {
			t.Errorf("%+v and %+v: %s; want %s", w.a, w.b, got, w.want)
		}
	}
}
