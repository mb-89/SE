package principles

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The fake repository: the contracts of the doors, one door that asks conditionally, and the file under test.
const contractsGo = `package io

type Files interface {
	Read(path string) ([]byte, error)
	Write(path string, data []byte) error
}

type VersionControl interface {
	Log(ref string) ([]string, error)
	Tag(name string) error
}

type Tracker interface {
	Get(id string) (string, error)
}

type HubPort interface {
	Write(name string, ms ...string) error
}

type IO struct {
	Files   Files
	VCS     VersionControl
	Tracker Tracker
	Port    HubPort
}
`

const forgeGo = `package forge

type Door struct{}

// Get sends If-None-Match.
func (Door) Get(id string) (string, error) { return id, nil }
`

const text5 = `# Principles

- **Many by default.** Build for many.
- **Batch by default.** Ask once.
- **Read once, share the answer.** Keep it.
- **Pure functions.** Only doors do I/O.
- **Locality.** Together.
- **Be kind.** Always.
`

// check measures the body as the file app/app.go of the fake repository and gives the tables by name.
func check(t *testing.T, body string, locality ...Row) map[string]Table {
	t.Helper()
	ts, broken := Check(Source{Principles: text5, Modules: map[string]string{"se": "se"}, Doors: []string{"se/io/forge"}, Locality: locality,
		Files: []File{{"se/io/io.go", []byte(contractsGo)}, {"se/io/forge/forge.go", []byte(forgeGo)},
			{"se/app/app.go", []byte("package app\n\nimport \"se/io\"\n\n" + body)}}})
	if len(broken) > 0 {
		t.Fatalf("broken: %v", broken)
	}
	out := map[string]Table{}
	for _, x := range ts {
		out[x.Name] = x
	}
	return out
}

// has says whether one row holds every word.
func has(x Table, words ...string) bool {
	for _, r := range x.Rows {
		all := true
		for _, w := range words {
			all = all && strings.Contains(r.Place+" "+r.Finding+" "+r.Reason, w)
		}
		if all {
			return true
		}
	}
	return false
}

// F22.g: a loop that calls an outside service once per item is reported, directly and through a helper; the reason
// the design wrote stands beside it.
func TestLoopOfOutsideCalls(t *testing.T) {
	b := check(t, `func Direct(x io.IO, refs []string) {
	for _, r := range refs {
		_, _ = x.VCS.Log(r)
	}
}

func one(x io.IO, r string) { _ = x.VCS.Tag(r) }

func Through(x io.IO, refs []string) {
	// unbatched: git tags one name per call
	for _, r := range refs {
		one(x, r)
	}
}

func Local(x io.IO, ps []string) {
	for _, p := range ps {
		_, _ = x.Files.Read(p)
	}
}

func Outside(x io.IO) {
	all, _ := x.VCS.Log("HEAD")
	for range all {
	}
}
`)["Batch by default"]
	if !has(b, "se/app/app.go:6", "`Direct` calls VersionControl.Log once per item") {
		t.Errorf("the direct loop: %+v", b.Rows)
	}
	if !has(b, "`Through` calls `one` once per item", "VersionControl.Tag", "git tags one name per call") {
		t.Errorf("the loop through a helper, with its reason: %+v", b.Rows)
	}
	if len(b.Rows) != 2 || b.Open() != 1 {
		t.Errorf("a local read in a loop, or a call before the loop, is reported: %+v", b.Rows)
	}
}

// F22.g: a batch that the door offers is named.
func TestBatchOnOffer(t *testing.T) {
	b := check(t, `func Send(p io.HubPort, ms []string) {
	for _, m := range ms {
		_ = p.Write("a/b", m)
	}
}
`)["Batch by default"]
	if !has(b, "HubPort.Write once per item", "Write takes many") {
		t.Errorf("%+v", b.Rows)
	}
}

// F22.g: the same read twice in one function, or on each pass of a loop, is reported; a conditional door is not.
func TestRepeatedRead(t *testing.T) {
	r := check(t, `func Twice(x io.IO) {
	_, _ = x.VCS.Log("HEAD")
	_, _ = x.VCS.Log("HEAD")
}

func Passes(x io.IO, ps []string) {
	for range ps {
		_, _ = x.VCS.Log("main")
	}
}

func Asks(x io.IO) {
	_, _ = x.Tracker.Get("1")
	_, _ = x.Tracker.Get("1")
}

func Or(x io.IO, n int) {
	if n > 1 {
		_, _ = x.VCS.Log("HEAD")
	} else {
		_, _ = x.VCS.Log("HEAD")
	}
}

func Changed(x io.IO) {
	_, _ = x.Files.Read("a")
	_ = x.Files.Write("a", nil)
	_, _ = x.Files.Read("a")
}
`)["Read once, share the answer"]
	if !has(r, "`Twice` reads", `Log("HEAD")`, "twice") || !has(r, "`Passes`", "each pass of a loop") {
		t.Errorf("%+v", r.Rows)
	}
	if len(r.Rows) != 2 {
		t.Errorf("a conditional read, a read in the other branch or a read after a write is reported: %+v", r.Rows)
	}
}

