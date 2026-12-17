package programs

import (
	"encoding/json"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// valeOut is what the taught vale writes for the example: one alert, exit 1 as the real vale gives with alerts.
const valeOut = "docs/plan.md:3:1:SE.Passive:avoid the passive\n"

// counting is a door that counts its runs.
type counting struct {
	*Fake
	runs int
}

func (c *counting) Run(name string, args []string, stdin string) (sio.Result, error) {
	c.runs++
	return c.Fake.Run(name, args, stdin)
}

// served gives the Programs element on a fake hub as the instance programs, with a fake door that knows the
// example's vale run.
func served(t *testing.T) (*fakehub.Hub, *counting) {
	t.Helper()
	f := NewFake()
	f.List = RunList()
	f.Teach("vale docs/plan.md", sio.Result{Exit: 1, Stdout: valeOut})
	door := &counting{Fake: f}
	h := fakehub.New(t, "programs")
	stop, err := NewRunner(door).Serve(h.Port())
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h, door
}

func example(t *testing.T) *msg.Request {
	return kit.Load(t, "request/vale-on-the-changed-prose.yaml")[0].(*msg.Request)
}

// T1, contract test programs/run 1: the answer of example "vale on the changed prose" meets #Answer and holds
// vale's output; the calls are the scripted ones (none) and log/append.
func TestContractAnswersVale(t *testing.T) {
	h, door := served(t)
	a, err := h.Ask(Name, example(t))
	if err != nil || len(a) != 1 {
		t.Fatalf("Ask: %v %v", a, err)
	}
	kit.Sends(t, a[0], "answer/a-log-line-appended.yaml")
	if ans, ok := a[0].(*msg.Answer); !ok || ans.Text != valeOut || ans.NeedsPerson {
		t.Errorf("the answer: %+v; want vale's output and needs_person false", a[0])
	}
	if door.runs != 1 {
		t.Errorf("the door ran %d times, want 1", door.runs)
	}
	for _, c := range h.Made() {
		if c.Name != "log/append" {
			t.Errorf("an unscripted call: %s", c.Name)
		}
	}
	h.Done()
}

// T2, contract test programs/run 2: the first example's ask with v: 2 is refused with Q5, by the hub's strict read
// and by the element's bytes entry point; nothing runs.
func TestContractRefusesNewer(t *testing.T) {
	f := NewFake()
	f.List = RunList()
	door := &counting{Fake: f}
	r := NewRunner(door)
	_, err := r.RunRaw(kit.Newer(t, "request/vale-on-the-changed-prose.yaml"))
	kit.Refused(t, err)
	e := example(t)
	e.V = 2
	_, err = r.Run(e)
	kit.Refused(t, err)
	if door.runs != 0 {
		t.Errorf("a newer ask ran %d times", door.runs)
	}
}

// logs gives the log/append asks the element sent.
func logs(t *testing.T, h *fakehub.Hub) []json.RawMessage {
	var out []json.RawMessage
	for _, c := range h.Made() {
		if c.Name == "log/append" {
			out = append(out, c.Ask)
		}
	}
	return out
}

// T3, contract test log/append 1: every log/append ask the element sends meets #Log and carries the fields of
// the recorded operation.
func TestContractLogSendsWithinAssume(t *testing.T) {
	h, _ := served(t)
	if _, err := h.Ask(Name, example(t)); err != nil {
		t.Fatal(err)
	}
	ls := logs(t, h)
	if len(ls) != 1 {
		t.Fatalf("%d log/append asks, want 1", len(ls))
	}
	for _, l := range ls {
		kit.Sends(t, []byte(l), "log/a-program-run.yaml")
		var e msg.Log
		if err := msg.DecodeInto(l, &e); err != nil || e.Session != "s-41" || e.Kind != "operation" ||
			e.Text != "vale docs/plan.md" {
			t.Errorf("the log line: %+v %v", e, err)
		}
	}
	h.Done()
}

// T4, contract test log/append 2: the fake responder gives the answer of example "an operation"; the caller does
// not fail.
func TestContractLogTakesTheAnswer(t *testing.T) {
	h, _ := served(t)
	reply, _ := json.Marshal(map[string]any{"answer": kit.Load(t, "answer/a-log-line-appended.yaml")[0]})
	h.Script(fakehub.Call{Name: "log/append", Reply: reply})
	if a, err := h.Ask(Name, example(t)); err != nil || len(a) != 1 {
		t.Fatalf("Ask: %v %v", a, err)
	}
	h.Done()
}

// T5: an ask outside assume is refused with Q5 and runs nothing.
func TestRunRefusesOutsideAssume(t *testing.T) {
	for name, args := range map[string]map[string]any{
		"a shell":                         {"program": "sh", "args": []any{"-c", "true"}},
		"cmd":                             {"program": "cmd", "args": []any{"/c", "ver"}},
		"git, the version control door's": {"program": "git", "args": []any{"status"}},
		"an extra key":                    {"program": "vale", "args": []any{"docs/plan.md"}, "shell": true},
		"args not strings":                {"program": "vale", "args": []any{1}},
		"args not a list":                 {"program": "vale", "args": "docs/plan.md"},
		"no program":                      {"args": []any{"docs/plan.md"}},
		"a NUL byte":                      {"program": "vale", "args": []any{"a\x00b"}},
	} {
		t.Run(name, func(t *testing.T) {
			h, door := served(t)
			e := example(t)
			e.Args = args
			_, err := h.Ask(Name, e)
			if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause+r.Expectation, "program") {
				t.Errorf("the refusal does not name the program: %+v", r)
			}
			if door.runs != 0 {
				t.Errorf("the door ran")
			}
		})
	}
}

