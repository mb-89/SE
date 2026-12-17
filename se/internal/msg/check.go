package msg

import (
	"fmt"
	"slices"
)

// The checks mirror the rules of each CUE type in contracts.cue: #Text is text that is not empty, an enum holds one
// of its values, a number keeps its bound. The first broken rule gives the refusal. TestFieldsMatchContracts keeps
// the fields equal to contracts.cue; a change of a rule there needs a change here.

// checker collects the first broken rule of one message.
type checker struct {
	typ string
	r   *Refusal
}

func (c *checker) fail(field, cause, want string) {
	if c.r != nil {
		return
	}
	c.r = &Refusal{
		Cause:       fmt.Sprintf("the %s message breaks its type: field %q %s", c.typ, field, cause),
		Expectation: fmt.Sprintf("%s: %s, as %s defines it", field, want, Contracts),
		Remedy:      fmt.Sprintf("fix the sender of %s so that %s is %s", c.typ, field, want),
		Link:        Contracts,
	}
}

// text: a required #Text.
func (c *checker) text(field, v string) {
	if v == "" {
		c.fail(field, "is empty or missing", "text that is not empty")
	}
}

// oneOf: a required enum; with opt, the empty string stands for "not set".
func (c *checker) oneOf(field, v string, opt bool, values ...string) {
	if opt && v == "" || slices.Contains(values, v) {
		return
	}
	c.fail(field, fmt.Sprintf("is %q", v), fmt.Sprintf("one of %q", values))
}

// texts: each entry is a #Text.
func (c *checker) texts(field string, vs []string) {
	for _, v := range vs {
		if v == "" {
			c.fail(field, "has an empty entry", "a list of texts that are not empty")
		}
	}
}

// given: a required list or map is not null and not missing.
func (c *checker) given(field string, isNil bool) {
	if isNil {
		c.fail(field, "is null or missing", "a list or a map, which may be empty")
	}
}

// atLeast: a number is at least min.
func (c *checker) atLeast(field string, v float64, min float64) {
	if v < min {
		c.fail(field, fmt.Sprintf("is %v", v), fmt.Sprintf("a number of at least %v", min))
	}
}

func (c *checker) err() error {
	if c.r == nil {
		return nil
	}
	return c.r
}

func actors() []string { return []string{"person", "agent", "worker"} }
func proofs() []string { return []string{"page button", "shell prompt", "typed command"} }

func (m *Session) Check() error {
	c := &checker{typ: "session"}
	c.oneOf("event", m.Event, false, "start", "resume", "compaction", "end")
	c.text("session", m.Session)
	c.oneOf("role", m.Role, false, "main", "worker")
	c.text("harness", m.Harness)
	return c.err()
}

func (m *Action) Check() error {
	c := &checker{typ: "action"}
	c.oneOf("actor", m.Actor, false, actors()...)
	c.oneOf("via", m.Via, false, "hook", "acp", "shell", "page", "typed")
	c.text("tool", m.Tool)
	c.given("args", m.Args == nil)
	c.given("paths", m.Paths == nil)
	c.oneOf("proof", m.Proof, true, proofs()...)
	return c.err()
}

func (m *Verdict) Check() error {
	c := &checker{typ: "verdict"}
	if !m.Allow {
		c.text("cause", m.Cause)
		c.text("expectation", m.Expectation)
		c.text("remedy", m.Remedy)
	}
	return c.err()
}

func (m *Request) Check() error {
	c := &checker{typ: "request"}
	c.text("kind", m.Kind)
	c.given("args", m.Args == nil)
	c.oneOf("actor", m.Actor, false, actors()...)
	c.oneOf("proof", m.Proof, true, proofs()...)
	return c.err()
}

func (m *Answer) Check() error {
	c := &checker{typ: "answer"}
	c.texts("choices", m.Choices)
	c.texts("lines", m.Lines)
	return c.err()
}

