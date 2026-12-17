package app

import (
	"errors"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	side "se/internal/tools"
)

// failingHub fails on any use and counts the uses.
type failingHub struct{ uses int }

func (h *failingHub) Port(string) (sio.HubPort, error) {
	h.uses++
	return nil, errors.New("the hub was used")
}
func (h *failingHub) Close() {}

// T3 (TL1.1, F62.a): from a folder outside any project, se tool undo and se tool call-listener start both reach
// their built program with their arguments. The hub fails on any use, and is never used.
func TestBothCommandsFromAnyFolder(t *testing.T) {
	src := files.NewFake(files.Rules{Owners: files.Owners{side.Cache: side.Owner}})
	for _, name := range []string{"undo", "call-listener"} {
		_ = src.Seed("tools/"+name+"/go.mod", []byte("module "+name+"\n"))
		_ = src.Seed("tools/"+name+"/main.go", []byte("package main\n\nfunc main() {}\n"))
	}
	p := programs.NewFake()
	p.Tools = "/opt/se/.build/tools"
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if len(args) > 2 && args[2] == "env" {
			return sio.Result{Stdout: "go1.24.7\nlinux\namd64\n"}
		}
		return sio.Result{}
	})
	for _, name := range []string{"undo", "call-listener"} {
		p.TeachTool(name, func(args []string, _ string) sio.Result {
			return sio.Result{Stdout: name + " got " + strings.Join(args, "|") + "\n"}
		})
	}
	h := &failingHub{}
	nowhere := files.NewFake(files.Rules{Owners: files.Default()}) // the current folder: no repository, no project
	x := sio.IO{Files: nowhere, Programs: p, Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)),
		Env: map[string]string{}, Dir: "/tmp/elsewhere", Hub: h, Copy: "/opt/se", CopyFiles: src}
	for words, want := range map[string]string{"tool undo": "undo got \n", "tool call-listener start --now": "call-listener got start|--now\n"} {
		code, out, errs := run(x, "", strings.Fields(words)...)
		if code != 0 || out != want || !strings.Contains(errs, "se tool: building") {
			t.Errorf("se %s: %d %q %q; want %q after the build line", words, code, out, errs, want)
		}
	}
	if h.uses != 0 || len(nowhere.Snapshot()) != 0 {
		t.Errorf("the hub was used %d times; the current folder got %q", h.uses, nowhere.Snapshot())
	}
}

// T7 at the command line (L8, RG1.2 L7): a tool command whose source is missing prints its help, then "not built
// yet", exit 3.
func TestToolWithoutSourceExit3(t *testing.T) {
	src := files.NewFake(files.Rules{Owners: files.Owners{side.Cache: side.Owner}})
	x := sio.IO{Files: files.NewFake(files.Rules{}), Programs: programs.NewFake(), Env: map[string]string{},
		Copy: "/opt/se", CopyFiles: src}
	code, out, errs := run(x, "", "tool", "undo")
	_, help, _ := run(x, "", "tool", "undo", "-h")
	if code != 3 || out != help || !strings.HasPrefix(errs, "se: not implemented: tool undo: tool-not-built: not built yet") ||
		!strings.Contains(errs, "tools/undo/") {
		t.Errorf("%d %q %q; want the help, then not built yet naming tools/undo/, exit 3", code, out, errs)
	}
}

// panicHarness is a harness that fails the test on any use: no session, no agent.
type panicHarness struct{ sio.Harness }

// E-1 (TL1.2, card, F62.b): a side tool runs with no session and no agent. The environment names no chat, and the
// harness and the hub fail on any use. se tool undo reaches its program with its arguments and passes its exit code.
func TestRunsWithNoSessionNoAgent(t *testing.T) {
	src := files.NewFake(files.Rules{Owners: files.Owners{side.Cache: side.Owner}})
	_ = src.Seed("tools/undo/go.mod", []byte("module undo\n"))
	_ = src.Seed("tools/undo/main.go", []byte("package main\n\nfunc main() {}\n"))
	p := programs.NewFake()
	p.Tools = "/opt/se/.build/tools"
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if len(args) > 2 && args[2] == "env" {
			return sio.Result{Stdout: "go1.24.7\nlinux\namd64\n"}
		}
		return sio.Result{}
	})
	p.TeachTool("undo", func(args []string, _ string) sio.Result {
		return sio.Result{Exit: 5, Stdout: "undo got " + strings.Join(args, "|") + "\n"}
	})
	h := &failingHub{}
	x := sio.IO{Files: files.NewFake(files.Rules{Owners: files.Default()}), Programs: p, Harness: panicHarness{},
		Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Env: map[string]string{},
		Dir: "/tmp/elsewhere", Hub: h, Copy: "/opt/se", CopyFiles: src}
	code, out, errs := run(x, "", "tool", "undo", "a b")
	if code != 5 || out != "undo got a b\n" || h.uses != 0 {
		t.Errorf("%d %q %q, hub used %d times; want the tool's output and exit 5, no hub", code, out, errs, h.uses)
	}
}
