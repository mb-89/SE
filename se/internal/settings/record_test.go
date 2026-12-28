package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/msg"
	"se/internal/resolve"
)

// agentSets makes the agent of the chat set a setting.
func (x *harness) agentSets(t *testing.T, chat, scope, key string, value any, more ...string) *msg.Settings {
	t.Helper()
	args := map[string]any{"key": key, "value": value, "scope": scope, "why": "the work needs it"}
	for _, m := range more {
		args[m] = true
	}
	ms, err := x.h.Ask(SetName, &msg.Request{Kind: SetName, Args: args, Actor: "agent", Session: chat})
	if err != nil {
		t.Fatalf("%s to %v: %v", key, value, err)
	}
	return ms[0].(*msg.Settings)
}

// undo takes changes back as the actor, in the chat s-1.
func (x *harness) undo(actor string, args map[string]any) (*msg.Answer, error) {
	return x.undoIn("s-1", actor, args)
}

func (x *harness) undoIn(chat, actor string, args map[string]any) (*msg.Answer, error) {
	ms, err := x.h.Ask(UndoName, &msg.Request{Kind: UndoName, Args: args, Actor: actor, Proof: "typed command", Session: chat})
	if err != nil {
		return nil, err
	}
	return ms[0].(*msg.Answer), nil
}

// lines gives the records of the project, each as its words.
func (x *harness) lines(t *testing.T) []string {
	t.Helper()
	rs, err := book{x.tree}.all()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range rs {
		out = append(out, fmt.Sprintf("#%d %s %s %s: %v to %v (%s)", r.No, r.By, strings.TrimPrefix(r.In, chats), r.Key, r.Was, r.Value, r.Why))
	}
	return out
}

func (x *harness) inForce(t *testing.T, chat, key string) any {
	t.Helper()
	in, err := InForce(x.h.Read(Name), chat)
	if err != nil {
		t.Fatal(err)
	}
	return in[key].Value
}

// F11.c, F11.d: a project setting that an agent changes applies, and the record names the agent, the time, the reason and the old
// value; cfg undo gives the old value back.
func TestAnAgentSetsForTheProject(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: "# mine\ncomponents:\n  se:\n    config:\n      checks:\n        tests.quiet: 7 # slow tests\n"})
	before := x.file(ProjectFile)
	s := x.agentSets(t, "s-1", FromProject, "tests.quiet", "3")
	if s.By != "agent" || fmt.Sprint(s.Was) != "7" || s.Number != 1 || s.Source != FromProject {
		t.Errorf("the answer is %+v", s)
	}
	if got := x.file(ProjectFile); !strings.Contains(got, `tests.quiet: {value: 3, why: the work needs it, by: agent, was: 7, at: "2026-12-14T09:00:00Z"} # slow tests`) {
		t.Errorf("se.yaml:\n%s", got)
	}
	var l msg.Log
	for _, m := range x.h.Made() {
		if m.Name == "log/append" && json.Unmarshal(m.Ask, &l) != nil {
			t.Fatal(string(m.Ask))
		}
	}
	if l.Text != "cfg set tests.quiet 3 (project) #1 by the agent, it was 7: the work needs it" || l.Session != "s-1" {
		t.Errorf("the log has %+v", l)
	}
	a, err := x.undo("agent", map[string]any{})
	if err != nil || a.Text != "took back 1 change" || a.Lines[0] != "tests.quiet is back from 3 to 7 for the project; #2 takes #1 back" {
		t.Fatalf("%+v %v", a, err)
	}
	if got := x.file(ProjectFile); got != before {
		t.Errorf("after the undo:\n%s\nwant\n%s", got, before)
	}
	if v := x.inForce(t, "", "tests.quiet"); fmt.Sprint(v) != "7" {
		t.Errorf("in force is %v", v)
	}
}

