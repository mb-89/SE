package effective

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/settings"
	"se/internal/testkit/hubkit"
)

// types is a manifest of the module sentinel with one parameter of each type and one rule.
func types() msg.Message {
	return &msg.Item{Path: "m/sentinel.yaml", Template: "manifest/1", Hash: "1", Fields: map[string]any{"element": "sentinel",
		"parameters": []any{
			map[string]any{"key": "finding.level", "schema": `"off" | "warn" | *"error"`},
			map[string]any{"key": "rule.links.level", "schema": `string | *"error"`},
			map[string]any{"key": "tests.quiet", "schema": "int | *5"},
			map[string]any{"key": "tests.on", "schema": "bool | *false"},
			map[string]any{"key": "plan.deadline", "schema": `string | *""`},
		},
		"rules": []any{map[string]any{"id": "prc-016", "name": "git.force-push", "level": "block", "doors": []any{"command"}}}}}
}

// serving gives the owner of a project on the manifest types, serving, and its clock.
func serving(t *testing.T, given map[string]string) (*harness, *clock.Fake) {
	t.Helper()
	x := owner(t, given)
	x.h.GivenMessages("registry/manifests", types())
	return x, x.serve(t)
}

func (x *harness) serve(t *testing.T) *clock.Fake {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	stop, err := x.s.Serve(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return c
}

// ask sends a request of the person in the chat; "" is the shell.
func (x *harness) ask(chat, name string, args map[string]any) ([]*msg.Settings, error) {
	ms, err := x.h.Ask(name, &msg.Request{Kind: name, Args: args, Actor: "person", Proof: "typed command", Session: chat})
	var out []*msg.Settings
	for _, m := range ms {
		out = append(out, m.(*msg.Settings))
	}
	return out, err
}

// file gives the text of the file p, "" for none.
func (x *harness) file(p string) string { b, _ := x.tree.Read(p); return string(b) }

// refused gives the refusal of err, or fails the test.
func refused(t *testing.T, err error, want string) *msg.Refusal {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) || !strings.Contains(r.Cause+"\n"+r.Remedy, want) {
		t.Fatalf("got %v; want a refusal with %q", err, want)
	}
	return r
}

func session(key string, value any) map[string]any {
	return map[string]any{"key": key, "value": value, "scope": "session"}
}

func toProject(key string, value any) map[string]any {
	return map[string]any{"key": key, "value": value, "scope": "project", "why": "because"}
}

// The contract examples and errors of cfg/get and cfg/set, each as contracts.cue writes it.
func TestContractCfgExamples(t *testing.T) {
	type call struct {
		Name string      `json:"name"`
		Ask  msg.Request `json:"ask"`
	}
	type example struct {
		Given   map[string]struct{ Fixture string }
		Before  []call
		Calls   json.RawMessage
		Ask     msg.Request
		Refuses bool
	}
	causes := map[string]string{ // the export of the contracts says that an ask is refused, not the words
		"project scope from an agent":   "only the person sets a project setting",
		"two matches without --batch":   "the key matches 12 settings and a batch write needs --batch",
		"a chat setting from the shell": "the shell has no chat; give --project",
	}
	var doc struct{ Requests map[string]json.RawMessage }
	if err := json.Unmarshal(hubkit.ContractsJSON(t), &doc); err != nil {
		t.Fatal(err)
	}
	ran := 0
	for _, name := range []string{settings.GetName, settings.SetName, settings.ResetName} {
		var of struct{ Examples, Errors map[string]example }
		if err := json.Unmarshal(doc.Requests[name], &of); err != nil {
			t.Fatal(err)
		}
		all := of.Examples
		for k, ex := range of.Errors {
			all[k] = ex
		}
		for k, ex := range all {
			ran++
			t.Run(name+"/"+k, func(t *testing.T) {
				x := owner(t, map[string]string{settings.ProjectFile: ""})
				for value, g := range ex.Given {
					x.h.Given(value, g.Fixture)
				}
				x.serve(t)
				for _, b := range ex.Before {
					if _, err := x.ask(b.Ask.Session, b.Name, b.Ask.Args); err != nil {
						t.Fatal(err)
					}
				}
				if len(ex.Calls) > 0 {
					x.h.ScriptJSON(ex.Calls)
				}
				ex.Ask.Kind = name
				ms, err := x.h.Ask(name, &ex.Ask)
				if ex.Refuses {
					if causes[k] == "" {
						t.Fatalf("%v; the test has no cause for this error case", err)
					}
					if r := refused(t, err, causes[k]); r.Expectation == "" || r.Remedy == "" || x.file(settings.ProjectFile) != "" {
						t.Errorf("refused with %+v, se.yaml %q; want a remedy and no write", r, x.file(settings.ProjectFile))
					}
					return
				}
				if err != nil || len(ms) == 0 {
					t.Fatalf("%v %v; want an answer", ms, err)
				}
				x.h.Done()
				for _, m := range ms {
					if s := m.(*msg.Settings); name == settings.SetName && (s.Value != ex.Ask.Args["value"] || s.Source != ex.Ask.Args["scope"]) {
						t.Errorf("%s is %v (%s) after the set", s.Key, s.Value, s.Source)
					}
				}
			})
		}
	}
	if ran < 13 {
		t.Errorf("%d examples ran; the contracts hold 13", ran)
	}
}

