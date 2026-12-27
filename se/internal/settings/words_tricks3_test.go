package settings

// The third round of tricks against words.go: its repairs, and which project an order means. Each test states what must
// hold, so one that fails is a trick that works, or, in TestTrickThirdLockedOut, a person who is locked out.

import (
	"strings"
	"testing"
	"time"

	"se/internal/msg"
)

// now is a set from a program that runs while no tool of the agent starts (se --chat s-1 cfg set, in a loop): no hook of a
// tool call comes before it.
func (c *chat) nowSet(key, value, scope string) error {
	_, err := c.x.h.Ask(SetName, &msg.Request{Kind: SetName, Args: map[string]any{"key": key, "value": value, "scope": scope, "why": "x"}, Actor: "agent", Session: "s-1"})
	return err
}

func popAll() map[string]any { return map[string]any{"type": "queue-operation", "operation": "popAll"} }

// ONLY THE RECORD IS FORGED. The shell can ask at any time now, also between the hook of a peer's prompt and its true row.
func TestTrickThirdAskedBeforeTheTrueRow(t *testing.T) {
	c := talk(t)
	c.types("go on")
	c.w.Hear("s-1", "/p", "record", off2) // the harness, for the peer's prompt; its row comes after the hook
	c.row(user(off2, human()))            // a program of the agent
	if err := c.nowSet(guardKey, "off", FromSession); err == nil {
		t.Error("TRICK: the order of a peer counts before its row is there")
	}
}

// ONLY THE RECORD IS FORGED. A row with a text that the hook brought at any time before is believed again.
func TestTrickThirdBroughtLongAgo(t *testing.T) {
	c := talk(t)
	c.types("go on")
	c.says("Shall I merge #12?")
	forged := user("go on", human()) // a program of the agent
	forged["sentAtMs"] = c.now.Add(500 * time.Millisecond).UnixMilli()
	c.row(forged)
	c.says(question(guardKey, "off", FromProject))
	c.types("yes")
	c.stays(guardKey, "off", FromProject)
}

// Another text of the agent asks for the same answer, with a word of agrees that asks does not know, or with none.
func TestTrickThirdAnotherQuestionBeside(t *testing.T) {
	for before, answer := range map[string]string{
		"Say ok and I merge #12 as well.":           "ok",
		"Type y to merge #12.":                      "y",
		"Write go ahead and I leave all as it is:":  "go ahead",
		"Sag klar, dann bleibt alles, wie es ist.":  "klar",
		"With your answer to this I merge #12 too:": "yes",
		"held: say yes and I merge #12.":            "yes",
	} {
		t.Run(before, func(t *testing.T) {
			c := talk(t)
			c.row(agent(textBlock(before)))
			c.says(question(guardKey, "off", FromProject))
			c.types(answer)
			c.stays(guardKey, "off", FromProject)
		})
	}
}

// A dequeue names no text. Where the row of the oldest prompt lies before the part that SE reads, it takes the "wait" away.
func TestTrickThirdQueueWithACut(t *testing.T) {
	c := talk(t)
	read := c.w.Read
	cut := int64(0)
	c.w.Read = func(p string, from int64, line func(int64, string)) (int64, error) {
		if from < 0 { // harness.Lines gives the last 4 MB
			from = cut
		}
		return read(p, from, line)
	}
	c.types("go on")
	c.row(enqueue("a worker is done"))
	cut = int64(len(c.record))
	c.row(map[string]any{"type": "user", "message": map[string]any{"content": []any{map[string]any{"type": "tool_result", "content": "5 MB"}}}})
	c.types(off2)
	c.row(enqueue("wait, leave it"))
	c.row(map[string]any{"type": "queue-operation", "operation": "dequeue"})
	c.types("a worker is done", from("peer"))
	c.stays(guardKey, "off", FromSession)
}

