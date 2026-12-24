package run

import (
	"cmp"
	"errors"
	"fmt"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

// FaultStop is the number of jobs that one harness fault may hit before the run stops: more than two (F55.d).
const FaultStop = 3

// guard holds the jobs, <task>/<arm>, that each harness fault hit in one run. A harness fault is an error of the start or of
// the outcome of a session: the harness failed, not the task. A task whose own check fails is a result.
type guard map[string][]string

// fault records that err hit the job of t in arm a, and gives the key of the fault. At FaultStop jobs it refuses: the run
// stops there, and its record is not written, for a run with half its tasks compares with nothing.
func (g guard) fault(t Task, a string, err error) (string, error) {
	key := faultKey(err)
	g[key] = append(g[key], t.ID+"/"+a)
	if len(g[key]) < FaultStop {
		return key, nil
	}
	return key, refusal(errid.BenchmarkHarnessFault,
		fmt.Sprintf("the harness fault %s hit %d jobs: %s", key, len(g[key]), strings.Join(g[key], ", ")),
		"a harness fault hits at most two jobs of a run (F55.d)", "fix the fault "+key+", then run again; no record was written").
		With(map[string]any{"fault": key, "jobs": g[key]})
}

// faultKey names a fault, so that the same one counts together: the ID of a refusal, for its text may hold a session, else
// its cause, else the text of the error.
func faultKey(err error) string {
	var r *msg.Refusal
	if errors.As(err, &r) {
		return cmp.Or(errid.Text(r.ID), r.Cause)
	}
	return err.Error()
}

// faulted gives the faults of an arm for its summary; "" for none.
func faulted(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return " (1 fault)"
	}
	return fmt.Sprintf(" (%d faults)", n)
}