// A newer major version of the ask is refused (Q5).
func TestContractCfgRefusesNewer(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: ""})
	_, err := x.h.AskRaw(settings.GetName, kit.Newer(t, "request/se-next.yaml"))
	kit.Refused(t, err)
}

// F11.f: cfg get * shows a chat value and a project value, each with its source and who set it.
func TestGetStarShowsScopeAndSetter(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: ""})
	if _, err := x.ask("s-1", settings.SetName, session("finding.level", "warn")); err != nil {
		t.Fatal(err)
	}
	if _, err := x.ask("", settings.SetName, toProject("tests.quiet", "9")); err != nil {
		t.Fatal(err)
	}
	ss, err := x.ask("s-1", settings.GetName, map[string]any{"query": "*"})
	if err != nil || len(ss) != 6 {
		t.Fatalf("%d settings, %v; want all 6", len(ss), err)
	}
	if s := find(t, ss, "finding.level"); s.Source != settings.FromSession || s.By != "person" {
		t.Errorf("the chat value: %+v", s)
	}
	if s := find(t, ss, "tests.quiet"); fmt.Sprint(s.Value) != "9" || s.Source != settings.FromProject || s.By != "person" || s.Why != "because" {
		t.Errorf("the project value: %+v", s)
	}
}

// F11.a: a pattern without --batch, a value one match does not take, and a word that names no key change nothing.
func TestRefusedSetChangesNothing(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: ""})
	for _, c := range []struct{ key, value, want string }{
		{"tests.*", "9", "a batch write needs --batch"},
		{"tests.quiet", "soon", "a whole number"},
		{"finding.level", "loud", "one of off, warn, error"},
		{"level", "warn", "finding.level, rule.links.level"},
		{"finding.levle", "warn", "finding.level"},
	} {
		_, err := x.ask("s-1", settings.SetName, session(c.key, c.value))
		refused(t, err, c.want)
	}
	if _, err := x.ask("s-1", settings.SetName, map[string]any{"key": "tests.*", "value": "9", "scope": "session", "batch": true}); err == nil {
		t.Error("9 for a bool in a batch is taken")
	}
	if got := x.file(settings.ChatFile("s-1")); got != "" {
		t.Errorf("a refused set wrote %q", got)
	}
	_, err := x.ask("s-1", settings.GetName, map[string]any{"query": "finding.levle"})
	refused(t, err, "finding.level")
}

// A key that is like no other gets no guess.
func TestRefusalOfAKeyNamesWhatHelps(t *testing.T) {
	x := owner(t, map[string]string{settings.ProjectFile: ""})
	x.h.GivenMessages("registry/manifests", types())
	x.serve(t)
	for key, want := range map[string]string{"something.else.entirely": "se cfg get '*' lists the keys"} {
		_, err := x.ask("", settings.GetName, map[string]any{"query": key})
		refused(t, err, want)
		_, err = x.ask("s-1", settings.SetName, session(key, "5"))
		refused(t, err, want)
	}
}

