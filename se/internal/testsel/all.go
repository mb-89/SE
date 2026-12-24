package testsel

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
)

// The suite of a release. Nothing red gets out, so what nobody ran must not look green: a filter in the environment, a test file
// that no runner takes, a language with code and no test, and the project's own test command each stop it, or have a line.

// All runs every test of every language of the files (the release suite, F15), and the test command of the project, and keeps the
// results for the tree. A second one takes the passes of the first on the same files and in the same environment, and of no other run. What did not run gives a finding chk-042 on its file (C32 error 2), so the release stops until a person settles it: with the test command of the project, which stands
// for all that SE does not run itself, or with the level of the rule. A test that measured nothing here gives one too (F10.a).
func All(x sio.IO, files []string, tree string) (Outcome, error) { return whole(x, files, tree, true) }

// AllAnew is All with no pass of a run before: each test runs now.
func AllAnew(x sio.IO, files []string, tree string) (Outcome, error) {
	return whole(x, files, tree, false)
}

// whole is All; reuse says whether the passes of a release suite before count.
func whole(x sio.IO, files []string, tree string, reuse bool) (Outcome, error) {
	x.VCS = sio.OneLook(x.VCS)
	langs, none := split(files)
	if left, err := Filtered(x, files); err != nil || len(left) > 0 {
		return Outcome{Results: Results{Tree: tree}, Unknown: left}, err
	}
	o, err := run(x, langs, selection{all: true, reuse: reuse, suite: around(x), extra: extra{sure: true}}, tree)
	if err != nil {
		return o, err
	}
	command, err := Command(x)
	if err != nil {
		return o, err
	}
	if command != "" {
		_, _, no, err := RunCommand(x, command, true)
		if err != nil {
			return o, err
		}
		if no != nil {
			o.Unknown, o.RedCommand = append(o.Unknown, *no), true
		} else {
			o.Command = command
		}
	}
	o.Notes, o.none = append(o.Notes, noRunner(none)...), none
	silent := map[string][]string{} // the tests that gave no result, by their files
	for _, id := range o.unknown {
		file, name, _ := strings.Cut(id, "::")
		silent[file] = append(silent[file], name)
	}
	quiet, err := unrun(x, files, langs, &o)
	if err != nil {
		return o, err
	}
	var skipped []skip
	for _, l := range none {
		skipped = append(skipped, skip{l, noRunnerFor + l, ""})
	}
	for _, file := range slices.Sorted(maps.Keys(silent)) {
		skipped = append(skipped, skip{file, "go gave no result for " + Brief(silent[file]) + ": SE runs it with no cgo, or a TestMain ended before", ""})
	}
	for _, s := range slices.Concat(skipped, o.failed, quiet) {
		o.NotRun = append(o.NotRun, s.lang)
		if command != "" { // it stands for them, and the report names them; when it is red, that stops the release
			continue
		}
		i := slices.IndexFunc(files, func(p string) bool { return p == s.lang || language(p) == s.lang })
		remedy := "name the command that runs them: " + SetCommand + "; or, when they need not run: /se:cfg set rule." + NotRunRule + ".level off --project --why <why>"
		if s.remedy != "" {
			remedy = s.remedy + "; or " + remedy
		}
		o.Found = append(o.Found, api.Finding{Rule: NotRunRule, Path: files[i], Severity: "warning", Cause: "tests not run: " + s.cause, Remedy: remedy})
	}
	o.Found = append(o.Found, measuring(o.Tests, o.skipped)...)
	return o, nil
}

// Covered is what a suite looked at.
type Covered struct {
	Ran     []string // the tests with a result
	Skipped []string // what gave none on purpose: a test or a case that skips itself, one that may fail, and a file for another system or tag
	Apart   []string // the files of tests that only the command of the project runs: SE sees no test in them
	Left    int      // the tests that the settings of pytest leave out
}

