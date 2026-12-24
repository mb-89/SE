package bridgehead

import (
	"testing"

	sio "se/internal/io"
)

// Two projects of one call let it pass: the agent reads what each of them says, and the call gets its new input once.
func TestTheAnswerOfTwoProjects(t *testing.T) {
	var none sio.Answer
	a := sio.Answer{Context: "one", Input: "x"}
	b := sio.Answer{Context: "two", Input: "x", Notice: "m"}
	c := sio.Answer{Input: "x"}
	for _, w := range []struct{ a, b, want sio.Answer }{
		{none, b, b}, {a, none, a}, {a, a, a}, {a, c, a}, {c, a, a},
		{a, b, sio.Answer{Context: "one\ntwo", Input: "x", Notice: "m"}}, {a, sio.Answer{Context: "two"}, sio.Answer{Context: "one\ntwo", Input: "x"}},
	} {
		if got := with(w.a, w.b); got != w.want {
			t.Errorf("%+v and %+v: %+v; want %+v", w.a, w.b, got, w.want)
		}
	}
}
