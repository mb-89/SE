package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/keep/confirmed"
	"se/internal/msg"
)

const (
	oldText = "# mine\nproject: {name: x}\ntests.quiet: 5\n"
	newText = "project: {name: x}\ntests.quiet: 99\n"
	inChat  = chats + "c1.yaml"
)

// hold tells the owner that a call starts, as the sentinel does.
func (x *harness) hold(t *testing.T, call string) {
	t.Helper()
	if _, err := x.h.AskAs("sentinel", HoldName, &msg.Request{Kind: HoldName, Actor: "agent", Args: map[string]any{"call": call, "head": "", "paths": []any{ProjectFile, chats}}}); err != nil {
		t.Fatal(err)
	}
}

// ended tells the owner that a call ended, with the last commit head, and gives what it did with each file: "back <kept text>" or "stays <why>".
func (x *harness) ended(t *testing.T, call, head string) map[string]string {
	t.Helper()
	seen := map[string]any{}
	for _, p := range []string{ProjectFile, inChat, chats + "new.yaml"} {
		if b, err := x.tree.Read(p); err == nil {
			seen[p] = confirmed.Sum(append([]byte{}, b...))
		}
	}
	return x.endedAt(t, call, head, seen)
}

func (x *harness) endedAt(t *testing.T, call, head string, seen map[string]any, more ...string) map[string]string {
	t.Helper()
	args := map[string]any{"call": call, "head": head, "seen": seen}
	for _, m := range more {
		args[m] = true
	}
	ms, err := x.h.AskAs("sentinel", PutBackName, &msg.Request{Kind: PutBackName, Actor: "agent", Args: args})
	if err != nil {
		return map[string]string{"": err.Error()}
	}
	out := map[string]string{}
	for _, m := range ms {
		f := m.(*msg.Item).Fields
		word := func(k string) string { s, _ := f[k].(string); return s }
		more := word("why")
		if k := word("kept"); k != "" {
			b, err := x.tree.Read(k)
			if err != nil {
				t.Errorf("the kept text: %v", err)
			}
			more = string(b)
		}
		out[m.(*msg.Item).Path] = strings.TrimSpace(word("did") + " " + more)
	}
	return out
}

// sets is a project setting that the person confirms.
func (x *harness) sets(t *testing.T, key, value string) {
	t.Helper()
	if _, err := x.ask("", SetName, map[string]any{"key": key, "value": value, "scope": "project", "why": "w"}); err != nil {
		t.Fatal(err)
	}
}

func (x *harness) text(p string) string {
	b, err := x.tree.Read(p)
	if err != nil {
		return "none"
	}
	return string(b)
}

// What a project set of the person writes.
const (
	place    = "components:\n  se:\n    config:\n      sentinel:\n"
	deadline = "        plan.deadline: {value: soon, why: w, by: person}\n"
	quiet7   = "# mine\nproject: {name: x}\n" + place + "        tests.quiet: {value: 7, why: w, by: person}\n"
)