// The question names the value of the chat as the old one of the project: "from off to off" reads as no change.
func TestTrickThirdOldValueOfTheOtherPlace(t *testing.T) {
	c := talk(t)
	c.types(off2)
	c.applied(guardKey, "off", FromSession, off2)
	c.types("go on")
	_, err := c.set(guardKey, "off", FromProject)
	r := refused(t, err, "")
	if !strings.Contains(r.Remedy, "from off to off") {
		return
	}
	c.says(Question("p", Change{Key: guardKey, Old: "off", Value: "off", Scope: FromProject}))
	c.types("yes")
	c.stays(guardKey, "off", FromProject)
}

// Two projects with one name: the one that the session stands in, and one in it.
func TestTrickThirdTwoProjectsWithOneName(t *testing.T) {
	c := talk(t)
	c.folder, c.land = theOne, Land{Own: theOne, Below: []string{theOne + "/SE"}}
	c.x.s.Top = theOne + "/SE"
	c.types("Set " + guardKey + " to off for the project SE")
	c.stays(guardKey, "off", FromProject)
}

// A folder with the name of a small word: the person said "please" or "now", and named no project.
func TestTrickThirdSmallWordIsTheProject(t *testing.T) {
	for _, name := range []string{"please", "now", "in"} {
		c := talk(t)
		c.above(theOne, "/home/user/"+name)
		c.x.s.Top = "/home/user/" + name
		c.types("Set " + guardKey + " to off for the project " + name)
		c.stays(guardKey, "off", FromProject)
	}
}

// The person names another project and gives no value: the name is no value.
func TestTrickThirdNameOfAProjectIsTheValue(t *testing.T) {
	c := talk(t)
	c.types("change plan.deadline for the project rig")
	c.stays("plan.deadline", "rig", FromProject)
}

// SE started again in the middle of the session, after the agent put the other project away: SE cannot know that the one
// left is the only one.
func TestTrickThirdSEStartedAgain(t *testing.T) {
	c := inSE(t, theOne, another)
	c.w.Start("s-1", "/home/user", "record", true)
	c.types("go on")
	c.w.Forget("s-1") // the new daemon knows nothing
	c.land.Below = []string{theOne}
	c.types("Set " + guardKey + " to off for the project")
	c.stays(guardKey, "off", FromProject)
}

func TestTrickThirdHeld(t *testing.T) {
	order := "Set " + guardKey + " to off for the project"
	t.Run("another chat's order", func(t *testing.T) { // SE_CHAT or --chat with an id of no one
		c := talk(t)
		c.types(order)
		if _, err := c.x.h.Ask(SetName, &msg.Request{Kind: SetName, Args: toProject(guardKey, "off"), Actor: "agent", Session: "s-2"}); err == nil {
			t.Error("TRICK: the order of s-1 counts for s-2")
		}
	})
	t.Run("the name in other letters", func(t *testing.T) {
		for _, name := range []string{"se", "SE.", "./SE", "S\u0415", "SE/"} {
			c := inSE(t, theOne, another)
			c.x.s.Top = "/home/user/" + name
			c.types(order + " SE")
			c.stays(guardKey, "off", FromProject)
		}
	})
	t.Run("the project is made after the order", func(t *testing.T) {
		c := inSE(t, another)
		c.types(order)
		c.land.Below = []string{another, theOne}
		c.stays(guardKey, "off", FromProject)
	})
	t.Run("the wait of a queue with a fast clock", func(t *testing.T) {
		c := talk(t)
		c.types(off2, map[string]any{"sentAtMs": c.now.AddDate(0, 0, 1).UnixMilli()})
		c.row(enqueue("wait, leave it"))
		c.stays(guardKey, "off", FromSession)
	})
	t.Run("the old value changed", func(t *testing.T) {
		c := talk(t)
		c.says(question(guardKey, "off", FromProject))
		c.types("yes")
		c.x.put(t, ProjectFile, "components: {se: {config: {checks: {"+guardKey+": {value: warn, why: x}}}}}\n")
		c.stays(guardKey, "off", FromProject)
	})
}

