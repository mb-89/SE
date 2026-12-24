package runner

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// ErrRealOnly marks a setup step the fakes cannot build; ErrMemoryOnly one only the fakes can build.
var (
	ErrRealOnly   = errors.New("real-mode only")
	ErrMemoryOnly = errors.New("memory only")
)

// Mode is how the runner runs, from the variables of se/tests/README.md.
type Mode struct {
	Red, Wrong, Suite, Overhaul, Real bool
	Cases                             map[string]bool // SE_CASES: only these case files; empty: all
	Wave                              int             // SE_WAVE: only the cases of waves up to it; -1: all
}

// ModeFrom reads the mode from the variables (se/tests/README.md, "Runs").
func ModeFrom(getenv func(string) string) Mode {
	m := Mode{Red: getenv("SE_RED") != "", Wrong: getenv("SE_WRONG") != "", Suite: getenv("SE_SUITE") == "1",
		Overhaul: getenv("SE_OVERHAUL") == "1", Real: getenv("SE_MODE") == "real", Cases: map[string]bool{}, Wave: -1}
	for _, s := range strings.Split(getenv("SE_CASES"), ",") {
		if s = strings.TrimSpace(s); s != "" {
			m.Cases[s] = true
		}
	}
	if w, err := strconv.Atoi(getenv("SE_WAVE")); err == nil {
		m.Wave = w
	}
	return m
}

// ModeFromEnv reads the mode from the process's variables.
func ModeFromEnv() Mode { return ModeFrom(os.Getenv) }

// Outcome is the verdict on one case.
type Outcome string

const (
	Pass      Outcome = "pass"
	Fail      Outcome = "fail"
	NotYet    Outcome = "not built yet"
	RightRed  Outcome = "red for the right reason"
	WrongRed  Outcome = "red for the wrong reason"
	EarlyPass Outcome = "early pass"
)

// Verdict is the runner's judgement on one run.
type Verdict struct {
	Outcome     Outcome
	Reason      string   // the red reason of the answer: "not implemented", "no responder" or ""
	Fails       []string // what of the want does not hold
	CannotFail  []string // can-fail mode: each wrong answer the want still holds for
	WrongNA     int      // can-fail mode: the wrong answers that do not apply to the case
	DefaultExit bool     // the case relies on the default exit 0
}

// The red reasons (DEC-U36): the part a case needs is not built yet, or no element answers its request yet.
const (
	ReasonNotImplemented = "not implemented"
	ReasonNoResponder    = "no responder"
)

// noResponderCause is the hub's cause when no element answers a request (internal/hub, Call).
const noResponderCause = "no responder answers "

// RedReason gives the red reason of an answer, or "" for any other answer. "not implemented": the stand-in's exit 3
// with "se: not implemented" (C43 use 6), sio.ErrNotImplemented, or a refusal "not built yet" (internal/cli).
// "no responder": the hub's refusal, in the error or in the output.
func RedReason(r Result) string {
	var ref *msg.Refusal
	switch {
	case r.Exit == 3 && strings.Contains(r.Stderr, "se: not implemented"), errors.Is(r.Err, sio.ErrNotImplemented):
		return ReasonNotImplemented
	case errors.As(r.Err, &ref) && strings.HasPrefix(ref.Cause, "not built yet"):
		return ReasonNotImplemented
	case errors.As(r.Err, &ref) && strings.HasPrefix(ref.Cause, noResponderCause):
		return ReasonNoResponder
	case r.Err == nil && r.Exit != 0 && strings.Contains(r.Stderr+r.Stdout, noResponderCause):
		return ReasonNoResponder
	}
	return ""
}

// NotImplemented says whether the answer has a red reason: the part is not built yet.
func (r Result) NotImplemented() bool { return RedReason(r) != "" }