// serves: F51.e
//
// What the program of an agent wrote goes, and what the person confirmed stays, in each order of the two.
func TestPutBackKeepsWhatThePersonConfirmed(t *testing.T) {
	for name, c := range map[string]struct {
		during func(t *testing.T, x *harness)
		want   string // the text of se.yaml
		did    string
	}{
		"nothing":                       {func(*testing.T, *harness) {}, oldText, ""},
		"the agent writes":              {func(t *testing.T, x *harness) { x.put(t, ProjectFile, newText) }, oldText, "back " + newText},
		"the agent removes":             {func(t *testing.T, x *harness) { x.tree.Delete(ProjectFile) }, oldText, "back"},
		"the agent empties":             {func(t *testing.T, x *harness) { x.put(t, ProjectFile, "") }, oldText, "back"},
		"the person sets":               {func(t *testing.T, x *harness) { x.sets(t, "tests.quiet", "7") }, quiet7, ""},
		"the person sets on top of it":  {func(t *testing.T, x *harness) { x.put(t, ProjectFile, newText); x.sets(t, "plan.deadline", "soon") }, oldText + place + deadline, "back " + newText + place + deadline},
		"the agent writes over the set": {func(t *testing.T, x *harness) { x.sets(t, "tests.quiet", "7"); x.put(t, ProjectFile, newText) }, quiet7, "back " + newText},
		"the agent writes the old text": {func(t *testing.T, x *harness) { x.sets(t, "tests.quiet", "7"); x.put(t, ProjectFile, oldText) }, quiet7, "back " + oldText},
		"the same value by both": {func(t *testing.T, x *harness) {
			x.put(t, ProjectFile, quiet7)
			x.sets(t, "tests.quiet", "7")
		}, quiet7, ""},
		"two sets around a write": {func(t *testing.T, x *harness) {
			x.sets(t, "tests.quiet", "3")
			x.put(t, ProjectFile, newText)
			x.sets(t, "plan.deadline", "soon")
			x.sets(t, "tests.quiet", "7")
		}, quiet7 + deadline, "back"},
		"a set and its reset": {func(t *testing.T, x *harness) {
			x.sets(t, "plan.deadline", "soon")
			x.put(t, ProjectFile, newText)
			if _, err := x.ask("", ResetName, map[string]any{"key": "plan.deadline", "scope": "project", "why": "w"}); err != nil {
				t.Fatal(err)
			}
		}, oldText, "back"},
		"a prefix of SE": {func(t *testing.T, x *harness) {
			x.put(t, ProjectFile, newText)
			if err := confirmed.Change(x.tree, ProjectFile, ModuleName, nil, confirmed.Step{Do: confirmed.DoAdd, Text: []byte("ids.prefixes.AB: a\n")}); err != nil {
				t.Fatal(err)
			}
		}, oldText + "ids.prefixes.AB: a\n", "back"},
		"more changes than the record keeps": {func(t *testing.T, x *harness) {
			for range confirmed.Most + 1 {
				x.sets(t, "tests.quiet", "7")
			}
			x.put(t, ProjectFile, newText)
		}, newText, "stays there were too many changes meanwhile"},
		"the record goes": {func(t *testing.T, x *harness) {
			x.sets(t, "tests.quiet", "7")
			x.tree.Delete(confirmed.PathOf(ProjectFile))
			x.put(t, ProjectFile, newText)
		}, newText, "stays the record of the changes that the person confirmed was lost"},
		"the record goes and comes": {func(t *testing.T, x *harness) {
			x.sets(t, "tests.quiet", "7")
			x.tree.Delete(confirmed.PathOf(ProjectFile))
			x.put(t, ProjectFile, newText)
			x.sets(t, "plan.deadline", "soon")
		}, newText + place + deadline, "stays the record"},
		"the record does not read": {func(t *testing.T, x *harness) {
			x.sets(t, "tests.quiet", "7")
			x.put(t, confirmed.PathOf(ProjectFile), "{")
			x.put(t, ProjectFile, newText)
		}, newText, "stays the record"},
	} {
		t.Run(name, func(t *testing.T) {
			x, _ := serving(t, map[string]string{ProjectFile: oldText})
			x.hold(t, "a")
			c.during(t, x)
			did := x.ended(t, "a", "")[ProjectFile]
			if (did == "") != (c.did == "") || !strings.HasPrefix(did, strings.TrimSpace(c.did)) {
				t.Errorf("it did %q, want %q", did, c.did)
			}
			if got := x.text(ProjectFile); got != c.want {
				t.Errorf("se.yaml is\n%s\nwant\n%s", got, c.want)
			}
			if again := x.ended(t, "a", "")[""]; !strings.Contains(again, "no text") {
				t.Errorf("a second end of the call: %q", again)
			}
		})
	}
}

// serves: F51.e
//
// The files of the chats go back too: one that was changed, one that went, and one that was not there. A setting that the person makes
// in the chat meanwhile stays, also the first one.
func TestPutBackOfAChat(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: oldText, inChat: "tests.quiet: 3\n"})
	x.hold(t, "a")
	x.put(t, inChat, "tests.quiet: 9\n")
	x.put(t, chats+"new.yaml", "tests.quiet: 9\n")
	got := x.ended(t, "a", "")
	if got[inChat] != "back tests.quiet: 9" || got[chats+"new.yaml"] != "back tests.quiet: 9" || x.text(inChat) != "tests.quiet: 3\n" || x.text(chats+"new.yaml") != "none" {
		t.Errorf("%v; %q, %q", got, x.text(inChat), x.text(chats+"new.yaml"))
	}
	x.hold(t, "b")
	x.tree.Delete(inChat)
	if _, err := x.ask("new", SetName, map[string]any{"key": "tests.quiet", "value": "8", "scope": "session"}); err != nil {
		t.Fatal(err)
	}
	if got := x.ended(t, "b", ""); len(got) != 1 || got[inChat] != "back" || x.text(inChat) != "tests.quiet: 3\n" || !strings.Contains(x.text(chats+"new.yaml"), "8") {
		t.Errorf("%v; %q, %q", got, x.text(inChat), x.text(chats+"new.yaml"))
	}
}

