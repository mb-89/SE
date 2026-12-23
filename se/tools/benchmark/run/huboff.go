package run

import (
	"fmt"
	"strings"

	"se/internal/errid"
)

// The run with the hub off (F55.e): SE_HUB_OFF=1 switches the hub off for the whole process, so the same command runs the
// suite again, with SE only, and compares with the run that had the hub on. It shows which tasks need the hub. The switch
// is an experiment: when it goes, this file goes with it, Options.HubOff and the field hub of the record.

// hubOn gives the records of rs with the hub on, in their order. Only they are baselines, and only they count for the advice.
func hubOn(rs []record) []record {
	var out []record
	for _, r := range rs {
		if !r.HubOff {
			out = append(out, r)
		}
	}
	return out
}

// partnerOf gives the newest of the records on, those of one model with the hub on, with the same version and suite; nil for
// none.
func partnerOf(on []record, version, suite string) *record {
	for i := range on {
		if on[i].Version == version && on[i].Suite == suite {
			return &on[i]
		}
	}
	return nil
}

// noPartner refuses a run with the hub off that has nothing to compare with, before any session costs something.
func (b *Benchmark) noPartner(hash string) error {
	return refusal(errid.BenchmarkNoHubOnRun, fmt.Sprintf("no run with the hub on of %s, %s, suite %s", b.o.Version, b.o.Model, hash[:8]),
		"a run with the hub off compares with a run of the same tasks with the hub on (F55.e)",
		"run the benchmark once without SE_HUB_OFF, then again with it")
}

// compared gives the result with SE of the partner on beside that of off, and the tasks whose result differs.
func compared(on, off record) string {
	var with []arm
	passed := map[string]bool{}
	for _, t := range on.Tasks {
		if t.Arm == ArmOn {
			with = append(with, t)
			passed[t.ID] = t.Passed
		}
	}
	var differ []string
	for _, t := range off.Tasks {
		if was, ok := passed[t.ID]; ok && was != t.Passed {
			differ = append(differ, t.ID)
		}
	}
	same := "No task has another result."
	if len(differ) > 0 {
		same = "Another result: " + strings.Join(differ, ", ") + "."
	}
	return "Hub on: " + record{Tasks: with}.summary() + ". " + same
}
