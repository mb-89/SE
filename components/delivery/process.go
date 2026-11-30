// se:template se/go-package 1.0.0

package delivery

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"se/components/start"
)

// Program is one program a command runs: its arguments, the folder it runs in ("" the
// command's), the variables laid over the environment (NAME=value), its stdin, and where its
// stdout and stderr go (nil: answered in Done).
type Program struct {
	Argv   []string
	Dir    string
	Env    []string
	Stdin  []byte
	Stdout io.Writer
	Stderr io.Writer
}

// Done is what a program answered: its exit code (-1 where it did not start), and its stdout and
// stderr where the Program named no writer for them.
type Done struct {
	Code   int
	Stdout string
	Stderr string
	Err    error // why it did not start
}

// Runner runs one program; Real runs it, a test answers it in-process (Use).
type Runner func(ctx context.Context, p Program) Done

var (
	runnerMu sync.Mutex
	runner   Runner = Real
)

// Use makes r the runner of every program the commands run, until the returned restore.
func Use(r Runner) (restore func()) {
	runnerMu.Lock()
	before := runner
	runner = r
	runnerMu.Unlock()
	return func() {
		runnerMu.Lock()
		runner = before
		runnerMu.Unlock()
	}
}

// runProgram runs p with the runner in use.
func runProgram(ctx context.Context, p Program) Done {
	runnerMu.Lock()
	r := runner
	runnerMu.Unlock()
	return r(ctx, p)
}

// Real runs p as a child process.
func Real(ctx context.Context, p Program) Done {
	if len(p.Argv) == 0 {
		return Done{Code: -1, Err: errors.New("no program named")}
	}
	cmd := exec.CommandContext(ctx, p.Argv[0], p.Argv[1:]...)
	cmd.Dir = p.Dir
	if len(p.Env) > 0 {
		cmd.Env = append(os.Environ(), p.Env...)
	}
	if p.Stdin != nil {
		cmd.Stdin = bytes.NewReader(p.Stdin)
	}
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	if p.Stdout != nil {
		cmd.Stdout = p.Stdout
	}
	if p.Stderr != nil {
		cmd.Stderr = p.Stderr
	}
	err := cmd.Run()
	done := Done{Stdout: out.String(), Stderr: errs.String()}
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		done.Code = exit.ExitCode()
	default:
		done.Code, done.Err = -1, err
	}
	return done
}

// detail is what a failed program said on stderr, or its exit code where it said nothing.
func (d Done) detail() string {
	if d.Err != nil {
		return d.Err.Error()
	}
	if s := strings.TrimSpace(d.Stderr); s != "" {
		return s
	}
	return fmt.Sprintf("exit code %d", d.Code)
}

// SE is SE's own checkout: the folder holding the scripts this binary's commands call out to,
// $SE_ROOT where set (scripts/go_door.py `route` sets it to the checkout it routes from), else the checkout the working directory lies in that holds
// scripts/work_tickets.py, else ~/.claude/skills/se.
func SE() string {
	if root := os.Getenv("SE_ROOT"); root != "" {
		return root
	}
	if dir, err := os.Getwd(); err == nil {
		for d := dir; ; d = filepath.Dir(d) {
			if isFile(filepath.Join(d, "scripts", "work_tickets.py")) {
				return d
			}
			if filepath.Dir(d) == d {
				break
			}
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude", "skills", "se")
}

// script is the argv of SE's Python script name with args, run through uv as the start runs SE's
// scripts (package start).
func script(name string, args ...string) []string {
	return append([]string{"uv", "run", "--no-project", "--python", ">=" + start.PythonVersion, "python",
		filepath.ToSlash(filepath.Join(SE(), "scripts", name))}, args...)
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
