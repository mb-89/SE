package testsel

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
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

// Command gives the test command that the project declares: the setting, else the line "Test command:" that a step of the
// process names, once the code of that step is there. "" for none.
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
	for _, s := range model {
		want, command, err := wstate.TestCommand(s.Holds, x.Files)
		if err != nil || want != "pass" || command == "" {
			continue
		}
		for _, h := range s.Holds {
			if h.In != "" && wstate.Files(x.Files, h.In) > 0 {
				return command
			}
		}
	}
	return ""
}

// RunCommand runs the test command of the project on the files as they are now, and answers why they are not green: nil
// for a pass. It runs nothing when the command passed on the same code before: a page of prose is no code. again runs it also
// then: a file that Git ignores can have changed.
func RunCommand(x sio.IO, command string, again bool) (ran bool, no *cli.Note, err error) {
	code, err := codeHash(x)
	if err != nil {
		return false, nil, err
	}
	key := greenKey(code, command)
	if was, err := x.Files.Read(commandGreen); err == nil && !again && slices.Equal(was, key) {
		return false, nil, nil
	}
	if g, ok := x.Programs.(interface {
		Within(limit time.Duration) sio.Programs
	}); ok {
		x.Programs = g.Within(commandLimit(x))
	}
	// a test gets no hub of the person, as with every other runner
	r, err := x.Programs.Run("sh", []string{"-c", "unset SE_WORKSPACE SE_WORKSPACE_TOKEN\n" + command}, "")
	if late := (*sio.Late)(nil); errors.As(err, &late) {
		if err := x.Files.Write(commandOutput, []byte(r.Stdout+r.Stderr), owner); err != nil {
			return true, nil, err
		}
		return true, &cli.Note{Cause: "the project's tests did not end within " + late.Limit.String() + ": " + command,
			Remedy: "read " + commandOutput + " for where it stopped; a test that hangs needs a fix; GOFLAGS=-timeout=60m in the environment gives the command more time"}, nil
	}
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

// commandLimit is the time that the test command of the project has: that of the tests of one package (realLimit), or what GOFLAGS gives them;
// 0 for no limit.
func commandLimit(x sio.IO) time.Duration {
	limit, _ := time.ParseDuration(realLimit)
	for _, f := range strings.Fields(x.Env["GOFLAGS"]) {
		if v, ok := strings.CutPrefix(strings.TrimLeft(f, "-"), "timeout="); ok {
			if d, err := time.ParseDuration(v); err == nil {
				limit = d
			}
		}
	}
	return limit
}

// covered says whether the run o of every test did what the command does: a bare call of a runner of SE, and all passed.
func covered(command string, o Outcome) bool {
	bare := []string{"go test ./..."}
	for _, c := range []string{"pytest", "python -m pytest", "python3 -m pytest"} {
		bare = append(bare, c, c+" -q")
	}
	return slices.Contains(bare, command) && o.Passed > 0 && o.Failed == 0 && len(o.OverTime) == 0 && o.silent() == ""
}

// everyTest runs the test command after a run of every test, so that the push of the same code need not run it again.
func everyTest(x sio.IO, o Outcome) (line string, no *cli.Note, err error) {
	command := Command(x)
	if command == "" || state.Mode(x) != "SE" {
		return "", nil, nil
	}
	if covered(command, o) {
		code, err := codeHash(x)
		if err == nil {
			err = x.Files.Write(commandGreen, greenKey(code, command), owner)
		}
		return "", nil, err
	}
	if _, no, err = RunCommand(x, command, false); no != nil || err != nil {
		return "", no, err
	}
	return "the project's tests pass: " + command, nil, nil
}

// greenKey is what commandGreen holds.
func greenKey(code, command string) []byte { return []byte(code + " " + command + "\n") }

// SetCommand is the command with which a person declares it.
const SetCommand = `se config set tests.command "<command>" --project --reason "<why>"`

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
