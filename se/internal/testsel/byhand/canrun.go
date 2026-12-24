// Package byhand judges a test command that somebody types by hand (the sentinel rule tests.direct): whether se test can run these tests
// here, and which line of se test does the same.
package byhand

import (
	"fmt"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/errid"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/state"
	"se/internal/testsel"
)

// manualTest is the key of the level of the rule of a test command by hand. Its default, block, holds where se test can run the
// language. A project that sets it to block itself is strict: the rule holds there always.
func manualTest() string { return api.LevelKey(errid.TestsDirect.String()) }

// runners gives the language of each test command by hand that se test replaces.
func runners() map[string]string {
	return map[string]string{"go test": "go", "pytest": "python", "npx jest": "javascript"}
}

// ownRepo is the file of SE's own repository that holds the rule. Who works on the rule and on se test keeps both: SE's
// own repository is strict with no setting.
const ownRepo = "se/internal/sentinel/module.yaml"

// ByHand gives why the test command match passes by hand in this project now: se test cannot run the tests of its language. "" when
// it can, or when the project is strict or SE's own. A door that the gate refuses says nothing of the project, so the rule holds. It
// asks the tools, so it takes as long as they do to start; the sentinel asks it only for a test command by hand (tests.direct).
func ByHand(x sio.IO, match string) string {
	lang := runners()[match]
	if lang == "" {
		return ""
	}
	if v, _ := state.Read(x, state.Schema{manualTest(): "block"}, "").Get(manualTest()); v.Scope == "project" && v.Value == "block" {
		return ""
	}
	if _, err := x.Files.Read(ownRepo); err == nil {
		return ""
	}
	why := "the project has no " + lang + " test that se test sees"
	tree, err := checks.Tree(x.VCS)
	if err == nil && testsel.HasTestFile(x, tree, lang) {
		if err = starts(x, lang, tree); err == nil {
			return ""
		}
	}
	if err != nil {
		why, _, _ = strings.Cut(err.Error(), "; remedy: ")
	}
	if gate.Refused(err) {
		return ""
	}
	return "se test cannot run the " + lang + " tests here (" + why + ")"
}

// starts says why the test tool of the language does not start in the project with the files tree; nil when it does. No test runs.
func starts(x sio.IO, lang string, tree []string) error {
	switch lang {
	case "go":
		mods, err := testsel.GoModules(x, tree)
		for _, m := range mods {
			if err == nil {
				r, no := testsel.GoList(x, m)
				err = ended(r, no, "go list")
			}
		}
		return err
	case "python": // with --version twice pytest reads every option, starts no test and tells its plugins
		return testsel.PytestStopped(x.Programs.Run("pytest", []string{"--testmon", "--version", "--version"}, ""))
	}
	r, err := testsel.RunJest(x, "--version")
	return ended(r, err, "jest")
}

// ended is nil for a run that ended with 0, else its error or the first line it printed as an error of what.
func ended(r sio.Result, err error, what string) error {
	if err != nil || r.Exit == 0 {
		return err
	}
	line, _, _ := strings.Cut(strings.TrimSpace(r.Stderr), "\n")
	return fmt.Errorf("%s: %s", what, line)
}
