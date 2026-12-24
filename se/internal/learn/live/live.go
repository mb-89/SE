// Package live judges the live tests of an overhaul (LN2.13, F22.g): a clean start of SE in the person's own agent, and a small
// change that lands. It reads the event stream of a headless run, as Claude Code writes it, and starts nothing.
package live

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

// The results of a test. A test that could not run is none that passed.
const (
	Pass   = "pass"
	Fail   = "fail"
	NotRun = "not run"
)

// The names of the tests, as the report shows them.
const (
	StartName   = "Clean start"
	LandingName = "Small change"
)

// The limits: a hook answers within a second (IF1.b), and a small change lands within five minutes (Q2).
const (
	HookLimit    = time.Second
	LandingLimit = 5 * time.Minute
)

// Test is the result of one live test.
type Test struct {
	Name     string `json:"name"`
	Result   string `json:"result"`
	Measured string `json:"measured"` // what was measured, in words; "" for nothing
	Limit    string `json:"limit"`
	Cause    string `json:"cause,omitempty"`  // why it failed or did not run
	Record   string `json:"record,omitempty"` // the event stream
}

func (t Test) end(result, cause string) Test {
	t.Result, t.Cause = result, cause
	return t
}

// Skipped is a test that did not run.
func Skipped(name, cause string) Test { return begun(name).end(NotRun, cause) }

func begun(name string) Test {
	t := Test{Name: name, Limit: "each hook answers within 1 s"}
	if name == LandingName {
		t.Limit = "5 min without the time of the model"
	}
	return t
}

// Wanted is what the start of a session must say, and what it must not say.
type Wanted struct {
	Version  string   // of the running SE
	Never    []string // SE does not answer, or something old
	Server   string   // the name of SE's MCP server in the harness
	HelpTool string   // the end of the name of SE's help tool
}

// event is what the judges read of one line of the stream.
type event struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	Servers []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	} `json:"mcp_servers"`
	HookID  string    `json:"hook_id"`
	Hook    string    `json:"hook_name"`
	Kind    string    `json:"hook_event"`
	Output  string    `json:"output"`
	Outcome string    `json:"outcome"`
	Written time.Time `json:"written_at"`
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	IsError bool     `json:"is_error"`
	Text    string   `json:"result"`
	Model   *float64 `json:"duration_api_ms"`
}

type block struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	For   string `json:"tool_use_id"`
	Error bool   `json:"is_error"`
}

// events reads the stream. A line of a kind that a judge does not know is left out.
func events(stream string) []event {
	var out []event
	for l := range strings.Lines(stream) {
		var e event
		if json.Unmarshal([]byte(l), &e) == nil && e.Type != "" {
			out = append(out, e)
		}
	}
	return out
}

func (e event) blocks() []block {
	var bs []block
	_ = json.Unmarshal(e.Message.Content, &bs) // a text message has a string as its content
	return bs
}

// ended gives the last event of a run; nil where the run did not come to its end.
func ended(es []event) *event {
	if i := slices.IndexFunc(es, func(e event) bool { return e.Type == "result" }); i >= 0 {
		return &es[i]
	}
	return nil
}

// noAgent says why no agent worked in the run: it did not start, or the model did not answer, as with no login. "" when one did.
func noAgent(es []event) string {
	for _, e := range es {
		for _, b := range e.blocks() {
			if b.Type == "tool_use" {
				return ""
			}
		}
	}
	end := ended(es)
	switch {
	case len(es) == 0:
		return "the harness wrote no event"
	case end == nil:
		return "the run did not come to its end"
	case end.IsError:
		return "the model did not answer: " + line(end.Text)
	}
	return ""
}

func line(s string) string { return strings.Join(strings.Fields(s), " ") }