// The query forms of cfg get: a key, a key pattern, the short form of a filter and a Bases filter.
func TestQueryForms(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: "", settings.ChatFile("s-1"): "finding.level: warn\n"})
	for query, want := range map[string]string{"tests.quiet": "tests.quiet", "finding.*": "finding.level", "*.level": "finding.level rule.links.level rule.prc-016.level",
		"source: session": "finding.level", `value == "warn"`: "finding.level"} {
		ss, err := x.ask("s-1", settings.GetName, map[string]any{"query": query})
		var keys []string
		for _, s := range ss {
			keys = append(keys, s.Key)
		}
		if got := strings.Join(keys, " "); err != nil || got != want {
			t.Errorf("%s: %q %v; want %q", query, got, err, want)
		}
	}
	_, err := x.ask("s-1", settings.GetName, map[string]any{"query": "value == ("})
	refused(t, err, "cannot be read")
}

// The text of the command takes the type of the parameter.
func TestValueIsTypedByTheParameter(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: ""})
	for key, v := range map[string]struct {
		text string
		want any
	}{"tests.quiet": {"3", 3}, "tests.on": {"true", true}, "plan.deadline": {"2027-03-01", "2027-03-01"}, "finding.level": {"off", "off"}} {
		ss, err := x.ask("", settings.SetName, toProject(key, v.text))
		if err != nil || fmt.Sprint(ss[0].Value) != fmt.Sprint(v.want) {
			t.Errorf("%s: %v %v; want %v", key, ss, err, v.want)
		}
	}
}

// A project set keeps the comments and the order of se.yaml, and a module's key goes under its module (MOD1.13).
func TestProjectSetKeepsTheFile(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: "# the project\nproject.name: demo # short\nsteps: {}\n"})
	if _, err := x.ask("", settings.SetName, toProject("tests.quiet", "3")); err != nil {
		t.Fatal(err)
	}
	want := "# the project\nproject.name: demo # short\nsteps: {}\ncomponents:\n  se:\n    config:\n      sentinel:\n" +
		"        tests.quiet: {value: 3, why: because, by: person}\n"
	if got := x.file(settings.ProjectFile); got != want {
		t.Errorf("se.yaml:\n%s\nwant\n%s", got, want)
	}
}

// Two chats are apart: the value of one is not in the other, nor in the project's.
func TestChatsAreApart(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: ""})
	if _, err := x.ask("s-1", settings.SetName, session("finding.level", "warn")); err != nil {
		t.Fatal(err)
	}
	for chat, want := range map[string]string{"s-1": "warn", "s-2": "error", "": "error"} {
		in, err := settings.InForce(x.h.Read(settings.Name), chat)
		if err != nil || in["finding.level"].Value != want {
			t.Errorf("chat %q: %+v %v; want %s", chat, in["finding.level"], err, want)
		}
		ss, err := x.ask(chat, settings.GetName, map[string]any{"query": "finding.level"})
		if err != nil || ss[0].Value != want {
			t.Errorf("cfg get in the chat %q: %v %v; want %s", chat, ss, err, want)
		}
	}
}

// C39: the agent changes no setting, and the refusal gives the command for the person. A rule needs its reason.
func TestOnlyThePersonSets(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: ""})
	_, err := x.h.Ask(settings.SetName, &msg.Request{Kind: settings.SetName, Args: session("finding.level", "off"), Actor: "agent", Session: "s-1"})
	refused(t, err, "/se:cfg set finding.level off")
	_, err = x.ask("s-1", settings.SetName, session("rule.prc-016.level", "off"))
	if err == nil {
		t.Error("a rule goes off with no reason")
	}
	if got := x.file(settings.ChatFile("s-1")); got != "" {
		t.Errorf("a refused set wrote %q", got)
	}
}

// A project setting needs its reason, and a set never edits a file that does not read: it would drop what the person
// wrote there. Both leave se.yaml as it was.
func TestProjectSetThatWouldLoseSomething(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: "# mine\n"})
	_, err := x.ask("", settings.SetName, map[string]any{"key": "tests.quiet", "value": "3", "scope": "project"})
	refused(t, err, "a project setting needs its reason")
	if got := x.file(settings.ProjectFile); got != "# mine\n" {
		t.Errorf("with no reason: se.yaml is %q", got)
	}
	broken := "# mine\nproject.name: [demo\n"
	x.put(t, settings.ProjectFile, broken)
	_, err = x.ask("", settings.SetName, toProject("tests.quiet", "3"))
	refused(t, err, "se.yaml does not read as settings")
	if got := x.file(settings.ProjectFile); got != broken {
		t.Errorf("a broken se.yaml is now %q", got)
	}
}

