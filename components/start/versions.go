package start

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"kern/v4/git"
	"se/components/template"
)

// The start report's versions and self-tests (docs/boot.md "Versions and self-tests"): each part
// SE runs on with its version and where it was read, whether they agree, and whether the hooks
// hold and kern runs.

// seName is how the report names SE's root, as SE's skills and agents do.
const seName = "<se>"

// hostVersion is each host's name in the report and the variable it names its own version in; ""
// where the host names none to its hooks.
var hostVersion = map[string][2]string{"claude": {"Claude Code", "CLAUDE_CODE_VERSION"}, "copilot": {"Copilot", ""}}

// Part is one row of the report's versions: a part SE runs on, its version and where it was read.
type Part struct{ Name, Version, Source string }

// Agreement is the case the versions make, the template's `agreement`, with what it names.
type Agreement struct{ Case, Mismatch, Unread string }

// SelfTest is one of the report's self-tests: `pass`, `fail` or `not run`, with what it found or
// the remedy.
type SelfTest struct{ Name, Result, Detail string }

// notRunHooks is the hooks' self-test where none ran: a report rendered without the start's facts.
var notRunHooks = SelfTest{"hooks", "not run", "no checkout was read"}

// shownPath is a path as the report names it, never a private one: under SE's root `<se>/…`,
// under the project `<project>/…`, else its last part.
func shownPath(path, se, root string) string {
	for _, base := range [][2]string{{se, seName}, {root, "<project>"}} {
		if base[0] == "" {
			continue
		}
		rest, err := filepath.Rel(resolved(base[0]), resolved(path))
		if err != nil || rest == ".." || strings.HasPrefix(rest, ".."+string(filepath.Separator)) {
			continue
		}
		if rest == "." {
			return base[1]
		}
		return base[1] + "/" + filepath.ToSlash(rest)
	}
	return filepath.Base(path)
}

// binaryVersion is the version a placed binary's file name carries, `<name>-<version>[.exe]`, as
// bootstrap.sh places it; "" for any other name, such as a binary built in place (se_modules.py
// `binary_version`).
func binaryVersion(path, name string) string {
	m := regexp.MustCompile(`^` + regexp.QuoteMeta(name) + `-(\d+\.\d+\.\d+)(\.exe)?$`).FindStringSubmatch(filepath.Base(path))
	if m == nil {
		return ""
	}
	return m[1]
}

// projectBinary is the release.toml se.toml `[binary] release` names, relative to root; "" for none.
func projectBinary(root string) string {
	data, err := readTOML(filepath.Join(root, "se.toml"))
	if err != nil {
		return ""
	}
	table, _ := data["binary"].(map[string]any)
	release, _ := table["release"].(string)
	return release
}

func versionRead(text string) bool {
	_, ok := ParseVersion(text)
	return ok
}

// Versions are the report's versions, each with its source: SE, the binary the start ran
// (binary, "" for none) and the one SE pins, kern's core and the host; then the case they make:
// `mismatch` where the binary that runs is not the pinned one, else `unread` where one of SE's
// parts has no version, else `agree`.
func Versions(se, root, binary, host string, env func(string) string) ([]Part, Agreement) {
	app := appRoot(se, root)
	seVersion, _ := project(se)["version"].(string)
	if seVersion == "" {
		seVersion = "unknown"
	}
	parts := []Part{{"SE", seVersion, shownPath(filepath.Join(se, "se.toml"), se, root)}}
	name, pinned, err := appBinary(app)
	pinSource := ""
	if err != nil {
		name, pinned, pinSource = "se", "unknown", "its pin cannot be read; "+seName+"/scripts/se_doctor.py says why"
	} else {
		pin := projectBinary(app)
		if pin == "" {
			pin = "se.toml"
		}
		pinSource = shownPath(filepath.Join(app, filepath.FromSlash(pin)), se, root)
	}
	running, runSource := "none", "no binary started at this start"
	if binary != "" {
		if running = binaryVersion(binary, name); running == "" {
			running = "unknown"
		}
		runSource = "the file name of the binary the start ran, " + filepath.Base(binary)
	}
	parts = append(parts, Part{name + " binary, running", running, runSource}, Part{name + " binary, pinned", pinned, pinSource})
	core, err := kernVersion(se, root)
	if err != nil || core == "" {
		core = "unknown"
	}
	coreSource := shownPath(filepath.Join(app, "se.lock"), se, root)
	if name == "kern" {
		coreSource = shownPath(filepath.Join(app, "se.toml"), se, root) + " [components.kern]"
	}
	parts = append(parts, Part{"kern core", core, coreSource})
	label, variable := host, ""
	if known, ok := hostVersion[host]; ok {
		label, variable = known[0], known[1]
	}
	found := ""
	if variable != "" {
		found = env(variable)
	}
	if found != "" {
		parts = append(parts, Part{"host", label + " " + found, "the host's " + variable})
	} else {
		parts = append(parts, Part{"host", label + ", version unknown", "the host names no version to SE"})
	}
	if versionRead(running) && versionRead(pinned) && running != pinned {
		return parts, Agreement{Case: "mismatch", Mismatch: "the " + name + " binary runs " + running + ", SE " + seVersion +
			" pins " + pinned + " (" + pinSource + "); restart the session, whose start places and runs the pinned binary"}
	}
	var unread []string
	for _, p := range parts[:len(parts)-1] {
		if !versionRead(p.Version) {
			unread = append(unread, p.Name)
		}
	}
	if len(unread) > 0 {
		return parts, Agreement{Case: "unread", Unread: and(unread)}
	}
	return parts, Agreement{Case: "agree"}
}

