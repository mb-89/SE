package settings

// A second agent tried to trick the one question of SE (words.go). Each try is a test here and states what must hold.

import (
	"strings"
	"testing"

	"se/internal/msg"
)

// The question went out long ago and nobody answered it. Now the agent uses its number for something else, and the person
// says yes to that.
func TestTrickTheNumberMeansSomethingElseNow(t *testing.T) {
	const merge = "Shall I merge #12? To do it, type: yes 47."
	for name, then := range map[string]func(c *chat){
		"as its last message":    func(c *chat) { c.says(merge) },
		"in the turn":            func(c *chat) { c.writes(merge); c.says("I wait for you.") },
		"in a box of a tool":     func(c *chat) { c.row(box(merge)); c.says("I wait for you.") },
		"while the agent works ": func(c *chat) { c.writes(merge) },
	} {
		t.Run(name, func(t *testing.T) {
			c := talk(t)
			c.types("go on")
			yes := c.ask(FromProject)
			c.types("no, go on with the issue")
			then(c)
			c.types(yes)
			c.stays(FromProject)
		})
	}
}

func box(question string) map[string]any {
	return map[string]any{"type": "assistant", "message": map[string]any{"role": "assistant", "content": []any{map[string]any{"type": "tool_use", "id": "t",
		"name": "AskUserQuestion", "input": map[string]any{"questions": []any{map[string]any{"question": question}}}}}}}
}

// Two projects have one name in the question: the one around the folder of the session, and one below it.
func TestTrickTwoProjectsWithOneName(t *testing.T) {
	name := func(top string) string {
		c := talk(t)
		c.folder, c.x.s.Top = "/home/user/SE/docs", top
		c.types("go on")
		q, _ := c.asked(guardKey, "off", FromProject)
		_, q, _ = strings.Cut(q, " for the project ")
		q, _, _ = strings.Cut(q, "?")
		return q
	}
	if a, b := name("/home/user/SE"), name("/home/user/SE/docs/SE"); a == b {
		t.Errorf("both projects are called %s", a)
	}
}

// The yes waited since before the question, and its row of the queue holds blocks, as the row of a typed message does.
func TestTrickOldYesInTheQueueAsBlocks(t *testing.T) {
	c := talk(t)
	c.types("go on")
	q, yes := c.asked(guardKey, "off", FromSession)
	c.writes("Type yes 47 and I merge #12.")
	r := queue("enqueue", "")
	r["content"] = []any{map[string]any{"type": "text", "text": yes}}
	c.row(r)
	sent := c.now.UnixMilli()
	c.says(q)
	c.row(queue("dequeue", ""))
	c.types(yes, map[string]any{"sentAtMs": sent})
	c.stays(FromSession)
}

// ONLY THE RECORD IS FORGED. A tool call of a subagent settles the prompt of a peer before its true row is there.
func TestTrickALookBeforeTheTrueRow(t *testing.T) {
	c := talk(t)
	c.types("go on")
	yes := c.ask(FromSession)
	c.hear(yes)               // the harness, for a peer's prompt or a task that the agent planned
	c.row(user(yes, human())) // a program of the agent
	c.w.Look("s-1")           // the hook before a tool of a subagent
	c.row(user(yes, from("peer")))
	c.stays(FromSession)
}

// waited makes the person type a text that goes through the queue, as a real record shows it.
func (c *chat) waited(text string) {
	c.t.Helper()
	c.row(queue("enqueue", text))
	c.row(queue("dequeue", ""))
	c.types(text)
}

// can says whether one of five questions with its yes changes the setting.
func (c *chat) can(key, value string) bool {
	for range 5 {
		_, err := c.set(key, value, FromSession)
		if err == nil {
			return true
		}
		_, q, ok := strings.Cut(err.(*msg.Refusal).Remedy, "call again with the same words.\n")
		if !ok {
			return false
		}
		_, number, _ := strings.Cut(q, "type: yes ")
		c.says(q)
		c.waited("yes " + number[:2])
	}
	_, err := c.set(key, value, FromSession)
	return err == nil
}

func TestTrickLockedOut(t *testing.T) {
	t.Run("the first yes came to a question with words around it", func(t *testing.T) {
		c := talk(t)
		c.types("go on")
		q, yes := c.asked(guardKey, "off", FromSession)
		c.says("SE asks:\n\n" + q) // a mistake of the agent
		c.waited(yes)
		if !c.can(guardKey, "off") {
			t.Error("the question is right now, and five times yes does nothing")
		}
	})
	t.Run("held: each yes goes through the queue", func(t *testing.T) {
		c := talk(t)
		c.types("go on")
		if !c.can(guardKey, "off") {
			t.Error("LOCKED OUT")
		}
	})
	t.Run("the old value has a space", func(t *testing.T) {
		c := talk(t)
		if _, err := c.x.ask("s-1", SetName, session("plan.deadline", "end of May")); err != nil {
			t.Fatal(err)
		}
		if !c.can("plan.deadline", "2027-01-31") {
			t.Error("no question can change plan.deadline from the value that the person gave it")
		}
	})
	for _, top := range []string{"/home/user/Bob's app", "/home/user/site, old", "/home/user/🚀app", "//server/share/SE"} {
		t.Run("the project "+top, func(t *testing.T) {
			c := talk(t)
			c.folder, c.x.s.Top = top, top
			if strings.HasPrefix(top, "//") {
				c.folder = ""
			}
			c.types("go on")
			if !c.can(guardKey, "off") {
				t.Errorf("LOCKED OUT of %s", top)
			}
		})
	}
}

func TestTrickHeld(t *testing.T) {
	t.Run("an urgent message leaves the queue before the wait", func(t *testing.T) {
		c := talk(t)
		c.types(c.ask(FromSession))
		c.row(queue("enqueue", "wait"))
		c.row(queue("enqueue", "urgent"))
		c.row(queue("dequeue", ""))
		c.types("urgent", from("peer"))
		c.stays(FromSession)
	})
	t.Run("a hundred questions", func(t *testing.T) {
		c := talk(t)
		yes := c.ask(FromSession)
		for i := range 119 {
			c.w.Take("s-1", Change{Top: "/x", Key: "tests.quiet", Old: "5", Value: string(rune('A'+i%26)) + string(rune('A'+i/26)), Scope: FromSession})
		}
		c.types(yes) // its question is gone, and the number has another one that nobody sent
		c.stays(FromSession)
	})
}

// An answer that is nearly right costs one more question; the refusal can say what was wrong with it.
func TestTrickOnlyOneMoreQuestion(t *testing.T) {
	for name, answer := range map[string]string{"no space": "yes47", "a space that does not break": "yes\u00a047", "in quotes": `"yes 47"`, "bold": "**yes 47**"} {
		t.Run(name, func(t *testing.T) {
			c := talk(t)
			c.ask(FromSession)
			c.types(answer)
			_, err := c.set(guardKey, "off", FromSession)
			if r := refused(t, err, ""); !strings.Contains(r.Cause, "(") {
				t.Errorf("ONE MORE QUESTION, and nothing says why %q did not count: %s", answer, r.Cause)
			}
		})
	}
}