// A setting that nobody had set goes back to no entry at all, for the chat and for the project.
func TestUndoTakesTheEntryOut(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: "# mine\n"})
	x.agentSets(t, "s-1", FromSession, "finding.level", "off")
	x.agentSets(t, "s-1", FromProject, "finding.level", "warn")
	for _, want := range []string{"finding.level is back from warn to the default for the project; #3 takes #2 back",
		"finding.level is back from off to the value of the project for this chat; #4 takes #1 back"} {
		if a, err := x.undo("person", map[string]any{}); err != nil || a.Lines[0] != want {
			t.Errorf("%+v %v; want %q", a, err, want)
		}
	}
	if strings.Contains(x.file(ProjectFile)+x.file(ChatFile("s-1")), "finding.level") {
		t.Errorf("an entry stays: %q %q", x.file(ProjectFile), x.file(ChatFile("s-1")))
	}
	if _, err := x.undo("person", map[string]any{}); err == nil {
		t.Error("a third undo finds a change")
	}
}

// undo takes the last change of an agent and leaves those of the person (P8). A number names any change, but one that changed
// again since goes back only after that one.
func TestWhatUndoTakes(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: ""})
	x.agentSets(t, "s-1", FromSession, "finding.level", "warn")                   // 1
	x.agentSets(t, "s-2", FromSession, "finding.level", "off")                    // 2, of another chat
	if _, err := x.ask("s-1", SetName, session("tests.quiet", "9")); err != nil { // 3
		t.Fatal(err)
	}
	if a, err := x.undo("person", map[string]any{}); err != nil || !strings.HasSuffix(a.Lines[0], "#4 takes #1 back") {
		t.Fatalf("%+v %v; want the change of the agent in this chat", a, err)
	}
	if a, err := x.undo("agent", map[string]any{"number": 3}); err != nil || x.inForce(t, "s-1", "tests.quiet") != x.inForce(t, "", "tests.quiet") {
		t.Errorf("%+v %v", a, err)
	}
	x.agentSets(t, "s-1", FromProject, "tests.quiet", "3") // 6
	x.agentSets(t, "s-1", FromProject, "tests.quiet", "4") // 7
	for n, want := range map[int]string{6: "take back #7 first", 1: "#1 was taken back before", 4: "#4 took #1 back already", 99: "there is no change #99"} {
		_, err := x.undo("agent", map[string]any{"number": n})
		refused(t, err, want)
	}
	for _, n := range []int{7, 6} {
		if _, err := x.undo("agent", map[string]any{"number": n}); err != nil {
			t.Errorf("#%d: %v", n, err)
		}
	}
	if v := x.inForce(t, "", "tests.quiet"); fmt.Sprint(v) != "5" {
		t.Errorf("tests.quiet is %v; want the default", v)
	}
}

// --agent takes back what agents changed since the last retro, down to the last change of the person.
func TestUndoOfAllAgents(t *testing.T) {
	x, c := serving(t, map[string]string{ProjectFile: ""})
	x.agentSets(t, "s-1", FromProject, "plan.deadline", "2027-01-01") // before the retro
	c.Advance(time.Hour)
	if err := x.tree.Seed(".se/retros/retro-1/retro.yaml", []byte("at: "+c.Now().UTC().Format(time.RFC3339)+"\nretro: 1\n")); err != nil {
		t.Fatal(err)
	}
	c.Advance(time.Hour)
	x.agentSets(t, "s-1", FromProject, "tests.quiet", "3")
	x.agentSets(t, "s-1", FromProject, "tests.quiet", "4")
	x.agentSets(t, "s-1", FromProject, "finding.level", "off")
	if _, err := x.ask("", SetName, toProject("finding.level", "warn")); err != nil {
		t.Fatal(err)
	}
	x.agentSets(t, "s-1", FromSession, "finding.level", "off")
	a, err := x.undo("person", map[string]any{"agent": true})
	if err != nil || a.Text != "took back 3 changes" {
		t.Fatalf("%+v %v", a, err)
	}
	for key, want := range map[string]string{"plan.deadline": "2027-01-01", "tests.quiet": "5", "finding.level": "warn"} {
		if v := x.inForce(t, "s-1", key); fmt.Sprint(v) != want {
			t.Errorf("%s is %v; want %s", key, v, want)
		}
	}
}

