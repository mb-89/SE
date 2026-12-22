// Package cost is the test kit for cost. A normal test never reads the wall clock; it counts the instructions an
// operation runs and holds them against a budget in instructions: the time budget times the conversion factor of
// the reference machine (factor.json). Only the benchmark measures time (bench.go, SE_OVERHAUL=1).
//
// Instructions are counted with Valgrind's Cachegrind (`--cache-sim=no`, the I refs). AtMost runs a copy of the
// test binary under Cachegrind with only the named subtest, and the client requests of Cachegrind start and stop
// the count around the operation, so the setup before it is not counted.
//
// Child processes are not traced: a count holds the instructions of the test process alone. A test that runs a
// program counts the program's starts as work (calls on a fake), or counts the program alone with AtMostCommand.
package cost

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// envRun names the subtest that a child copy of the test binary counts.
const envRun = "SE_COST_RUN"

// The client requests of Cachegrind (cachegrind.h, Valgrind 3.22): VG_USERREQ_TOOL_BASE('C','G') and the next.
const (
	startInstrumentation = uint64('C')<<24 | uint64('G')<<16
	stopInstrumentation  = startInstrumentation + 1
)

// Factor is the conversion factor between time and instructions on the reference machine, with the time of the
// reference task there. The benchmark measures both (overhaul_test.go, SE_OVERHAUL=1 se test --update).
type Factor struct {
	InstructionsPerMs float64            `json:"instructions_per_ms"`
	ReferenceTaskMs   float64            `json:"reference_task_ms"`
	Provisional       bool               `json:"provisional"`
	Machine           string             `json:"machine"`
	Operations        map[string]float64 `json:"operations,omitempty"` // instructions per ms of each reference operation
}

//go:embed factor.json
var factorJSON string

// ReadFactor gives the stored factor.
func ReadFactor() Factor {
	var f Factor
	if err := json.Unmarshal([]byte(factorJSON), &f); err != nil || f.InstructionsPerMs <= 0 {
		panic(fmt.Sprintf("cost: factor.json holds no factor: %v", err))
	}
	return f
}

// Budget gives the time budget d in instructions: d in milliseconds times the factor.
func Budget(d time.Duration) uint64 {
	return uint64(float64(d) / float64(time.Millisecond) * ReadFactor().InstructionsPerMs)
}

// NotMeasured starts the reason of each count that did not run. se test knows a missing measurement by it, and keeps it
// as a warning (F10.a).
const NotMeasured = "not measured: "

// Why gives the reason why no count can run here, or "" when it can.
func Why() string {
	valgrind := false
	if runtime.GOOS == "linux" { // no search of PATH where it does not matter
		_, err := exec.LookPath("valgrind")
		valgrind = err == nil
	}
	return whyNot(runtime.GOOS, runtime.GOARCH, requests, raceOn(), valgrind)
}

// whyNot is Why for a system: requests says whether its build has the client requests of Cachegrind, race whether the
// race detector is on, and valgrind whether Valgrind is there. The reason is "not measured: <cause>; remedy: <remedy>".
func whyNot(goos, goarch string, requests, race, valgrind bool) string {
	cause, remedy := "", ""
	switch {
	case goos != "linux" || !requests:
		cause, remedy = "instructions are counted on linux/amd64 only, not on "+goos+"/"+goarch, "run the cost tests on linux/amd64"
	case race: // Valgrind cannot run its shadow memory
		cause, remedy = "the race detector is on, and it multiplies the count", "run se test without -race"
	case !valgrind:
		cause, remedy = "valgrind is missing", "install valgrind: apt install valgrind"
	default:
		return ""
	}
	return NotMeasured + cause + "; remedy: " + remedy
}

// AtMost fails t when op runs more instructions than budget converts to (Budget). It runs as the subtest label:
// a copy of the test binary runs the test again under Cachegrind and counts op alone. It skips the subtest, with
// the reason, where no count can run. The count runs in parallel, after the test's body: op must not depend on
// what the test does after AtMost, and the test must not set environment variables (t.Setenv).
func AtMost(t *testing.T, label string, budget time.Duration, op func()) {
	t.Helper()
	measure(t, label, op, true, func(t *testing.T, n uint64) { check(t, n, budget) })
}

// Instructions gives the instructions op runs, counted as AtMost counts them, in the subtest label. It gives 0
// where no count can run (the subtest is skipped with the reason).
func Instructions(t *testing.T, label string, op func()) uint64 {
	t.Helper()
	return measure(t, label, op, false, func(t *testing.T, n uint64) { t.Logf("%s instructions", group(n)) })
}

// measure counts op in the subtest label. With parallel, the parent's subtest waits for the end of the test's
// body and runs beside the other counts; the count of a copy always runs at once.
func measure(t *testing.T, label string, op func(), parallel bool, then func(*testing.T, uint64)) uint64 {
	t.Helper()
	var n uint64
	t.Run(label, func(t *testing.T) {
		if child(t, op) {
			return
		}
		if parallel && Why() == "" {
			t.Parallel()
		}
		got, ok := Count(t)
		if !ok {
			return
		}
		n = got
		then(t, n)
	})
	return n
}