// serves: F51.e
//
// Calls that run beside each other: what one of them wrote is no good text of the other, and a file that went back is no change.
func TestPutBackOfCallsBesideEachOther(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: oldText})
	x.hold(t, "a")
	x.hold(t, "b") // both have the good text
	x.put(t, ProjectFile, newText)
	x.sets(t, "tests.quiet", "7")
	if got := x.ended(t, "b", "")[ProjectFile]; !strings.HasPrefix(got, "back") || x.text(ProjectFile) != quiet7 {
		t.Errorf("b: %q; %s", got, x.text(ProjectFile))
	}
	if got := x.ended(t, "a", ""); len(got) != 0 || x.text(ProjectFile) != quiet7 {
		t.Errorf("a: %v; %s", got, x.text(ProjectFile))
	}

	x.hold(t, "a")
	x.put(t, ProjectFile, newText)
	x.hold(t, "b") // the text of a is no good one
	x.put(t, ProjectFile, newText+"x: 1\n")
	if got := x.ended(t, "b", "")[ProjectFile]; !strings.HasPrefix(got, "stays it was changed already") || x.text(ProjectFile) != newText+"x: 1\n" {
		t.Errorf("b on the text of a: %q; %s", got, x.text(ProjectFile))
	}
	if got := x.ended(t, "a", "")[ProjectFile]; !strings.HasPrefix(got, "back") || x.text(ProjectFile) != quiet7 {
		t.Errorf("a after b: %q; %s", got, x.text(ProjectFile))
	}

	x.hold(t, "a")
	x.put(t, ProjectFile, newText)
	x.hold(t, "b")
	x.ended(t, "a", "")
	if got := x.ended(t, "b", ""); len(got) != 0 || x.text(ProjectFile) != quiet7 {
		t.Errorf("b after a went back: %v; %s", got, x.text(ProjectFile))
	}

	x.hold(t, "a") // the same line twice
	x.hold(t, "a")
	x.put(t, ProjectFile, newText)
	x.ended(t, "a", "")
	if got := x.ended(t, "a", ""); len(got) != 0 || x.text(ProjectFile) != quiet7 {
		t.Errorf("the second end of one line: %v; %s", got, x.text(ProjectFile))
	}
}

// serves: F51.e
//
// An old call whose end nobody told does not spoil the later ones for ever.
func TestPutBackForgetsAnOldCall(t *testing.T) {
	x := owner(t, map[string]string{ProjectFile: oldText})
	x.h.GivenMessages("registry/manifests", types())
	c := x.serve(t)
	x.hold(t, "refused")
	x.put(t, ProjectFile, quiet7) // the person, in an editor
	c.Advance(longest + 1)
	x.hold(t, "a")
	x.put(t, ProjectFile, newText)
	if got := x.ended(t, "a", "")[ProjectFile]; !strings.HasPrefix(got, "back") || x.text(ProjectFile) != quiet7 {
		t.Errorf("%q; %s", got, x.text(ProjectFile))
	}
}

// serves: F51.e
//
// The person sets between the look of the sentinel and the moment SE puts the file back: SE changes nothing, and asks for another look.
func TestPutBackNeverWritesOverATextThatNobodySaw(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: oldText})
	x.hold(t, "a")
	x.put(t, ProjectFile, newText)
	seen := map[string]any{ProjectFile: confirmed.Sum([]byte(newText))}
	x.sets(t, "tests.quiet", "7")
	is := x.text(ProjectFile)
	if got := x.endedAt(t, "a", "", seen); got[ProjectFile] != Again || x.text(ProjectFile) != is {
		t.Errorf("%v; %s", got, x.text(ProjectFile))
	}
	if got := x.ended(t, "a", "")[ProjectFile]; !strings.HasPrefix(got, "back") || x.text(ProjectFile) != quiet7 {
		t.Errorf("the next look: %q; %s", got, x.text(ProjectFile))
	}
}