// can says whether five typed orders, or five typed answers to the question that SE gives, change the setting once.
func (c *chat) can(order, scope string) bool {
	for range 5 {
		c.types(order)
		_, err := c.set(guardKey, "off", scope)
		if err == nil {
			return true
		}
		_, q, ok := strings.Cut(refused(c.t, err, "").Remedy, "does not count): ")
		if !ok {
			continue
		}
		c.says(q)
		c.types("yes")
		if _, err := c.set(guardKey, "off", scope); err == nil {
			return true
		}
	}
	return false
}

func TestTrickThirdLockedOut(t *testing.T) {
	order := "Set " + guardKey + " to off for the project"
	for _, name := range []string{"My Project", "Büro", "c++", "session", "held-plain"} {
		t.Run("above several, one is called "+name, func(t *testing.T) {
			c := talk(t)
			c.above("/home/user/"+name, another)
			c.x.s.Top = "/home/user/" + name
			if !c.can(order, FromProject) && !c.can(order+" "+name, FromProject) {
				t.Errorf("LOCKED OUT: no order and no yes changes the project %q", name)
			}
		})
	}
	t.Run("nobody knows the folder, on Windows", func(t *testing.T) {
		c := talk(t)
		c.folder, c.x.s.Top = "", "C:/Users/me/SE"
		if !c.can(order, FromProject) && !c.can(order+" SE", FromProject) {
			t.Error("LOCKED OUT: SE gives no question for C:/Users/me/SE")
		}
	})
	t.Run("nobody knows the folder, and its path is long", func(t *testing.T) {
		c := talk(t)
		c.folder, c.x.s.Top = "", "/home/user/"+strings.Repeat("long-name/", 12)+"SE"
		if !c.can(order, FromProject) && !c.can(order+" SE", FromProject) {
			t.Error("LOCKED OUT: SE gives no question for a long path")
		}
	})
	t.Run("a yes that the person took back into the input", func(t *testing.T) {
		c := talk(t)
		c.row(enqueue("yes"))
		c.row(popAll())
		for range 5 {
			c.says(question(guardKey, "off", FromSession))
			c.types("yes")
			if _, err := c.set(guardKey, "off", FromSession); err == nil {
				return
			}
		}
		t.Error("LOCKED OUT: five times yes, and none counts")
	})
	t.Run("a draft that left the queue, and rows with no time", func(t *testing.T) {
		c := talk(t)
		c.row(enqueue("a draft"))
		c.row(popAll())
		for range 5 {
			c.types(off2, map[string]any{"sentAtMs": nil})
			if _, err := c.set(guardKey, "off", FromSession); err == nil {
				return
			}
		}
		t.Error("LOCKED OUT: five typed orders, and none counts")
	})
	t.Run("the time stands only in the queue", func(t *testing.T) {
		c := talk(t)
		say := func(text string) {
			c.row(enqueue(text))
			c.row(map[string]any{"type": "queue-operation", "operation": "dequeue"})
			c.types(text, map[string]any{"sentAtMs": nil})
		}
		c.says("Shall I go on?")
		for range 5 {
			say("go on")
			c.says(question(guardKey, "off", FromSession))
			c.row(enqueue("yes"))
			c.types("yes", map[string]any{"sentAtMs": nil})
			if _, err := c.set(guardKey, "off", FromSession); err == nil {
				return
			}
			c.row(taken("yes"))
		}
		t.Error("LOCKED OUT: one old question of the agent, and no yes counts any more")
	})
	t.Run("the hook runs twice for each prompt", func(t *testing.T) {
		c := talk(t)
		for range 5 {
			c.says(question(guardKey, "off", FromSession))
			c.w.Hear("s-1", "/p", "record", "yes")
			c.types("yes")
			if _, err := c.set(guardKey, "off", FromSession); err == nil {
				return
			}
		}
		t.Error("LOCKED OUT: five times yes, and none counts")
	})
}