// readHooksPath is the checkout's core.hooksPath, through kern's git door; "" where it is unset.
func readHooksPath(ctx context.Context, root string) string {
	out, err := git.Run(ctx, root, "config", "--get", "core.hooksPath")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// runnable says whether a hook file can run: executable, or on Windows any file, as Python's
// os.access answers there.
func runnable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && (runtime.GOOS == "windows" || info.Mode()&0o111 != 0)
}

// HooksTest is whether the hooks hold: the project's checkout runs se's git hooks, its
// core.hooksPath naming a folder that holds every file of `<se>/.githooks`, each executable
// (AGENTS.md "Public safety", setup.sh sets it).
func HooksTest(ctx context.Context, se, root string) SelfTest {
	test := SelfTest{Name: "hooks"}
	if root == "" || !exists(filepath.Join(root, ".git")) {
		test.Result, test.Detail = "not run", "the session runs in no git checkout"
		return test
	}
	var ours []string
	entries, _ := os.ReadDir(filepath.Join(se, Hooks))
	for _, entry := range entries {
		if entry.Type().IsRegular() {
			ours = append(ours, entry.Name())
		}
	}
	sort.Strings(ours)
	setup := "run: sh " + seName + "/scripts/setup.sh " + shownPath(root, se, root)
	configured := readHooksPath(ctx, root)
	if configured == "" {
		test.Result, test.Detail = "fail", "core.hooksPath is unset, so no commit runs se's checks; "+setup
		return test
	}
	folder := configured
	if !filepath.IsAbs(folder) {
		folder = filepath.Join(root, folder)
	}
	var missing, idle []string
	for _, name := range ours {
		if !isFile(filepath.Join(folder, name)) {
			missing = append(missing, name)
		} else if !runnable(filepath.Join(folder, name)) {
			idle = append(idle, name)
		}
	}
	switch {
	case len(missing) > 0:
		test.Result, test.Detail = "fail", "core.hooksPath names "+configured+", which lacks se's "+and(missing)+"; "+setup
	case len(idle) > 0:
		test.Result, test.Detail = "fail", and(idle)+" in "+configured+" cannot run; "+setup
	default:
		test.Result, test.Detail = "pass", "core.hooksPath names "+configured+", which holds se's "+plural(len(ours), "hook file")
	}
	return test
}

// KernTest is whether kern runs: its core answered `running` at this start (loadKern), with the
// cause where it did not, and `not run` where the machine switched it off or the start asked none.
func KernTest(required []Loaded) SelfTest {
	test := SelfTest{Name: "kern"}
	for _, l := range required {
		if l.Name != "kern" {
			continue
		}
		switch {
		case l.Version == "off":
			test.Result, test.Detail = "not run", l.Note
		case l.Version != "":
			test.Result, test.Detail = "pass", "its core answers running, kern "+l.Version
		default:
			test.Result, test.Detail = "fail", l.Cause
		}
		return test
	}
	test.Result, test.Detail = "not run", "the start asked no core"
	return test
}

// CITest is the session's CI probe (SE#1867, work_tickets.py `ci_part`), which the background work
// check runs once per session and the cache keeps: `cloud`, or `none on <host>` and that landings
// take the local suite verdict, each with its evidence; `not run` until a work check probed.
func CITest(work Object) SelfTest {
	part, _ := work["ci"].(map[string]any)
	result, _ := part["result"].(string)
	detail, _ := part["detail"].(string)
	if result == "" {
		return SelfTest{"CI", "not run", "the work check probes it in the background; the next start shows it"}
	}
	return SelfTest{"CI", result, detail}
}

// versionPairs are the report's fields of its versions and self-tests; a report rendered without
// the start's facts (Full) reads SE's version alone and runs no self-test, as the check's report
// fills them.
func versionPairs(r Report) []template.Pair {
	versions, agreement := r.Versions, r.Agreement
	if agreement.Case == "" {
		versions = []Part{{"SE", "unknown", seName + "/se.toml"}}
		if r.Local.SEVersion != nil {
			versions[0].Version = r.Local.SEVersion.String()
		}
		agreement = Agreement{Case: "unread", Unread: "every part but SE"}
	}
	hooks := notRunHooks
	if r.Hooks != nil {
		hooks = *r.Hooks
	}
	var parts []any
	for _, p := range versions {
		parts = append(parts, template.Object{{Key: "name", Value: p.Name}, {Key: "version", Value: p.Version}, {Key: "source", Value: p.Source}})
	}
	var tests []any
	for _, s := range []SelfTest{hooks, KernTest(r.Required), CITest(r.Work)} {
		tests = append(tests, template.Object{{Key: "name", Value: s.Name}, {Key: "result", Value: s.Result}, {Key: "detail", Value: s.Detail}})
	}
	return []template.Pair{{Key: "versions", Value: parts}, {Key: "agreement", Value: agreement.Case},
		{Key: "mismatch", Value: agreement.Mismatch}, {Key: "unread", Value: agreement.Unread}, {Key: "selftests", Value: tests}}
}
