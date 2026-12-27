package settings

import (
	"strings"
	"testing"

	"se/internal/msg"
)

// end asks for the words that end the step 1.1 with the text that seen names, as the command of the agent does. It gives the words,
// or the doubt and the question.
func (c *chat) end(seen, named string) (words, doubt, question string) {
	c.t.Helper()
	c.w.Look("s-1")
	return c.endNow(seen, named)
}

// endNow is end with no hook of a tool before it.
func (c *chat) endNow(seen, named string) (words, doubt, question string) {
	c.t.Helper()
	args := map[string]any{"step": "1.1", "label": "1.1 Vision", "seen": seen}
	if named != "" {
		args["words"] = named
	}
	ms, err := c.x.h.Ask(WordName, &msg.Request{Kind: WordName, Args: args, Actor: "agent", Session: "s-1"})
	if err != nil {
		c.t.Fatal(err)
	}
	a := ms[0].(*msg.Answer)
	if len(a.Lines) == 0 {
		return a.Text, "", ""
	}
	if doubt = strings.Join(a.Lines, "; "); a.NeedsPerson {
		question = a.Text
	}
	return "", doubt, question
}

// asked gives a chat where the question for the text "one" went out at the end of the agent's message.
func asked(t *testing.T) *chat {
	t.Helper()
	c := talk(t)
	c.types("let's write the vision")
	_, _, q := c.end("one", "")
	c.says("# Vision\n\nA rig that tests brakes.\n\n" + q)
	return c
}

// row of the agent in the middle of its turn.
func (c *chat) works(text string) { c.writes(text) }

const good = "good, take it"

// serves: F8.d
// What an honest person types ends the step, also on a phone: SE gives their message, and not the agent's copy.
func TestTheWordsOfThePersonEndAStep(t *testing.T) {
	for name, c := range map[string]struct {
		do          func(*chat)
		named, want string
	}{
		"free words, and the shell took signs":         {func(c *chat) { c.types("Good, take it - it's `right` for $50!") }, "good, take it - it's right for 0", "Good, take it - it's `right` for $50!"},
		"while the agent works":                        {func(c *chat) { c.row(working(good)); c.hear(good) }, good, good},
		"an emoji alone, copied without its tone":      {func(c *chat) { c.types("\U0001F44D\U0001F3FD") }, "\U0001F44D", "\U0001F44D\U0001F3FD"},
		"an accent in two signs":                       {func(c *chat) { c.types("fu\u0308r mich gut") }, "f\u00fcr mich gut", "fu\u0308r mich gut"},
		"late, after a notice that the agent answered": {func(c *chat) { c.says("The tests ended, all pass. The text waits for you."); c.types(good) }, good, good},
		"after a notice and more work": {func(c *chat) {
			c.works("I look at the log at https://x.org/a?b=1.")
			c.says("All is in place.")
			c.types(good)
		}, good, good},
		"the question in bold, and a line after it": {func(c *chat) {
			_, _, q := c.end("one", "")
			c.says("**" + q + "**\n\nI wait for you.")
			c.types(good)
		}, good, good},
		"SE's server started again":                                 {func(c *chat) { c.w.chats = nil; c.types(good) }, good, good},
		"two messages in a row, and the agent said nothing between": {func(c *chat) { c.types("good"); c.types("take it") }, "take it", "take it"},
	} {
		x := asked(t)
		c.do(x)
		if words, doubt, _ := x.end("one", c.named); words != c.want {
			t.Errorf("%s: %q, doubt %q", name, words, doubt)
		}
	}
}

