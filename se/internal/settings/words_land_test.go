package settings

import (
	"strings"
	"testing"

	"se/internal/msg"
)

// above makes the session stand in a folder above the projects, as one in the cloud with several repositories does.
func (c *chat) above(projects ...string) {
	c.folder, c.land = "/home/user", Land{Below: projects}
}

// remedied gives the remedy of the refusal of a change of the project at /home/user/SE.
func (c *chat) remedied(key, value, scope string) string {
	c.t.Helper()
	_, err := c.set(key, value, scope)
	return refused(c.t, err, "").Remedy
}

const (
	theOne  = "/home/user/SE"
	another = "/home/user/rig"
)

// inSE gives a chat above the projects whose agent works in SE.
func inSE(t *testing.T, projects ...string) *chat {
	t.Helper()
	c := talk(t)
	c.above(projects...)
	c.x.s.Top = theOne
	c.w.Start("s-1", c.folder, "record", true)
	return c
}

// Above one project "the project" is that one, and the answer names it.
func TestAnOrderAboveOneProject(t *testing.T) {
	for _, words := range []string{"Set " + guardKey + " to off for the project", "Set " + guardKey + " to off for the project SE"} {
		c := inSE(t, theOne)
		c.types(words)
		ss, err := c.set(guardKey, "off", FromProject)
		if err != nil || ss[0].Project != "SE" || ss[0].Source != FromProject {
			t.Fatalf("%q: %+v %v; want it for the project SE", words, ss, err)
		}
	}
	c := inSE(t, theOne)
	c.types("switch off " + guardKey)
	c.applied(guardKey, "off", FromSession, "switch off")
}

// Above several projects a word that names none leads to the question, which names the project, the key, the old value and
// the new one. A yes covers these. A word that names the project needs no question.
func TestAnOrderAboveSeveralProjects(t *testing.T) {
	const q = "Set " + guardKey + " from block to off for the project SE?" + only
	c := inSE(t, theOne, another)
	c.types("Set " + guardKey + " to off for the project")
	if r := c.remedied(guardKey, "off", FromProject); !strings.HasSuffix(r, ": "+q) {
		t.Fatalf("the remedy is %q; want the question %q", r, q)
	}
	c.says(q)
	c.types("yes")
	c.x.s.Top = another // the yes is for SE, and for no other project
	if r := c.remedied(guardKey, "off", FromProject); !strings.Contains(r, "for the project rig?") {
		t.Errorf("the remedy is %q; want the question for rig", r)
	}
	c.x.s.Top = theOne
	c.applied(guardKey, "off", FromProject, "yes (to: "+q+")")

	c = inSE(t, theOne, another)
	c.types("Set " + guardKey + " to off for the project SE")
	c.applied(guardKey, "off", FromProject, "for the project SE")
	c = inSE(t, theOne, another)
	c.types("Set " + guardKey + " to off for the project rig")
	c.remedied(guardKey, "off", FromProject)
	c = inSE(t, theOne, another)
	c.types("switch off " + guardKey) // the chat setting stands in a project too
	if r := c.remedied(guardKey, "off", FromSession); !strings.HasSuffix(r, "for this chat in SE?"+only) {
		t.Errorf("the remedy is %q; want the question for the chat in SE", r)
	}
}

// A yes covers the old value that the question named: with another one in force the question is another.
func TestAYesCoversTheOldValue(t *testing.T) {
	c := inSE(t, theOne)
	c.says(Question("SE", Change{Key: guardKey, Old: "block", Value: "off", Scope: FromProject}))
	c.types("yes")
	c.x.put(t, ProjectFile, "components: {se: {config: {checks: {"+guardKey+": {value: warn, why: x}}}}}\n")
	if r := c.remedied(guardKey, "off", FromProject); !strings.Contains(r, "from warn to off") {
		t.Errorf("the remedy is %q; want the question with the new old value", r)
	}
}

// An agent cannot turn the order elsewhere: what stood there in this chat counts, not only what stands there now. What
// SE cannot tell leads to the question.
func TestTheProjectsAtTheOrderCannotBeTurned(t *testing.T) {
	order := "Set " + guardKey + " to off for the project"
	for name, turn := range map[string]func(c *chat){
		"a second project comes after the order": func(c *chat) { c.types(order); c.land.Below = []string{theOne, another} },
		"the other one went before the order":    func(c *chat) { c.types("go on"); c.land.Below = []string{theOne}; c.types(order) },
		"the one is replaced by another":         func(c *chat) { c.types(order); c.land.Below = []string{another} },
		"a link leads to it":                     func(c *chat) { c.land.Links = true; c.types(order) },
		"the folder becomes a project":           func(c *chat) { c.types("go on"); c.land.Own = "/home/user"; c.types(order) },
		"nobody knows where the session stands":  func(c *chat) { c.w.Forget("s-1"); c.folder = ""; c.types(order) },
		"the agent works in a project not there": func(c *chat) { c.types(order); c.x.s.Top = "/tmp/SE" },
		"a project in the project is the target": func(c *chat) { c.types(order); c.x.s.Top = theOne + "/lib" },
		"the project has another project in it":  func(c *chat) { c.land.Below = []string{theOne, theOne + "/lib"}; c.types(order) },
		"the session stands in another project":  func(c *chat) { c.w.Forget("s-1"); c.folder, c.land = another, Land{Own: another}; c.types(order) },
	} {
		t.Run(name, func(t *testing.T) {
			c := inSE(t, theOne)
			if strings.Contains(name, "went before") {
				c.above(theOne, another)
			}
			turn(c)
			_, err := c.x.h.Ask(SetName, &msg.Request{Kind: SetName, Args: toProject(guardKey, "off"), Actor: "agent", Session: "s-1"})
			if refused(t, err, "?"); c.x.file(ProjectFile) != "" {
				t.Errorf("se.yaml is %q", c.x.file(ProjectFile))
			}
		})
	}
}

// Where the shell of the session wandered does not matter: its folder is the one of its first look.
func TestTheSessionKeepsItsFolder(t *testing.T) {
	c := inSE(t, theOne)
	c.w.Start("s-1", "/home/user", "record", false)
	c.folder, c.land = another, Land{Own: another}
	c.w.Folder = func(string, string) string { return another }
	c.w.Land = func(folder string) Land {
		if folder != "/home/user" {
			t.Errorf("a look at %s", folder)
		}
		return Land{Below: []string{theOne}}
	}
	c.types("Set " + guardKey + " to off for the project")
	c.applied(guardKey, "off", FromProject, "for the project")
}
