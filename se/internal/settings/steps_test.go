package settings

import (
	"strings"
	"testing"

	"se/internal/msg"
)

// end asks for the words that end the step 1.1 with the output, as the command of the agent does.
func (c *chat) end(output, named string) (words, question, doubt string) {
	c.t.Helper()
	c.w.Look("s-1")
	return c.endNow(output, named)
}

// endNow is end with no hook of a tool before it.
func (c *chat) endNow(output, named string) (words, question, doubt string) {
	c.t.Helper()
	args := map[string]any{"step": "1.1", "label": "1.1 Vision", "output": output}
	if named != "" {
		args["words"] = named
	}
	ms, err := c.x.h.Ask(WordName, &msg.Request{Kind: WordName, Args: args, Actor: "agent", Session: "s-1"})
	if err != nil {
		c.t.Fatal(err)
	}
	a := ms[0].(*msg.Answer)
	if a.NeedsPerson {
		return "", a.Text, strings.Join(a.Lines, "; ")
	}
	return a.Text, "", ""
}

// asked gives a chat where the question for the output "one" went out at the end of the agent's message.
func asked(t *testing.T) *chat {
	t.Helper()
	c := talk(t)
	c.types("let's write the vision")
	_, q, _ := c.end("one", "")
	c.says("# Vision\n\nA rig that tests brakes.\n\n" + q)
	return c
}

// serves: F8.d
// The words of the person end the step: free text, at rest or while the agent works, and SE gives their message and not the
// agent's copy.
func TestTheWordsOfThePersonEndAStep(t *testing.T) {
	c := asked(t)
	c.types("Good, take it - the \"brakes\" are right!")
	if words, q, doubt := c.end("one", "good, take it - the brakes are right"); words != "Good, take it - the \"brakes\" are right!" {
		t.Errorf("%q %q %q", words, q, doubt)
	}
	c = asked(t)
	c.types("wait")
	c.row(working("ok, good"))
	c.hear("ok, good")
	if words, q, doubt := c.end("one", "ok, good"); words != "ok, good" {
		t.Errorf("while the agent works: %q %q %q", words, q, doubt)
	}
}

// serves: F8.d
// What is no answer of the person to the question for this output ends nothing. SE says why and gives the question again.
func TestWhatEndsNoStep(t *testing.T) {
	const good = "good, take it"
	for name, c := range map[string]struct {
		do           func(*chat) (output, named string)
		doubt        string
		beforeTheAsk bool
	}{
		"nobody answered":          {do: func(c *chat) (string, string) { return "one", good }, doubt: "typed nothing since"},
		"other words than theirs":  {do: func(c *chat) (string, string) { c.types("no, shorter"); return "one", good }, doubt: "is another one"},
		"a part of their words":    {do: func(c *chat) (string, string) { c.types("not good, take it back"); return "one", good }, doubt: "is another one"},
		"no words named":           {do: func(c *chat) (string, string) { c.types(good); return "one", "" }, doubt: "does not name"},
		"the output changed since": {do: func(c *chat) (string, string) { c.types(good); return "two", good }, doubt: "the output changed"},
		"they said more after it":  {do: func(c *chat) (string, string) { c.types(good); c.types("no, wait"); return "one", good }, doubt: "typed nothing since|is another one"},
		"more waits in the queue":  {do: func(c *chat) (string, string) { c.types(good); c.row(queue("enqueue", "no, wait")); return "one", good }, doubt: "a message waits"},
		"tapped": {do: func(c *chat) (string, string) {
			c.types(good, map[string]any{"textNotTyped": true})
			return "one", good
		}, doubt: "tapped"},
		"an unknown mark": {do: func(c *chat) (string, string) { c.types(good, map[string]any{"turnOrigin": "new"}); return "one", good }, doubt: "cannot tell"},
		"a scheduled task": {do: func(c *chat) (string, string) {
			c.types(good, map[string]any{"scheduledTaskId": "t"})
			return "one", good
		}, doubt: "typed nothing since"},
		"another session":               {do: func(c *chat) (string, string) { c.types(good, from("peer")); return "one", good }, doubt: "typed nothing since"},
		"a row that nobody heard":       {do: func(c *chat) (string, string) { c.row(user(good, human())); return "one", good }, doubt: "typed nothing since"},
		"the question went out before":  {do: func(c *chat) (string, string) { c.says("The rig has two parts."); c.types(good); return "one", good }, doubt: "typed nothing since"},
		"the record lacks the question": {do: func(c *chat) (string, string) { c.record = nil; c.types(good); return "one", good }, doubt: "cannot tell"},
	} {
		x := asked(t)
		output, named := c.do(x)
		words, q, doubt := x.end(output, named)
		ok := false
		for _, d := range strings.Split(c.doubt, "|") {
			ok = ok || strings.Contains(doubt, d)
		}
		if words != "" || !strings.HasPrefix(q, "Is step 1.1 Vision of SE right as you see it here?") || !ok {
			t.Errorf("%s: words %q, doubt %q, question %q", name, words, doubt, q)
		}
	}
	c := talk(t) // an answer before the question
	c.types(good)
	c.end("one", "")
	if words, _, _ := c.end("one", good); words != "" {
		t.Errorf("words of before the question: %q", words)
	}
	c = asked(t) // a message that no look settled yet
	c.hear(good)
	c.row(user(good, human()))
	if words, _, doubt := c.endNow("one", good); words != "" || !strings.Contains(doubt, "cannot tell yet") {
		t.Errorf("before a look: %q %q", words, doubt)
	}
	c = talk(t) // SE hears nothing in this session
	c.end("one", "")
	if _, _, doubt := c.end("one", good); !strings.Contains(doubt, "sees no message") {
		t.Errorf("a session with no hook: %q", doubt)
	}
}

// One answer is for one step, and each question leads to a new one: nobody is locked out.
func TestAfterEachDoubtThePersonCanAnswer(t *testing.T) {
	c := asked(t)
	c.types("what does it mean?")
	c.says("It is what the rig is for.")
	c.types("good")
	_, q, doubt := c.end("one", "good")
	if doubt == "" {
		t.Fatal("words after another message of the agent count")
	}
	c.says("Again, please:\n" + q)
	c.types("yes, good")
	if words, _, doubt := c.end("one", "yes, good"); words != "yes, good" {
		t.Errorf("%q %q", words, doubt)
	}
	_, q, _ = c.end("two", "yes, good")
	c.says(q)
	c.types("fine")
	if words, _, doubt := c.end("two", "fine"); words != "fine" {
		t.Errorf("the changed output: %q %q", words, doubt)
	}
}
