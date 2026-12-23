package cost

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// sink keeps work from being optimised away.
var sink uint64

// work runs k rounds of fixed work that allocates nothing, so no garbage collection adds to the count.
func work(k int) {
	var x uint64 = 1
	for i := range k * 2_000_000 {
		x = x*6364136223846793005 + uint64(i)
	}
	sink = x
}

// The client request does nothing outside Valgrind.
func TestRequestIsANoOpNatively(t *testing.T) {
	args := [6]uint64{startInstrumentation}
	if got := request(&args); got != 0 {
		t.Errorf("request outside Valgrind gave %d; want the default 0", got)
	}
}

// A count holds the operation alone: the setup before it is not counted, two counts of one operation agree, and
// twice the work counts about twice.
func TestCountsTheOperationAlone(t *testing.T) {
	work(3) // setup: not counted
	if Why() != "" {
		t.Skip(Why())
	}
	one := Instructions(t, "one round", func() { work(1) })
	again := Instructions(t, "one round again", func() { work(1) })
	two := Instructions(t, "two rounds", func() { work(2) })
	if d := float64(again)/float64(one) - 1; d > 0.01 || d < -0.01 {
		t.Errorf("two counts of one round: %d and %d; want within 1%%", one, again)
	}
	if r := float64(two) / float64(one); r < 1.9 || r > 2.1 {
		t.Errorf("two rounds count %.2f times one round; want about 2 (the setup of 3 rounds is not counted)", r)
	}
}

// One copy counts several operations, each alone.
func TestOneCopyCountsEachOperation(t *testing.T) {
	if child(t, Op{Run: func() { work(1) }}, Op{Run: func() { work(2) }}, Op{Run: func() { work(1) }}) {
		return
	}
	if Why() != "" {
		t.Skip(Why())
	}
	ns := count(t, 3)
	if r := float64(ns[1]) / float64(ns[0]); r < 1.9 || r > 2.1 {
		t.Errorf("the second operation counts %.2f times the first; want about 2: %d", r, ns)
	}
	if d := float64(ns[2])/float64(ns[0]) - 1; d > 0.01 || d < -0.01 {
		t.Errorf("one operation before and after another: %d; want within 1%%", ns)
	}
}

// AtMost passes an operation within its budget; the budget of a quarter of the operation's time would not hold.
func TestAtMostHoldsTheBudget(t *testing.T) {
	if Why() != "" {
		t.Skip(Why())
	}
	n := Instructions(t, "a round", func() { work(1) }) // 0 in the copy that counts "within"
	f := ReadFactor()
	need := time.Duration(float64(n)/f.InstructionsPerMs*float64(time.Millisecond)) + time.Millisecond
	AtMost(t, "within", need, func() { work(1) })
	if n <= Budget(need/4) {
		t.Errorf("a budget of a quarter holds %d instructions: %d", Budget(need/4), n)
	}
}

// told keeps what check says.
type told struct{ lines []string }

func (o *told) Helper()         {}
func (o *told) Log(args ...any) { o.lines = append(o.lines, fmt.Sprint(args...)) }
func (o *told) Logf(format string, args ...any) {
	o.lines = append(o.lines, fmt.Sprintf(format, args...))
}

// A budget advises: a count over it is told in a line that se test reads, and one within it is not. check has no way to
// fail the test.
func TestOverTheBudgetIsTold(t *testing.T) {
	limit := Budget(time.Millisecond)
	var within, above told
	check(&within, limit, time.Millisecond)
	check(&above, limit+1, time.Millisecond)
	if len(within.lines) != 1 || len(above.lines) != 2 || !strings.HasPrefix(above.lines[1], Over+group(limit+1)+" instructions, at most "+group(limit)) {
		t.Errorf("within: %q; over: %q", within.lines, above.lines)
	}
}

func TestPattern(t *testing.T) {
	if got := pattern("TestA/one_round.x"); got != `^TestA$/^one_round\.x$` {
		t.Errorf("pattern: %s", got)
	}
}

func TestSummary(t *testing.T) {
	if _, err := summary(t.TempDir() + "/none"); err == nil || !strings.Contains(err.Error(), "no Callgrind out file") {
		t.Errorf("a missing file: %v", err)
	}
}

// F10.a: each cause for which no count can run gives one form of words, with its remedy: se test keeps it as a warning.
// Where a count can run there is none.
func TestNoCountStatesAWarning(t *testing.T) {
	for _, c := range []struct {
		name, goos, goarch       string
		requests, race, valgrind bool
		cause, remedy            string
	}{
		{"all present", "linux", "amd64", true, false, true, "", ""},
		{"another system", "windows", "amd64", true, false, false, "windows/amd64", "run the cost tests on linux/amd64"},
		{"another processor", "linux", "arm64", false, false, true, "linux/arm64", "run the cost tests on linux/amd64"},
		{"the race detector", "linux", "amd64", true, true, true, "race detector", "run se test without -race"},
		{"no Valgrind", "linux", "amd64", true, false, false, "valgrind", "install valgrind: apt install valgrind"},
	} {
		got := whyNot(c.goos, c.goarch, c.requests, c.race, c.valgrind)
		if c.cause == "" {
			if got != "" {
				t.Errorf("%s: %q, want none", c.name, got)
			}
			continue
		}
		cause, remedy, _ := strings.Cut(strings.TrimPrefix(got, NotMeasured), "; remedy: ")
		if !strings.HasPrefix(got, NotMeasured) || !strings.Contains(cause, c.cause) || remedy != c.remedy {
			t.Errorf("%s: %q; want %q, %q and the remedy %q", c.name, got, NotMeasured, c.cause, c.remedy)
		}
	}
}
