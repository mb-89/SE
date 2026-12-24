// Package driver holds the two files that a package gets for a run with breaks (se test --mutate): the switch that each break asks, and the
// test that tries them. It is text alone, and knows nothing of SE.
package driver

import (
	"strconv"
	"strings"
)

// Break is the switch that each break asks, and Field gives a value or, with the break on, none: functions that Switch adds to the package.
const (
	Break = "seBreak"
	Field = "seBreakField"
)

// The environment of a run with breaks: the number that is on, and the file that takes the numbers a run reached.
const (
	breakVar   = "SE_BREAK"
	reachedVar = "SE_BREAK_REACHED"
)

// Switch gives the file that a package with n breaks gets: the switch, and the note of the breaks a run reaches.
func Switch(pkg string, n int) []byte {
	return []byte(strings.NewReplacer("PKG", pkg, "SIZE", strconv.Itoa(n+1), "BREAKVAR", breakVar, "REACHEDVAR", reachedVar,
		"SWITCH", Break, "FIELD", Field).Replace(`package PKG

import (
	seos "os"
	sestrconv "strconv"
	seatomic "sync/atomic"
)

var (
	seBreakOn, _  = sestrconv.Atoi(seos.Getenv("BREAKVAR"))
	seBreakTo     = seos.Getenv("REACHEDVAR")
	seBreakSeen   [SIZE]seatomic.Bool
)

func SWITCH(n int) bool {
	if seBreakTo != "" && !seBreakSeen[n].Swap(true) {
		if f, err := seos.OpenFile(seBreakTo, seos.O_APPEND|seos.O_CREATE|seos.O_WRONLY, 0o600); err == nil {
			_, _ = f.WriteString(sestrconv.Itoa(n) + "\n")
			_ = f.Close()
		}
	}
	return n == seBreakOn
}

func FIELD[T any](on bool, v T) (none T) {
	if on {
		return none
	}
	return v
}
`))
}

// Test gives the test file that a package with tests gets for one run: a test that runs the test binary itself. It
// first runs each test with no break, to see which breaks it reaches: beside a copy of itself and other tests, and when
// that fails, with nothing beside it (a fixed port). Then it runs each break with only the tests that reach it. A break
// is caught when a test fails with it and then passes without it: else something else failed it (a full disk, a file
// that a break took away), and the break counts as not tried. A slow test of many cases counts as its cases
// ("TestCases/C04.u2"): a break then runs only the cases that reach it. plan is the JSON of a plan; the answer
// is one line with the mark Mark and the JSON of what it saw.
func Test(pkg string, plan []byte) []byte {
	return []byte(strings.NewReplacer("PKG", pkg, "PLAN", strconv.Quote(string(plan)), "BREAKVAR", breakVar, "REACHEDVAR", reachedVar,
		"MARK", Mark).Replace(driverText))
}

// Mark starts the answer line of the driver.
const Mark = "se-breaks: "

// Name is the name of the driver's test.
const Name = "TestSEBreaks"