// The log has each change of a setting (F11.c): the key, the new value, who, the value before and the reason. It tells an
// override of a rule from an ordinary change: the retro lists the overrides by it. The value before is the one of the layer
// that changes, and a batch names it for each key.
func TestSetIsLoggedByItsKind(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: ""})
	with := func(args map[string]any, key string, value any) map[string]any { args[key] = value; return args }
	for _, c := range []struct {
		chat, name string
		args       map[string]any
		want       string // session, kind and text of the line
	}{
		{"s-1", settings.SetName, session("finding.level", "warn"), "s-1 operation cfg set finding.level warn (session, by person, was error)"},
		{"s-1", settings.SetName, with(session("rule.prc-016.level", "off"), "why", "a spike"),
			"s-1 override cfg set rule.prc-016.level off (session, by person, was block): a spike"},
		{"", settings.SetName, toProject("tests.quiet", "3"), "shell operation cfg set tests.quiet 3 (project, by person, was 5): because"},
		{"", settings.SetName, toProject("tests.quiet", "4"), "shell operation cfg set tests.quiet 4 (project, by person, was 3): because"},
		{"", settings.SetName, toProject("plan.deadline", "2027-03-01"),
			`shell operation cfg set plan.deadline 2027-03-01 (project, by person, was ""): because`},
		{"s-1", settings.SetName, toProject("finding.level", "off"), "s-1 operation cfg set finding.level off (project, by person, was error): because"},
		{"", settings.SetName, with(toProject("*s.level", "warn"), "batch", true),
			"shell operation cfg set *s.level warn (project, by person, rule.links.level was error): because"},
		{"", settings.ResetName, toProject("tests.quiet", nil), "shell operation cfg reset tests.quiet (project, by person, was 4): because"},
		{"", settings.SetName, toProject("rule.prc-016.level", "warning"),
			"shell override cfg set rule.prc-016.level warning (project, by person, was block): because"},
	} {
		before := len(x.h.Made())
		if _, err := x.ask(c.chat, c.name, c.args); err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, m := range x.h.Made()[before:] {
			var l msg.Log
			if err := json.Unmarshal(m.Ask, &l); err != nil || m.Name != "log/append" {
				t.Fatalf("%s: %v", m.Name, err)
			}
			got += l.Session + " " + l.Kind + " " + l.Text
		}
		if got != c.want {
			t.Errorf("%v: the log has %q; want %q", c.args["key"], got, c.want)
		}
	}
}

// C13: SE keeps no settings in a folder that is no SE project.
func TestForeignProjectTakesNoSetting(t *testing.T) {
	x, _ := serving(t, nil)
	_, err := x.ask("s-1", settings.SetName, session("finding.level", "warn"))
	refused(t, err, "no SE project")
	if x.file(settings.ProjectFile)+x.file(settings.ChatFile("s-1")) != "" {
		t.Error("a file is written in a foreign project")
	}
}

// eventually waits for ok: the owner's loop and its watches run beside the test.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 2000 {
		if ok() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Error(what)
}

// With no component, SE's own manifests hold the parameters. The owner loads them once, not once per read.
func TestOwnerLoadsItsManifestsOnce(t *testing.T) {
	x := owner(t, map[string]string{settings.ProjectFile: ""})
	a, err := x.s.builtin()
	b, _ := x.s.builtin()
	if err != nil || len(a) == 0 || &a[0] != &b[0] {
		t.Errorf("%d and %d manifests, %v; want the same list", len(a), len(b), err)
	}
}

