package testsel

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// The test command of the project (tests.command): the line that a person of the project types to run its tests, in any
// language. A push runs it on the merged tree. SE's own runners select tests; this command is the word of the project.

// commandKey is the setting with the command, of the project alone.
const commandKey = "tests.command"

const (
	commandGreen  = resultsDir + "command.green.txt"  // the command and the code that it passed on last
	commandOutput = resultsDir + "command.output.txt" // what it printed when it failed last
)

// Command gives the test command that the project declares: the setting, else the line "Test command:" of the step that builds the
// code, once that code is there, or of an earlier step while it has none. "" for none.
func Command(x sio.IO) string {
	v, _ := state.Read(x, state.Schema{commandKey: ""}, "").Get(commandKey)
	if v.Value != nil {
		if c := strings.TrimSpace(fmt.Sprint(v.Value)); c != "" {
			return c
		}
	}
	if x.Files == nil || state.Mode(x) != "SE" {
		return ""
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil { // se state says why
		return ""
	}
	known := "" // the command of an earlier step: code that is there before its own step names one is not taken with no test
	for _, s := range model {
		_, command, err := wstate.TestCommand(s.Holds, x.Files)
		if err != nil {
			continue
		}
		known = cmp.Or(known, command)
		if !slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return h.Tests == "pass" }) || known == "" {
			continue
		}
		for _, h := range s.Holds {
			if h.In != "" && wstate.Files(x.Files, h.In) > 0 {
				return cmp.Or(command, known)
			}
		}
	}
	return ""
}

// RunCommand runs the test command of the project on the files as they are now, and answers why they are not green: nil
// for a pass. It runs nothing when the command passed on the same code before: a page of prose is no code.
func RunCommand(x sio.IO, command string) (ran bool, no *cli.Note, err error) {
	code, err := codeHash(x)
	if err != nil {
		return false, nil, err
	}
	key := greenKey(code, command)
	if was, err := x.Files.Read(commandGreen); err == nil && slices.Equal(was, key) {
		return false, nil, nil
	}
	// a test gets no hub of the person, as with every other runner
	r, err := x.Programs.Run("sh", []string{"-c", "unset SE_WORKSPACE SE_WORKSPACE_TOKEN\n" + command}, "")
	if err != nil || r.Exit == 126 || r.Exit == 127 {
		why := lastLine(r.Stdout + "\n" + r.Stderr)
		if err != nil {
			why = err.Error()
		}
		return true, &cli.Note{Cause: "the project's tests cannot run: " + command + ": " + why,
			Remedy: "install what the command needs, or correct it: " + SetCommand}, nil
	}
	if r.Exit != 0 {
		if err := x.Files.Write(commandOutput, []byte(r.Stdout+r.Stderr), owner); err != nil {
			return true, nil, err
		}
		return true, &cli.Note{Cause: fmt.Sprintf("the project's tests fail: %s ended with exit %d: %s", command, r.Exit, lastLine(r.Stdout+"\n"+r.Stderr)),
			Remedy: "read " + commandOutput + ", make the tests pass"}, nil
	}
	return true, nil, x.Files.Write(commandGreen, key, owner)
}

// greenKey is what commandGreen holds.
func greenKey(code, command string) []byte { return []byte(code + " " + command + "\n") }

// SetCommand is the command with which a person declares it.
const SetCommand = `se cfg set tests.command "<command>" --project --why "<why>"`

// Unproven says why a changed code file has no test run behind it: a tool that did not run, a language that SE has no runner
// for, or no test at all; the project declares no command that would stand for them. "" when the tests ran, or no code
// changed. Each push says it: a check that did not run must not look like one that passed.
func (o Outcome) Unproven(changed []string) string {
	if !slices.ContainsFunc(changed, func(p string) bool { return language(p) != "" }) || o.Total > 0 && o.silent() == "" {
		return ""
	}
	var why []string
	for _, f := range o.failed {
		why = append(why, f.cause)
	}
	for _, l := range o.none {
		why = append(why, noRunnerFor+l)
	}
	if len(why) == 0 {
		why = []string{"SE found none, and the project declares no test command"}
	}
	which := "the tests"
	if o.Total > 0 {
		which = "some tests"
	}
	return which + " did not run: " + strings.Join(why, "; ")
}

// Said is what a push says of the run: what passed, or that nothing ran, with the reason when the tests passed before; and
// what waits for the release suite.
func (o Outcome) Said() string {
	said := "no test ran" + o.stillPassed()
	if o.Selected > 0 {
		said = fmt.Sprintf("%d of %d selected tests pass", o.Passed, o.Selected)
	}
	if left := o.suiteLeft(); left != "" {
		said += ", " + left
	}
	return said
}

// suiteLeft tells the suite-only tests that the run left out; "" for none.
func (o Outcome) suiteLeft() string {
	n := len(o.SuiteOnly)
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("%d suite-only %s left for the release suite", n, plural(n, "test"))
}

// Quiet gives the notes of the run without those of the languages that did not run: the test command stands for them.
func (o Outcome) Quiet() []cli.Note {
	return slices.DeleteFunc(slices.Clone(o.Notes), func(n cli.Note) bool { return strings.Contains(n.Cause, " tests not run: ") })
}
