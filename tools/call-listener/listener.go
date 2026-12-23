// serves: F60

package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"call-listener/control"
)

// The words of the tool.
const (
	wordStart  = "start"
	wordStop   = "stop"
	wordStatus = "status"
	wordCheck  = "check"
	wordMap    = "map"
	wordTasks  = "tasks"
)

func words() []string {
	return []string{wordStart, wordStop, wordStatus, wordCheck, wordMap, wordTasks}
}

// The errors of the tool (DEC-U81): each ID stands once in the code.
const (
	errSystem  = "call-listener.unsupported-system"
	errWord    = "call-listener.unknown-word"
	errList    = "call-listener.list-failed"
	errNoRoute = "call-listener.no-route"
	errDevice  = "call-listener.unknown-device"
	errLoop    = "call-listener.loop"
	errOpen    = "call-listener.device-refused"
	errLost    = "call-listener.device-lost"
	errRuns    = "call-listener.runs"
	errStops   = "call-listener.does-not-stop"
)

// The exit codes.
const (
	exitDone    = 0
	exitNoRoute = 1 // check: no way is ready
	exitSilent  = 1 // map: nobody spoke of an item
	exitError   = 2
)

// reminder is the last line of each answer that leads to a call (F60.b).
const reminder = "Tell the others on the call that an agent follows it."

// stopWait is how long stop waits for the end of the one that runs.
const stopWait = 5 * time.Second

// fault is an error of the tool: its ID, what is wrong, and what helps.
type fault struct{ id, what, remedy string }

func (f fault) Error() string {
	return fmt.Sprintf("call-listener: error %s: %s. Remedy: %s.", f.id, f.what, f.remedy)
}

// sound is the audio of the computer. It reads, records and plays; nothing in it sets a default device, a level or a mute
// (F60.c).
type sound interface {
	// devices gives every recording and playback device, those too that are switched off or not plugged in.
	devices() ([]device, error)
	// usual gives the ids of the microphone and of the playback device that Windows uses for calls; "" for none.
	usual() (mic, call string)
	// silent says whether a device is muted or at zero.
	silent(d device) bool
	// record records what a recording device hears, or what a playback device plays.
	record(d device) (source, error)
	play(d device) (sink, error)
	close()
}

// station is where the tool that runs and a second call of it meet: no file and no connection. Windows takes it away with
// the process, also with one that was killed.
type station interface {
	// enter takes the place and shows the text to who looks. stop closes when somebody asks for the end. ok is false when
	// another one has the place.
	enter(text string) (stop <-chan struct{}, leave func(), ok bool, err error)
	// look gives the text of the one that runs; ok is false when none does.
	look() (text string, ok bool)
	// end asks the one that runs to end, and waits; it says whether it ended.
	end(wait time.Duration) bool
}

// machine is the computer that the tool runs on.
type machine struct {
	goos    string
	open    func() (sound, error)
	station station
	ticks   func() (tick <-chan time.Time, stop func())
	stdin   io.Reader
	// breaks closes when the person presses Ctrl+C or closes the window.
	breaks <-chan struct{}
}

// run does one call of the tool, and gives the exit code. For each word that needs the audio devices the system comes first:
// on another one than Windows nothing else happens. The work on text runs on every system.
func run(m machine, args []string, stdout, stderr io.Writer) int {
	code, err := answer(m, args, stdout)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	return code
}

func answer(m machine, args []string, stdout io.Writer) (int, error) {
	if len(args) > 0 && args[0] == wordTasks {
		fmt.Fprint(stdout, control.Tasks)
		return exitDone, nil
	}
	if len(args) > 0 && args[0] == wordMap {
		silent, err := control.Run(args[1:], m.stdin, stdout)
		if f := (control.Fault{}); errors.As(err, &f) {
			return 0, fault{f.ID, f.What, f.Remedy}
		}
		if silent {
			return exitSilent, err
		}
		return exitDone, err
	}
	if m.goos != "windows" {
		return 0, fault{errSystem, "the call listener runs on Windows only, and this system is " + m.goos + "; it records the Windows audio devices",
			"run it on a Windows computer"}
	}
	word := ""
	if len(args) > 0 {
		word, args = args[0], args[1:]
	}
	w, err := options(word, args)
	if err != nil {
		return 0, err
	}
	switch word {
	case wordCheck:
		return check(m, stdout)
	case wordStart:
		return exitDone, start(m, w, stdout)
	case wordStop:
		if _, runs := m.station.look(); !runs {
			fmt.Fprintln(stdout, "not running")
			return exitDone, nil
		}
		if !m.station.end(stopWait) {
			return 0, fault{errStops, "the call listener that runs did not end", "close its window, or end call-listener in the Task Manager; no setting needs a repair"}
		}
		fmt.Fprintln(stdout, "stopped; every audio default and level is as before the call, for none was changed")
		return exitDone, nil
	}
	if text, runs := m.station.look(); runs {
		fmt.Fprintln(stdout, "running: "+text)
	} else {
		fmt.Fprintln(stdout, "stopped")
	}
	return exitDone, nil
}

