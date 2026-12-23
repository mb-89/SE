package tests

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// A suite run ({"suite": "files", "test": "write then read"}) runs one case of an I/O module's contract suite
// (C9, E10): against the fake in memory, against the real module in real mode (SE_REAL=1). The suites live with the
// modules (se/internal/io/<module>/contract_test.go); a table case names the suite case that checks its contract
// line, so the claim check sees it. "test" is the name of a case of the shared suite (run as TestFake/<name> in
// memory and TestReal/<name> in real mode), or a test function or one of its cases ("TestFakeNotTaught",
// "TestFakeTold/windows: ...") that runs the same in both modes.
//
// The answer: exit 0 when the suite case passed, 1 when it failed or does not exist; exit 3 with "se: not
// implemented" when it failed or skipped because the module (or the operation) is a stand-in (7.4). A suite case
// of a stand-in skips with "not implemented", so go test ./... stays green before the build.

// suiteDirs maps a module of C29's shell block lists (checks/<module>.toml) to its package.
var suiteDirs = map[string]string{
	"files": "files", "git": "git", "programs": "programs", "harness": "harness", "clock": "clock", "os": "osdoor",
	"cli": "../cli", // the answer form of C43 (its stand-in answer), not an I/O module
	// the rules on SE's own code, which no command runs: the import check and the contract cases (IT29, IT28)
	"boundary": "../checks/boundary", "contracts": "../../tests/contracts",
	"forms": "../pages/forms", // a form filled in a real browser and read back (IT24)
}

type suiteCase struct {
	action string // pass, fail, skip
	output strings.Builder
}

var (
	suiteMu   sync.Mutex
	suiteRuns = map[string]map[string]*suiteCase{} // module -> test name -> result
)

// suiteResults runs the module's contract suite once per test process and keeps the result of each test.
func suiteResults(module string, real bool) (map[string]*suiteCase, error) {
	suiteMu.Lock()
	defer suiteMu.Unlock()
	if r, ok := suiteRuns[module]; ok {
		return r, nil
	}
	dir, ok := suiteDirs[module]
	if !ok {
		return nil, fmt.Errorf("no contract suite for module %q", module)
	}
	cmd := exec.Command("go", "test", "-json", "./internal/io/"+dir)
	cmd.Dir = ".." // the module root, se/
	cmd.Env = append(os.Environ(), "SE_REAL=0")
	if real {
		cmd.Env = append(os.Environ(), "SE_REAL=1")
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	_ = cmd.Run() // a failed case is a result, not an error
	res := map[string]*suiteCase{}
	sc := bufio.NewScanner(&out)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var e struct{ Action, Test, Output string }
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Test == "" {
			continue
		}
		c := res[e.Test]
		if c == nil {
			c = &suiteCase{}
			res[e.Test] = c
		}
		switch e.Action {
		case "pass", "fail", "skip":
			c.action = e.Action
		case "output":
			c.output.WriteString(e.Output)
		}
	}
	if len(res) == 0 {
		return nil, fmt.Errorf("the contract suite of %s did not run: %s", module, strings.TrimSpace(errb.String()+out.String()))
	}
	suiteRuns[module] = res
	return res, nil
}

// suiteName is the name go test gives a case: blanks become underscores.
func suiteName(s string) string { return strings.ReplaceAll(s, " ", "_") }

// runSuite gives the answer of one case of a module's contract suite.
func runSuite(module, test string, real bool) result {
	res, err := suiteResults(module, real)
	if err != nil {
		return result{Exit: 1, Stderr: err.Error()}
	}
	name := suiteName(test)
	switch {
	case test == "all": // every case of the shared suite: TestFake in memory, TestReal in real mode (E10.b1)
		name = map[bool]string{false: "TestFake", true: "TestReal"}[real]
	case !strings.HasPrefix(test, "Test"):
		name = map[bool]string{false: "TestFake/", true: "TestReal/"}[real] + name
	}
	c, ok := res[name]
	if !ok {
		return result{Exit: 1, Stderr: fmt.Sprintf("the contract suite of %s has no case %q", module, name)}
	}
	out := c.output.String()
	for n, sub := range res { // a test that passes while a case below it is a stand-in is not built yet
		if strings.HasPrefix(n, name+"/") && sub.action == "skip" && strings.Contains(sub.output.String(), "not implemented") {
			out += sub.output.String()
			c = &suiteCase{action: "skip"}
		}
	}
	switch {
	case c.action == "pass":
		return result{Exit: 0, Stdout: out}
	case c.action != "pass" && strings.Contains(out, "not implemented"):
		return result{Exit: 3, Stdout: out, Stderr: "se: not implemented: suite " + module + ": " + test}
	case c.action == "skip":
		return result{Exit: 1, Stdout: out, Stderr: "skipped: " + name}
	}
	return result{Exit: 1, Stdout: out, Stderr: "failed: " + name}
}
