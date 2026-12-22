package testsel

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/state"
)

// manualTest is the setting of a test command by hand. Its default, refuse, holds where se test can run the language.
// A project that sets it to refuse itself is strict: the refusal holds there always.
const manualTest = "step.test.manual"

// ownRepo is the file of SE's own repository that holds the rule. Who works on the rule and on se test keeps both: SE's
// own repository is strict with no setting.
const ownRepo = "se/internal/checks/module.yaml"

// CanRun says whether se test can run the tests of the language in this project now: nil when it can, or when the project
// is strict or SE's own; else why not. It asks the tools, so it takes as long as they do to start; the guard asks it only for a test
// command by hand.
func CanRun(x sio.IO, lang string) *checks.NoRunner {
	if v, _ := state.Read(x, state.Schema{manualTest: "refuse"}, "").Get(manualTest); v.Scope == "project" && v.Value == "refuse" {
		return nil
	}
	if _, err := x.Files.Read(ownRepo); err == nil {
		return nil
	}
	tree, err := checks.Tree(x.VCS)
	if err != nil {
		return &checks.NoRunner{Why: err.Error()}
	}
	if !slices.ContainsFunc(tree, func(p string) bool { return language(p) == lang && testFile(x, p) }) {
		return &checks.NoRunner{Why: "the project has no " + lang + " test that se test sees"}
	}
	switch lang {
	case "go":
		for _, m := range goModules(x, tree) {
			if err = ran0(x, "go", inModule(m, goListArgs()), "go list"); err != nil {
				break
			}
		}
	case "python": // with --version twice pytest reads every option, starts no test and tells its plugins
		err = pytestStopped(ranWith(x, "pytest", "--testmon", "--version", "--version"))
	case "javascript":
		err = ran0(x, "jest", []string{"--version"}, "jest")
	}
	if err == nil {
		return nil
	}
	why, remedy, _ := strings.Cut(err.Error(), "; remedy: ")
	if e := (notRun{}); errors.As(err, &e) {
		remedy = e.remedy
	}
	return &checks.NoRunner{Why: why, Remedy: remedy}
}

// ByHand gives why the test command match passes by hand in this project now, or "": for the sentinel rule tests.direct.
func ByHand(x sio.IO, match string) string {
	if lang := checks.Runners()[match]; lang != "" {
		if no := CanRun(x, lang); no != nil {
			return no.Cause(match)
		}
	}
	return ""
}

// ranWith runs the program with the arguments.
func ranWith(x sio.IO, name string, args ...string) (sio.Result, error) {
	return x.Programs.Run(name, args, "")
}

// ran0 is nil when the program ran and ended with 0, else the first line it printed as an error of what.
func ran0(x sio.IO, name string, args []string, what string) error {
	r, err := ranWith(x, name, args...)
	if err != nil || r.Exit == 0 {
		return err
	}
	line, _, _ := strings.Cut(strings.TrimSpace(r.Stderr), "\n")
	return fmt.Errorf("%s: %s", what, line)
}

// CanRunCall is the call E7.can_run {lang}: nil, or why se test cannot run the tests of the language (CanRun).
func CanRunCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Lang string }
	if err := json.Unmarshal(args, &a); err != nil || a.Lang == "" {
		return nil, fmt.Errorf("can_run needs a language")
	}
	if no := CanRun(x, a.Lang); no != nil {
		return *no, nil
	}
	return nil, nil
}