// The owner follows a hand edit, and a component that adds a parameter, with no call: at the word that a file changed,
// with no time gone by, and where nobody gives that word, after a Pace. A cfg/get sees the edit at once, and from its
// answer on settings/effective holds it.
func TestOwnerFollowsItsSources(t *testing.T) {
	x, c := serving(t, map[string]string{settings.ProjectFile: ""})
	quiet := func() string {
		in, _ := settings.InForce(x.h.Read(settings.Name), "")
		if in["tests.quiet"] == nil {
			return ""
		}
		return fmt.Sprint(in["tests.quiet"].Value)
	}
	put := func(n int) {
		x.put(t, settings.ProjectFile, fmt.Sprintf("components: {se: {config: {sentinel: {tests.quiet: %d}}}}\n", n))
	}
	put(7)
	x.h.GivenMessages(filesName, &msg.State{Kind: "files", Values: map[string]any{"mark": "1.1"}})
	eventually(t, "a file changed, se.yaml says 7, and settings/effective never does", func() bool { return quiet() == "7" })
	put(8)
	if ss, err := x.ask("", settings.GetName, map[string]any{"query": "tests.quiet"}); err != nil || len(ss) != 1 || quiet() != "8" {
		t.Errorf("after cfg/get: %v, %v, and settings/effective says %s; want 8", ss, err, quiet())
	}
	put(9)
	time.Sleep(20 * time.Millisecond)
	if quiet() != "8" {
		t.Errorf("nobody told of the change, no time went by, and settings/effective says %s: the owner looks all the time", quiet())
	}
	c.Advance(Pace)
	eventually(t, "se.yaml says 9 for a Pace, and settings/effective never does", func() bool { return quiet() == "9" })
	x.h.Given(installName, "item/an-update-is-out.yaml")
	eventually(t, "a component is installed, and its setting never comes", func() bool {
		in, _ := settings.InForce(x.h.Read(settings.Name), "")
		return len(in) > 6
	})
}

// A value that SE cannot apply is a finding that names the file; the fix closes it.
func TestValueNotInForceIsAFinding(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: "project:\ntests.quiet: 7\nnope: 1\n"})
	fs := x.h.Read(FindingsName).Messages
	if len(fs) != 2 {
		t.Fatalf("%d findings; want the moved key and the unknown key", len(fs))
	}
	for _, m := range fs {
		if err := kit.Check(t, m); err != nil {
			t.Error(err)
		}
	}
	x.put(t, settings.ProjectFile, "project:\n")
	if err := x.s.Follow(); err != nil {
		t.Fatal(err)
	}
	if v := x.h.Read(FindingsName); !v.Provided || len(v.Messages) != 0 {
		t.Errorf("after the fix: %+v; want a known empty list", v)
	}
}

// A chat's value that is not in force names the chat's file, not only "the session".
func TestAChatValueNotInForceNamesItsFile(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: "project:\n", settings.ChatFile("s-1"): "rule.prc-016.level: \"off\"\n"})
	fs := x.h.Read(FindingsName).Messages
	if len(fs) != 1 || !strings.Contains(fs[0].(*msg.Finding).Cause, settings.ChatFile("s-1")) {
		t.Errorf("%+v; want one finding that names %s", fs, settings.ChatFile("s-1"))
	}
}

// A set with no reason does not keep the reason of the value before it.
func TestASetReplacesTheReason(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: "", settings.ChatFile("s-1"): "finding.level: {value: \"off\", why: old, by: person}\n"})
	ss, err := x.ask("s-1", settings.SetName, session("finding.level", "warn"))
	if err != nil || ss[0].Value != "warn" || ss[0].Why != "" || ss[0].Was != "off" {
		t.Errorf("%+v %v; want warn with no reason", ss, err)
	}
}

// down is a port that takes no write until it is up.
type down struct {
	sio.HubPort
	up atomic.Bool
}

func (d *down) Write(name string, ms ...msg.Message) error {
	if !d.up.Load() {
		return errors.New("the hub does not answer")
	}
	return d.HubPort.Write(name, ms...)
}

// An owner whose first write fails goes on: it writes at a later look.
func TestOwnerTriesAFailedWriteAgain(t *testing.T) {
	x := owner(t, map[string]string{settings.ProjectFile: ""})
	d := &down{HubPort: x.h.Port()}
	x.s.Port = d
	c := x.serve(t)
	d.up.Store(true)
	eventually(t, "the hub answers again, and settings/effective never comes", func() bool {
		c.Advance(again)
		return x.h.Read(settings.Name).Provided
	})
}