const driverText = `package PKG

import (
	secontext "context"
	sejson "encoding/json"
	sefmt "fmt"
	seos "os"
	seexec "os/exec"
	sefilepath "path/filepath"
	seregexp "regexp"
	seruntime "runtime"
	sesort "sort"
	sestrconv "strconv"
	sestrings "strings"
	sesync "sync"
	setesting "testing"
	setime "time"
)

func TestSEBreaks(t *setesting.T) {
	type known struct {
		Ms                   int64
		Passes, Skips, Alone bool
		Reaches              []int
	}
	var plan struct {
		Unseen []string
		Try    []int
		Known  map[string]known
		Until  int64
		Above  string
	}
	if err := sejson.Unmarshal([]byte(PLAN), &plan); err != nil {
		t.Fatal(err)
	}
	late := func() bool { return setime.Now().UnixMilli() > plan.Until }
	parent := func(test string) string { p, _, _ := sestrings.Cut(test, "/"); return p }
	var beside sesync.RWMutex
	run := func(tests []string, limit setime.Duration, alone bool, env string) (string, bool) { // all top tests, or cases of one
		if alone {
			beside.Lock()
			defer beside.Unlock()
		} else {
			beside.RLock()
			defer beside.RUnlock()
		}
		ctx, stop := secontext.WithTimeout(secontext.Background(), limit+5*setime.Second)
		defer stop()
		pattern := "^(" + sestrings.Join(tests, "|") + ")$"
		if top := parent(tests[0]); top != tests[0] {
			var cases []string
			for _, n := range tests {
				cases = append(cases, seregexp.QuoteMeta(n[len(top)+1:]))
			}
			pattern = "^" + top + "$/^(" + sestrings.Join(cases, "|") + ")$"
		}
		c := seexec.CommandContext(ctx, seos.Args[0], "-test.run="+pattern, "-test.count=1", "-test.v",
			"-test.failfast", "-test.timeout="+limit.String())
		c.Env, c.WaitDelay = append(seos.Environ(), env, "GIT_CEILING_DIRECTORIES="+plan.Above), 2*setime.Second // git finds no repository above the copy
		out, err := c.CombinedOutput()
		return string(out), err == nil
	}
	var mu sesync.Mutex
	each := func(n int, do func(i int)) {
		var all sesync.WaitGroup
		slots := make(chan bool, seruntime.GOMAXPROCS(0))
		for i := 0; i < n; i++ {
			slots <- true
			all.Add(1)
			go func(i int) {
				defer func() { <-slots; all.Done() }()
				do(i)
			}(i)
		}
		all.Wait()
	}
	var unseen []string
	if len(plan.Unseen) > 0 {
		if plan.Known == nil {
			plan.Known = map[string]known{}
		}
		dir, files := t.TempDir(), 0
		var cases []string
		firstLevel := seregexp.MustCompile("(?m)^    --- (?:PASS|SKIP): (\\S+) ")
		see := func(test string) {
			mu.Lock()
			files++
			to := sefilepath.Join(dir, sestrconv.Itoa(files))
			if late() {
				unseen = append(unseen, test)
				mu.Unlock()
				return
			}
			mu.Unlock()
			look := func(alone bool) (string, bool) { return run([]string{test}, 2*setime.Minute, alone, "REACHEDVAR="+to) }
			second, start := make(chan bool), setime.Now()
			go func() { _, ok := look(false); second <- ok }()
			out, ok := look(false)
			ok = <-second && ok
			k := known{Ms: setime.Since(start).Milliseconds()}
			if !ok {
				out, ok = look(true)
				k.Alone = ok
			}
			k.Skips = sestrings.Contains(out, "--- SKIP: "+test+" (")
			k.Passes = ok && !k.Skips
			b, _ := seos.ReadFile(to)
			met := map[int]bool{}
			for _, w := range sestrings.Fields(string(b)) {
				if n, err := sestrconv.Atoi(w); err == nil && !met[n] {
					met[n], k.Reaches = true, append(k.Reaches, n)
				}
			}
			var below []string
			plain := true
			for _, m := range firstLevel.FindAllStringSubmatch(out, -1) {
				below = append(below, m[1])
				plain = plain && sestrings.Count(m[1], "/") == 1
			}
			mu.Lock()
			defer mu.Unlock()
			if ok && k.Ms > 3000 && len(k.Reaches) > 0 && len(below) > 3 && plain && parent(test) == test {
				cases = append(cases, below...)
				return
			}
			plan.Known[test] = k
		}
		each(len(plan.Unseen), func(i int) { see(plan.Unseen[i]) })
		each(len(cases), func(i int) { see(cases[i]) })
	}
	tried := map[string]string{}
	if len(unseen) == 0 {
		try := func(tests []string, env string) (string, bool) {
			ms, alone := int64(0), false
			for _, n := range tests {
				ms, alone = ms+plan.Known[n].Ms, alone || plan.Known[n].Alone
			}
			limit := 10*setime.Second + setime.Duration(5*ms)*setime.Millisecond
			if limit > 3*setime.Minute {
				limit = 3 * setime.Minute
			}
			return run(tests, limit, alone, env)
		}
		by := map[int][]string{}
		for n, k := range plan.Known {
			if k.Passes {
				for _, b := range k.Reaches {
					by[b] = append(by[b], n)
				}
			}
		}
		each(len(plan.Try), func(i int) {
			b := plan.Try[i]
			tests, caught := by[b], ""
			sesort.Slice(tests, func(i, j int) bool { // the cases of one test stand together, after the tests
				a, b := tests[i], tests[j]
				if x, y := parent(a) != a, parent(b) != b; x != y || x && parent(a) != parent(b) {
					return x != y && y || x == y && a < b
				}
				if x, y := plan.Known[a].Ms, plan.Known[b].Ms; x != y {
					return x < y
				}
				return a < b
			})
			for len(tests) > 0 && caught == "" {
				if late() {
					return
				}
				n := 0
				top := parent(tests[0])
				for n < len(tests) && n < 100 && (n == 0 || plan.Known[tests[n]].Ms < 400 || top != tests[0]) &&
					(top == tests[0]) == (parent(tests[n]) == tests[n]) && (top == tests[0] || parent(tests[n]) == top) {
					n++
				}
				if out, ok := try(tests[:n], "BREAKVAR="+sestrconv.Itoa(b)); !ok {
					who := tests[:n] // the program stopped: any of them
					for i := range who {
						if sestrings.Contains(out, "--- FAIL: "+who[i]+" (") {
							who = who[i : i+1]
							break
						}
					}
					if _, ok := try(who, "BREAKVAR=0"); !ok {
						return
					}
					caught = sestrings.Join(who, " ")
				}
				tests = tests[n:]
			}
			mu.Lock()
			defer mu.Unlock()
			tried[sestrconv.Itoa(b)] = caught
		})
	}
	b, err := sejson.Marshal(map[string]any{"Unseen": unseen, "Known": plan.Known, "Tried": tried})
	if err != nil {
		t.Fatal(err)
	}
	sefmt.Println("\nMARK" + string(b))
}
`
