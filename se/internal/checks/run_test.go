package checks

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"se/internal/checks/store"
	"se/internal/checks/trace"
	sio "se/internal/io"
)

// countingFiles counts the reads of each path through the files port.
type countingFiles struct {
	sio.Files
	mu     sync.Mutex
	reads  map[string]int
	broken string // the file that cannot be read, "" for none
	// updates counts the writes of the findings set: each takes the lock of the set once (change)
	updates atomic.Int32
}

func (c *countingFiles) Update(p, by string, fn func([]byte) ([]byte, error)) error {
	if p == store.LockOf(store.FindingsName) {
		c.updates.Add(1)
	}
	return c.Files.Update(p, by, fn)
}

func (c *countingFiles) Read(p string) ([]byte, error) {
	c.mu.Lock()
	c.reads[p]++
	c.mu.Unlock()
	if p == c.broken {
		return nil, errors.New("access denied")
	}
	return c.Files.Read(p)
}

// countingVCS counts the reads of the committed tree (Files).
type countingVCS struct {
	sio.VersionControl
	trees int
}

func (c *countingVCS) Files(rev string) ([]string, error) {
	c.trees++
	return c.VersionControl.Files(rev)
}

// sample gives an SE project of n items, n/2 code files and a contracts file, with the counting doors, and its paths.
func sample(t *testing.T, n int) (sio.IO, *countingFiles, *countingVCS, []string) {
	t.Helper()
	fs := map[string]string{"contracts.json": `{"contracts": {"C1": {"uses": ["a"], "errors": []}}}`}
	for i := range n {
		fs[fmt.Sprintf("reqs/R%d.md", i)] = fmt.Sprintf("---\nid: R%d\nkind: element\ntraces: [R%d]\n---\n", i, (i+1)%n)
	}
	for i := range n / 2 {
		fs[fmt.Sprintf("src/f%d.go", i)] = fmt.Sprintf("// traces: R%d\n// serves: C1.u1\npackage src\n", i)
	}
	x := ruleWorld(t, fs)
	cf := &countingFiles{Files: x.Files, reads: map[string]int{}}
	cv := &countingVCS{VersionControl: x.VCS}
	x.Files, x.VCS = cf, cv
	ps := slices.Sorted(func(yield func(string) bool) {
		for p := range fs {
			if !yield(p) {
				return
			}
		}
	})
	return x, cf, cv, ps
}

// CK1.6 T1 (card): a run over the whole project reads the tree once and each Markdown and code file once.
func TestTreeReadOnce(t *testing.T) {
	x, cf, cv, ps := sample(t, 20)
	if _, err := Paths(x, "", ps); err != nil {
		t.Fatal(err)
	}
	if cv.trees != 1 {
		t.Errorf("the tree was read %d times; want once per run", cv.trees)
	}
	for _, p := range ps {
		if (strings.HasSuffix(p, ".md") || strings.HasSuffix(p, ".go")) && cf.reads[p] != 1 {
			t.Errorf("%s was read %d times; want once", p, cf.reads[p])
		}
	}
}

// A check of one file reads that file and never the project: the item index says what the project holds.
func TestOneFileCostsThatFile(t *testing.T) {
	x, cf, cv, _ := sample(t, 200)
	for _, p := range []string{"reqs/R7.md", "src/f7.go"} {
		cf.reads = map[string]int{}
		if got := rulesOf(t, x, p); got != "" {
			t.Errorf("%s: %s", p, got)
		}
		for q := range cf.reads {
			if q != p && (strings.HasSuffix(q, ".md") || strings.HasSuffix(q, ".go")) {
				t.Errorf("the check of %s read %s", p, q)
			}
		}
		if cv.trees != 0 {
			t.Errorf("the check of %s listed the committed tree %d times", p, cv.trees)
		}
	}
}

// With no item index, the rules that ask it did not check: the run says so once, and gives no false finding.
func TestNoIndexIsTold(t *testing.T) {
	x, _, _, _ := sample(t, 4)
	x.Hub = kvHub(t) // a hub on which no part answers items/ids
	res, err := Paths(x, "", []string{"reqs/R1.md", "reqs/R2.md"})
	if err != nil || len(res.Found) != 0 {
		t.Fatalf("a run with no index: %v, %v; want no finding", res.Found, err)
	}
	if len(res.Missed) != 1 || !slices.Equal(res.Missed[0].Rules, []string{"chk-028", "chk-025"}) || res.Missed[0].Remedy == "" {
		t.Errorf("missed: %+v; want chk-028 and chk-025 not checked, with a remedy", res.Missed)
	}
}

// CK1.6 T2 (card): the findings are the ones of the file-by-file runs, as a set.
func TestFindingsUnchanged(t *testing.T) {
	x, _, _, ps := sample(t, 20)
	res, err := Paths(x, "", ps)
	if err != nil {
		t.Fatal(err)
	}
	var one []store.Finding
	for _, p := range ps {
		run, err := Paths(x, "", []string{p})
		if err != nil {
			t.Fatal(err)
		}
		one = append(one, run.Found...)
	}
	key := func(fs []store.Finding) []string {
		var out []string
		for _, f := range fs {
			out = append(out, f.Rule+" "+f.Path+" "+f.Cause)
		}
		slices.Sort(out)
		return out
	}
	if !slices.Equal(key(res.Found), key(one)) {
		t.Errorf("one run gave %v; the file-by-file runs gave %v", key(res.Found), key(one))
	}
}

