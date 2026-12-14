package cost

import (
	"encoding/json"
	"flag"
	"os"
	"slices"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "write factor.json from this machine (the reference machine only)")

// TestOverhaulFactor measures the conversion factor of this machine (overhaul tier, SE_OVERHAUL=1): each reference
// operation's wall time natively (the median of 21 runs) and its instructions under Cachegrind. The factor is the
// sum of the instructions over the sum of the milliseconds. It also times the reference task. With -update, on the
// reference machine, it writes factor.json, still marked provisional; else it reports how far this machine is from
// the stored factor.
func TestOverhaulFactor(t *testing.T) {
	Overhaul(t)
	if Why() != "" {
		t.Skip(Why())
	}
	ops := Operations()
	names := make([]string, 0, len(ops))
	for n := range ops {
		names = append(names, n)
	}
	slices.Sort(names)
	per := map[string]float64{}
	var instr, ms float64
	for _, n := range names {
		wall := Wall(21, ops[n])
		count := Instructions(t, n, ops[n]) // 0 in a copy that counts another operation; it ends at its own
		m := float64(wall) / float64(time.Millisecond)
		per[n] = float64(count) / m
		instr += float64(count)
		ms += m
		t.Logf("%s: %v natively, %d instructions: %.0f instructions per ms", n, wall, count, per[n])
	}
	for n, f := range per {
		if f == 0 {
			t.Fatalf("%s: no count", n)
		}
	}
	dir := t.TempDir()
	ref := Wall(7, func() { Reference(dir) })
	got := Factor{InstructionsPerMs: instr / ms, ReferenceTaskMs: float64(ref) / float64(time.Millisecond),
		Provisional: true, Machine: "the cloud box (reference machine), measured by TestOverhaulFactor", Operations: per}
	stored := ReadFactor()
	t.Logf("factor here: %.0f instructions per ms; reference task %.1f ms (stored: %.0f, %.1f ms)",
		got.InstructionsPerMs, got.ReferenceTaskMs, stored.InstructionsPerMs, stored.ReferenceTaskMs)
	if !*update {
		return
	}
	b, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("factor.json", append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote factor.json")
}

// TestOverhaulTurnsJudgeTheRatio checks the benchmark itself: the reference task, timed against itself, passes a
// budget of twice its time on the reference machine.
func TestOverhaulTurnsJudgeTheRatio(t *testing.T) {
	Overhaul(t)
	dir := t.TempDir()
	f := ReadFactor()
	Turns(t, "the reference task", time.Duration(2*f.ReferenceTaskMs*float64(time.Millisecond)),
		Same(func() { Reference(dir) }))
}
