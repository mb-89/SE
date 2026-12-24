package testsel

import (
	"fmt"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/errid"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/state"
)

// manualTest is the key of the level of the rule of a test command by hand. Its default, block, holds where se test can run the
// language. A project that sets it to block itself is strict: the rule holds there always.
func manualTest() string { return api.LevelKey(errid.TestsDirect.String()) }

// runners gives the language of each test command by hand that se test replaces.
func runners() map[string]string {
	return map[string]string{"go test": "go", "pytest": "python", "npx jest": "javascript"}
}

// NoRunner says why se test cannot run the tests of a language in the project now, and what helps ("" for nothing).
type NoRunner struct {
	Why, Remedy string
	err         error
}

// ownRepo is the file of SE's own repository that holds the rule. Who works on the rule and on se test keeps both: SE's
// own repository is strict with no setting.
const ownRepo = "se/internal/sentinel/module.yaml"

// CanRun says whether se test can run the tests of the language in this project now: nil when it can, or when the project
// is strict or SE's own; else why not. It asks the tools, so it takes as long as they do to start; the sentinel asks it only for a test
// command by hand.
func CanRun(x doorset.IO, lang string) *NoRunner {
	if v, _ := state.Read(x, state.Schema{manualTest(): "block"}, "").Get(manualTest()); v.Scope == "project" && v.Value == "block" {
		return nil
	}
	if _, err := x.Files.Read(ownRepo); err == nil {
		return nil
	}
	tree, err := checks.Tree(x.VCS)
	if err != nil {
		return &NoRunner{Why: err.Error(), err: err}
	}
	if !slices.ContainsFunc(tree, func(p string) bool { return language(p) == lang && testFile(x, p) }) {
		return &NoRunner{Why: "the project has no " + lang + " test that se test sees"}
	}
	switch lang {
	case "go":
		var mods []string
		if mods, err = goModules(x, tree); err != nil {
			break
		}
		for _, m := range mods {
			if err = ran0(x, "go", inModule(m, goListArgs()), "go list"); err != nil {
				break
			}
		}
	case "python": // with --version twice pytest reads every option, starts no test and tells its plugins
		err = pytestStopped(ranWith(x, "pytest", "--testmon", "--version", "--version"))
	case "javascript":
		r, no := runJest(x, "--version")
		err = ended(r, no, "jest")
	}
	if err == nil {
		return nil
	}
	why, remedy, _ := strings.Cut(err.Error(), "; remedy: ")
	return &NoRunner{Why: why, Remedy: remedy, err: err}
}

// ByHand gives why the test command match passes by hand in this project now, or "": for the sentinel rule
// tests.direct. A door that the gate refuses says nothing of the project, so the rule holds.
func ByHand(x doorset.IO, match string) string {
	if lang := runners()[match]; lang != "" {
		if no := CanRun(x, lang); no != nil && !gate.Refused(no.err) {
			return "se test cannot run the " + lang + " tests here (" + no.Why + ")"
		}
	}
	return ""
}

// ranWith runs the program with the arguments.
func ranWith(x doorset.IO, name string, args ...string) (sio.Result, error) {
	return x.Programs.Run(name, args, "")
}

// ran0 runs the program and tells how it ended.
func ran0(x doorset.IO, name string, args []string, what string) error {
	r, err := ranWith(x, name, args...)
	return ended(r, err, what)
}

// ended is nil for a run that ended with 0, else its error or the first line it printed as an error of what.
func ended(r sio.Result, err error, what string) error {
	if err != nil || r.Exit == 0 {
		return err
	}
	line, _, _ := strings.Cut(strings.TrimSpace(r.Stderr), "\n")
	return fmt.Errorf("%s: %s", what, line)
}
