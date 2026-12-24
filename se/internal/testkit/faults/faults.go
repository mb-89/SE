// Package faults makes the doors of SE fail, one call after the other: a full disk, a lock of git, a line that breaks. A
// test runs a command once for each call that the command makes, and looks at what a person is told and still has.
package faults

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"se/internal/cli"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/msg"
)

// Err is the error of the call that fails.
var Err = errors.New("the disk is full")

// Doors counts the calls of the doors that it wraps. The call number At fails.
type Doors struct {
	At   int
	mu   sync.Mutex // a command may call its doors from more than one goroutine
	seen []string   // the calls so far
	in   string     // a package: line has the line of it that each call comes from, "" for none
	line []string
	Last string // the call that failed
}

func (d *Doors) fails(name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seen, d.line = append(d.seen, name), append(d.line, caller(d.in))
	if len(d.seen) != d.At {
		return nil
	}
	d.Last = fmt.Sprint(name, " (call ", d.At, ")")
	return Err
}

// caller gives the innermost line of the package in that waits for this call.
func caller(in string) string {
	if in == "" {
		return ""
	}
	pcs := make([]uintptr, 64)
	for frames := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs)]); ; {
		f, more := frames.Next()
		if strings.HasPrefix(f.Function, in+".") && !strings.HasSuffix(f.File, "_test.go") {
			return fmt.Sprint(f.File, ":", f.Line)
		}
		if !more {
			return ""
		}
	}
}

// Wrap gives x with its files, its Git, its operating system, its programs and its hub behind d.
func (d *Doors) Wrap(x sio.IO) sio.IO {
	x = gate.Through(x, func(c gate.Call) error { return d.fails(c.Name) })
	if x.Hub != nil {
		x.Hub = hub{x.Hub, d}
	}
	return x
}

// Each runs the command with no fault, and then once for each call that it makes, with that call failing. Every run needs
// a world of its own: some run at once. That takes time, so a run without SE_REAL=1 takes the last call of each kind only. With the
// package in, "se/internal/land" say, it takes the last call that each line of that package waits for too, and no more with SE_REAL=1.
func Each(t *testing.T, run func(d *Doors), in ...string) {
	t.Helper()
	good := Doors{in: strings.Join(in, "")}
	run(&good)
	if len(good.seen) < 2 {
		t.Fatal("the command makes one call at most: it does not use these doors")
	}
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	var all sync.WaitGroup
	for i, name := range good.seen {
		if (os.Getenv("SE_REAL") != "1" || len(in) > 0) && slices.Contains(good.seen[i+1:], name) && (good.line[i] == "" || slices.Contains(good.line[i+1:], good.line[i])) {
			continue
		}
		slots <- struct{}{}
		all.Go(func() {
			run(&Doors{At: i + 1})
			<-slots
		})
	}
	all.Wait()
}

// Command runs a command under each fault, as Each does, and then once more with none. world
// makes the world of one run, and gives the check of what must be true once the command is done: after the second run, and
// already after the first when its answer says "done" and no warning names the fault. Any other answer must name it.
func Command(t *testing.T, world func() (x sio.IO, check func(a cli.Answer) error), command func(x sio.IO) cli.Answer, in ...string) {
	t.Helper()
	x, _ := world()
	good := command(x)
	if good.Kind != cli.Done {
		t.Fatalf("with no fault: %+v", good)
	}
	Each(t, func(d *Doors) {
		x, check := world()
		a := command(d.Wrap(x))
		if a.Kind == cli.Done && !slices.ContainsFunc(a.Warnings, func(w cli.Note) bool { return strings.Contains(w.Cause, Err.Error()) }) {
			if err := check(a); err != nil {
				t.Errorf("%s fails, and the answer does not say it: %v\n%+v", d.Last, err, a)
			}
		}
		if a.Kind != cli.Done && !strings.Contains(a.Note.Cause, Err.Error()) {
			t.Errorf("%s fails, and the answer does not say why: %+v", d.Last, a.Note)
		}
		again := command(x)
		if err := check(again); err != nil {
			t.Errorf("%s failed: %v\nfirst %+v\nthen %+v", d.Last, err, a, again)
		}
	}, in...)
}

// hub is the hub of the machine: each use of a port can fail.
type hub struct {
	sio.Hub
	d *Doors
}

func (g hub) Port(instance string) (sio.HubPort, error) {
	if err := g.d.fails("Port of the hub"); err != nil {
		return nil, err
	}
	p, err := g.Hub.Port(instance)
	return port{p, g.d}, err
}

type port struct {
	sio.HubPort
	d *Doors
}

func (g port) Write(name string, ms ...msg.Message) error {
	if err := g.d.fails("Write of " + name); err != nil {
		return err
	}
	return g.HubPort.Write(name, ms...)
}

func (g port) Change(name string, groups []string, fn func(now []msg.Message) ([]msg.Message, error)) error {
	if err := g.d.fails("Change of " + name); err != nil {
		return err
	}
	return g.HubPort.Change(name, groups, fn)
}

func (g port) Read(name string, groups ...string) (sio.Value, error) {
	if err := g.d.fails("Read of " + name); err != nil {
		return sio.Value{}, err
	}
	return g.HubPort.Read(name, groups...)
}

func (g port) Count(name string) (sio.Value, error) {
	if err := g.d.fails("Count of " + name); err != nil {
		return sio.Value{}, err
	}
	return g.HubPort.Count(name)
}

func (g port) Call(name string, ask msg.Message) ([]msg.Message, error) {
	if err := g.d.fails("Call of " + name); err != nil {
		return nil, err
	}
	return g.HubPort.Call(name, ask)
}
