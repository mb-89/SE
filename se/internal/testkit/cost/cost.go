// Package cost is the test kit for cost. A normal test never reads the wall clock; it counts the instructions an
// operation runs and holds them against a budget in instructions: the time budget times the conversion factor of
// the reference machine (factor.json). Only the benchmark measures time (bench.go, SE_OVERHAUL=1).
//
// Instructions are counted with Valgrind's Callgrind (`--cache-sim=no`, the I refs). AtMost runs a copy of the
// test binary under Callgrind with only the named subtest, and the client requests of Callgrind start the count
// at the operation and take it after it, so the setup before it is not counted. The setup is still slow there: operations
// on one big setup share one copy (EachAtMost).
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
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// envRun names the test, or the subtest, that a child copy of the test binary counts.
const envRun = "SE_COST_RUN"

// The client requests of Callgrind (callgrind.h, Valgrind 3.22), from VG_USERREQ_TOOL_BASE('C','T') on. dumpStats writes
// the count to a file of its own and starts the next one. There is no stop: it leaves the next count wrong.
const (
	dumpStats            = uint64('C')<<24 | uint64('T')<<16
	startInstrumentation = dumpStats + 4
)

// noSignals keeps the runtime of Go from its signals to threads: Callgrind stops at one.
const noSignals = "GODEBUG=asyncpreemptoff=1"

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
	return whyNot(runtime.GOOS, runtime.GOARCH, requests, raceOn(), runtime.GOOS == "linux" && valgrind() != "") // no search where it does not matter
}

// valgrind gives the path of Valgrind, "" where it is not installed.
func valgrind() string { return find("valgrind", "/usr/bin", "/usr/local/bin") }

// find gives the path of the program name: on PATH, or in one of the folders. A sealed run has only go on its PATH (se test), so that a test
// reaches no program of the machine by accident. The count reaches Valgrind on purpose, by its path.
func find(name string, folders ...string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, d := range folders {
		if p, err := exec.LookPath(filepath.Join(d, name)); err == nil {
			return p
		}
	}
	return ""
}

// whyNot is Why for a system: requests says whether its build has the client requests of Callgrind, race whether the
// race detector is on, and valgrind whether Valgrind is there. The reason is "not measured: <cause>; remedy: <remedy>".
func whyNot(goos, goarch string, requests, race, valgrind bool) string {
	cause, remedy := "", ""
	switch {
	case goos != "linux" || !requests:
		cause, remedy = "instructions are counted with Callgrind on linux/amd64 only, not on "+goos+"/"+goarch, "run the cost tests on linux/amd64"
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
// a copy of the test binary runs the test again under Callgrind and counts op alone. It skips the subtest, with
// the reason, where no count can run. The count runs in parallel, after the test's body: op must not depend on
// what the test does after AtMost, and the test must not set environment variables (t.Setenv).
func AtMost(t *testing.T, label string, budget time.Duration, op func()) {
	t.Helper()
	measure(t, label, op, true, func(t *testing.T, n uint64) { check(t, n, budget) })
}

// Op is a named operation to count.
type Op struct {
	Name string
	Run  func()
}

// EachAtMost is AtMost for operations on one setup: one copy of the test binary counts them all, in their order, and
// the subtest of each has its name. It waits for the copy, so a slow test calls t.Parallel.
func EachAtMost(t *testing.T, budget time.Duration, ops ...Op) {
	t.Helper()
	if !child(t, ops...) {
		var ns []uint64
		if Why() == "" {
			ns = count(t, len(ops))
		}
		for i, op := range ops {
			t.Run(op.Name, func(t *testing.T) {
				if ns == nil {
					t.Skip(Why())
				}
				check(t, ns[i], budget)
			})
		}
	}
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
		switch {
		case child(t, Op{Run: op}):
			t.Skip("a copy that counts another subtest")
		case Why() != "":
			t.Skip(Why())
		case parallel:
			t.Parallel()
		}
		n = count(t, 1)[0]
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

// child says whether this process is a copy that counts. In the copy that counts t, it counts each op
// by the client requests, and ends the process.
func child(t *testing.T, ops ...Op) bool {
	want := os.Getenv(envRun)
	if want != t.Name() {
		return want != ""
	}
	debug.SetGCPercent(100) // the copy's setup collects less (count)
	runtime.GC()            // a clean heap: the garbage of the setup is not collected in the count
	request(&[6]uint64{startInstrumentation})
	for _, op := range ops {
		op.Run()
		request(&[6]uint64{dumpStats})
	}
	os.Exit(0) // the counts are in the out files; the rest of the test is not counted and need not run
	return true
}

// count runs the test binary again under Callgrind with only the test or subtest t, and gives the instructions of each
// of its n operations.
func count(t *testing.T, n int) []uint64 {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "callgrind.out")
	args := append(callgrind(out), "--instr-atstart=no", os.Args[0], "-test.run="+pattern(t.Name()), "-test.count=1")
	if testing.Short() {
		args = append(args, "-test.short")
	}
	cmd := exec.Command(valgrind(), args...)
	cmd.Env = append(os.Environ(), envRun+"="+t.Name(), "TMPDIR="+dir, noSignals, "GOMAXPROCS=1", "GOGC=400")
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the count under Callgrind failed: %v\n%s", err, tail(b))
	}
	ns := make([]uint64, n)
	for i := range ns { // each dump is a file: callgrind.out.1 and on
		if ns[i], err = summary(out + "." + strconv.Itoa(i+1)); err != nil {
			t.Fatalf("%v\n%s", err, tail(b))
		}
		if ns[i] == 0 {
			t.Fatalf("Callgrind counted no instruction: the copy did not reach the operation\n%s", tail(b))
		}
	}
	return ns
}

// callgrind gives the arguments of valgrind for a count that goes to the file out.
func callgrind(out string) []string {
	return []string{"--tool=callgrind", "--cache-sim=no", "--callgrind-out-file=" + out}
}

// AtMostCommand fails t when the program of cmd, run once under Callgrind, runs more instructions than budget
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
		out := filepath.Join(t.TempDir(), "callgrind.out")
		c := exec.Command(valgrind(), slices.Concat(callgrind(out), []string{"--log-file=" + out + ".log", cmd.Path}, cmd.Args[1:])...)
		c.Dir, c.Env, c.Stdin = cmd.Dir, append(cmd.Environ(), noSignals), cmd.Stdin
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

// summary reads the total of a Callgrind out file: the line "summary: <I refs>".
func summary(path string) (uint64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("no Callgrind out file: %w", err)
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
	return 0, fmt.Errorf("the Callgrind out file %s holds no summary", path)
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
