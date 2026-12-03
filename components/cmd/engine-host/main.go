// se:template se/go-package 1.0.0

// Command engine-host is SE's template engine as one long-lived process, for SE's Python tests
// alone: a test may start no process (the guidance note tests-spawn-no-processes), so the process
// door's fake (tests/fake_processes.py `se_template`) starts this host once per test process,
// before any test runs, and hands it every `se template <verb>` and `se templates <command>`, the
// same code the se binary runs (components/template cli.go, commandline.go); and `se delivery
// identity` (components/delivery/identity.go), whose only door is git, as sync runs it
// (tests/fake_delivery.py `se_delivery`). tests/se_binary.py builds it beside the binary, in the
// suite's setup; it is plain Go and needs no C compiler.
//
// It speaks one JSON object per line on stdin and stdout. A call is `{"args": [...], "stdin":
// "...", "env": {...}, "cwd": "..."}`: the words after `se`, the request, the whole environment the
// call runs with and its working directory. While it runs, every git command the engine runs is
// asked back as `{"git": {"dir", "args", "env"}}` and every other program it starts
// (template.Program) as `{"program": {"program", "dir", "args"}}`; the caller answers each with one
// line `{"code", "stdout", "stderr"}`, from the test's git door and process door, so the engine
// reads the test's fake repositories. The call ends with `{"answer": {"code", "stdout", "stderr"}}`,
// as the binary would exit and write. Calls run one at a time; the host ends at the end of stdin.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"kern/v4/cli"
	"kern/v4/git"
	"se/components/delivery"
	"se/components/template"
)

// reply is the caller's answer to one git command or program, and the host's answer to a call.
type reply struct {
	Code   int    `json:"code"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

// caller is the other end of the pipe: the host asks it one question and reads its answer.
type caller struct {
	in  *bufio.Reader
	out io.Writer
}

func (c caller) ask(kind string, question any) (reply, error) {
	if err := c.send(map[string]any{kind: question}); err != nil {
		return reply{}, err
	}
	line, err := c.in.ReadBytes('\n')
	if err != nil {
		return reply{}, fmt.Errorf("engine-host: no answer to the %s request: %w", kind, err)
	}
	var got reply
	if err := json.Unmarshal(line, &got); err != nil {
		return reply{}, fmt.Errorf("engine-host: the answer to the %s request is no JSON object: %w", kind, err)
	}
	return got, nil
}

func (c caller) send(message any) error {
	line, err := json.Marshal(message)
	if err != nil {
		return err
	}
	_, err = c.out.Write(append(line, '\n'))
	return err
}

// callerGit is a git door backend that asks the caller each command.
type callerGit struct{ caller }

func (b callerGit) Run(_ context.Context, c git.Command) (string, error) {
	got, err := b.ask("git", map[string]any{"dir": c.Dir, "args": c.Args, "env": c.Env})
	if err != nil {
		return "", &git.Error{Command: c, Code: -1, Err: err}
	}
	if got.Code != 0 {
		return got.Stdout, &git.Error{Command: c, Code: got.Code, Stderr: got.Stderr, Err: fmt.Errorf("exit status %d", got.Code)}
	}
	return got.Stdout, nil
}

// callerProgram asks the caller each program the engine starts (template.Program).
func callerProgram(c caller) func(dir, name string, args ...string) (string, string, error) {
	return func(dir, name string, args ...string) (string, string, error) {
		got, err := c.ask("program", map[string]any{"program": name, "dir": dir, "args": args})
		if err != nil {
			return "", "", err
		}
		if got.Code != 0 {
			return got.Stdout, got.Stderr, fmt.Errorf("exit status %d", got.Code)
		}
		return got.Stdout, got.Stderr, nil
	}
}

// serve answers each call of `in` on `out` until `in` ends.
func serve(in io.Reader, out io.Writer) error {
	c := caller{in: bufio.NewReader(in), out: out}
	for {
		line, err := c.in.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			if sent := c.send(map[string]any{"answer": answer(c, line)}); sent != nil {
				return sent
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// answer runs one call in this process's environment and working directory, set as it names them.
func answer(c caller, line []byte) reply {
	var r struct {
		Args  []string          `json:"args"`
		Stdin string            `json:"stdin"`
		Env   map[string]string `json:"env"`
		Cwd   string            `json:"cwd"`
	}
	if err := json.Unmarshal(line, &r); err != nil {
		return reply{Code: 2, Stderr: fmt.Sprintf("engine-host: the call is no JSON object: %v\n", err)}
	}
	var out, errs bytes.Buffer
	os.Clearenv()
	for name, value := range r.Env {
		os.Setenv(name, value)
	}
	if r.Cwd != "" {
		if err := os.Chdir(r.Cwd); err != nil {
			fmt.Fprintf(&errs, "engine-host: %v\n", err)
		}
	}
	restore, program := git.Use(callerGit{c}), template.Program
	template.Program = callerProgram(c)
	code := run(r.Args, strings.NewReader(r.Stdin), &out, &errs)
	template.Program = program
	restore()
	return reply{Code: code, Stdout: out.String(), Stderr: errs.String()}
}

// run is `se <args>` for the template verb or the template commands, as kern's cli runs them,
// or for `se delivery identity`, as delivery's own registry runs it.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 1 && args[0] == delivery.Verb.Name && args[1] == "identity" {
		return delivery.Run(args[1], args[2:], stdin, stdout, stderr)
	}
	var v cli.Verb
	for _, each := range []cli.Verb{template.Verb, template.Commands} {
		if len(args) > 1 && args[0] == each.Name {
			v = each
		}
	}
	if v.Run == nil {
		fmt.Fprintf(stderr, "engine-host: only `se %s <verb>`, `se %s <command>` and `se %s identity` run here, not `se %s`\n",
			template.Verb.Name, template.Commands.Name, delivery.Verb.Name, strings.Join(args, " "))
		return 2
	}
	fs := flag.NewFlagSet("se "+v.Name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	v.Flags(fs)
	if err := fs.Parse(args[2:]); err != nil {
		return 2
	}
	return v.Run(&cli.Call{Name: "se", Verb: v.Name, Lead: args[1], Flags: fs, Stdin: stdin, Stdout: stdout, Stderr: stderr})
}

func main() {
	if err := serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
