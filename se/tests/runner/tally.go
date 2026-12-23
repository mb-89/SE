package runner

import (
	"fmt"
	"sort"
	"sync"
)

// Tally keeps the lists the run reports, so that no skip is silent.
type Tally struct {
	Lists       map[string][]string // case ids by outcome (Pass, Fail, ...) or by skip list ("todo", "release", ...)
	Wrong       map[string]string   // red for the wrong reason, or a case the runner could not set up: id to why
	CannotFail  []string            // "<id> (<why>)": each want that cannot fail
	WrongNA     int                 // the wrong answers that did not apply
	DefaultExit []string            // the cases that rely on the default exit 0
	mu          sync.Mutex          // held while it grows: cases run side by side
}

// NewTally gives an empty tally.
func NewTally() *Tally { return &Tally{Lists: map[string][]string{}, Wrong: map[string]string{}} }

// Add counts a verdict.
func (l *Tally) Add(id string, v Verdict) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Lists[string(v.Outcome)] = append(l.Lists[string(v.Outcome)], id)
	if v.DefaultExit {
		l.DefaultExit = append(l.DefaultExit, id)
	}
	for _, why := range v.CannotFail {
		l.CannotFail = append(l.CannotFail, id+" ("+why+")")
	}
	l.WrongNA += v.WrongNA
}

// Broken counts a case that the runner could not set up or read: a failure in every mode, never a red reason.
func (l *Tally) Broken(id, why string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Wrong[id] = why
}

// Skipped counts a skipped case under its list.
func (l *Tally) Skipped(id, list string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Lists[list] = append(l.Lists[list], id)
}

// Failed says whether the run fails: a failed or broken case, a red for the wrong reason, an early pass, or a want
// that cannot fail.
func (l *Tally) Failed() bool {
	return len(l.Lists[string(Fail)])+len(l.Lists[string(WrongRed)])+len(l.Lists[string(EarlyPass)])+len(l.Wrong)+
		len(l.CannotFail) > 0
}

// Report gives the lines of the report: the counts of the mode and each kind of skip by name.
func (l *Tally) Report(m Mode, n int) []string {
	get := func(k any) []string { return l.Lists[fmt.Sprint(k)] }
	wrong := make([]string, 0, len(l.Wrong))
	for id, why := range l.Wrong {
		wrong = append(wrong, id+" ("+why+")")
	}
	for _, id := range get(WrongRed) {
		if _, ok := l.Wrong[id]; !ok {
			wrong = append(wrong, id)
		}
	}
	sort.Strings(wrong)
	mode := map[bool]string{true: "real", false: "memory"}[m.Real]
	out := []string{fmt.Sprintf("%s mode: %d cases (ready and judged)", mode, n)}
	if m.Red {
		out = append(out,
			fmt.Sprintf("red for the right reason: %d", len(get(RightRed))),
			fmt.Sprintf("red for the wrong reason: %d %v", len(wrong), wrong),
			fmt.Sprintf("early pass: %d %v", len(get(EarlyPass)), get(EarlyPass)))
	} else {
		out = append(out, fmt.Sprintf("pass: %d; fail: %d; not built yet (skipped): %d", len(get(Pass)),
			len(get(Fail))+len(wrong), len(get(NotYet))))
		if len(get(Fail))+len(wrong) > 0 {
			out = append(out, fmt.Sprintf("failed: %v %v", get(Fail), wrong))
		}
	}
	out = append(out, fmt.Sprintf("skipped, todo (not written yet): %d %v", len(get("todo")), get("todo")))
	if m.Real {
		out = append(out, fmt.Sprintf("skipped, memory mode (go test ./tests/ runs them): %d", len(get("memory"))))
	} else {
		out = append(out, fmt.Sprintf("skipped, real mode only (SE_MODE=real runs them): %d %v", len(get("real")), get("real")))
	}
	out = append(out,
		fmt.Sprintf("skipped, memory only (a faked operating system or release source): %d %v", len(get("memory only")), get("memory only")),
		fmt.Sprintf("skipped, release tier (SE_SUITE=1: judged tests, agent runs): %d %v", len(get("release")), get("release")),
		fmt.Sprintf("skipped, overhaul tier (SE_OVERHAUL=1: timed tests): %d %v", len(get("overhaul")), get("overhaul")))
	if len(get("story")) > 0 {
		out = append(out, fmt.Sprintf("skipped, walks on the installed program (se/tests/stories runs them): %d", len(get("story"))))
	}
	if len(get("work")) > 0 {
		out = append(out, fmt.Sprintf("skipped, work tests (a tier run runs its tier only): %d", len(get("work"))))
	}
	out = append(out, fmt.Sprintf("ran with the default exit 0 (no exit in want): %d", len(l.DefaultExit)))
	if m.Wrong {
		out = append(out,
			fmt.Sprintf("want cannot fail: %d %v", len(l.CannotFail), l.CannotFail),
			fmt.Sprintf("wrong answers not checked (no exit in want, or a silent or suite want): %d", l.WrongNA))
	}
	return out
}