// Covers gives what the run of the files looked at.
func (o Outcome) Covers(x sio.IO, files []string) (Covered, error) {
	c := Covered{Skipped: slices.Concat(slices.Sorted(maps.Keys(o.skipped)), o.xfail), Left: o.Deselected}
	heard := map[string]bool{}
	for _, t := range o.Tests {
		file, _, _ := strings.Cut(t.ID, "::")
		heard[file] = true
		if t.Result == "pass" || t.Result == "fail" {
			c.Ran = append(c.Ran, t.ID)
		}
	}
	for _, p := range files {
		if heard[p] || aside.MatchString(p) || !named.MatchString(p) && !script(p) {
			continue
		}
		b, err := x.Files.Read(p)
		if err != nil {
			return c, err
		}
		if !holds(p, b) || slices.ContainsFunc(c.Skipped, func(id string) bool { return strings.HasPrefix(id, p+":") }) {
			continue
		}
		if path.Ext(p) == ".go" {
			c.Skipped = append(c.Skipped, p)
		} else {
			c.Apart = append(c.Apart, p)
		}
	}
	return c, nil
}

// Looks gives what the suite of the files looks at, green or red, with no word on what did not run. It takes the passes of a suite before.
func Looks(x sio.IO, files []string, tree string) (Covered, error) {
	x.VCS = sio.OneLook(x.VCS)
	langs, _ := split(files)
	o, err := run(x, langs, selection{all: true, reuse: true, suite: around(x), extra: extra{sure: true}}, tree)
	if err != nil {
		return Covered{}, err
	}
	return o.Covers(x, files)
}

// around gives the hash of the environment, which a test can read and no hash of its files says.
func around(x sio.IO) string {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(x.Env)) {
		b.WriteString(k + "=" + x.Env[k] + "\x00")
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:8])
}

// harmless are the flags in GOFLAGS that leave no test out and change none.
var harmless = regexp.MustCompile(`^--?(timeout|mod|modcacherw|buildvcs|trimpath|p|v|x|race|msan|asan|json|count|cover|ldflags|gcflags|asmflags|vet|shuffle|parallel|work|a)(=|$)`)

// plain are the options in PYTEST_ADDOPTS that do so, each with its value where it has one.
var plain = regexp.MustCompile(`^(?:\s*(?:-[vqs]+|-r\w+|--(?:color|tb|durations|strict-markers|strict-config|no-header|no-summary|showlocals)(?:=\S*)?|--(?:color|tb|durations)\s+\w+|-n\s*\w+|-W\s*\S+))*\s*$`)

// Filtered says what in the environment can leave a test of the files out of a run: such a run is no word on the whole.
func Filtered(x sio.IO, files []string) ([]cli.Note, error) {
	langs, _ := split(files)
	var out []cli.Note
	if v := strings.TrimSpace(x.Env["PYTEST_ADDOPTS"]); !plain.MatchString(v) && slices.Contains(langs, "python") {
		out = append(out, cli.Note{Cause: "PYTEST_ADDOPTS=" + v + " can leave tests out", Remedy: "take it out of the environment; what the project always wants stands in its pytest settings"})
	}
	if !slices.Contains(langs, "go") {
		return out, nil
	}
	names := []string{"GOFLAGS", "GOOS", "GOARCH", "GOHOSTOS", "GOHOSTARCH"}
	r, err := x.Programs.Run("go", append([]string{"env", "-json"}, names...), "") // the environment, and what go env -w keeps
	if errors.Is(err, sio.ErrNotInstalled) || errors.Is(err, sio.ErrNotImplemented) {
		return out, nil // its tests do not run, and that has a finding
	}
	var is map[string]string
	if err == nil {
		err = json.Unmarshal([]byte(r.Stdout), &is)
	}
	if err != nil {
		return nil, fmt.Errorf("go env: %w", err)
	}
	for _, f := range strings.Fields(is["GOFLAGS"]) {
		if !harmless.MatchString(f) {
			out = append(out, cli.Note{Cause: f + " in GOFLAGS can leave tests out", Remedy: "take it out of the environment, or with go env -u GOFLAGS; a project whose tests need it names them in " + commandKey})
		}
	}
	if is["GOOS"] != is["GOHOSTOS"] || is["GOARCH"] != is["GOHOSTARCH"] {
		out = append(out, cli.Note{Cause: "go builds for " + is["GOOS"] + "/" + is["GOARCH"] + ", and this machine is " + is["GOHOSTOS"] + "/" + is["GOHOSTARCH"], Remedy: "take GOOS and GOARCH out of the environment"})
	}
	return out, nil
}

