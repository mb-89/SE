// se:template se/go-package 1.0.0

// Command libse is SE's template engine as a C shared library, for SE's Python tests alone: a
// test may start no process (the guidance note tests-spawn-no-processes), so the process door's
// fake (tests/fake_processes.py `se_template`) loads this library into the test's own process and
// runs `se template <verb>` and `se templates <command>` there, the same code the se binary runs
// (components/template cli.go, commandline.go); and `se delivery identity`
// (components/delivery/identity.go), whose only door is git, as sync runs it
// (tests/fake_delivery.py `se_delivery`).
// tests/se_binary.py builds it beside the binary, in the suite's setup.
//
// SERun takes one call as JSON, `{"args": [...], "stdin": "...", "env": {...}, "cwd": "..."}`:
// the words after `se`, the request, the whole environment the call runs with and its working
// directory; it answers `{"code", "stdout", "stderr"}` as the binary would exit and write. Every git
// command the engine runs goes to the caller's function, which the fake answers through the test's
// git door, so the engine reads the test's fake repositories; it takes `{"dir", "args", "env"}` and
// answers `{"code", "stdout", "stderr"}`. Every other program the engine starts (template.Program)
// goes to the same function as `{"program", "dir", "args"}`, which the fake answers through the
// test's process door. Calls run one at a time.
package main

/*
#include <stdlib.h>
typedef char* (*git_fn)(char* request);
static char* call_git(git_fn f, char* request) { return f(request); }
*/
import "C"

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"unsafe"

	"kern/v4/cli"
	"kern/v4/git"
	"se/components/delivery"
	"se/components/template"
)

var mu sync.Mutex

// callerGit is a git door backend that hands each command to the caller's git function.
type callerGit struct{ fn C.git_fn }

func (b callerGit) Run(_ context.Context, c git.Command) (string, error) {
	request, _ := json.Marshal(map[string]any{"dir": c.Dir, "args": c.Args, "env": c.Env})
	asked := C.CString(string(request))
	defer C.free(unsafe.Pointer(asked))
	var got struct {
		Code   int    `json:"code"`
		Stdout string `json:"stdout"`
		Stderr string `json:"stderr"`
	}
	if err := json.Unmarshal([]byte(C.GoString(C.call_git(b.fn, asked))), &got); err != nil {
		return "", &git.Error{Command: c, Code: -1, Err: err}
	}
	if got.Code != 0 {
		return got.Stdout, &git.Error{Command: c, Code: got.Code, Stderr: got.Stderr, Err: fmt.Errorf("exit status %d", got.Code)}
	}
	return got.Stdout, nil
}

// callerProgram hands each program the engine starts (template.Program) to the caller's function,
// as `{"program", "dir", "args"}`, so the caller's process door answers it.
func callerProgram(fn C.git_fn) func(dir, name string, args ...string) (string, string, error) {
	return func(dir, name string, args ...string) (string, string, error) {
		request, _ := json.Marshal(map[string]any{"program": name, "dir": dir, "args": args})
		asked := C.CString(string(request))
		defer C.free(unsafe.Pointer(asked))
		var got struct {
			Code   int    `json:"code"`
			Stdout string `json:"stdout"`
			Stderr string `json:"stderr"`
		}
		if err := json.Unmarshal([]byte(C.GoString(C.call_git(fn, asked))), &got); err != nil {
			return "", "", err
		}
		if got.Code != 0 {
			return got.Stdout, got.Stderr, fmt.Errorf("exit status %d", got.Code)
		}
		return got.Stdout, got.Stderr, nil
	}
}

// SERun runs one call of the template verb, as the package doc says; the caller frees the answer
// with SEFree.
//
//export SERun
func SERun(call *C.char, fn C.git_fn) *C.char {
	mu.Lock()
	defer mu.Unlock()
	var r struct {
		Args  []string          `json:"args"`
		Stdin string            `json:"stdin"`
		Env   map[string]string `json:"env"`
		Cwd   string            `json:"cwd"`
	}
	var out, errs bytes.Buffer
	code := 2
	if err := json.Unmarshal([]byte(C.GoString(call)), &r); err != nil {
		fmt.Fprintf(&errs, "libse: the call is no JSON object: %v\n", err)
	} else {
		os.Clearenv()
		for name, value := range r.Env {
			os.Setenv(name, value)
		}
		if r.Cwd != "" {
			if err := os.Chdir(r.Cwd); err != nil {
				fmt.Fprintf(&errs, "libse: %v\n", err)
			}
		}
		restore, program := git.Use(callerGit{fn}), template.Program
		template.Program = callerProgram(fn)
		code = run(r.Args, strings.NewReader(r.Stdin), &out, &errs)
		template.Program = program
		restore()
	}
	answer, _ := json.Marshal(map[string]any{"code": code, "stdout": out.String(), "stderr": errs.String()})
	return C.CString(string(answer))
}

// SEFree frees an answer of SERun.
//
//export SEFree
func SEFree(answer *C.char) { C.free(unsafe.Pointer(answer)) }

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
		fmt.Fprintf(stderr, "libse: only `se %s <verb>`, `se %s <command>` and `se %s identity` run here, not `se %s`\n",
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

func main() {}