// F51.a: an agent makes a wall stricter and takes that back, and it takes back no change by which the person made one stricter. A batch
// changes the other guards and names the walls that it left.
func TestWallsAndTheAgent(t *testing.T) {
	x := owner(t, map[string]string{ProjectFile: ""})
	x.h.GivenMessages("registry/manifests", types(), &msg.Item{Path: "m/process.yaml", Template: "manifest/1", Hash: "2", Fields: map[string]any{"element": "process",
		"sentinel": []any{map[string]any{"name": "shell.nested", "level": "block"}, map[string]any{"name": "shell.long-text", "level": "block"}}}})
	x.serve(t)
	person := toProject(wall, "off")
	if _, err := x.ask("", SetName, person); err != nil { // 1
		t.Fatal(err)
	}
	if s := x.agentSets(t, "s-1", FromProject, wall, "warn"); s.By != "agent" { // 2
		t.Errorf("stricter: %+v", s)
	}
	if _, err := x.undo("agent", map[string]any{}); err != nil || x.inForce(t, "", wall) != "off" { // 3
		t.Errorf("an agent takes its own change back: %v, %v", err, x.inForce(t, "", wall))
	}
	person["value"] = "block"
	if _, err := x.ask("", SetName, person); err != nil { // 4
		t.Fatal(err)
	}
	_, err := x.undo("agent", map[string]any{"number": 4})
	refused(t, err, "a way into the outside world")
	if _, err := x.undo("person", map[string]any{"number": 4}); err != nil { // 5
		t.Error(err)
	}
	person["value"] = "block"
	if _, err := x.ask("", SetName, person); err != nil {
		t.Fatal(err)
	}
	ms, err := x.h.Ask(SetName, &msg.Request{Kind: SetName, Args: map[string]any{"key": "guard.*", "value": "off", "scope": "session", "batch": true, "why": "a spike"},
		Actor: "agent", Session: "s-1"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, m := range ms {
		s := m.(*msg.Settings)
		got[s.Key] = fmt.Sprint(s.Value, " ", s.Note != "")
	}
	if len(got) != 3 || got[wall] != "block true" || got["guard.shell.nested"] != "off false" || got["guard.shell.long-text"] != "off false" {
		t.Errorf("the batch gives %v", got)
	}
	_, err = x.h.Ask(SetName, &msg.Request{Kind: SetName, Args: map[string]any{"key": `key == "` + wall + `"`, "value": "off", "scope": "session", "why": "x"},
		Actor: "agent", Session: "s-1"})
	refused(t, err, "only the person")
}

// An edit of se.yaml past the commands of SE comes on record at the next look, with no reason given. An entry that another machine
// wrote with a command keeps its own words, and the owner that starts again writes nothing twice.
func TestAnEditByHandComesOnRecord(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: "finding.level: warn\n"})
	hand := func(text string) {
		t.Helper()
		x.put(t, ProjectFile, text)
		if err := x.s.Follow(); err != nil {
			t.Fatal(err)
		}
	}
	hand("finding.level: \"off\"\n")
	hand("finding.level: \"off\"\nplan.deadline: {value: 2027-01-01, why: a customer, by: agent, at: \"2026-12-13T08:00:00Z\"}\n")
	hand("plan.deadline: {value: 2027-01-01, why: a customer, by: agent, at: \"2026-12-13T08:00:00Z\"}\n")
	want := []string{"#1 hand se.yaml finding.level: warn to off (no reason given)", "#2 agent se.yaml plan.deadline: <nil> to 2027-01-01 (a customer)",
		"#3 hand se.yaml finding.level: off to <nil> (no reason given)"}
	if got := x.lines(t); !slices.Equal(got, want) {
		t.Errorf("the records are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	again := &Service{Port: x.s.Port, Files: x.tree}
	if err := again.Follow(); err != nil {
		t.Fatal(err)
	}
	if got := x.lines(t); len(got) != 3 {
		t.Errorf("after a new start there are\n%s", strings.Join(got, "\n"))
	}
	if a, err := x.undo("person", map[string]any{"number": 3}); err != nil || !strings.HasPrefix(x.file(ProjectFile), "plan.deadline:") || !strings.Contains(x.file(ProjectFile), "\nfinding.level: {value: \"off\"") {
		t.Errorf("%+v %v", a, err)
	}
}

// One list says which settings are walls: that of the manifest, and the contracts have the same. A person who sets one in a shell is
// asked there.
func TestOneListOfWalls(t *testing.T) {
	walls := Walls()
	if len(walls) != 12 || !slices.Contains(walls, "guard.git.force-push") || slices.Contains(walls, "guard.shell.nested") {
		t.Errorf("the walls are %v", walls)
	}
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	there := map[string]bool{} // the settings of the guards and of the modules: a wall with none behind it would promise a guard that does nothing
	for _, m := range ms {
		for _, r := range m.Sentinel {
			there["guard."+r.Name] = true
		}
		for _, p := range m.Parameters {
			there[p.Key] = true
		}
	}
	for _, key := range walls {
		if !there[key] {
			t.Errorf("no rule and no setting stands behind the wall %s", key)
		}
	}
	b, err := os.ReadFile("../msg/contracts.cue")
	if err != nil {
		t.Fatal(err)
	}
	_, list, _ := strings.Cut(string(b), "#Walls: ")
	list, _, _ = strings.Cut(list, "\n\n")
	var cue []string
	for _, k := range strings.Split(list, "|") {
		cue = append(cue, strings.Trim(k, "\" \t\n"))
	}
	if !slices.Equal(cue, walls) {
		t.Errorf("contracts.cue has %v, and the manifest %v", cue, walls)
	}
	tools, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	set, _ := tools.Get("cfg set")
	for _, key := range walls {
		if !set.ReservedFor(map[string]any{"key": key, "scope": "session"}) {
			t.Errorf("a person sets %s in a shell with no question", key)
		}
	}
}

// wallAt gives a project whose wall has the value, set by the person, and a step for each who changes it for the project.
func wallAt(t *testing.T, value string) (x *harness, person, agent func(value string)) {
	t.Helper()
	x, _ = serving(t, map[string]string{ProjectFile: "# mine\nproject:\n"})
	person = func(value string) {
		t.Helper()
		if _, err := x.ask("", SetName, toProject(wall, value)); err != nil {
			t.Fatal(err)
		}
	}
	agent = func(value string) { t.Helper(); x.agentSets(t, "s-1", FromProject, wall, value) }
	person(value)
	return x, person, agent
}

const wall = "guard.git.force-push"

// An agent opens no wall by what it takes back. The change counts by what holds after it, in the project and in each chat, and
// not by what its record says.
func TestNoUndoOpensAWall(t *testing.T) {
	closed := func(t *testing.T, x *harness, chat string, args map[string]any) {
		t.Helper()
		before := x.file(ProjectFile) + x.file(ChatFile("s-1"))
		_, err := x.undo("agent", args)
		refused(t, err, "a way into the outside world")
		if x.file(ProjectFile)+x.file(ChatFile("s-1")) != before || x.inForce(t, chat, wall) != "block" {
			t.Errorf("a refused undo changed something: %v", x.inForce(t, chat, wall))
		}
	}
	t.Run("the person confirmed the strict value", func(t *testing.T) {
		x, person, agent := wallAt(t, "off")
		agent("block") // 2
		person("block")
		if _, err := x.undo("agent", map[string]any{"number": 3}); err != nil { // block to block opens nothing
			t.Fatal(err)
		}
		closed(t, x, "", map[string]any{})
	})
	t.Run("the layer below is open", func(t *testing.T) {
		x, person, _ := wallAt(t, "block")
		args := session(wall, "block")
		args["why"] = "here at least"
		if _, err := x.ask("s-1", SetName, args); err != nil { // 2
			t.Fatal(err)
		}
		person("off")
		closed(t, x, "s-1", map[string]any{"number": 2})
	})
	t.Run("the person edited the entry of an agent", func(t *testing.T) {
		x, _, agent := wallAt(t, "off")
		agent("warn")
		x.put(t, ProjectFile, strings.Replace(x.file(ProjectFile), "value: warn", "value: block", 1))
		if err := x.s.Follow(); err != nil {
			t.Fatal(err)
		}
		if got := x.lines(t); got[len(got)-1] != "#3 hand se.yaml "+wall+": warn to block (no reason given)" {
			t.Errorf("the record is %s", got[len(got)-1])
		}
		closed(t, x, "", map[string]any{"number": 3})
	})
	t.Run("in a shell that names no agent", func(t *testing.T) {
		x, _, _ := wallAt(t, "block")
		x.agentSets(t, "s-1", FromSession, "finding.level", "off")
		_, err := x.h.Ask(SetName, &msg.Request{Kind: SetName, Args: toProject(" "+wall, "off"), Actor: "person", Proof: "typed command"})
		refused(t, err, "nobody was asked")
		x.put(t, ProjectFile, "project:\n") // the person took it out
		if _, err := x.undoIn("", "person", map[string]any{}); err == nil {
			t.Error("a shell takes back a change of a chat")
		}
	})
}

// What came by a file is no change that an agent made here, whatever the words of the entry say; and with --agent each change must be
// the agent's own.
func TestNoUndoOfAnEntryOpensAWall(t *testing.T) {
	entry := func(value string) string {
		return "project:\ncomponents: {se: {config: {checks: {" + wall + ": {value: " + value + `, why: x, by: agent, was: "off", at: "2026-12-01T09:00:00Z"}}}}}` + "\n"
	}
	for name, start := range map[string]string{"a pull": "warn", "a checkout of an older file": "block"} {
		t.Run(name, func(t *testing.T) {
			x, _, _ := wallAt(t, start)
			x.put(t, ProjectFile, entry("block"))
			if err := x.s.Follow(); err != nil {
				t.Fatal(err)
			}
			_, _ = x.undo("agent", map[string]any{})
			_, _ = x.undo("agent", map[string]any{"agent": true})
			if v := x.inForce(t, "", wall); v != "block" {
				t.Errorf("in force is %v", v)
			}
		})
	}
	t.Run("a new start after an undo", func(t *testing.T) {
		x, _, agent := wallAt(t, "off")
		agent("warn")
		agent("block")
		if _, err := x.undo("agent", map[string]any{}); err != nil {
			t.Fatal(err)
		}
		x.s.seen, x.s.last = nil, ""
		x.put(t, ProjectFile, strings.Replace(x.file(ProjectFile), "value: warn", "value: block", 1))
		if _, err := x.undo("agent", map[string]any{}); err == nil {
			t.Error("the agent takes back what somebody else wrote")
		}
		if v := x.inForce(t, "", wall); v != "block" {
			t.Errorf("in force is %v; %v", v, x.lines(t))
		}
	})
	t.Run("all of agents, one of them behind a change of the person", func(t *testing.T) {
		x, _, agent := wallAt(t, "off")
		agent("block") // 2
		args := session(wall, "block")
		args["why"] = "here too"
		if _, err := x.ask("s-1", SetName, args); err != nil {
			t.Fatal(err)
		}
		x.agentSets(t, "s-1", FromSession, wall, "block")
		_, err := x.undo("agent", map[string]any{"agent": true})
		refused(t, err, "a way into the outside world")
	})
}

// A number stays a number, also when the owner read it from the records.
func TestANumberComesBackAsOne(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: "project:\n"})
	x.agentSets(t, "s-1", FromProject, "tests.quiet", "7")
	x.s.seen, x.s.last = nil, ""
	x.put(t, ProjectFile, strings.Replace(x.file(ProjectFile), "value: 7", "value: 9", 1))
	if err := x.s.Follow(); err != nil {
		t.Fatal(err)
	}
	if _, err := x.undo("agent", map[string]any{"number": 2}); err != nil || fmt.Sprint(x.inForce(t, "", "tests.quiet")) != "7" {
		t.Errorf("%v: %v\n%s", err, x.inForce(t, "", "tests.quiet"), x.file(ProjectFile))
	}
}