// options reads what stands after the word: the devices of start.
func options(word string, args []string) (w wish, err error) {
	bad := func(what string) error {
		ws := words()
		return fault{errWord, what, "use " + strings.Join(ws[:len(ws)-1], ", ") + " or " + ws[len(ws)-1] + "; start takes --mic, --call and --into, each with a part of the name of a device"}
	}
	switch {
	case word == "":
		return w, bad("no word is given")
	case !slices.Contains(words(), word):
		return w, bad(fmt.Sprintf("%q is no word of the call listener", word))
	}
	into := map[string]*string{"--mic": &w.mic, "--call": &w.call, "--into": &w.into}
	for i := 0; i < len(args); i += 2 {
		rest := strings.Join(args[i:], " ")
		name, value, joined := strings.Cut(args[i], "=")
		if joined {
			i--
		} else if i+1 < len(args) {
			value = args[i+1]
		}
		if word != wordStart || into[name] == nil || strings.TrimSpace(value) == "" {
			return w, bad(fmt.Sprintf("%s does not take %q", word, rest))
		}
		*into[name] = value
	}
	return w, nil
}

func check(m machine, stdout io.Writer) (int, error) {
	s, ds, err := listed(m)
	if err != nil {
		return 0, err
	}
	defer s.close()
	lines, ready := report(ds)
	fmt.Fprintln(stdout, strings.Join(append(lines, reminder), "\n"))
	if !ready {
		return exitNoRoute, nil
	}
	return exitDone, nil
}

// listed opens the audio of the computer and lists its devices.
func listed(m machine) (sound, []device, error) {
	s, err := m.open()
	var ds []device
	if err == nil {
		if ds, err = s.devices(); err != nil {
			s.close()
		}
	}
	if err != nil {
		first, _, _ := strings.Cut(err.Error(), "\n")
		return nil, nil, fault{errList, "the audio devices cannot be listed: " + first, "check that the service Windows Audio runs (services.msc), then try again"}
	}
	return s, ds, nil
}

// start plays both sides of the call into the recording device of the route, until somebody stops it.
func start(m machine, w wish, stdout io.Writer) error {
	const remedy = "run se tool call-listener stop, then start again"
	if text, runs := m.station.look(); runs {
		return fault{errRuns, "the call listener runs already: " + text, remedy}
	}
	s, ds, err := listed(m)
	if err != nil {
		return err
	}
	defer s.close()
	mic, call := s.usual()
	p, err := plan(ds, w, mic, call)
	if err != nil {
		return err
	}
	near := &part{name: p.mic.name}
	far := &part{name: p.call.name}
	if near.from, err = s.record(p.mic); err != nil {
		return refusal(p.mic.name, err)
	}
	defer near.from.close()
	if !p.nearOnly {
		if far.from, err = s.record(p.call); err != nil {
			return refusal(p.call.name, err)
		}
		defer far.from.close()
	}
	out, err := s.play(p.into)
	if err != nil {
		return refusal(p.into.name, err)
	}
	defer out.close()

	stop, leave, ok, err := m.station.enter(fmt.Sprintf("it hears %q and what %q plays; the dictation app records %s", p.mic.name, p.call.name, p.records))
	switch {
	case err != nil:
		return fault{errOpen, "Windows gives no place for it: " + err.Error(), "sign out of Windows and in again"}
	case !ok:
		return fault{errRuns, "the call listener runs already", remedy}
	}
	defer leave()
	fmt.Fprintf(stdout, "Select %s as the microphone in your dictation app.\n", p.records)
	fmt.Fprintf(stdout, "It hears you at %q and the others at %q.\n", p.mic.name, p.call.name)
	for _, l := range append(p.say, quiet(s, ds, p)...) {
		fmt.Fprintln(stdout, l)
	}
	fmt.Fprintln(stdout, "It runs until you press Ctrl+C or run se tool call-listener stop.")
	fmt.Fprintln(stdout, reminder)

	tick, end := m.ticks()
	defer end()
	over := make(chan struct{})
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-stop:
		case <-m.breaks:
		case <-done:
			return
		}
		close(over)
	}()
	var l lost
	if err := play(near, far, p.into.name, out, tick, over); errors.As(err, &l) {
		return refusal(l.device, l.err)
	}
	fmt.Fprintln(stdout, "stopped")
	return nil
}

// quiet says which device of the way is muted or at zero. A muted speaker beside Stereo Mix is wanted.
func quiet(s sound, ds []device, p setup) []string {
	var out []string
	for _, d := range ds {
		on := "Recording"
		switch {
		case d.state != isOn:
			continue
		case d.records && p.records == "\""+d.name+"\"":
		case d.id == p.into.id && marked(cable, d) != "":
			on = "Playback"
		default:
			continue
		}
		if s.silent(d) {
			out = append(out, fmt.Sprintf("%q is muted or at zero, so nothing arrives: sound settings, %s, its properties, Levels.", d.name, on))
		}
	}
	return out
}
