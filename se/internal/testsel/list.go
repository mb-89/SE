package testsel

import (
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/state"
	"se/internal/testsel/words"
)

// The checks of the project beyond the tests that SE selects: a format, a linter, a plan. They stand in one file, which the job of
// the host runs whole (se test --checks). se test and se push run the ones that a change touches and that are quick enough, and name
// the others, so that no red of the job comes as news.

// ListPath is the file with the checks, and listFormat its form.
const (
	ListPath   = ".github/checks.yaml"
	listFormat = "checks/1"
)

// The moments that run a check.
const (
	WithChange = "change"
	WithPush   = "push"
)

// check is one entry of the list; the head of .github/checks.yaml says what each field means.
type check struct {
	Name    string   `yaml:"name"`
	Run     string   `yaml:"run"`
	Touches []string `yaml:"touches"`
	With    string   `yaml:"with"`
	Can     string   `yaml:"can"`
	Suite   bool     `yaml:"suite"`
	Within  string   `yaml:"within"`
	Tests   []string `yaml:"tests"`
}

// listOf reads the list of the project; none: no file, no check.
func listOf(x sio.IO) ([]check, error) {
	b, err := x.Files.Read(ListPath)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var file struct {
		Format string  `yaml:"format"`
		Checks []check `yaml:"checks"`
	}
	if err := api.YAML(ListPath, listFormat, b, &file); err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, c := range file.Checks {
		switch {
		case c.Name == "" || c.Run == "":
			return nil, fmt.Errorf("%s: the check %q has no name or no run", ListPath, c.Name)
		case names[c.Name]:
			return nil, fmt.Errorf("%s: two checks have the name %s", ListPath, c.Name)
		case !slices.Contains([]string{"", WithChange, WithPush}, c.With):
			return nil, fmt.Errorf("%s: the check %s has with: %s; it is %s, %s or nothing", ListPath, c.Name, c.With, WithChange, WithPush)
		case c.Within != "" && !names[c.Within]:
			return nil, fmt.Errorf("%s: the check %s is within %s, which does not stand before it", ListPath, c.Name, c.Within)
		}
		names[c.Name] = true
	}
	return file.Checks, nil
}

// touched says whether one of the files is what the check reads. The list itself touches each check.
func (c check) touched(changed []string) bool {
	return slices.ContainsFunc(changed, func(p string) bool {
		return len(c.Touches) == 0 || p == ListPath || slices.ContainsFunc(c.Touches, func(t string) bool {
			if strings.HasSuffix(t, "/") {
				return strings.HasPrefix(p, t)
			}
			name := p
			if !strings.Contains(t, "/") { // a name counts in each folder
				name = path.Base(p)
			}
			ok, _ := path.Match(t, name)
			return ok
		})
	})
}

// readers gives the test files that the list names for the changed files: they read the code of other packages, which no build says.
func readers(x sio.IO, changed []string) map[string]bool {
	out := map[string]bool{}
	list, _ := listOf(x) // the run of the checks tells of a list that cannot be read
	for _, c := range list {
		if len(c.Tests) > 0 && c.touched(changed) {
			for _, t := range c.Tests {
				out[t] = true
			}
		}
	}
	return out
}

// Checked is what the checks of a change gave: what passed, what did not run, each with the reason, and what is red.
type Checked struct {
	Passed []string
	Left   []string
	Red    []cli.Note
}

// Line tells the checks in one line; "" when the change touches none.
func (c Checked) Line() string {
	var parts []string
	if len(c.Passed) > 0 {
		parts = append(parts, "checks passed: "+strings.Join(c.Passed, ", "))
	}
	if len(c.Left) > 0 {
		parts = append(parts, "not run, and the job of the host runs them: "+strings.Join(c.Left, ", ")+" (se test --checks <name>)")
	}
	return strings.Join(parts, "; ")
}