// F22.g: one read that two callees of a function make apart is reported at that function, and not at its callers.
func TestFetchedApart(t *testing.T) {
	r := check(t, `const p = "a.md"

func a(x io.IO) { _, _ = x.Files.Read(p) }
func b(x io.IO) { _, _ = x.Files.Read(p) }

func Run(x io.IO) {
	a(x)
	b(x)
}

func Main(x io.IO) { Run(x) }

func Either(x io.IO, n int) {
	switch n {
	case 1:
		a(x)
	case 2:
		b(x)
	}
}
`)["Read once, share the answer"]
	if !has(r, "in `Run`, `Files.Read(p)` is fetched apart by a, b") || len(r.Rows) != 1 {
		t.Errorf("%+v", r.Rows)
	}
}

// F22.g: a function outside a door that branches and writes is reported with its lines and its share; a door's
// function, a pure one and one with only error checks are not.
func TestComputeAndIO(t *testing.T) {
	p := check(t, `func Mixed(x io.IO, n int) {
	if n > 1 {
		_ = x.Files.Write("a", nil)
	}
}

func Only(x io.IO) error {
	b, err := x.Files.Read("a")
	if err != nil {
		return err
	}
	return x.Files.Write("b", b)
}

func Sum(n int) int {
	for range 3 {
		n++
	}
	return n
}
`)["Pure functions"]
	if !has(p, "se/app/app.go:5", "`Mixed` (5 lines) computes and calls Files.Write") || len(p.Rows) != 1 {
		t.Errorf("%+v", p.Rows)
	}
	if p.Share != "5 of 18 lines (27 %) of the code outside doors are in such functions." {
		t.Errorf("the share: %q", p.Share)
	}
}

// F22.g: a fixed count of one is reported, with the reason where the design wrote one.
func TestFixedOne(t *testing.T) {
	m := check(t, `const maxWorkers = 1

// one: the hub is one per machine
const hubLimit = 1

const version = 1
`)["Many by default"]
	if !has(m, "maxWorkers = 1") || !has(m, "hubLimit = 1", "the hub is one per machine") || len(m.Rows) != 2 || m.Open() != 1 {
		t.Errorf("%+v", m.Rows)
	}
}

// F22.g: one table per principle of PRINCIPLES.md, in its order; a principle with no measure says so; the rows of
// Locality are those of LN2.8.
func TestTablePerPrinciple(t *testing.T) {
	ts, _ := Check(Source{Principles: text5, Locality: []Row{{Place: "a.go", Finding: "central"}}})
	var names []string
	for _, x := range ts {
		names = append(names, x.Name)
	}
	if got := strings.Join(names, "|"); got != "Many by default|Batch by default|Read once, share the answer|Pure functions|Locality|Be kind" {
		t.Fatalf("the tables: %s", got)
	}
	if ts[5].Unchecked != "no measurement for this principle" || len(ts[4].Rows) != 1 || !strings.Contains(ts[1].Unchecked, "no doors") {
		t.Errorf("%+v", ts)
	}
	if ts, _ := Check(Source{}); ts != nil {
		t.Errorf("no PRINCIPLES.md: %+v; want no table", ts)
	}
}

// A call on a value whose type the syntax does not show is counted, not reported.
func TestUnresolvedReceiver(t *testing.T) {
	b := check(t, `func Hidden(xs []io.IO) {
	for _, x := range xs {
		_, _ = x.VCS.Log("HEAD")
	}
}
`)["Batch by default"]
	if len(b.Rows) != 0 || !strings.HasPrefix(b.Unchecked, "1 calls whose receiver type") {
		t.Errorf("%+v", b)
	}
}

// A file that does not parse is named, and the others are still measured.
func TestBrokenFileIsNamed(t *testing.T) {
	ts, broken := Check(Source{Principles: text5, Files: []File{{"a.go", []byte("package")}, {"b.go", []byte("package b\n\nconst maxRuns = 1\n")}}})
	if len(broken) != 1 || broken[0] != "a.go" || !has(ts[0], "maxRuns") {
		t.Errorf("broken %v, tables %+v", broken, ts)
	}
}

// The principles that hold in a project with none of its own are those of SE that have a measure, by the names of PRINCIPLES.md.
func TestOwnPrinciplesAreMeasured(t *testing.T) {
	b, err := os.ReadFile("../../../../PRINCIPLES.md")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, n := range Names(string(b)) {
		if measures()[strings.ToLower(n)] != nil {
			want = append(want, n)
		}
	}
	if got := Names(Own); !slices.Equal(got, want) || len(got) != len(measures()) {
		t.Errorf("Own has %q; PRINCIPLES.md has %q with a measure", got, want)
	}
}