func (m *Finding) Check() error {
	c := &checker{typ: "finding"}
	c.text("id", m.ID)
	c.text("rule", m.Rule)
	c.oneOf("severity", m.Severity, false, "info", "warning", "error", "critical")
	c.atLeast("line", float64(m.Line), 0) // 0 is "not set": omitempty drops it
	c.text("cause", m.Cause)
	c.text("expectation", m.Expectation)
	c.text("remedy", m.Remedy)
	c.text("link", m.Link)
	return c.err()
}

func (m *Item) Check() error {
	c := &checker{typ: "item"}
	c.text("path", m.Path) // the template may be empty: a file that names none is an item too (IT3.2)
	c.text("hash", m.Hash)
	c.given("fields", m.Fields == nil)
	return c.err()
}

func (m *State) Check() error {
	c := &checker{typ: "state"}
	c.oneOf("kind", m.Kind, false, "status", "release", "clock")
	c.given("values", m.Values == nil)
	return c.err()
}

func (m *Settings) Check() error {
	c := &checker{typ: "settings"}
	c.text("key", m.Key)
	c.oneOf("source", m.Origin, false, "default", "project", "session")
	c.text("by", m.By)
	return c.err()
}

func (m *Step) Check() error {
	c := &checker{typ: "step"}
	c.text("id", m.ID)
	c.oneOf("kind", m.Kind, false, "step", "gate")
	switch m.Kind {
	case "step":
		// A step carries no state: the Work queue derives it and writes it in work/state (WQ1.1).
		if m.State != "" {
			c.fail("state", fmt.Sprintf("is %q, but a step carries no state", m.State), "absent: the Work queue owns the step states (work/state)")
		}
	case "gate":
		c.oneOf("state", m.State, false, "not ready", "open", "passed", "failed")
	}
	c.given("guidance", m.Guidance == nil)
	c.given("tools", m.Tools == nil)
	c.given("parameters", m.Parameters == nil)
	c.given("templates", m.Templates == nil)
	c.texts("inputs", m.Inputs)
	c.texts("owns", m.Owns)
	for _, v := range m.Templates {
		if v == "" {
			c.fail("templates", "has an empty version", "a map of template versions that are not empty")
		}
	}
	if m.OpenPoints != nil {
		c.atLeast("open_points", float64(*m.OpenPoints), 0)
	}
	c.texts("changes", m.Changes)
	c.texts("fixes", m.Fixes)
	return c.err()
}

func (m *Trace) Check() error {
	c := &checker{typ: "trace"}
	c.given("links", m.Links == nil)
	c.given("orphans", m.Orphans == nil)
	c.given("suspects", m.Suspects == nil)
	c.given("clipped", m.Clipped == nil)
	for _, vs := range m.Links {
		c.texts("links", vs)
	}
	c.texts("orphans", m.Orphans)
	for _, vs := range m.Suspects {
		c.texts("suspects", vs)
	}
	c.texts("clipped", m.Clipped)
	return c.err()
}

func (m *Result) Check() error {
	c := &checker{typ: "result"}
	c.text("test", m.Test)
	c.text("inputs", m.Inputs)
	c.atLeast("duration", m.Duration, 0)
	c.texts("green_points", m.GreenPoints)
	return c.err()
}

func (m *Package) Check() error {
	c := &checker{typ: "package"}
	c.text("id", m.ID)
	c.oneOf("state", m.State, false, "planned", "ready", "input waiting", "input blessed", "taken",
		"output waiting", "sent back", "merged", "backlogged")
	c.text("issue", m.Issue)
	c.texts("sync_points", m.SyncPoints)
	c.texts("green_points", m.GreenPoints)
	return c.err()
}

func (m *Log) Check() error {
	c := &checker{typ: "log"}
	c.text("session", m.Session)
	c.oneOf("kind", m.Kind, false, "operation", "finding", "override", "note")
	c.text("text", m.Text)
	if m.Tokens != nil {
		c.atLeast("tokens", float64(*m.Tokens), 0)
	}
	return c.err()
}

func (m *Note) Check() error {
	c := &checker{typ: "note"}
	c.text("id", m.ID)
	c.text("session", m.Session)
	// disposition: optional text, a name of the Learn element's dispositions table (LN1.4); Learn checks the name.
	c.oneOf("op", m.Op, true, "keep", "return", "delete")
	return c.err()
}