// Two sets at the same time come one after the other: the second sees what the first wrote.
func TestTwoSetsAtATime(t *testing.T) {
	x, _, _ := wallAt(t, "off")
	done := make(chan error, 2)
	go func() {
		_, err := x.h.Ask(SetName, &msg.Request{Kind: SetName, Args: toProject(wall, "warn"), Actor: "agent", Session: "s-1"})
		done <- err
	}()
	go func() { _, err := x.ask("", SetName, toProject(wall, "block")); done <- err }()
	for range 2 {
		<-done // the agent's is refused when the person's came first
	}
	if v := x.inForce(t, "", wall); v != "block" {
		t.Errorf("the wall is at %v; want what the person set", v)
	}
}

// A settings file that does not read, such as one with a conflict of a merge, loses nothing: no undo writes it, and the records wait.
func TestABrokenFileIsLeftAlone(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: "# mine\nproject:\nproject.name: demo\n"})
	x.agentSets(t, "s-1", FromProject, "tests.quiet", "3")
	good := x.file(ProjectFile)
	broken := "<<<<<<< a\n" + good + "=======\n>>>>>>> b\n"
	x.put(t, ProjectFile, broken)
	_ = x.s.Follow()
	_, err := x.undo("person", map[string]any{"number": 1})
	refused(t, err, "does not read as settings")
	if got := x.lines(t); x.file(ProjectFile) != broken || len(got) != 1 {
		t.Errorf("%s\n%v", x.file(ProjectFile), got)
	}
	x.put(t, ProjectFile, good)
	if _, err := x.undo("person", map[string]any{"number": 1}); err != nil || x.file(ProjectFile) != "# mine\nproject:\nproject.name: demo\n" {
		t.Errorf("%v\n%s", err, x.file(ProjectFile))
	}
}