// Start judges the run that asks for one call of SE's help tool.
func Start(stream string, want Wanted) Test {
	t, es := begun(StartName), events(stream)
	if why := noAgent(es); why != "" {
		return t.end(NotRun, why)
	}
	var faults []string
	fault := func(f string, a ...any) { faults = append(faults, fmt.Sprintf(f, a...)) }

	status := "missing"
	for _, e := range es {
		for _, s := range e.Servers {
			if s.Name == want.Server {
				status = s.Status
			}
		}
	}
	if status != "connected" && status != "pending" {
		fault("the server %s is %s", want.Server, status)
	}
	call, answered := "", false
	for _, e := range es {
		for _, b := range e.blocks() {
			if b.Type == "tool_use" && strings.HasSuffix(b.Name, want.HelpTool) {
				call = b.ID
			}
			answered = answered || b.Type == "tool_result" && call != "" && b.For == call && !b.Error
		}
	}
	if !answered {
		fault("the tool %s gave no answer", want.HelpTool)
	}

	slowest, slow, timed, hooks := "", time.Duration(0), true, 0
	said := ""
	for i, e := range es {
		if e.Type == "result" {
			break // the end of the session has no reader any more
		}
		if e.Subtype != "hook_started" {
			continue
		}
		hooks++
		at := slices.IndexFunc(es[i:], func(x event) bool { return x.Subtype == "hook_response" && x.HookID == e.HookID })
		if at < 0 {
			fault("the hook %s gave no answer", e.Hook)
			continue
		}
		a := es[i+at]
		if a.Outcome != "" && a.Outcome != "success" {
			fault("the hook %s failed: %s", e.Hook, line(a.Output))
		}
		if e.Kind == "SessionStart" {
			said += a.Output + "\n"
		}
		if e.Written.IsZero() || a.Written.IsZero() {
			timed = false
			continue
		}
		took := a.Written.Sub(e.Written)
		if took > slow || slowest == "" {
			slow, slowest = took, e.Hook
		}
		if took > HookLimit {
			fault("the hook %s took %s", e.Hook, seconds(took))
		}
	}
	if hooks == 0 {
		fault("no hook ran")
	}
	if slowest != "" {
		t.Measured = fmt.Sprintf("slowest hook %s (%s)", seconds(slow), slowest)
	}
	if hooks > 0 {
		if !strings.Contains(said, "SE "+want.Version) {
			fault("the start does not name SE %s", want.Version)
		}
		for _, n := range want.Never {
			if strings.Contains(strings.ToLower(said), strings.ToLower(n)) {
				fault("the start says %q", n)
			}
		}
	}
	switch {
	case len(faults) > 0:
		return t.end(Fail, strings.Join(faults, "; "))
	case !timed:
		return t.end(NotRun, "the harness names no times of its hooks")
	}
	return t.end(Pass, "")
}

// Landed is what the default branch holds after the run of the small change.
type Landed struct {
	Pushed bool   // its newest commit is a push of SE
	Value  bool   // the file has the new value
	Cause  string // why the branch could not be read; ""
}

// Landing judges the run that changes one value and pushes it. total is the time from its start to its end.
func Landing(stream string, total time.Duration, l Landed) Test {
	t, es := begun(LandingName), events(stream)
	if why := noAgent(es); why != "" {
		return t.end(NotRun, why)
	}
	end := ended(es)
	if end == nil || end.Model == nil {
		return t.end(NotRun, "the harness names no time of the model")
	}
	model := time.Duration(*end.Model * float64(time.Millisecond))
	counted := max(total-model, 0)
	t.Measured = fmt.Sprintf("%s counted (%s in all, %s of it the model)", seconds(counted), seconds(total), seconds(model))
	switch {
	case l.Cause != "":
		return t.end(NotRun, l.Cause)
	case !l.Pushed:
		return t.end(Fail, "the change is not on the default branch: "+line(end.Text))
	case !l.Value:
		return t.end(Fail, "the default branch does not have the new value")
	case counted > LandingLimit:
		return t.end(Fail, "it took longer than "+t.Limit)
	}
	return t.end(Pass, "")
}

// seconds gives a time as the report shows it: "0.24 s", "3 min 20 s".
func seconds(d time.Duration) string {
	if d < 10*time.Second {
		return fmt.Sprintf("%.2f s", d.Seconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.0f s", d.Seconds())
	}
	d = d.Round(time.Second)
	return fmt.Sprintf("%d min %d s", int(d.Minutes()), int(d.Seconds())%60)
}