// check holds n against the budget.
func check(t *testing.T, n uint64, budget time.Duration) {
	t.Helper()
	f := ReadFactor()
	limit := Budget(budget)
	mark := ""
	if f.Provisional {
		mark = ", provisional factor"
	}
	t.Logf("%s instructions; budget %s = %v x %.0f instructions per ms%s", group(n), group(limit), budget,
		f.InstructionsPerMs, mark)
	if n > limit {
		t.Errorf("%s instructions; want at most %s (%v on the reference machine)", group(n), group(limit), budget)
	}
}

// child runs op between the client requests when this process is the copy that counts t, and ends the process. It
// skips t in a copy that counts another subtest. It gives false in the parent.
func child(t *testing.T, op func()) bool {
	want := os.Getenv(envRun)
	switch {
	case want == "":
		return false
	case want != t.Name():
		t.Skip("a copy that counts another subtest")
	}
	runtime.GC() // a clean heap: the garbage of the setup is not collected in the count
	args := [6]uint64{startInstrumentation}
	request(&args)
	op()
	args[0] = stopInstrumentation
	request(&args)
	os.Exit(0) // the count is in the out file; the rest of the test is not counted and need not run
	return true
}

// Count runs the test binary again under Cachegrind with only the subtest t and gives the instructions its op ran.
// It skips t, with the reason, where no count can run.
func Count(t *testing.T) (uint64, bool) {
	t.Helper()
	if why := Why(); why != "" {
		t.Skip(why)
		return 0, false
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "cachegrind.out")
	args := []string{"--tool=cachegrind", "--cache-sim=no", "--instr-at-start=no", "--cachegrind-out-file=" + out,
		os.Args[0], "-test.run=" + pattern(t.Name()), "-test.count=1"}
	if testing.Short() {
		args = append(args, "-test.short")
	}
	cmd := exec.Command("valgrind", args...)
	cmd.Env = append(os.Environ(), envRun+"="+t.Name(), "TMPDIR="+dir, "GODEBUG=asyncpreemptoff=1", "GOMAXPROCS=1")
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the count under Cachegrind failed: %v\n%s", err, tail(b))
	}
	n, err := summary(out)
	if err != nil {
		t.Fatalf("%v\n%s", err, tail(b))
	}
	if n == 0 {
		t.Fatalf("Cachegrind counted no instruction: the copy did not reach the operation\n%s", tail(b))
	}
	return n, true
}

// AtMostCommand fails t when the program of cmd, run once under Cachegrind, runs more instructions than budget
// converts to. The count holds the program's own process from its start, without its children. It gives the
// program's exit code, standard output and standard error for the test's own checks.
func AtMostCommand(t *testing.T, label string, budget time.Duration, cmd *exec.Cmd) (code int, stdout, stderr string) {
	t.Helper()
	t.Run(label, func(t *testing.T) {
		if why := Why(); why != "" {
			t.Skip(why)
		}
		if os.Getenv(envRun) != "" {
			t.Skip("a copy that counts another subtest")
		}
		out := filepath.Join(t.TempDir(), "cachegrind.out")
		c := exec.Command("valgrind", append([]string{"--tool=cachegrind", "--cache-sim=no",
			"--cachegrind-out-file=" + out, "--log-file=" + out + ".log", cmd.Path}, cmd.Args[1:]...)...)
		c.Dir, c.Env, c.Stdin = cmd.Dir, cmd.Env, cmd.Stdin
		var o, e strings.Builder
		c.Stdout, c.Stderr = &o, &e
		err := c.Run()
		if x, ok := err.(*exec.ExitError); ok {
			code = x.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		stdout, stderr = o.String(), e.String()
		n, err := summary(out)
		if err != nil {
			t.Fatal(err)
		}
		check(t, n, budget)
	})
	return code, stdout, stderr
}

// pattern gives the -test.run pattern of exactly the test name n (with its subtests' names).
func pattern(n string) string {
	parts := strings.Split(n, "/")
	for i, p := range parts {
		parts[i] = "^" + regexp.QuoteMeta(p) + "$"
	}
	return strings.Join(parts, "/")
}

// summary reads the total of a Cachegrind out file: the line "summary: <I refs>".
func summary(path string) (uint64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("no Cachegrind out file: %w", err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(l, "summary:"); ok {
			f := strings.Fields(rest)
			if len(f) == 0 {
				break
			}
			return strconv.ParseUint(f[0], 10, 64)
		}
	}
	return 0, fmt.Errorf("the Cachegrind out file %s holds no summary", path)
}

// group writes n with thousands separators.
func group(n uint64) string {
	s := strconv.FormatUint(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func tail(b []byte) string {
	const keep = 2000
	if len(b) > keep {
		return "..." + string(b[len(b)-keep:])
	}
	return string(b)
}
