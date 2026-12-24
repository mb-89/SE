package app

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/programs"
	"se/internal/resolve"
	side "se/internal/tools"
)

// toolLine runs a command of a side tool that a manifest declares, with the launcher of the command line.
func toolLine(t *testing.T, x doorset.IO, words ...string) (int, string, string) {
	t.Helper()
	does := map[string]string{resolve.PlaceShell: "runs the tool"}
	reg, err := resolve.New([]*resolve.Manifest{{Element: "shell", Commands: []resolve.Command{
		{Name: "tool call-listener start", Purpose: "start", Places: does},
		{Name: "tool call-listener stop", Purpose: "stop", Places: does}}}})
	if err != nil {
		t.Fatal(err)
	}
	l := cli.Line{Tools: reg, Hub: x.Hub, Side: side.Launcher{Copy: x.Copy, Files: x.CopyFiles, Programs: x.Programs}.Launch}
	var out, errs strings.Builder
	code, _ := l.Run(words, &out, &errs)
	return code, out.String(), errs.String()
}

// failingHub fails on any use and counts the uses.
type failingHub struct{ uses int }

func (h *failingHub) Port(string) (sio.HubPort, error) {
	h.uses++
	return nil, errors.New("the hub was used")
}
func (h *failingHub) Close() {}

// T3 (TL1.1, F62.a): from a folder outside any project, se tool call-listener start and stop both reach their
// built program with their arguments. The hub fails on any use, and is never used.
// serves: F62.a
func TestBothCommandsFromAnyFolder(t *testing.T) {
	src := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{side.Cache: side.Owner}})
	for _, name := range []string{"call-listener"} {
		_ = src.Seed("tools/"+name+"/go.mod", []byte("module "+name+"\n"))
		_ = src.Seed("tools/"+name+"/main.go", []byte("package main\n\nfunc main() {}\n"))
	}
	copyOf := filepath.Join(t.TempDir(), "se") // an absolute path on Windows too
	p := programs.NewFake()
	p.Tools = filepath.Join(copyOf, ".build", "tools")
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if len(args) > 2 && args[2] == "env" {
			return sio.Result{Stdout: "go1.24.7\nlinux\namd64\n"}
		}
		return sio.Result{}
	})
	for _, name := range []string{"call-listener"} {
		p.TeachTool(name, func(args []string, _ string) sio.Result {
			return sio.Result{Stdout: name + " got " + strings.Join(args, "|") + "\n"}
		})
	}
	h := &failingHub{}
	nowhere := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local}) // the current folder: no repository, no project
	x := doorset.IO{Files: nowhere, Programs: p, Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)),
		Env: map[string]string{}, Dir: "/tmp/elsewhere", Hub: h, Copy: copyOf, CopyFiles: src}
	for i, c := range [][2]string{{"tool call-listener start --now", "call-listener got start|--now\n"},
		{"tool call-listener stop", "call-listener got stop\n"}} {
		code, out, errs := toolLine(t, x, strings.Fields(c[0])...)
		if built := strings.Contains(errs, "se tool: building"); code != 0 || out != c[1] || built != (i == 0) {
			t.Errorf("se %s: %d %q %q; want %q, the build line on the first call only", c[0], code, out, errs, c[1])
		}
	}
	if h.uses != 0 || len(nowhere.Snapshot()) != 0 {
		t.Errorf("the hub was used %d times; the current folder got %q", h.uses, nowhere.Snapshot())
	}
}

// T7 at the command line (L8, RG1.2 L7): a tool command whose source is missing prints its help, then "not built
// yet", exit 3.
func TestToolWithoutSourceExit3(t *testing.T) {
	src := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{side.Cache: side.Owner}})
	x := doorset.IO{Files: fakefiles.NewFake(filerules.Rules{}), Programs: programs.NewFake(), Env: map[string]string{},
		Copy: "/opt/se", CopyFiles: src}
	code, out, errs := toolLine(t, x, "tool", "call-listener", "stop")
	_, help, _ := toolLine(t, x, "tool", "call-listener", "stop", "-h")
	if code != 3 || out != help || !strings.HasPrefix(errs, "se: not implemented: tool call-listener stop: cli-002: not built yet") ||
		!strings.Contains(errs, "tools/call-listener/") {
		t.Errorf("%d %q %q; want the help, then not built yet naming tools/call-listener/, exit 3", code, out, errs)
	}
}

// panicHarness is a harness that fails the test on any use: no session, no agent.
type panicHarness struct{ sio.Harness }

// E-1 (TL1.2, card, F62.b): a side tool runs with no session and no agent. The environment names no chat, and the
// harness and the hub fail on any use. se tool call-listener reaches its program with its arguments and passes its
// exit code.
// serves: F62.b
func TestRunsWithNoSessionNoAgent(t *testing.T) {
	src := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{side.Cache: side.Owner}})
	_ = src.Seed("tools/call-listener/go.mod", []byte("module call-listener\n"))
	_ = src.Seed("tools/call-listener/main.go", []byte("package main\n\nfunc main() {}\n"))
	copyOf := filepath.Join(t.TempDir(), "se") // an absolute path on Windows too
	p := programs.NewFake()
	p.Tools = filepath.Join(copyOf, ".build", "tools")
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if len(args) > 2 && args[2] == "env" {
			return sio.Result{Stdout: "go1.24.7\nlinux\namd64\n"}
		}
		return sio.Result{}
	})
	p.TeachTool("call-listener", func(args []string, _ string) sio.Result {
		return sio.Result{Exit: 5, Stdout: "call-listener got " + strings.Join(args, "|") + "\n"}
	})
	h := &failingHub{}
	x := doorset.IO{Files: fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local}), Programs: p, Harness: panicHarness{},
		Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Env: map[string]string{},
		Dir: "/tmp/elsewhere", Hub: h, Copy: copyOf, CopyFiles: src}
	code, out, errs := toolLine(t, x, "tool", "call-listener", "start", "a b")
	if code != 5 || out != "call-listener got start|a b\n" || h.uses != 0 {
		t.Errorf("%d %q %q, hub used %d times; want the tool's output and exit 5, no hub", code, out, errs, h.uses)
	}
}
