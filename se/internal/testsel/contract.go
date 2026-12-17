package testsel

import (
	"path"
	"slices"
	"strings"

	"se/internal/checks"
	sio "se/internal/io"
)

// The contract shortcut (F29, DEC-8g, CK3.1 S8, CK3.2): a user of a module of modules.yaml builds from the module's
// contract suite in place of its code while the suite holds. Then a change to the module that keeps the suite's
// result leaves its users closed.

// suiteOf gives the package of the module's suite file and its tests in that file, from the packages with tests
// (by import path) and their folders. ok is false when no package holds the suite.
func suiteOf(md checks.Module, tests map[string][]goTest, dirs map[string]string) (ip string, suite []goTest, ok bool) {
	for p, ts := range tests {
		if dirs[p] != path.Dir(md.Suite) {
			continue
		}
		for _, t := range ts {
			if t.file == md.Suite {
				suite = append(suite, t)
			}
		}
		if len(suite) > 0 {
			return p, suite, true
		}
	}
	return "", nil, false
}

// contractHeld says whether each test of the module's suite has a kept pass for its inputs now (C2, C5): inputsNow
// gives the inputs hash per test id of the suite. A suite with no test, or with one test that has no such pass (a
// fail, pending, none), does not hold.
func contractHeld(s selection, md checks.Module, inputsNow map[string]string) bool {
	if md.Suite == "" || len(inputsNow) == 0 {
		return false
	}
	for id, in := range inputsNow {
		if !strings.HasPrefix(id, md.Suite+"::") || !s.passed[Result{ID: id, Result: "pass", Inputs: in}] {
			return false
		}
	}
	return true
}

// keptContracts sets held for each module whose suite does not run in this call (no package of todo holds it) and
// holds by its kept results (C2). A suite's inputs can go through the contract of another module, so the rule
// repeats until nothing changes. The suite is never added to the ask (C3).
func keptContracts(x sio.IO, s selection, m string, modules []checks.Module, todo []goPkg,
	tests map[string][]goTest, dirs map[string]string, files map[string][]string, held map[string]bool) error {
	if len(s.passed) == 0 {
		return nil
	}
	for range len(modules) + 1 {
		changed := false
		for _, md := range modules {
			if held[md.Name] || md.Suite == "" || slices.ContainsFunc(todo, func(g goPkg) bool {
				return slices.ContainsFunc(g.tests, func(t goTest) bool { return t.file == md.Suite })
			}) {
				continue
			}
			ip, suite, ok := suiteOf(md, tests, dirs)
			if !ok {
				continue
			}
			sum, _, err := goInputs(x, m, dirs[ip], files[ip], modules, held)
			if err != nil {
				return err
			}
			now := map[string]string{}
			for _, t := range suite {
				now[t.file+"::"+t.name] = sum
			}
			if contractHeld(s, md, now) {
				held[md.Name], changed = true, true
			}
		}
		if !changed {
			return nil
		}
	}
	return nil
}

// throughContract says whether the file f, built by a package in the folder dir of the module own, counts as the
// suite of its module: the module is another one and its contract holds (held).
func throughContract(f, dir string, own checks.Module, modules []checks.Module, held map[string]bool) (string, bool) {
	md, ok := checks.ModuleOf(modules, f)
	if ok && md.Name != own.Name && held[md.Name] && !strings.HasPrefix(f, dir+"/") {
		return md.Suite, true
	}
	return "", false
}