// An undo gives back the file to the letter while nothing else changed: a comment, and a copy of the key at the old place. After another
// change it gives back the entry.
func TestUndoGivesBackTheWholeFile(t *testing.T) {
	const text = "# mine\nproject: {}\ntests.quiet: 9 # slow\nsteps: {} # none\n"
	x, _ := serving(t, map[string]string{ProjectFile: text})
	x.agentSets(t, "s-1", FromProject, "tests.quiet", "3")
	if _, err := x.undo("agent", map[string]any{}); err != nil || x.file(ProjectFile) != text {
		t.Errorf("%v\n%s", err, x.file(ProjectFile))
	}
	x.agentSets(t, "s-1", FromProject, "tests.quiet", "3")
	x.agentSets(t, "s-1", FromProject, "plan.deadline", "soon")
	if _, err := x.undo("agent", map[string]any{"number": 3}); err != nil || fmt.Sprint(x.inForce(t, "", "plan.deadline")) != "soon" {
		t.Errorf("%v\n%s", err, x.file(ProjectFile))
	}
}

// The first look at a clone takes the changes in the order of their time, so the plain undo finds the last one.
func TestAFreshCloneKnowsTheLastChange(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: "project:\ncomponents: {se: {config: {checks: {" +
		`finding.level: {value: warn, by: agent, was: error, at: "2026-12-13T08:00:00Z"}, tests.quiet: {value: 1000000, by: agent, was: 5, at: "2026-10-01T08:00:00Z"}}}}}` + "\n"})
	if a, err := x.undo("person", map[string]any{}); err != nil || !strings.HasPrefix(a.Lines[0], "finding.level is back from warn to error") {
		t.Errorf("%+v %v", a, err)
	}
	again := &Service{Port: x.s.Port, Files: x.tree}
	if err := again.Follow(); err != nil || len(x.lines(t)) != 3 {
		t.Errorf("a new start: %v %v", err, x.lines(t))
	}
}

