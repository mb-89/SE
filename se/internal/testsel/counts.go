package testsel

import (
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/checks/trace"
	"se/internal/cli"
	sio "se/internal/io"
)

// countsFile holds the counts of the last `se test --counts` that said something of the change.
const countsFile = resultsDir + "counts.txt"

// counts is what a merge asks of a test run: the tests that ran, each one passed or failed, and the chosen ones that gave
// no result. Why stands where none ran and none had to.
type counts struct {
	Ran    int    `json:"ran"`
	Passed int    `json:"passed"`
	Failed int    `json:"failed"`
	NotRun int    `json:"not_run"`
	Why    string `json:"why,omitempty"`
}

// machine is the sign that the machine stopped a run, and not the code: a killed program, a full disk, no memory.
var machine = regexp.MustCompile(`(?m)^\s*(?:FAIL\s.*)?signal: (?:killed|terminated)|no space left on device|cannot allocate memory|fatal error: (?:runtime: )?(?:out of memory|cannot allocate)`)

// codePlace is the sign that go tells a fault of the code: a place in it, or its module file.
var codePlace = regexp.MustCompile(`\.go:\d+|go\.(?:mod|sum)\b|import cycle|is not in std`)

// noBuild says whether go says in the text that the code does not build.
func noBuild(text string) bool { return codePlace.MatchString(text) && !machine.MatchString(text) }

// counts gives the counts of the run; code are the changed files whose code changed. Where the run does not say whether the
// change is good, unknown says why: a chosen test that nobody ran must not look like a pass, nor a fault of the machine like
// one of the change. A test that failed says enough, whatever else did not run.
func (o Outcome) counts(x sio.IO, changed, code []string) (c counts, unknown string) {
	c.Passed = o.Passed
	stopped := 0 // failed, because the machine stopped it
	for _, t := range o.Tests {
		if t.Result == "fail" && machine.MatchString(t.out) {
			stopped++
		}
	}
	c.Failed = o.Failed - stopped
	for _, s := range o.failed {
		if s.broken { // go cannot read the module, or SE of this commit cannot choose its tests: one failed, for no other one ran
			c.Failed++
		} else if unknown == "" {
			unknown = s.lang + " tests did not run: " + s.cause + "; " + s.remedy
		}
	}
	for _, l := range o.none {
		if unknown == "" && o.files(x, changed, l) {
			unknown = noRunnerFor + l
		}
	}
	unread := slices.DeleteFunc(slices.Clone(changed), func(p string) bool { return !ofTests(p) || slices.Contains(o.met, p) })
	c.Ran, c.NotRun = c.Passed+c.Failed, o.Selected-o.Passed-o.Failed+stopped
	switch {
	case c.Failed > 0:
		return c, ""
	case unknown != "":
		return c, unknown
	case len(o.OverTime) > 0:
		return c, o.OverTime[0]
	case stopped > 0:
		return c, "the machine stopped a test (killed, no memory or a full disk)"
	case len(unread) > 0: // also beside tests that passed: they say nothing of it
		return c, "a file of the tests changed, and no test says that it reads it: " + strings.Join(unread, ", ") +
			"; write // se: reads <path> into the test file that does"
	case c.Ran > 0:
		return c, ""
	case o.Selected > 0:
		return c, "no chosen test gave a result: " + strings.Join(changed, ", ")
	case slices.Contains(o.reasons(), ReasonSuiteOnly):
		return c, "only tests of the release suite read the changed files: " + strings.Join(changed, ", ")
	case len(changed) == 0:
		return c, "no file changed"
	case len(code) > 0:
		return c, "code changed, and no test was chosen for it, nor has its folder one: " + strings.Join(code, ", ") + "; write a test for it"
	case slices.ContainsFunc(changed, func(p string) bool { return isProgram(p) && !strings.HasPrefix(p, ".flow/") }):
		c.Why = "only comments or spaces of the code changed"
	default:
		c.Why = "SE finds no test that reads the changed files"
	}
	return c, ""
}

// testFolder is a folder that holds tests or their data.
var testFolder = regexp.MustCompile(`(^|/)(tests?|testdata|__tests__)/`)

// ofTests says whether the file p is data of tests, such as a table of cases: not a program, and not a text for people.
func ofTests(p string) bool {
	return testFolder.MatchString(p) && !isProgram(p) && !slices.Contains([]string{".md", ".txt"}, path.Ext(p))
}

// codeOf gives the changed files whose code differs from the commit base: not one of Go where only comments or spaces do, nor a copy
// of the flow tool.
func codeOf(x sio.IO, base string, changed []string) []string {
	var out []string
	for _, p := range changed {
		if !isProgram(p) || strings.HasPrefix(p, ".flow/") { // the flow tool has its own tests, in its own repository
			continue
		}
		if path.Ext(p) == ".go" {
			old, no := x.VCS.Show(base, p)
			now, bad := x.Files.Read(p)
			if no == nil && bad == nil && sameCode(old, now) {
				continue
			}
		}
		out = append(out, p)
	}
	return out
}

// beside gives the test files in the folders of the files: for code that no test was chosen for, the tests of its package
// are the nearest ones.
func beside(x sio.IO, files []string) []string {
	var out []string
	for _, p := range files {
		names, _ := x.Files.List(path.Dir(p))
		for _, n := range names {
			f := path.Join(path.Dir(p), n)
			if (path.Ext(f) != ".go" || strings.HasSuffix(f, "_test.go")) && testFile(x, f) && !slices.Contains(out, f) {
				out = append(out, f)
			}
		}
	}
	return out
}

// isProgram says whether the file p is code, that of a script, a page or a schema too.
func isProgram(p string) bool {
	return language(p) != "" || trace.IsCode(p) || slices.Contains([]string{".cmd", ".bat", ".cjs", ".mjs", ".html", ".cue"}, path.Ext(p))
}

// keepCounts writes the counts of the run to countsFile. Where nobody knows whether the change passes, it does not end with
// 0; then it writes the reason, but only with no test that ran: such numbers would read as a red.
func keepCounts(x sio.IO, a cli.Answer, o Outcome, changed, code []string) (cli.Answer, error) {
	c, unknown := o.counts(x, changed, code)
	switch {
	case unknown != "":
		if a.Exit == 0 {
			a.Exit = exitNotRun
		}
		a = a.Warn("nobody knows whether the change passes: "+unknown, "run the tests that it needs")
		if c.Ran > 0 {
			return a, nil
		}
		c.Why = unknown
	case c.Failed > 0:
		a.Exit = exitFailed
	default:
		a.Exit = 0 // the counts tell what tests.exit would
	}
	b, err := json.Marshal(c)
	if err != nil {
		return a, err
	}
	return a, x.Files.Write(countsFile, append(b, '\n'), owner)
}
