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
	ms, err := x.h.Ask(UndoName, &msg.Request{Kind: UndoName, Args: args, Actor: actor, Proof: "typed command", Session: "s-1"})
	if err != nil {
		return nil, err
	}
	return ms[0].(*msg.Answer), nil
}

// lines gives the records of the project, each as its words.
func (x *harness) lines(t *testing.T) []string {
	t.Helper()
	rs, err := x.s.records()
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
	const wall = "guard.git.force-push"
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
	refused(t, err, "the person made change #4")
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
	if a, err := x.undo("person", map[string]any{"number": 3}); err != nil || x.inForce(t, "", "finding.level") != "off" {
		t.Errorf("%+v %v", a, err)
	}
}

// One list says which settings are walls: that of the manifest, and the contracts have the same. A person who sets one in a shell is
// asked there.
func TestOneListOfWalls(t *testing.T) {
	walls := Walls()
	if len(walls) != 14 || !slices.Contains(walls, "guard.git.force-push") || slices.Contains(walls, "guard.settings.files") {
		t.Errorf("the walls are %v", walls)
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
