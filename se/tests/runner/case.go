// Package runner is the case runner (AT1.1): it reads the case tables, judges each run against its want, and keeps
// the counts. It is the world-free part of the iteration 1 runner of se/tests, ported. A world (in memory with the
// fakes, or real) sets a case up and runs it; the runner judges. See se/tests/README.md for the case format.
//
// Two guard modes check the cases themselves:
//
//	SE_RED=1    every case must fail, and only for its red reason: "not implemented" or "no responder" (DEC-U36)
//	SE_WRONG=1  each passing case is checked twice more against a wrong answer (the wrong exit, and SE did
//	            nothing); a want that still holds is the finding "want cannot fail"
package runner

import (
	"encoding/json"
	"slices"
)

// Case is one test of a table in cases/ (se/tests/README.md, "A case").
type Case struct {
	ID     string           `json:"id"`
	Source string           `json:"source"`
	Text   string           `json:"text"`
	Reqs   []string         `json:"reqs"`
	Needs  []string         `json:"needs"`
	Kind   string           `json:"kind"`
	Wave   *int             `json:"wave"`
	Setup  []map[string]any `json:"setup"`
	Run    json.RawMessage  `json:"run"`
	Want   map[string]any   `json:"want"`
	Status string           `json:"status"` // ready or judged
	Note   string           `json:"note"`
	// Todo: the case is not written yet; the runner skips it and lists it
	Todo string `json:"todo"`
	// Serves: the units the case serves (story row, verification sentence, contract line, design behaviour)
	Serves []string `json:"serves"`
	Claims []string `json:"claims"`
	// Rubric and Pass: a judged test's criteria (one sentence each) and its pass rule ("all" or a number)
	Rubric []string `json:"rubric"`
	Pass   any      `json:"pass"`
	// RealOnly: the case measures the real system, which no fake can give; it runs in real mode only
	RealOnly bool `json:"real_only"`
	// Suite: a timed test (overhaul tier, real mode only)
	Suite bool `json:"suite"`
	// Extra holds the variables the setup's env steps set for the run; Chat the chat of the last chat step. A world
	// fills them; they are not in the table.
	Extra map[string]string `json:"-"`
	Chat  string            `json:"-"`
}

// Run is what a case runs (se/tests/README.md, "Run").
type Run struct {
	Cmd    string          `json:"cmd"`
	Stdin  string          `json:"stdin"`
	By     string          `json:"by"`
	Prompt string          `json:"prompt"`
	Hook   string          `json:"hook"`
	Event  json.RawMessage `json:"event"`
	Call   string          `json:"call"`
	Args   json.RawMessage `json:"args"`
	// Agent: a prompt for the real harness, run headless in the case folder; real mode and SE_SUITE=1
	Agent    string   `json:"agent"`
	MaxTurns int      `json:"max_turns"`
	Model    string   `json:"model"`
	Allow    []string `json:"allow"`
	// Goes: the prompt is the person's next message in the session of the agent step before it
	Goes bool `json:"goes_on"`
	// File: an edit between two commands of the steps. {install} is the installed SE, {home} the scratch home
	File map[string]any `json:"file"`
	// Shell: a command line outside se, real mode only. NoSE: se is not on its PATH
	Shell string `json:"shell"`
	NoSE  bool   `json:"no_se"`
	Steps []Run  `json:"steps"`
	// Story: the case looks at a walk of a story on the installed program (se/tests/stories), which runs it
	Story string `json:"story"`
	// Suite and Test: one case of an I/O module's contract suite
	Suite string `json:"suite"`
	Test  string `json:"test"`
	// Exit: the exit code a step of the steps must give. A step before the last that states none must exit 0
	Exit *int `json:"exit"`
}

// HasAgent says whether the run or one of its steps is an agent run.
func (r Run) HasAgent() bool {
	return r.Agent != "" || slices.ContainsFunc(r.Steps, Run.HasAgent)
}

// ByWhom gives who makes the run: "by" if set, else "agent" for an api call (an element's call inside an agent's se
// call), else "person".
func (r Run) ByWhom() string {
	switch {
	case r.By != "":
		return r.By
	case r.Call != "":
		return "agent"
	}
	return "person"
}

// RealCase says whether the case runs in real mode: an agent run or a measurement of the real system. Every other
// case runs in memory (CR-13 #836).
func RealCase(c *Case, r Run) bool { return c.RealOnly || r.HasAgent() }

// Tier gives the tier of a case (CR-13 #837): "overhaul" for a timed test, "release" for an agent run or a judged
// test, else "work".
func Tier(c *Case, r Run) string {
	switch {
	case c.Status == "judged" || r.HasAgent():
		return "release"
	case c.Suite:
		return "overhaul"
	}
	return "work"
}

// TierRuns says whether a case of the tier runs: each tier runs alone. SE_SUITE=1 runs the release tier,
// SE_OVERHAUL=1 the overhaul tier, neither the work tests.
func TierRuns(tier string, suite, overhaul bool) bool {
	switch tier {
	case "release":
		return suite
	case "overhaul":
		return overhaul
	}
	return !suite && !overhaul
}
