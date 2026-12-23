package cost

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The benchmark: the only code of the tests that reads the wall clock. It runs in the overhaul tier
// (SE_OVERHAUL=1), from the files named overhaul_test.go.

// Overhaul skips t unless the overhaul tier runs (SE_OVERHAUL=1).
func Overhaul(t *testing.T) {
	t.Helper()
	if os.Getenv("SE_OVERHAUL") != "1" {
		t.Skip("a measurement of time, overhaul tier: set SE_OVERHAUL=1")
	}
}

// Repeats gives the number of turns of the benchmark: SE_OVERHAUL_REPEATS, else 5.
func Repeats() int {
	if n, err := strconv.Atoi(os.Getenv("SE_OVERHAUL_REPEATS")); err == nil && n > 0 {
		return n
	}
	return 5
}

// Reference runs the reference task once in dir: fixed CPU work and fixed small-file work. It is a tenth of the
// provisional reference task of the push-time spike (ch5/i2/spikes/push-time/reftask): 4,200 SHA-256 rounds of
// 64 KiB, and 200 writes and reads of 4 KiB.
func Reference(dir string) {
	referenceCPU()
	buf := make([]byte, 4096)
	for i := range 200 {
		p := filepath.Join(dir, fmt.Sprintf("f%03d", i%50))
		if err := os.WriteFile(p, buf, 0o644); err != nil {
			panic(err)
		}
		if _, err := os.ReadFile(p); err != nil {
			panic(err)
		}
	}
}

// referenceCPU is the CPU part of the reference task.
func referenceCPU() [32]byte {
	buf := make([]byte, 64<<10)
	sum := sha256.Sum256(buf)
	for range 4200 {
		copy(buf, sum[:])
		sum = sha256.Sum256(buf)
	}
	return sum
}

// referenceGo is the Go part of the reference operations of the factor: what SE's own code does most, JSON,
// maps and sorting, on 2,000 records.
func referenceGo() int {
	type rec struct {
		Path  string            `json:"path"`
		Links []string          `json:"links"`
		Field map[string]string `json:"fields"`
	}
	rs := make([]rec, 2000)
	for i := range rs {
		rs[i] = rec{Path: fmt.Sprintf("docs/R%d.md", i), Links: []string{fmt.Sprintf("R%d", (i+1)%2000)},
			Field: map[string]string{"id": strconv.Itoa(i), "title": "Requirement"}}
	}
	b, _ := json.Marshal(rs)
	var back []rec
	_ = json.Unmarshal(b, &back)
	by := map[string][]string{}
	for _, r := range back {
		for _, l := range r.Links {
			by[l] = append(by[l], r.Path)
		}
	}
	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return len(keys) + len(b)
}

// referenceText is the text part of the reference operations: lines split, matched and joined, as SE reads items.
func referenceText() int {
	re := regexp.MustCompile(`\[\[([A-Za-z0-9/.-]+)\]\]`)
	var b strings.Builder
	for i := range 3000 {
		fmt.Fprintf(&b, "Line %d of the item traces to [[R%d]] and [[docs/R%d.md]] with some prose.\n", i, i+1, i+2)
	}
	n := 0
	for _, l := range strings.Split(b.String(), "\n") {
		n += len(re.FindAllStringSubmatch(l, -1)) + len(strings.Fields(strings.ToLower(l)))
	}
	return n
}

// Operations are the reference operations of the conversion factor, by name: plain Go, the kind of work SE's own
// code does. They run in the process alone: the file part of the reference task is left out, since Callgrind does
// not count the kernel's work. So is the SHA-256 part: Go picks its SHA code by the CPU's features, and Valgrind's
// CPU has other features than the real one, so the count would not match the native time.
func Operations() map[string]func() {
	return map[string]func(){
		"go":   func() { referenceGo() },
		"text": func() { referenceText() },
	}
}

// Wall gives the median wall time of op over n runs, after one run that warms the caches.
func Wall(n int, op func()) time.Duration {
	op()
	ds := make([]time.Duration, n)
	for i := range ds {
		start := time.Now()
		op()
		ds[i] = time.Since(start)
	}
	slices.Sort(ds)
	return ds[n/2]
}

// Turns is the benchmark of one operation. It runs A, the operation, and B, the reference task, in turns on this
// machine, Repeats times; prepare sets up each turn of A untimed and gives the operation. It judges the median of
// the ratios A/B, times the time of the reference task on the reference machine (factor.json), against budget, and notes
// what is over it, as AtMost does. So
// a slower machine slows both and the judgement holds; it never uses a fixed limit alone.
func Turns(t *testing.T, label string, budget time.Duration, prepare func() (op func())) {
	t.Helper()
	Overhaul(t)
	f := ReadFactor()
	dir := t.TempDir()
	Reference(dir) // warm
	n := Repeats()
	ratios := make([]float64, n)
	var as, bs []time.Duration
	for i := range n {
		op := prepare()
		start := time.Now()
		op()
		a := time.Since(start)
		start = time.Now()
		Reference(dir)
		b := time.Since(start)
		as, bs = append(as, a), append(bs, b)
		ratios[i] = float64(a) / float64(b)
	}
	slices.Sort(ratios)
	ratio := ratios[n/2]
	scaled := time.Duration(ratio * f.ReferenceTaskMs * float64(time.Millisecond))
	t.Logf("%s: A %v, B (reference task) %v; median A/B %.4f; on the reference machine %v (budget %v, %d turns)",
		label, as, bs, ratio, scaled.Round(time.Microsecond), budget, n)
	if scaled > budget {
		t.Log(over(fmt.Sprintf("%v, at most %v (on the reference machine, median of %d turns)", scaled.Round(time.Microsecond), budget, n)))
	}
}

// Same is prepare for an operation that needs no new setup for each turn.
func Same(op func()) func() func() { return func() func() { return op } }