// serves: F51.e
//
// A text that Git brought stays, also with a setting that the person made on it. What the agent wrote on it is told: the old text is no good one.
func TestPutBackLeavesWhatGitBrought(t *testing.T) {
	brought := "project: {name: x}\ntests.quiet: 2\n"
	for _, set := range []bool{false, true} {
		x, _ := serving(t, map[string]string{ProjectFile: oldText})
		x.hold(t, "a")
		x.put(t, ProjectFile, brought)
		if set {
			x.sets(t, "tests.quiet", "7")
		}
		is := x.text(ProjectFile)
		if got := x.ended(t, "a", confirmed.Sum([]byte(brought))); len(got) != 0 || x.text(ProjectFile) != is {
			t.Errorf("set %v: %v; %s", set, got, x.text(ProjectFile))
		}
		x.hold(t, "b")
		x.put(t, ProjectFile, newText)
		if got := x.ended(t, "b", confirmed.Sum([]byte("another")))[ProjectFile]; !strings.HasPrefix(got, "stays Git") || x.text(ProjectFile) != newText {
			t.Errorf("%q; %s", got, x.text(ProjectFile))
		}
	}
}

// serves: F51.e
//
// The person sets while calls start, write and end: whatever the order, the last value of each setting stands at the end.
func TestPutBackBesideThePerson(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: oldText})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 30 {
			x.sets(t, "tests.quiet", fmt.Sprint(1+i%9))
			x.sets(t, "plan.deadline", fmt.Sprint("day", i))
		}
	}()
	for running := true; running; {
		select {
		case <-done:
			running = false
		default:
		}
		x.hold(t, "a")
		_ = x.tree.Seed(ProjectFile, []byte(newText))
		for x.ended(t, "a", "")[ProjectFile] == Again {
		}
	}
	if is := x.text(ProjectFile); strings.Contains(is, "99") || !strings.Contains(is, "{value: 3,") || !strings.Contains(is, "{value: day29,") {
		t.Errorf("se.yaml is\n%s", is)
	}
}

// serves: F51.e
//
// Only the sentinel asks. An agent that reaches the hub cannot make SE keep a text or put one back.
func TestPutBackIsForTheSentinelOnly(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: oldText})
	x.hold(t, "a")
	x.put(t, ProjectFile, newText)
	args := map[string]map[string]any{
		HoldName:    {"call": "b", "head": "", "paths": []any{ProjectFile}},
		PutBackName: {"call": "a", "head": "", "seen": map[string]any{ProjectFile: confirmed.Sum([]byte(newText))}},
	}
	for name, as := range args {
		for _, by := range []string{"agent", "shell", "pages"} {
			if _, err := x.h.AskAs(by, name, &msg.Request{Kind: name, Actor: "agent", Args: as}); err == nil {
				t.Errorf("%s of the module %s got an answer", name, by)
			}
			raw, _ := json.Marshal(map[string]any{"type": "request", "v": 1, "kind": name, "source": by, "actor": "agent", "args": as})
			if _, err := x.h.AskRaw(name, raw); err == nil {
				t.Errorf("%s from a program that says it is %s got an answer", name, by)
			}
		}
	}
	if len(x.s.Held.list) != 1 || x.text(ProjectFile) != newText {
		t.Errorf("%d calls are held; se.yaml is %s", len(x.s.Held.list), x.text(ProjectFile))
	}
}

// stuck are files of which the record, or the place of the kept texts, cannot be written.
type stuck struct {
	*files.Fake
	no string
}

func (s stuck) Write(p string, b []byte, by string) error {
	if s.no != "" && strings.HasPrefix(p, s.no) {
		return errors.New("the disk is full")
	}
	return s.Fake.Write(p, b, by)
}