// CK1.6 T3: the reads of a run grow with the project, not with its square: 500 items cost at most 12 times 50.
func TestCheckCostLinear(t *testing.T) {
	reads := func(n int) int {
		x, cf, _, ps := sample(t, n)
		if _, err := Paths(x, "", ps); err != nil {
			t.Fatal(err)
		}
		sum := 0
		for _, r := range cf.reads {
			sum += r
		}
		return sum
	}
	small, large := reads(50), reads(500)
	t.Logf("reads: %d for 50 items, %d for 500", small, large)
	if large > 12*small {
		t.Errorf("reads: %d for 50 items, %d for 500; want at most 12 times", small, large)
	}
}

// CK1.6 T4: two runs at once, on two projects, each get their own findings.
func TestTwoRunsDoNotShare(t *testing.T) {
	a := ruleWorld(t, map[string]string{"reqs/A.md": "---\nid: A\nkind: requirement\ntraces: [B]\n---\n"})
	b := ruleWorld(t, map[string]string{"reqs/A.md": "---\nid: A\nkind: requirement\ntraces: [B]\n---\n",
		"reqs/B.md": "---\nid: B\nkind: story\ntraces: []\n---\n"})
	var wg sync.WaitGroup
	got := make([]string, 2)
	for i, x := range []sio.IO{a, b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = rulesOf(t, x, "reqs/A.md")
		}()
	}
	wg.Wait()
	if got[0] != "chk-028:A traces to nothing (no item B)" || got[1] != "" {
		t.Errorf("runs gave %q and %q; want the missing B in the first only", got[0], got[1])
	}
}

// countingLock counts the writes of the findings set: each takes the set's lock once (change).
type countingLock struct {
	sio.Files
	updates int
}

func (c *countingLock) Update(p, by string, fn func([]byte) ([]byte, error)) error {
	if p == store.LockOf(store.FindingsName) {
		c.updates++
	}
	return c.Files.Update(p, by, fn)
}

// CK1.6 T5 (found on the live path): a run keeps its findings with one write of the set, not one per file, and the
// set holds what the file-by-file keeps gave.
func TestOneFindingsWritePerRun(t *testing.T) {
	x, _, _, ps := sample(t, 20)
	x.Hub = kvHub(t)
	cl := &countingLock{Files: x.Files}
	x.Files = cl
	res, err := Paths(x, "", ps)
	if err != nil {
		t.Fatal(err)
	}
	if cl.updates != 1 {
		t.Errorf("the findings set was written %d times; want once per run", cl.updates)
	}
	o, err := store.Open(x)
	if err != nil || len(o.Findings) != len(res.Found) {
		t.Errorf("open findings %d (%v); want the %d the run found", len(o.Findings), err, len(res.Found))
	}
}

// A serves line counts in any letter case, for the uses that a contract owes as for the trace of the file.
func TestServedByAnyLetterCase(t *testing.T) {
	for _, b := range []string{"// Serves: C1.u1\n", "// serves: C1.u1\n", "# SERVES: C1.u1\n"} {
		if got := trace.Named([]byte(b)); !slices.Equal(got, []string{"C1.u1"}) {
			t.Errorf("%q serves %v; want C1.u1", b, got)
		}
	}
}

// shut is a files port in which one file is there and does not read.
type shut struct {
	sio.Files
	p string
}

func (s shut) Read(p string) ([]byte, error) {
	if p == s.p {
		return nil, errors.New("no permission")
	}
	return s.Files.Read(p)
}

// A file that does not read can hold what the trace needs: a trace without it would say that nothing changed.
func TestNoTraceWithoutAFileThatDoesNotRead(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/F1.md": "---\nid: F1\nkind: requirement\n---\n\nIt works.\n"})
	x.Files = shut{x.Files, "docs/F1.md"}
	r := newRun(x)
	if r.Graph(); r.Broken == nil {
		t.Error("the trace leaves the file out and says nothing")
	}
}

// A process model that does not load is a finding at its file and line. The rules that do not need it check all the same, and those
// that do say that they did not.
func TestABrokenProcessModelStopsNoOtherRule(t *testing.T) {
	x := ruleWorld(t, map[string]string{"process/steps.cue": "package model\n\nuses: {\n\ts1: #Step & {owns: 3}\n}\n",
		"docs/a.md": "# A\n\nSee [the plan](missing.md).\n"})
	a := Check(x, []string{"--all"})
	for _, want := range []string{"process/steps.cue:4: prc-002 ", "docs/a.md:3: chk-030"} {
		if !strings.Contains(a.Result, want) {
			t.Errorf("%q is not in it:\n%+v", want, a)
		}
	}
	if !strings.Contains(fmt.Sprint(a.Warnings), "not checked: a process model that loads (process/steps.cue: line 4: ") {
		t.Errorf("the rules on the steps say nothing: %+v", a.Warnings)
	}
}
