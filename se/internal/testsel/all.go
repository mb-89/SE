package testsel

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
)

// The suite of a release. Nothing red gets out, so what nobody ran must not look green: a filter in the environment, a test file
// that no runner takes, a language with code and no test, and the project's own test command each stop it, or have a line.

// All runs every test of every language of the files (the release suite, F15), and the test command of the project, and keeps the
// results for the tree. A pass counts again only when a suite of a release gave it on the same inputs. What did not run gives a finding
// chk-042 on its file (C32 error 2), so the release stops until a person settles it: with the test command of the project, which stands
// for all that SE does not run itself, or with the level of the rule. A test that measured nothing here gives one too (F10.a).
func All(x sio.IO, files []string, tree string) (Outcome, error) {
	x.VCS = sio.OneLook(x.VCS)
	langs, none := split(files)
	if left, err := Filtered(x, files); err != nil || len(left) > 0 {
		return Outcome{Results: Results{Tree: tree}, Unknown: left}, err
	}
	o, err := run(x, langs, selection{all: true, reuse: true, suite: true, extra: extra{sure: true}}, tree)
	if err != nil {
		return o, err
	}
	for _, id := range o.unknown {
		o.Unknown = append(o.Unknown, cli.Note{Cause: id + " gave no result: " + o.skipped[id], Remedy: "see what ends the test program before it"})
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
			o.Unknown = append(o.Unknown, *no)
		} else {
			o.Command = command
		}
	}
	o.Notes, o.none = append(o.Notes, noRunner(none)...), none
	quiet, err := unrun(x, files, langs, &o)
	if err != nil {
		return o, err
	}
	var skipped []skip
	for _, l := range none {
		skipped = append(skipped, skip{l, noRunnerFor + l, ""})
	}
	for _, s := range slices.Concat(skipped, o.failed, quiet) {
		o.NotRun = append(o.NotRun, s.lang)
		if o.Command != "" { // it stands for them, and the report names them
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

// harmless are the flags in GOFLAGS that leave no test out and change none.
var harmless = regexp.MustCompile(`^--?(timeout|mod|modfile|modcacherw|buildvcs|trimpath|p|v|x|race|json|count|cover)(=|$)`)

// Filtered says what in the environment can leave a test of the files out of a run: such a run is no word on the whole.
func Filtered(x sio.IO, files []string) ([]cli.Note, error) {
	langs, _ := split(files)
	var out []cli.Note
	if v := strings.TrimSpace(x.Env["PYTEST_ADDOPTS"]); v != "" && slices.Contains(langs, "python") {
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

// testText finds a test in the text of a file, by the ending of its name.
func testText(p string) *regexp.Regexp {
	switch path.Ext(p) {
	case ".go":
		return regexp.MustCompile(`(?m)^func (Test|Fuzz)\w*\(`)
	case ".py":
		return regexp.MustCompile(`(?m)^\s*(async\s+)?def test|^class \w*Tests?\w*\b`)
	case ".js", ".jsx", ".ts", ".tsx":
		return regexp.MustCompile(`\b(test|it|describe)(\.\w+)?\s*\(`)
	}
	return nil
}

// unrun gives each language of langs with code and no test that ran, and each test file, by its path, of which no test gave a result: the
// runner does not take it. The files of Go for another system or a build tag go to o.Elsewhere.
func unrun(x sio.IO, files, langs []string, o *Outcome) ([]skip, error) {
	heard := map[string]bool{} // the files and the languages of which the run says something
	hear := func(id string) {
		file, _, _ := strings.Cut(id, "::")
		if i := strings.LastIndex(file, ":"); i > 0 && !strings.Contains(id, "::") { // a skip of pytest: "tests/test_s.py:3"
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
	for id := range o.Left {
		hear(id)
	}
	for _, f := range o.failed {
		heard[f.lang] = true
	}
	var out []skip
	for _, p := range files {
		as := p // the module forms of JavaScript have the tests of its other files
		if e := path.Ext(p); slices.Contains([]string{".mjs", ".cjs", ".mts", ".cts"}, e) {
			as = strings.TrimSuffix(p, e) + "." + e[2:]
		}
		text := testText(as)
		if heard[p] || text == nil || !checks.IsTest(as) || strings.Contains("/"+p, "/testdata/") || strings.Contains("/"+p, "/node_modules/") ||
			slices.ContainsFunc(o.failed, func(f skip) bool { return f.lang == language(as) }) {
			continue
		}
		b, err := x.Files.Read(p)
		if err != nil {
			return nil, err
		}
		switch {
		case !text.Match(b):
		case path.Ext(p) == ".go":
			if strings.HasSuffix(p, "_test.go") {
				o.Elsewhere = append(o.Elsewhere, p)
			}
		default:
			out = append(out, skip{p, "no runner of SE takes " + p, ""})
			heard[language(as)] = true // one word is enough
		}
	}
	for _, l := range langs {
		if !heard[l] {
			out = append(out, skip{l, "the project has " + l + " code, and SE found no test of it", ""})
		}
	}
	return out, nil
}