// A non-zero exit is an answer, not a refusal (P7); a missing program is a refusal with the remedy.
func TestRunExitAndMissing(t *testing.T) {
	h, door := served(t)
	door.Teach("go test ./...", sio.Result{Exit: 1, Stdout: "FAIL\n"})
	e := example(t)
	e.Args = map[string]any{"program": "go", "args": []any{"test", "./..."}}
	a, err := h.Ask(Name, e)
	if err != nil || len(a) != 1 || a[0].(*msg.Answer).Text != "FAIL\n" {
		t.Fatalf("a failing go test: %v %v", a, err)
	}
	door.Missing("vale")
	e.Args = map[string]any{"program": "vale", "args": []any{"."}}
	_, err = h.Ask(Name, e)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Remedy, "RUNME") {
		t.Errorf("the remedy: %+v", r)
	}
	e.Session = ""
	e.Args = map[string]any{"program": "go", "args": []any{"test", "./..."}}
	before := len(logs(t, h))
	if _, err := h.Ask(Name, e); err != nil {
		t.Fatal(err)
	}
	if n := len(logs(t, h)); n != before {
		t.Errorf("an ask with no session logged a line")
	}
}

// T7: no shell on the element's list; the old list holds only the named sh (RAID check lines, F22).
func TestNoShellOnTheLists(t *testing.T) {
	shells := []string{"sh", "bash", "zsh", "dash", "ksh", "fish", "cmd", "cmd.exe", "powershell", "pwsh"}
	want := []string{"go", "vale", "git-cliff"}
	if got := RunList(); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("RunList %v; want %v", got, want)
	}
	for _, s := range shells {
		for _, p := range RunList() {
			if p == s {
				t.Errorf("a shell on the element's list: %s", s)
			}
		}
		for _, p := range List() {
			if p == s && s != "sh" {
				t.Errorf("a shell on the old list: %s", s)
			}
		}
	}
}

// A run whose log line the Log element refuses still answers, and the answer says the line was lost (LOG1: a lost
// line is never silent).
func TestRunLogLost(t *testing.T) {
	h, _ := served(t)
	reply, _ := json.Marshal(map[string]any{"refused": map[string]string{"cause": "the state folder is full",
		"expectation": "a writable state folder", "remedy": "free space"}})
	h.Script(fakehub.Call{Name: "log/append", Reply: reply})
	a, err := h.Ask(Name, example(t))
	if err != nil || len(a) != 1 {
		t.Fatalf("Ask: %v %v", a, err)
	}
	if ans := a[0].(*msg.Answer); ans.Text != valeOut || len(ans.Lines) != 1 ||
		!strings.Contains(ans.Lines[0], "not logged") {
		t.Errorf("the answer: %+v", ans)
	}
	h.Done()
}

// UN1 T5 (DEC-U83): jj left SE with undo; programs/run refuses it like any program not on its list.
func TestRunListHasNoJJ(t *testing.T) {
	h, door := served(t)
	door.Teach("jj log", sio.Result{Stdout: "ran\n"})
	e := example(t)
	e.Args = map[string]any{"program": "jj", "args": []any{"log"}}
	_, err := h.Ask(Name, e)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, `"jj" is not one programs/run runs`) {
		t.Errorf("jj: %+v; want the refusal of a program not on the list", r)
	}
}
