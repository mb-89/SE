// Package byhand judges a test command that somebody types in place of se test: whether se test can do it here, and the line that does it.
package byhand

import (
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/state"
	"se/internal/testsel"
)

// manualTest is the key of the level of the rule of a test command by hand. Its default, warning, holds where se test can run the
// language. A project that sets it to block is strict: the rule holds there always.
func manualTest() string { return api.LevelKey(errid.TestsDirect.String()) }

// runners gives the language of each test command by hand that se test replaces.
func runners() map[string]string {
	return map[string]string{"go test": "go", "pytest": "python", "npx jest": "javascript"}
}

// ownRepo is the file of SE's own repository that holds the rule. Who works on the rule and on se test keeps both: SE's
// own repository is strict with no setting.
const ownRepo = "se/internal/sentinel/module.yaml"

// strict says whether the project of x lets no test command by hand pass: it set the rule itself, or it is SE's own.
func strict(x sio.IO) bool {
	v, _ := state.Read(x, state.Schema{manualTest(): "warning"}, "").Get(manualTest())
	_, err := x.Files.Read(ownRepo)
	return v.Scope == "project" && v.Value == "block" || err == nil
}

// Why gives why the test command match passes by hand in this project now, or "": for the sentinel rule
// tests.direct. It asks the tools, so it takes as long as they do to start; the sentinel asks it only for a test
// command by hand. A door that the gate refuses says nothing of the project, so the rule holds.
func Why(x sio.IO, match string) string {
	lang := runners()[match]
	if lang == "" || strict(x) {
		return ""
	}
	err := testsel.Starts(x, lang)
	if err == nil || msg.Is(err, errid.ModuleDoorUnnamed) {
		return ""
	}
	why, _, _ := strings.Cut(err.Error(), "; remedy: ")
	return "se test cannot run the " + lang + " tests here (" + why + ")"
}