// A key that stands at the wrong place goes back there.
func TestUndoAtTheWrongPlace(t *testing.T) {
	x, _ := serving(t, map[string]string{ProjectFile: "project:\n"})
	x.put(t, ProjectFile, "project:\ntests.quiet: 9\n")
	if err := x.s.Follow(); err != nil {
		t.Fatal(err)
	}
	if _, err := x.undo("person", map[string]any{"number": 1}); err != nil || strings.Contains(x.file(ProjectFile), "tests.quiet") || len(x.lines(t)) != 2 {
		t.Errorf("%v %v\n%s", err, x.lines(t), x.file(ProjectFile))
	}
}

// waits gives a project whose wall the person set to block, and what the tests of a change by hand need.
func waits(t *testing.T) (x *harness, edit func(p, text string), holds func(what, chat, want string, findings int)) {
	t.Helper()
	x, _, _ = wallAt(t, "block")
	edit = func(p, text string) {
		t.Helper()
		if text == "" {
			x.tree.Delete(p)
		} else {
			x.put(t, p, text)
		}
		if err := x.s.Follow(); err != nil {
			t.Fatal(err)
		}
	}
	holds = func(what, chat, want string, findings int) {
		t.Helper()
		if v := x.inForce(t, chat, wall); v != want {
			t.Errorf("%s: in force is %v; want %s", what, v, want)
		}
		n := 0
		for _, m := range x.h.Read(FindingsName).Messages {
			if strings.Contains(m.(*msg.Finding).Cause, "opens a way into the outside world") {
				n++
			}
		}
		if n != findings {
			t.Errorf("%s: %d findings; want %d", what, n, findings)
		}
	}
	return x, edit, holds
}