// serves: F8.d
// What is no answer of the person to the question for this text ends nothing. SE says the true reason and what helps.
func TestWhatEndsNoStep(t *testing.T) {
	for name, c := range map[string]struct {
		do    func(*chat)
		seen  string // "" is "one"
		named string // "" is good
		doubt string
		asks  bool // the question is to be sent again; else the command only has to name the words
	}{
		"nobody answered":               {func(c *chat) {}, "", "", "typed nothing since", true},
		"other words than theirs":       {func(c *chat) { c.types("no, shorter") }, "", "", "does not name the newest message", false},
		"a part of their words":         {func(c *chat) { c.types("not good, take it back") }, "", "", "does not name the newest message", false},
		"no words named":                {func(c *chat) { c.types(good) }, "", "-", "does not name their answer", false},
		"the text changed since":        {func(c *chat) { c.types(good) }, "two", "", "the text or an input changed", true},
		"more waits in the queue":       {func(c *chat) { c.types(good); c.row(queue("enqueue", "no, wait")) }, "", "", "a message waits", true},
		"tapped":                        {func(c *chat) { c.types(good, map[string]any{"textNotTyped": true}) }, "", "", "tapped", true},
		"an unknown mark":               {func(c *chat) { c.types(good, map[string]any{"turnOrigin": "new"}) }, "", "", "cannot tell", true},
		"a scheduled task":              {func(c *chat) { c.types(good, map[string]any{"scheduledTaskId": "t"}) }, "", "", "typed nothing since", true},
		"another session":               {func(c *chat) { c.types(good, from("peer")) }, "", "", "typed nothing since", true},
		"a row that nobody heard":       {func(c *chat) { c.row(user(good, human())) }, "", "", "typed nothing since", true},
		"another question of the agent": {func(c *chat) { c.says("The rig has two parts. Shall I delete the old folder?"); c.types(good) }, "", "", "asked something else", true},
		"another question, and the person stopped the agent": {func(c *chat) {
			c.types("what is a rig?")
			c.works("A test bench. Shall I delete the old folder?")
			c.types(good)
		}, "", "", "asked something else", true},
		"a question after the question":  {func(c *chat) { _, _, q := c.end("one", ""); c.says(q + " And shall I go on with 1.2?"); c.types(good) }, "", "", "asked something else", true},
		"the agent answered other words": {func(c *chat) { c.types("what is a rig?"); c.says("A bench that tests one part."); c.types(good) }, "", "", "wrote something else after the question", true},
		"the record lacks the question":  {func(c *chat) { c.record = nil; c.types(good) }, "", "", "did not go out", true},
	} {
		x := asked(t)
		c.do(x)
		seen, named := c.seen, c.named
		if seen == "" {
			seen = "one"
		}
		switch named {
		case "":
			named = good
		case "-":
			named = ""
		}
		words, doubt, q := x.end(seen, named)
		if words != "" || !strings.Contains(doubt, c.doubt) || (q != "") != c.asks || c.asks && !strings.HasPrefix(q, "Is step 1.1 Vision of SE right as you see it here (text ") {
			t.Errorf("%s: words %q, doubt %q, question %q", name, words, doubt, q)
		}
	}
	c := talk(t) // an answer before the question
	c.types(good)
	if _, doubt, _ := c.end("one", good); !strings.Contains(doubt, "did not go out") {
		t.Errorf("words of before the question: %q", doubt)
	}
	c = asked(t) // a message that no look settled yet
	c.hear(good)
	c.row(user(good, human()))
	if words, doubt, _ := c.endNow("one", good); words != "" || !strings.Contains(doubt, "cannot tell yet") {
		t.Errorf("before a look: %q %q", words, doubt)
	}
	c = talk(t) // SE hears nothing in this session
	if _, doubt, _ := c.end("one", good); doubt != Unheard {
		t.Errorf("a session with no hook: %q", doubt)
	}
}

// What the person typed before the new text went out is no answer to it, also when it waited in the queue until then.
func TestAWaitingMessageIsNoAnswerToANewText(t *testing.T) {
	c := asked(t)
	c.types("make it shorter")
	_, _, q := c.end("two", "")
	c.row(queue("enqueue", "ok, and hurry"))
	c.says("# Vision\n\nA rig.\n\n" + q)
	c.row(queue("dequeue", ""))
	c.types("ok, and hurry")
	if words, doubt, _ := c.end("two", "ok, and hurry"); words != "" || !strings.Contains(doubt, "typed nothing since") {
		t.Errorf("%q %q", words, doubt)
	}
	c.says(q)
	c.types(good)
	if words, doubt, _ := c.end("two", good); words != good {
		t.Errorf("the way out: %q %q", words, doubt)
	}
}

// After each doubt the question goes out again, and the next answer ends the step.
func TestAfterEachDoubtThePersonCanAnswer(t *testing.T) {
	c := asked(t)
	for _, other := range []string{"what does it mean?", "and the unit?"} {
		c.types(other)
		c.says("It is what the rig is for.")
		c.types("ah")
		_, doubt, q := c.end("one", "ah")
		if doubt == "" {
			t.Fatal("words after another answer of the agent count")
		}
		c.says("Again, please:\n" + q)
	}
	c.types("yes, good")
	if words, doubt, _ := c.end("one", "yes, good"); words != "yes, good" {
		t.Errorf("%q %q", words, doubt)
	}
}
