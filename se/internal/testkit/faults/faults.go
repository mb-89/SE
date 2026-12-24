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
	asks []string   // what they asked, each with its arguments
	ask  string     // each call that asks this fails (Lasting)
	in   []string   // packages: line has the line of one of them that each call comes from, "" for none
	line []string
	Last string // the call that failed
}

func (d *Doors) fails(name string, of ...string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seen, d.line = append(d.seen, name), append(d.line, caller(d.in))
	ask := strings.Join(append([]string{name}, of...), " ")
	d.asks = append(d.asks, ask)
	if d.ask != "" {
		if ask != d.ask {
			return nil
		}
		d.Last = "each " + ask
		return Err
	}
	if len(d.seen) != d.At {
		return nil
	}
	d.Last = fmt.Sprint(ask, " (call ", d.At, ")")
	return Err
}

// caller gives the innermost line of the package in that waits for this call.
func caller(in []string) string {
	if len(in) == 0 {
		return ""
	}
	pcs := make([]uintptr, 64)
	for frames := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs)]); ; {
		f, more := frames.Next()
		if slices.ContainsFunc(in, func(p string) bool { return strings.HasPrefix(f.Function, p+".") }) && !strings.HasSuffix(f.File, "_test.go") {
			return fmt.Sprint(f.File, ":", f.Line)
		}
		if !more {
			return ""
		}
	}
}

// Wrap gives x with its files, its Git, its operating system, its programs and its hub behind d.
func (d *Doors) Wrap(x sio.IO) sio.IO {
	starts := x.Programs
	index, _ := x.VCS.(interface{ Stage(p string) })
	x = gate.Through(x, func(c gate.Call) error {
		err := d.fails(c.Name, c.Of...)
		if err != nil && c.Name == "Commit" && index != nil { // a hook or a key refuses, and git add has run by then
			for _, p := range c.Of {
				index.Stage(p)
			}
		}
		return err
	})
	if starts != nil {
		x.Programs = programs{starts, d}
	}
	if x.Hub != nil {
		x.Hub = hub{x.Hub, d}
	}
	return x
}

// Each runs the command with no fault, and then once for each call that it makes, with that call failing. Every run needs
// a world of its own: some run at once. That takes time, so a run without SE_REAL=1 takes the last call of each kind only. With the
// packages in, "se/internal/land" say, it takes the last call that each line of them waits for too, and no more with SE_REAL=1.
// Each run is a test of its own, which closes its world at its end: a hundred open hubs take gigabytes.
func Each(t *testing.T, run func(t *testing.T, d *Doors), in ...string) {
	t.Helper()
	good := Doors{in: in}
	run(t, &good)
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
			t.Run(fmt.Sprintf("%s (call %d)", name, i+1), func(t *testing.T) { run(t, &Doors{At: i + 1}) })
			<-slots
		})
	}
	all.Wait()
}

// Lasting runs the command with no fault, and then once for each thing that it asks a door, with every call that asks it failing: a
// file that stays closed, a branch that Git cannot read. A second try heals a call that fails once, and not this.
// Each run is a test of its own, as in Each.
func Lasting(t *testing.T, run func(t *testing.T, d *Doors)) {
	t.Helper()
	var good Doors
	run(t, &good)
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	var all sync.WaitGroup
	for _, ask := range slices.Compact(slices.Sorted(slices.Values(good.asks))) {
		slots <- struct{}{}
		all.Go(func() {
			t.Run(ask, func(t *testing.T) { run(t, &Doors{ask: ask}) })
			<-slots
		})
	}
	all.Wait()
}

// Command runs a command under each fault, as Each does, and then once more with none. world
// makes the world of one run, and gives the check of what must be true once the command is done: after the second run, and
// already after the first when its answer says "done" and no warning names the fault. Any other answer must name it.
func Command(t *testing.T, world func(t *testing.T) (x sio.IO, check func(a cli.Answer) error), command func(x sio.IO) cli.Answer, in ...string) {
	t.Helper()
	x, _ := world(t)
	good := command(x)
	if good.Kind != cli.Done {
		t.Fatalf("with no fault: %+v", good)
	}
	Each(t, func(t *testing.T, d *Doors) {
		x, check := world(t)
		a := command(d.Wrap(x))
		if a.Kind == cli.Done && !slices.ContainsFunc(a.Warnings, func(w cli.Note) bool { return strings.Contains(w.Cause, Err.Error()) }) {
			if err := check(a); err != nil {
				t.Errorf("%s fails, and the answer does not say it: %v\n%+v", d.Last, err, a)
			}
		}
		if a.Kind != cli.Done && !strings.Contains(a.Note.Cause, Err.Error()) {
			t.Errorf("%s fails, and the answer does not say why: %+v", d.Last, a)
		}
		again := command(x)
		if err := check(again); err != nil {
			t.Errorf("%s failed: %v\nfirst %+v\nthen %+v", d.Last, err, a, again)
		}
	}, in...)
}

// programs is the door of the programs: one that starts and then breaks ends with exit 2 and its error on stderr.
type programs struct {
	sio.Programs
	d *Doors
}

func (g programs) Run(name string, args []string, stdin string) (sio.Result, error) {
	if err := g.d.fails("Run of " + name); err != nil {
		return sio.Result{Exit: 2, Stderr: name + ": " + err.Error() + "\n"}, nil
	}
	return g.Programs.Run(name, args, stdin)
}

func (g programs) Sealed(name string, args []string, stdin string) (sio.Result, error) {
	if err := g.d.fails("Run of " + name); err != nil {
		return sio.Result{Exit: 2, Stderr: name + ": " + err.Error() + "\n"}, nil
	}
	return g.Programs.Sealed(name, args, stdin)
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