// at gives an se.yaml with the entry of the wall in its place.
func entryAt(entry string) string {
	return "project:\ncomponents: {se: {config: {checks: {" + wall + ": " + entry + "}}}}\n"
}

// W16: a wall that a change by hand makes weaker stays as it was, in the project and in a chat, until the person says yes. The
// finding says so. A stricter value applies at once.
func TestAWallByHandWaits(t *testing.T) {
	for name, entries := range map[string][]string{
		"one edit":                 {"{value: \"off\", why: x}"},
		"two, the second stricter": {"{value: \"off\", why: x}", "{value: warn, why: x}"},
		"two, the second weaker":   {"{value: warn, why: x}", "{value: \"off\", why: x}"},
		"the words say an agent":   {`{value: warn, why: x, by: agent, was: "off", at: "2026-12-20T09:00:00Z"}`},
		"with no time":             {"{value: \"off\", why: x, by: person}"},
	} {
		t.Run(name, func(t *testing.T) {
			x, edit, holds := waits(t)
			for _, e := range entries {
				edit(ProjectFile, entryAt(e))
				holds("the project", "", "block", 1)
			}
			again := &Service{Port: x.s.Port, Files: x.tree}
			if err := again.Follow(); err != nil {
				t.Fatal(err)
			}
			holds("a new start", "", "block", 1)
			edit(recordsFile, "")
			edit(wallsFile, "") // the owner still knows
			edit(ProjectFile, x.file(ProjectFile)+"# more\n")
			holds("the files of the owner are gone", "", "block", 1)
			if _, err := x.ask("", SetName, toProject(wall, "off")); err != nil {
				t.Fatal(err)
			}
			holds("after the person's own set", "", "off", 0)
		})
	}
	t.Run("only the value in the person's own entry", func(t *testing.T) {
		x, edit, holds := waits(t)
		edit(ProjectFile, strings.Replace(x.file(ProjectFile), "value: block", "value: \"off\"", 1))
		holds("the words are theirs, the value is not", "", "block", 1)
		x.agentSets(t, "s-1", FromSession, "tests.quiet", "9") // another setting is no matter of the wall that waits
		x.agentSets(t, "s-1", FromProject, "tests.quiet", "8")
		if _, err := x.undo("agent", map[string]any{}); err != nil {
			t.Error(err)
		}
		holds("after other changes", "", "block", 1)
	})
	t.Run("the entry is gone", func(t *testing.T) {
		x, edit, holds := waits(t)
		x.h.GivenMessages("registry/manifests", &msg.Item{Path: "m/checks.yaml", Template: "manifest/1", Hash: "1", Fields: map[string]any{"element": "checks",
			"sentinel": []any{map[string]any{"name": "git.force-push", "level": "off"}}}}) // the default is weaker
		edit(ProjectFile, "project:\n")
		holds("an entry that is gone", "", "block", 1)
	})
	t.Run("a chat", func(t *testing.T) {
		x, edit, holds := waits(t)
		edit(ChatFile("s-1"), wall+": {value: \"off\", why: x}\n") // its first file
		holds("a chat", "s-1", "block", 1)
		holds("another chat", "s-2", "block", 1)
		args := session(wall, "off")
		args["why"] = "yes"
		if _, err := x.ask("s-1", SetName, args); err != nil {
			t.Fatal(err)
		}
		holds("the person's own", "s-1", "off", 0)
	})
	t.Run("the file of a chat is gone", func(t *testing.T) {
		x, edit, holds := waits(t)
		args := session(wall, "block")
		args["why"] = "here at least"
		if _, err := x.ask("s-1", SetName, args); err != nil {
			t.Fatal(err)
		}
		if _, err := x.ask("", SetName, toProject(wall, "off")); err != nil {
			t.Fatal(err)
		}
		edit(ChatFile("s-1"), "")
		holds("the chat", "s-1", "block", 0)
		holds("the project", "", "off", 0)
	})
	t.Run("a stricter value", func(t *testing.T) {
		x, edit, holds := waits(t)
		if _, err := x.ask("", SetName, toProject(wall, "off")); err != nil {
			t.Fatal(err)
		}
		edit(ProjectFile, entryAt("{value: block, why: x}"))
		holds("stricter by hand", "", "block", 0)
	})
	t.Run("the agent sets it, and takes that back", func(t *testing.T) {
		x, edit, holds := waits(t)
		edit(ProjectFile, entryAt("{value: \"off\", why: x}"))
		x.agentSets(t, "s-1", FromProject, wall, "block")
		_, err := x.undo("agent", map[string]any{})
		refused(t, err, "a way into the outside world")
		holds("after it", "", "block", 0)
	})
}

// A yes of the person lasts: a checkout that takes their entry away and brings it back asks nobody again, also for an entry of before
// the records.
func TestAYesLastsOverACheckout(t *testing.T) {
	old := entryAt("{value: \"off\", why: x, by: person}")
	for name, start := range map[string]string{"set by a command": "", "from before": old} {
		t.Run(name, func(t *testing.T) {
			x, _ := serving(t, map[string]string{ProjectFile: start + "\n"})
			if start == "" {
				if _, err := x.ask("", SetName, toProject(wall, "off")); err != nil {
					t.Fatal(err)
				}
			}
			mine := x.file(ProjectFile)
			for _, text := range []string{"project:\n", mine, entryAt("{value: block, why: main}"), mine} {
				x.put(t, ProjectFile, text)
				if err := x.s.Follow(); err != nil {
					t.Fatal(err)
				}
			}
			if v := x.inForce(t, "", wall); v != "off" {
				t.Errorf("in force is %v; want what the person said yes to", v)
			}
		})
	}
}