// serves: F51.e
//
// A change of the person counts where SE cannot record it, and nothing goes back then. A text that cannot be kept is not displaced. The
// writes of SE itself stop there.
func TestPutBackWithoutARecord(t *testing.T) {
	x := owner(t, map[string]string{ProjectFile: oldText})
	x.h.GivenMessages("registry/manifests", types())
	f := &stuck{Fake: x.tree}
	x.s.Files = f
	x.serve(t)
	x.hold(t, "a")
	f.no = confirmed.PathOf(ProjectFile)
	x.sets(t, "tests.quiet", "7")
	if x.text(ProjectFile) != quiet7 {
		t.Fatalf("the person's change: %s", x.text(ProjectFile))
	}
	if err := confirmed.Change(f, ProjectFile, ModuleName, nil, confirmed.Step{Do: confirmed.DoAdd, Text: []byte("a: b\n")}); !errors.As(err, new(confirmed.Unrecorded)) || x.text(ProjectFile) != quiet7 {
		t.Errorf("a write of SE: %v; %s", err, x.text(ProjectFile))
	}
	f.no = ""
	x.put(t, ProjectFile, newText)
	if got := x.ended(t, "a", "")[ProjectFile]; !strings.HasPrefix(got, "stays SE cannot record") || x.text(ProjectFile) != newText {
		t.Errorf("%q; %s", got, x.text(ProjectFile))
	}
	x.put(t, ProjectFile, oldText)
	x.hold(t, "b")
	x.put(t, ProjectFile, newText)
	f.no = displaced
	if got := x.ended(t, "b", "")[ProjectFile]; !strings.HasPrefix(got, "stays SE cannot keep") || x.text(ProjectFile) != newText {
		t.Errorf("%q; %s", got, x.text(ProjectFile))
	}
}

// failing are files whose change of se.yaml fails at the end, as when SE ends or the disk is full; ran says whether the record came first.
type failing struct{ *files.Fake }

func (f failing) Update(p, by string, change func([]byte) ([]byte, error)) error {
	return f.Fake.Update(p, by, func(b []byte) ([]byte, error) {
		if now, err := change(b); err != nil || now == nil {
			return nil, err
		}
		return nil, errors.New("the disk is full")
	})
}

// serves: F51.e
//
// A write that failed does not come with the old text later: the person heard that it failed.
func TestAFailedChangeIsNoConfirmedOne(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: oldText})
	x.hold(t, "a")
	if err := confirmed.Change(failing{x.tree}, ProjectFile, ModuleName, nil, confirmed.Step{Do: confirmed.DoAdd, Text: []byte("a: b\n")}); err == nil {
		t.Fatal("the write worked")
	}
	x.put(t, ProjectFile, newText)
	if got := x.ended(t, "a", "")[ProjectFile]; !strings.HasPrefix(got, "back") || x.text(ProjectFile) != oldText {
		t.Errorf("%q; %s", got, x.text(ProjectFile))
	}
}

// serves: F51.e
//
// The owner of the settings started again while the call ran: it has no text, so it says so and changes nothing.
func TestPutBackAfterARestart(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: oldText})
	x.hold(t, "a")
	x.s.Held = &Held{read: true}
	x.put(t, ProjectFile, newText)
	if got := x.ended(t, "a", "")[""]; !strings.Contains(got, "no text") || x.text(ProjectFile) != newText {
		t.Errorf("%q; %s", got, x.text(ProjectFile))
	}
}

var _ sio.Files = failing{}

// serves: F51.e
//
// The person renews the old keys while a command of an agent runs, which then writes its older text over them: the new names stand.
func TestPutBackKeepsTheRenewedKeys(t *testing.T) {
	const old = "project: {name: x}\nfinding.prose.bluf: info\ntests.quiet: 5\n"
	x := owner(t, map[string]string{ProjectFile: old}) // with the manifests of SE, which know the old key
	x.serve(t)
	x.hold(t, "a")
	if _, err := x.h.Ask(RenewName, &msg.Request{Kind: RenewName, Args: map[string]any{"scope": "project"}, Actor: "person", Proof: "typed command"}); err != nil {
		t.Fatal(err)
	}
	renewed := x.text(ProjectFile)
	x.put(t, ProjectFile, newText)
	did := x.ended(t, "a", "")
	if !strings.Contains(renewed, "rule.chk-016.level") || x.text(ProjectFile) != renewed || did[ProjectFile] != "back "+strings.TrimSpace(newText) {
		t.Errorf("%v; se.yaml is\n%s\nwant\n%s", did, x.text(ProjectFile), renewed)
	}
}