// Checks runs the checks of the list that the changed files touch and that go with one of the moments, and names the others. A check
// of a push that passed on the same code before does not run again.
func Checks(x sio.IO, changed []string, moments ...string) (Checked, error) {
	var out Checked
	list, err := listOf(x)
	if err != nil {
		return out, err
	}
	code := ""
	for _, c := range list {
		if c.Suite || !c.touched(changed) {
			continue
		}
		if !slices.Contains(moments, c.With) {
			name := c.Name
			if c.With == WithPush {
				name += " (se push runs it)"
			}
			out.Left = append(out.Left, name)
			continue
		}
		kept := c.file("green.txt")
		if c.With == WithPush { // a quick one costs less than the hash of the code
			if code == "" {
				if code, err = Code(x); err != nil {
					return out, err
				}
			}
			if was, err := x.Files.Read(kept); err == nil && string(was) == string(greenKey(code, c.Run)) {
				out.Passed = append(out.Passed, c.Name)
				continue
			}
		}
		if why := c.cannot(x); why != "" {
			out.Left = append(out.Left, c.Name+" ("+why+")")
			continue
		}
		red, _, err := c.run(x)
		if err != nil {
			return out, err
		}
		if red != nil {
			out.Red = append(out.Red, *red)
			continue
		}
		out.Passed = append(out.Passed, c.Name)
		if c.With == WithPush && state.Mode(x) == "SE" {
			on := code
			if code, err = Code(x); err != nil {
				return out, err
			}
			if code != on { // the check, or somebody beside it, changed a file: the pass is of code that is not here any more
				continue
			}
			if err := x.Files.Write(kept, greenKey(code, c.Run), owner); err != nil {
				return out, err
			}
		}
	}
	return out, nil
}

// file gives the path of a file that SE keeps for the check.
func (c check) file(end string) string {
	return resultsDir + "check." + strings.ReplaceAll(c.Name, " ", "-") + "." + end
}

// cannot says why the check cannot run on this machine; "" when it can.
func (c check) cannot(x sio.IO) string {
	if c.Can == "" {
		return ""
	}
	r, why := words.InShell(x, c.Can)
	if why == "" && r.Exit == 0 {
		return ""
	}
	return "it cannot run here: " + c.Can
}

// run runs the check, and gives what is red, with all that it printed.
func (c check) run(x sio.IO) (red *cli.Note, printed string, err error) {
	r, why := words.InShell(x, c.Run)
	printed = r.Stdout + r.Stderr
	if why == "" && r.Exit == 0 {
		return nil, printed, nil
	}
	if why == "" {
		why = fmt.Sprintf("exit %d: %s", r.Exit, words.LastLine(printed))
	}
	remedy := "correct it, then se test --checks " + quoted(c.Name)
	if state.Mode(x) == "SE" {
		at := c.file("output.txt")
		if err := x.Files.Write(at, []byte(printed), owner); err != nil {
			return nil, printed, err
		}
		remedy = "read " + at + ", " + remedy
	}
	return &cli.Note{Cause: "the check " + c.Name + " of " + ListPath + " is red: " + why, Remedy: remedy}, printed, nil
}

// quoted gives a name as one word of the shell.
func quoted(name string) string {
	if strings.Contains(name, " ") {
		return `"` + name + `"`
	}
	return name
}

// runList is `se test --checks [<name>...]`: it runs each check of the list but the tests, or the named ones, to the end. A red one
// hides none after it.
func runList(x sio.IO, names []string, progress io.Writer) cli.Answer {
	const usage = "se test --checks [<name>...]"
	list, err := listOf(x)
	switch {
	case err != nil:
		return cli.Refuse(errid.TestselFailed, "cannot read the checks of the project ("+err.Error()+")", "correct "+ListPath)
	case len(list) == 0:
		return cli.Refuse(errid.CliUsage, "the project has no list of checks", "write "+ListPath+", with format: "+listFormat+" and checks: of a name and a run each")
	}
	var known []string
	for _, c := range list {
		known = append(known, c.Name)
	}
	for _, n := range names {
		if !slices.Contains(known, n) {
			return cli.Refuse(errid.CliUsage, "no check has the name "+n, usage+"; the names are "+strings.Join(known, ", "))
		}
	}
	var lines []string
	var red []cli.Note
	for _, c := range list {
		if len(names) == 0 && (c.Suite || c.Within != "") || len(names) > 0 && !slices.Contains(names, c.Name) {
			continue
		}
		start := x.Clock.Now()
		var no *cli.Note
		printed := ""
		err := cli.Slow(x.Clock, progress, start, c.Name, func() (err error) { no, printed, err = c.run(x); return err })
		if err != nil {
			return cli.Fail(errid.TestselResultsUnkept, "cannot keep what the check "+c.Name+" printed ("+err.Error()+")", usage)
		}
		said, took := "passed", x.Clock.Now().Sub(start).Seconds()
		if no != nil {
			said, red = "red", append(red, *no)
		}
		lines = append(lines, fmt.Sprintf("%s: %s in %.0f s", c.Name, said, took))
		if no != nil {
			lines = append(lines, tail(printed)...)
		}
	}
	a := cli.Result(strings.Join(lines, "\n"))
	for _, n := range red {
		a = a.Warn(n.Cause, n.Remedy)
	}
	if len(red) > 0 {
		a.Exit = exitFailed
	}
	return a
}
