package testsel

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// Ask is what the caller asks for (CK3.1 S9): every test (All), or the named ones. A name is a test id
// ("<file>::<Test>"), a test file, or a folder: its tests and the tests below it. An ask with no names is all. Of
// All, only the tests that the change touches run, and of a folder too: a folder can hold every test. A test that is named
// by its id or its file runs, changed or not (Exact). Every test runs only in the release suite (All in testsel.go).
type Ask struct {
	All   bool
	Names []string
	// Here: a folder stands for the test files in it too, but not below it, as if each was named. --update asks so: a
	// golden file can come from files that no test builds from, so no change touches its test.
	Here bool
	// Outside: go is asked also when each changed file lies outside its module, for a test can read a file there. Else a
	// change of such a file touches no Go test.
	Outside bool
	// Anew: a test runs also when it passed before on the same inputs.
	Anew bool
}

// AskAll is the ask for every test: only the touched ones run.
func AskAll() Ask { return Ask{All: true} }

// Wants says whether the ask names the test id.
func (a Ask) Wants(id string) bool {
	if a.All || len(a.Names) == 0 {
		return true
	}
	file, _, _ := strings.Cut(id, "::")
	for _, n := range a.Names {
		if n == id {
			return true
		}
		if strings.Contains(n, "::") {
			continue
		}
		n = path.Clean(n)
		if n == "." || n == file || strings.HasPrefix(file, n+"/") {
			return true
		}
	}
	return false
}

// Exact says whether the ask names the test id by itself or by its file, and not only by a folder above it.
func (a Ask) Exact(id string) bool {
	file, _, _ := strings.Cut(id, "::")
	return slices.ContainsFunc(a.Names, func(n string) bool {
		n = path.Clean(n)
		return n == path.Clean(id) || n == file || a.Here && n == path.Dir(file)
	})
}

// String names the ask for the head line of se test: "all", or the names.
func (a Ask) String() string {
	if a.All || len(a.Names) == 0 {
		return "all"
	}
	return strings.Join(a.Names, " ")
}

// The reasons a known test did not run (CK3.1 S10), in the order se test lists them.
const (
	ReasonNotAsked   = "not asked"
	ReasonNotTouched = "not touched by the change"
	ReasonSuiteOnly  = "suite-only: it runs in the release suite"
	ReasonPassed     = "passed before on the same files"
	ReasonContract   = "stopped at a passing contract"
)

// reasons are the reasons in the order se test lists them.
func reasons() []string {
	return []string{ReasonNotTouched, ReasonNotAsked, ReasonSuiteOnly, ReasonPassed, ReasonContract}
}

// Choice is the selection of one run: the tests that run, and per test that does not, its reason.
type Choice struct {
	Run  []string
	Left map[string]string
}

// Choose is the selection rule (CK3.1 S9, S10): a known test runs when the ask names it AND it is touched,
// and the tool's filter keeps it. filter gives the reason that takes a test out, or ""; nil keeps every test. A
// test that is neither asked nor touched is "not asked".
func Choose(ask Ask, known []string, touched func(id string) bool, filter func(id string) string) Choice {
	c := Choice{Left: map[string]string{}}
	for _, id := range known {
		switch {
		case !ask.Wants(id):
			c.Left[id] = ReasonNotAsked
		case !touched(id):
			c.Left[id] = ReasonNotTouched
		case filter != nil && filter(id) != "":
			c.Left[id] = filter(id)
		default:
			c.Run = append(c.Run, id)
		}
	}
	return c
}

// SelectAsk is Select for the tests of the ask, then the tool's filter. But for a test named by its id or file, a test
// that passed before on the same inputs does not run (S4); nor does a user of a module whose contract suite passes (S8), with a pass of
// its own or none (F29.c).
func SelectAsk(x sio.IO, ask Ask, base string, changed []string, tree string) (Outcome, error) {
	return selectTests(x, ask, base, changed, nil, nil, tree, nil)
}

// leftLines gives one line per reason with the count of the tests it left out: "2 not run: not touched by the
// change".
func leftLines(left map[string]string) []string {
	var out []string
	for _, r := range reasons() {
		n := 0
		for _, v := range left {
			if v == r {
				n++
			}
		}
		if n > 0 {
			out = append(out, fmt.Sprintf("%d not run: %s", n, r))
		}
	}
	return out
}

// ViaHub gives the programs door with Run and Sealed sent as programs/run on the port (CK3.1 S2); the other
// methods stay the door's. programs/run carries no stdin, no exit code and no sealing: the answer's text is the
// output, the exit is 0, and a sealed run is a plain run (findings for PR1).
func ViaHub(door sio.Programs, port sio.HubPort) sio.Programs { return hubPrograms{door, port} }

// runName is the request of the Programs element (programs.Name; package programs imports testsel in its tests).
const runName = "programs/run"

type hubPrograms struct {
	sio.Programs
	port sio.HubPort
}

func (h hubPrograms) Run(name string, args []string, stdin string) (sio.Result, error) {
	if stdin != "" {
		return sio.Result{}, errors.New("programs/run carries no input for " + name)
	}
	list := make([]any, len(args))
	for i, a := range args {
		list[i] = a
	}
	ms, err := h.port.Call(runName, &msg.Request{Kind: runName, Actor: "agent",
		Args: map[string]any{"program": name, "args": list}})
	if err != nil {
		return sio.Result{}, err
	}
	var out strings.Builder
	for _, m := range ms {
		if a, ok := m.(*msg.Answer); ok {
			out.WriteString(a.Text)
		}
	}
	return sio.Result{Stdout: out.String()}, nil
}

func (h hubPrograms) Sealed(name string, args []string, stdin string) (sio.Result, error) {
	return h.Run(name, args, stdin)
}