// named finds the name of a test file, whatever its language: lib_test.cc, FeeSpec.scala, git.bats.
var named = regexp.MustCompile(`(?:^|[/_.-])(?:tests?|spec)[_.-][^/]*\.\w+$|[_.-](?:tests?|spec)\.\w+$|[a-z](?:Test|Tests|Spec)\.\w+$|\.bats$|(?:^|/)tests\.py$`)

// data are the endings of files that hold no test, whatever their name.
var data = regexp.MustCompile(`\.(?:md|txt|json|ya?ml|toml|xml|html?|css|csv|ini|cfg|conf|lock|snap|log|png|svg|jpe?g|gif|pdf|cue|golden|sum|mod|sql|proto|env|dat)$`)

// holds says whether the file p, with the text b, holds a test that nobody ran: by the text where SE knows how a test looks, else by its name.
func holds(p string, b []byte) bool {
	switch path.Ext(p) {
	case ".go":
		return strings.HasSuffix(p, "_test.go") && regexp.MustCompile(`(?m)^func (Test|Fuzz)\w*\(`).Match(b)
	case ".py":
		if path.Base(p) == "conftest.py" {
			return false // fixtures, whatever their names
		}
		return named.MatchString(p) && regexp.MustCompile(`(?m)^def test_|^class \w+\(.*TestCase\)|^class Test`).Match(b)
	case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".mts", ".cts":
		return regexp.MustCompile(`["']node:test["']`).Match(b) || (named.MatchString(p) || inTests.MatchString(p)) && regexp.MustCompile(`\b(test|it|describe)(\.\w+)?\s*\(`).Match(b)
	}
	return named.MatchString(p) && !data.MatchString(p)
}

// inTests finds a file in a folder of tests; aside one that is there for other reasons.
var (
	inTests = regexp.MustCompile(`(?:^|/)(?:tests?|specs?|__tests__)/`)
	aside   = regexp.MustCompile(`(?:^|/)(?:testdata|node_modules|fixtures|docs?|vendor)/`)
)

// unrun gives each test file, by its path, of which no test gave a result: no runner takes it. The files of Go for another system or a build
// tag go to o.Elsewhere, and a language of langs with code and no test that ran to o.Untested: SE cannot know whether that is on purpose.
func unrun(x sio.IO, files, langs []string, o *Outcome) ([]skip, error) {
	heard := map[string]bool{} // the files and the languages of which the run says something
	hear := func(id string) {
		file, _, test := strings.Cut(id, "::")
		if i := strings.LastIndex(file, ":"); i > 0 && !test { // a skip of pytest: "tests/test_s.py:3"
			file = file[:i]
		}
		heard[file], heard[language(file)] = true, true
	}
	for _, t := range o.Tests {
		hear(t.ID)
	}
	for id := range o.skipped {
		hear(id)
	}
	for _, f := range o.failed {
		heard[f.lang] = true
	}
	stopped := func(p string) bool { // the whole language did not run, and that is told
		return slices.ContainsFunc(o.failed, func(f skip) bool { return f.lang == language(p) }) || slices.Contains(o.none, language(p)) && language(p) != ""
	}
	var out []skip
	for _, p := range files {
		if heard[p] || aside.MatchString(p) || stopped(p) || !named.MatchString(p) && !script(p) {
			continue
		}
		b, err := x.Files.Read(p)
		if err != nil {
			return nil, err
		}
		switch {
		case !holds(p, b):
		case path.Ext(p) == ".go":
			o.Elsewhere = append(o.Elsewhere, p)
		default:
			out = append(out, skip{p, "no runner of SE takes " + p, ""})
		}
	}
	for _, l := range langs {
		if i := slices.IndexFunc(files, func(p string) bool { return language(p) == l && !aside.MatchString(p) }); !heard[l] && i >= 0 {
			o.Untested = append(o.Untested, l+" ("+files[i]+")")
		}
	}
	return out, nil
}

// script says whether p is a script of JavaScript, in any form: its text says whether it holds a test, for node takes one of any name.
func script(p string) bool {
	return slices.Contains([]string{".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".mts", ".cts"}, path.Ext(p))
}