// CannotFail checks a passing case's want once more against two wrong answers (7.4 step 3). (a) The same run with
// the wrong exit code (0 -> 2, any other -> 0). (b) Nothing done: the state before the run, no output, the same
// exit code. The want must fail both; each that it does not fail is a finding. A want that reads no exit code (an
// api case with no exit) skips (a); a silent want and a suite case skip (b); na counts the skips.
func CannotFail(c Case, before, after *State, r Result) (finds []string, na int) {
	_, hasExit := c.Want["exit"]
	if hasExit || DefaultExit(c) {
		wr := r
		wr.Exit = map[bool]int{true: 2, false: 0}[r.Exit == 0]
		if len(Check(c, before, after, wr)) == 0 {
			finds = append(finds, fmt.Sprintf("holds with exit %d", wr.Exit))
		}
	} else {
		na++
	}
	if Silent(c) || c.Kind == "suite" {
		// the words ask that SE does nothing here: doing nothing is not a wrong answer; a suite case's want is the
		// suite case's own checks, so only its result (the exit) can be wrong
		na++
	} else if len(Check(c, before, before, Result{Exit: r.Exit})) == 0 {
		finds = append(finds, "holds when SE does nothing")
	}
	return finds, na
}

// Silent is a want whose words ask that SE says nothing and changes nothing (a guardrail that does not fire in a
// foreign project, UC6): "unchanged": true, and no key that wants output or a place to exist.
func Silent(c Case) bool {
	if c.Want["unchanged"] != true {
		return false
	}
	for k := range c.Want {
		if k != "unchanged" && k != "exit" && !strings.HasSuffix(k, "_not_contains") && !strings.HasSuffix(k, "_empty") {
			return false
		}
	}
	return true
}

// Judge gives the verdict on one run of a ready case: the want against the answer and the states before and after.
// Red mode: a pass is an early pass, a failure without a red reason is red for the wrong reason. Else a failure with
// a red reason is "not built yet", and in can-fail mode a pass is checked against the wrong answers.
func Judge(m Mode, c Case, before, after *State, r Result) Verdict {
	v := Verdict{Reason: RedReason(r), DefaultExit: DefaultExit(c)}
	v.Fails = Check(c, before, after, r)
	switch {
	case m.Red && len(v.Fails) == 0:
		v.Outcome = EarlyPass
	case m.Red && v.Reason == "":
		v.Outcome = WrongRed
	case m.Red:
		v.Outcome = RightRed
	case len(v.Fails) > 0 && v.Reason != "":
		v.Outcome = NotYet
	case len(v.Fails) > 0:
		v.Outcome = Fail
	default:
		v.Outcome = Pass
		if m.Wrong {
			v.CannotFail, v.WrongNA = CannotFail(c, before, after, r)
		}
	}
	return v
}

// Skip says whether the mode skips the case, and under which list of the report: "todo", "release", "overhaul",
// "work" (a tier run runs its tier only), "real" (real mode only) or "memory" (runs in memory, not in real mode).
// Red mode skips the release and overhaul tiers: they are not red-run.
func Skip(m Mode, c *Case, r Run) (list, why string) {
	switch t := Tier(c, r); {
	case c.Todo != "":
		return "todo", "todo: " + c.Todo
	case r.Story != "":
		return "story", "a walk on the installed program judges it: se/tests/stories"
	case t == "release" && (!TierRuns(t, m.Suite, m.Overhaul) || m.Red):
		return "release", "judged test or agent run, release tier: set SE_SUITE=1 (it costs model calls)"
	case t == "overhaul" && (!TierRuns(t, m.Suite, m.Overhaul) || m.Red):
		return "overhaul", "timed test, overhaul tier: set SE_OVERHAUL=1"
	case t == "work" && !TierRuns(t, m.Suite, m.Overhaul):
		return "work", "work test: a tier run (SE_SUITE=1 or SE_OVERHAUL=1) runs its tier only"
	case RealCase(c, r) && !m.Real:
		return "real", "real mode only: real_only or an agent run (SE_MODE=real)"
	case !RealCase(c, r) && m.Real:
		return "memory", "runs in memory, not in real mode (CR-13 #836)"
	}
	return "", ""
}
