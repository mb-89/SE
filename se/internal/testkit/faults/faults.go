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
	"time"

	"se/internal/cli"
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
	in   string     // a package: line has the line of it that each call comes from, "" for none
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
	x.Files, x.VCS = files{x.Files, d}, git{x.VCS, d}
	if x.OS != nil {
		x.OS = system{x.OS, d}
	}
	if x.Hub != nil {
		x.Hub = hub{x.Hub, d}
	}
	if x.Programs != nil {
		x.Programs = programs{x.Programs, d}
	}
	return x
}

// Each runs the command with no fault, and then once for each call that it makes, with that call failing. Every run needs
// a world of its own: some run at once. That takes time, so a run without SE_REAL=1 takes the last call of each kind only. With the
// package in, "se/internal/land" say, it takes the last call that each line of that package waits for too, and no more with SE_REAL=1.
// Each run is a test of its own, which closes its world at its end: a hundred open hubs take gigabytes.
func Each(t *testing.T, run func(t *testing.T, d *Doors), in ...string) {
	t.Helper()
	good := Doors{in: strings.Join(in, "")}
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

type git struct {
	sio.VersionControl
	d *Doors
}

func (g git) Commit(message string, trailers sio.Trailers, paths []string) (r0 string, err error) {
	if err = g.d.fails("Commit"); err != nil {
		if f, ok := g.VersionControl.(interface{ Stage(p string) }); ok { // a hook or a key refuses, and git add has run by then
			for _, p := range paths {
				f.Stage(p)
			}
		}
		return
	}
	return g.VersionControl.Commit(message, trailers, paths)
}

func (g git) CommitEmpty(message string, trailers sio.Trailers) (r0 string, err error) {
	if err = g.d.fails("CommitEmpty"); err != nil {
		return
	}
	return g.VersionControl.CommitEmpty(message, trailers)
}

func (g git) Stash() (err error) {
	if err = g.d.fails("Stash"); err != nil {
		return
	}
	return g.VersionControl.Stash()
}

func (g git) Unstash() (err error) {
	if err = g.d.fails("Unstash"); err != nil {
		return
	}
	return g.VersionControl.Unstash()
}

func (g git) New(dir string) (r0 sio.VersionControl, err error) {
	if err = g.d.fails("New", dir); err != nil {
		return
	}
	return g.VersionControl.New(dir)
}

func (g git) Log(ref string) (r0 []sio.Commit, err error) {
	if err = g.d.fails("Log", ref); err != nil {
		return
	}
	return g.VersionControl.Log(ref)
}

func (g git) LogSince(ref string, since time.Time) (r0 []sio.Commit, err error) {
	if err = g.d.fails("LogSince", ref); err != nil {
		return
	}
	return g.VersionControl.LogSince(ref, since)
}

func (g git) Newest(ref string, n int) (r0 []sio.Commit, err error) {
	if err = g.d.fails("Newest", ref); err != nil {
		return
	}
	return g.VersionControl.Newest(ref, n)
}

func (g git) Head(ref string) (r0 sio.Commit, err error) {
	if err = g.d.fails("Head", ref); err != nil {
		return
	}
	return g.VersionControl.Head(ref)
}

func (g git) Tip(ref string) (r0 string, err error) {
	if err = g.d.fails("Tip", ref); err != nil {
		return
	}
	return g.VersionControl.Tip(ref)
}

func (g git) Joins(from, to, remote string, names sio.Names) (r0 []sio.Join, err error) {
	if err = g.d.fails("Joins", from, to, remote); err != nil {
		return
	}
	return g.VersionControl.Joins(from, to, remote, names)
}

func (g git) Deepen(remote string, by int, cut []string) (err error) {
	if err = g.d.fails("Deepen", remote); err != nil {
		return
	}
	return g.VersionControl.Deepen(remote, by, cut)
}

func (g git) Carries(remote, id string, has []string, most int) (r0 []sio.Carried, r1 bool, err error) {
	if err = g.d.fails("Carries"); err != nil {
		return
	}
	return g.VersionControl.Carries(remote, id, has, most)
}

func (g git) Object(name string, most int) (r0 int64, r1 []byte, err error) {
	if err = g.d.fails("Object"); err != nil {
		return
	}
	return g.VersionControl.Object(name, most)
}

func (g git) Outgoing(remote string, ref string, most int, wanted func(string) bool) (r0 []string, r1 []sio.Sent, err error) {
	if err = g.d.fails("Outgoing", remote, ref); err != nil {
		return
	}
	return g.VersionControl.Outgoing(remote, ref, most, wanted)
}

func (g git) Trailed(ref string, key string) (r0 []sio.Commit, r1 []string, err error) {
	if err = g.d.fails("Trailed", ref, key); err != nil {
		return
	}
	return g.VersionControl.Trailed(ref, key)
}

func (g git) Search(ref string, line string, most int) (r0 []sio.Commit, err error) {
	if err = g.d.fails("Search", ref, line); err != nil {
		return
	}
	return g.VersionControl.Search(ref, line, most)
}

func (g git) Meet(a string, b string) (r0 string, err error) {
	if err = g.d.fails("Meet", a, b); err != nil {
		return
	}
	return g.VersionControl.Meet(a, b)
}

func (g git) Show(ref string, path string) (r0 []byte, err error) {
	if err = g.d.fails("Show", ref, path); err != nil {
		return
	}
	return g.VersionControl.Show(ref, path)
}

func (g git) Files(ref string) (r0 []string, err error) {
	if err = g.d.fails("Files", ref); err != nil {
		return
	}
	return g.VersionControl.Files(ref)
}

func (g git) Changed(base string) (r0 []string, err error) {
	if err = g.d.fails("Changed", base); err != nil {
		return
	}
	return g.VersionControl.Changed(base)
}

func (g git) Untracked() (r0 []string, err error) {
	if err = g.d.fails("Untracked"); err != nil {
		return
	}
	return g.VersionControl.Untracked()
}

func (g git) Staged() (r0 []string, err error) {
	if err = g.d.fails("Staged"); err != nil {
		return
	}
	return g.VersionControl.Staged()
}

func (g git) Unstage(paths []string) (err error) {
	if err = g.d.fails("Unstage"); err != nil {
		return
	}
	return g.VersionControl.Unstage(paths)
}

func (g git) Unmerged() (r0 []string, err error) {
	if err = g.d.fails("Unmerged"); err != nil {
		return
	}
	return g.VersionControl.Unmerged()
}

func (g git) Uncommitted() (r0 []string, r1 []string, err error) {
	if err = g.d.fails("Uncommitted"); err != nil {
		return
	}
	return g.VersionControl.Uncommitted()
}

func (g git) Unpushed(base string, branch string) (r0 []string, err error) {
	if err = g.d.fails("Unpushed", base, branch); err != nil {
		return
	}
	return g.VersionControl.Unpushed(base, branch)
}

func (g git) Branch() (r0 string, err error) {
	if err = g.d.fails("Branch"); err != nil {
		return
	}
	return g.VersionControl.Branch()
}

func (g git) Branches() (r0 []string, err error) {
	if err = g.d.fails("Branches"); err != nil {
		return
	}
	return g.VersionControl.Branches()
}

func (g git) Tips() (r0 map[string]string, err error) {
	if err = g.d.fails("Tips"); err != nil {
		return
	}
	return g.VersionControl.Tips()
}

func (g git) DefaultBranch() (r0 string, r1 string, err error) {
	if err = g.d.fails("DefaultBranch"); err != nil {
		return
	}
	return g.VersionControl.DefaultBranch()
}

func (g git) PushRemote(b string) (r0 string, err error) {
	if err = g.d.fails("PushRemote", b); err != nil {
		return
	}
	return g.VersionControl.PushRemote(b)
}

func (g git) SetHooks(script string, names ...string) (r0 map[string]string, err error) {
	if err = g.d.fails("SetHooks"); err != nil {
		return
	}
	return g.VersionControl.SetHooks(script, names...)
}

func (g git) Shallow() (r0 bool, err error) {
	if err = g.d.fails("Shallow"); err != nil {
		return
	}
	return g.VersionControl.Shallow()
}

func (g git) Cut() (r0 string, err error) {
	if err = g.d.fails("Cut"); err != nil {
		return
	}
	return g.VersionControl.Cut()
}

func (g git) Checkout(ref string) (err error) {
	if err = g.d.fails("Checkout", ref); err != nil {
		return
	}
	return g.VersionControl.Checkout(ref)
}

func (g git) CheckoutNew(branch string) (err error) {
	if err = g.d.fails("CheckoutNew", branch); err != nil {
		return
	}
	return g.VersionControl.CheckoutNew(branch)
}

func (g git) BranchDelete(name string) (err error) {
	if err = g.d.fails("BranchDelete", name); err != nil {
		return
	}
	return g.VersionControl.BranchDelete(name)
}

func (g git) Merge(ref string, message string, trailers sio.Trailers) (r0 string, r1 []string, err error) {
	if err = g.d.fails("Merge", ref); err != nil {
		return
	}
	return g.VersionControl.Merge(ref, message, trailers)
}

func (g git) MergeInto(branch string, into string, message string, trailers sio.Trailers) (r0 string, r1 []string, err error) {
	if err = g.d.fails("MergeInto", branch, into); err != nil {
		return
	}
	return g.VersionControl.MergeInto(branch, into, message, trailers)
}

func (g git) SameContent(base string, branch string) (r0 bool, err error) {
	if err = g.d.fails("SameContent", base, branch); err != nil {
		return
	}
	return g.VersionControl.SameContent(base, branch)
}

func (g git) FastForward(branch string, id string) (err error) {
	if err = g.d.fails("FastForward", branch, id); err != nil {
		return
	}
	return g.VersionControl.FastForward(branch, id)
}

func (g git) Remotes() (r0 []sio.Remote, err error) {
	if err = g.d.fails("Remotes"); err != nil {
		return
	}
	return g.VersionControl.Remotes()
}

func (g git) Fetch(remote string, branch string) (err error) {
	if err = g.d.fails("Fetch", remote, branch); err != nil {
		return
	}
	return g.VersionControl.Fetch(remote, branch)
}

func (g git) Push(remote string, ref string) (err error) {
	if err = g.d.fails("Push", remote, ref); err != nil {
		return
	}
	return g.VersionControl.Push(remote, ref)
}

func (g git) PushWithLease(remote string, branch string, expect string) (err error) {
	if err = g.d.fails("PushWithLease", remote, branch, expect); err != nil {
		return
	}
	return g.VersionControl.PushWithLease(remote, branch, expect)
}

func (g git) Tags() (r0 []sio.Tag, err error) {
	if err = g.d.fails("Tags"); err != nil {
		return
	}
	return g.VersionControl.Tags()
}

func (g git) Tag(name string, message string) (err error) {
	if err = g.d.fails("Tag", name); err != nil {
		return
	}
	return g.VersionControl.Tag(name, message)
}

func (g git) RemoteTags(url string) (r0 []sio.Tag, err error) {
	if err = g.d.fails("RemoteTags", url); err != nil {
		return
	}
	return g.VersionControl.RemoteTags(url)
}

func (g git) ShowRemote(url string, tag string, path string) (r0 []byte, err error) {
	if err = g.d.fails("ShowRemote", url, tag, path); err != nil {
		return
	}
	return g.VersionControl.ShowRemote(url, tag, path)
}

func (g git) Tracked(path string) (r0 bool, err error) {
	if err = g.d.fails("Tracked", path); err != nil {
		return
	}
	return g.VersionControl.Tracked(path)
}

type files struct {
	sio.Files
	d *Doors
}

func (g files) Read(path string) (r0 []byte, err error) {
	if err = g.d.fails("Read", path); err != nil {
		return
	}
	return g.Files.Read(path)
}

func (g files) Look(path string, most int) (size int64, start []byte, err error) {
	if err = g.d.fails("Look", path); err != nil {
		return
	}
	return g.Files.Look(path, most)
}

func (g files) Write(path string, data []byte, by string) (err error) {
	if err = g.d.fails("Write", path); err != nil {
		return
	}
	return g.Files.Write(path, data, by)
}

func (g files) Update(path, by string, change func(old []byte) ([]byte, error)) (err error) {
	if err = g.d.fails("Update", path); err != nil {
		return
	}
	return g.Files.Update(path, by, change)
}

func (g files) Append(path string, line string, by string) (err error) {
	if err = g.d.fails("Append", path); err != nil {
		return
	}
	return g.Files.Append(path, line, by)
}

func (g files) Head(path string, first string, by string) (r0 string, err error) {
	if err = g.d.fails("Head", path); err != nil {
		return
	}
	return g.Files.Head(path, first, by)
}

func (g files) List(dir string) (r0 []string, err error) {
	if err = g.d.fails("List", dir); err != nil {
		return
	}
	return g.Files.List(dir)
}

func (g files) Remove(path string, by string) (err error) {
	if err = g.d.fails("Remove", path); err != nil {
		return
	}
	return g.Files.Remove(path, by)
}

// In gives the folder behind the same count.
func (g files) In(dir string) (sio.Files, error) {
	f, err := g.Files.In(dir)
	return files{f, g.d}, err
}

// system is the operating system: the calls that change the machine or read its packages.
type system struct {
	sio.OS
	d *Doors
}

func (g system) Mode(path string, mode uint32) error {
	if err := g.d.fails("Mode"); err != nil {
		return err
	}
	return g.OS.Mode(path, mode)
}

func (g system) Install(pkg string) error {
	if err := g.d.fails("Install"); err != nil {
		return err
	}
	return g.OS.Install(pkg)
}

func (g system) Remove(pkg string) error {
	if err := g.d.fails("Remove of a package"); err != nil {
		return err
	}
	return g.OS.Remove(pkg)
}

func (g system) Packages() (map[string]string, error) {
	if err := g.d.fails("Packages"); err != nil {
		return nil, err
	}
	return g.OS.Packages()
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