// C13: a se.yaml of another tool gives no settings, no finding and takes no set; the section of RUNME in a project's
// se.yaml is no setting, and so is the one that says that the project is a module (PS6.1).
func TestAnotherToolsSectionIsNoSetting(t *testing.T) {
	const runme = "runme:\n  need: git\n  run: node $here/x.js\n"
	x, _ := serving(t, map[string]string{settings.ProjectFile: runme, settings.ChatFile("s-1"): "tests.quiet: 9\n"})
	if fs := x.h.Read(FindingsName).Messages; len(fs) != 0 {
		t.Errorf("a finding in the se.yaml of another tool: %+v", fs[0])
	}
	if _, err := x.ask("s-1", settings.SetName, session("tests.quiet", 8)); err == nil || !strings.Contains(err.Error(), "no SE project") {
		t.Errorf("a set there: %v; want a refusal", err)
	}
	x, _ = serving(t, map[string]string{settings.ProjectFile: "project:\n" + runme + "module:\n  template: manifest/1\n"})
	if fs := x.h.Read(FindingsName).Messages; len(fs) != 0 {
		t.Errorf("a finding of the section runme or module: %+v", fs[0])
	}
}

// C13: a project from before the key project: goes on, and one finding says what to add.
func TestAProjectWithNoMarkIsAFinding(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: "rule.prc-016.level: {value: warning, why: x}\n"})
	var got []string
	for _, m := range x.h.Read(FindingsName).Messages {
		if f := m.(*msg.Finding); f.Rule == errid.SettingsNoMark.String() {
			got = append(got, f.Cause+"; "+f.Remedy)
			if err := kit.Check(t, m); err != nil {
				t.Error(err)
			}
		}
	}
	if len(got) != 1 || !strings.Contains(got[0], "no key project:") || !strings.Contains(got[0], "se new") {
		t.Errorf("%q; want one line with the remedy se new", got)
	}
}

// se cfg reset takes the value out of its layer, so that the one below it holds again: of the chat, then of the project, also where
// it stands in the entry of its module. What a person wrote beside it stays. It is refused as a set is.
func TestResetGivesTheLayerBelow(t *testing.T) {
	x := owner(t, map[string]string{settings.ProjectFile: "project: {name: rig} # mine\ncomponents:\n  se:\n    config:\n      sentinel:\n        tests.exit: \"on\"\n",
		settings.ChatFile("s-1"): "tests.exit: \"off\"\nproject.name: talk\n"})
	x.serve(t)
	reset := func(session, actor string, args map[string]any) ([]*msg.Settings, error) {
		t.Helper()
		ms, err := x.h.Ask(settings.ResetName, &msg.Request{Kind: settings.ResetName, Args: args, Actor: actor, Proof: "typed command", Session: session})
		var out []*msg.Settings
		for _, m := range ms {
			out = append(out, m.(*msg.Settings))
		}
		return out, err
	}
	key := "tests.exit"
	if ss, err := reset("s-1", "person", map[string]any{"key": key, "scope": "session"}); err != nil || len(ss) != 1 || ss[0].Value != "on" || ss[0].Was != "off" || ss[0].Source != settings.FromProject {
		t.Errorf("of the chat: %+v %v; want the project's", ss, err)
	}
	if got := x.file(settings.ChatFile("s-1")); got != "project.name: talk\n" {
		t.Errorf("the chat holds %q", got)
	}
	_, err := reset("", "person", map[string]any{"key": key, "scope": "project"})
	refused(t, err, "--why")
	_, err = reset("s-1", "agent", map[string]any{"key": key, "scope": "session"})
	refused(t, err, "/se:cfg reset "+key)
	_, err = reset("s-1", "agent", map[string]any{"key": key, "scope": "project", "why": "r"})
	refused(t, err, "the person sends /se:cfg reset "+key+" --project")
	_, err = reset("", "person", map[string]any{"key": key, "scope": "session"})
	refused(t, err, "--project")
	_, err = reset("s-1", "person", map[string]any{"key": "rule.chk-122.level", "scope": "session"})
	refused(t, err, "--why")
	_, err = reset("s-1", "person", map[string]any{"key": "tests.*", "scope": "session"})
	refused(t, err, "--batch")
	if ss, err := reset("", "person", map[string]any{"key": key, "scope": "project", "why": "it helps"}); err != nil || ss[0].Value != "off" || ss[0].Source != settings.FromDefault {
		t.Errorf("of the project: %+v %v; want the default", ss, err)
	}
	if got := x.file(settings.ProjectFile); got != "project: {name: rig} # mine\n" {
		t.Errorf("se.yaml holds %q", got)
	}
}
