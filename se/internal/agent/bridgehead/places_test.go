package bridgehead

import "testing"

// Two projects of one call let it pass: the agent reads what each of them says, and the call gets its new input once.
func TestTheAnswerOfTwoProjects(t *testing.T) {
	a := `{"hookSpecificOutput":{"additionalContext":"one","hookEventName":"PreToolUse","updatedInput":{"command":"x"}}}`
	b := `{"hookSpecificOutput":{"additionalContext":"two","hookEventName":"PreToolUse","updatedInput":{"command":"x"}},"systemMessage":"m"}`
	c := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"x"}}}`
	for _, w := range []struct{ a, b, want string }{
		{"", b, b}, {a, "", a}, {a, a, a}, {a, c, a}, {c, a, a},
		{a, b, `{"hookSpecificOutput":{"additionalContext":"one\ntwo","hookEventName":"PreToolUse","updatedInput":{"command":"x"}},"systemMessage":"m"}`},
	} {
		if got := both(w.a, w.b); got != w.want {
			t.Errorf("%s and %s: %s; want %s", w.a, w.b, got, w.want)
		}
	}
}
