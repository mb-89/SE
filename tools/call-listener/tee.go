// serves: F60

package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// This file is the call microphone without Windows (F60.a): which devices take part, and how the two sides of a call become
// one. All sound here is 48,000 frames a second, a frame is a left and a right sample of 16 bits.

const (
	rate     = 48000
	channels = 2

	// ahead is how much sound waits in the playback device: a late turn of the loop then makes no gap.
	ahead = 60 * rate / 1000
	// low and high are the limits of what one side may have waiting. The clocks of two devices differ a little, so one side
	// slowly gets ahead of the other: outside the limits it plays a hundredth faster or slower, which nobody hears.
	low  = 30 * rate / 1000
	high = 100 * rate / 1000
	// late is the most that waits: what is older goes.
	late = 200 * rate / 1000
	// turn is the time between two turns of the loop.
	turn = 10 * time.Millisecond
)

// queue holds the sound of one side of the call until it is played.
type queue struct {
	samples []int16
	flows   bool // enough came to play without a gap
}

func (q *queue) frames() int { return len(q.samples) / channels }

// add takes the sound that a device gave, and drops the oldest when too much waits.
func (q *queue) add(s []int16) {
	q.samples = append(q.samples, s...)
	if q.frames() > late {
		q.samples = append([]int16(nil), q.samples[len(q.samples)-ahead*channels:]...)
	}
}

// take gives the next n frames. A side that is silent sends nothing, so silence stands for what is not there.
func (q *queue) take(n int) []int16 {
	out := make([]int16, n*channels)
	have := q.frames()
	if n == 0 || !q.flows && have < ahead {
		return out
	}
	q.flows = true
	from := n // the frames of the queue that become n frames
	switch {
	case have > high:
		from += n/100 + 1
	case have < low:
		from -= n / 100
	}
	if have < from { // it runs dry: the rest as it is, then silence until enough is there again
		copy(out, q.samples)
		q.samples, q.flows = q.samples[:0], false
		return out
	}
	for i := range n {
		copy(out[i*channels:(i+1)*channels], q.samples[i*from/n*channels:])
	}
	q.samples = q.samples[from*channels:]
	return out
}

// knee is three quarters of the scale.
const knee = 24576

// mix gives the sum of both sides. Above three quarters of the scale it grows five times slower, so that two loud voices at
// once stay clear and never leave the scale.
func mix(a, b []int16) []int16 {
	out := make([]int16, len(a))
	for i := range a {
		s := int(a[i]) + int(b[i])
		switch {
		case s > knee:
			s = knee + (s-knee)/5
		case s < -knee:
			s = -knee + (s+knee)/5
		}
		out[i] = int16(s)
	}
	return out
}

// source is a device that is recorded.
type source interface {
	read() ([]int16, error) // what came since the last read
	close()
}

// sink is a device that plays.
type sink interface {
	room() (int, error) // the frames that it takes now, up to ahead
	write([]int16) error
	close()
}

// howl notices an echo without end. What the tool plays aloud comes back through the microphone, and each time louder, until
// the microphone is at its limit and stays there. A voice does not do that, also when the microphone is much too loud: it is
// quiet between two syllables. An echo that comes back quieter ends by itself; one that a program of the microphone holds down
// is not noticed.
type howl struct{ frames, peak, blocks int }

// howls is how long the microphone stays at its limit, above three quarters of the scale: 5 seconds, in blocks of 20 ms.
const howls = 250

func (h *howl) hears(near []int16) bool {
	for _, s := range near {
		h.peak = max(h.peak, int(s), -int(s))
	}
	if h.frames += len(near) / channels; h.frames < rate/50 {
		return false
	}
	h.blocks++
	if h.peak <= knee {
		h.blocks = 0
	}
	h.frames, h.peak = 0, 0
	return h.blocks >= howls
}

// errEcho is the end of the tool for an echo without end.
var errEcho = errors.New("an echo without end")

// lost is the end of a device while the tool ran.
type lost struct {
	device string
	err    error
}

func (l lost) Error() string { return l.device + ": " + l.err.Error() }

// part is a source with the name of its device; no source is silence.
type part struct {
	name string
	from source
	q    queue
	// aloud says that the tool plays on a speaker, so what it plays can come back into this source
	aloud bool
}

// play plays the mix of near and far into out, one turn for each tick, until stop closes, a device ends or
// the tool hears itself without end.
func play(near, far *part, into string, out sink, tick <-chan time.Time, stop <-chan struct{}) error {
	var h howl
	for {
		select {
		case <-stop:
			return nil
		case <-tick:
		}
		for _, p := range []*part{near, far} {
			if p.from == nil {
				continue
			}
			s, err := p.from.read()
			if err != nil {
				return lost{p.name, err}
			}
			p.q.add(s)
		}
		n, err := out.room()
		if err == nil && n > 0 {
			mine := near.q.take(n)
			if near.aloud && h.hears(mine) {
				return errEcho
			}
			err = out.write(mix(mine, far.q.take(n)))
		}
		if err != nil {
			return lost{into, err}
		}
	}
}

// wish is what the person names on the command line: a part of the name of each device, "" for the usual one.
type wish struct{ mic, call, into string }

// setup is which devices take part.
type setup struct {
	mic, call device
	into      device
	records   string // the recording device to select in the dictation app
	nearOnly  bool   // the other side is in the recording device already
	aloud     bool   // the tool plays on a speaker or on headphones, and not into a cable
	say       []string
}

// plan chooses the devices for a call, or says why it cannot work. mic and call are the ids of the devices that Windows uses
// for calls.
func plan(ds []device, w wish, mic, call string) (s setup, err error) {
	if s.mic, err = choose(ds, true, w.mic, mic, "microphone", "--mic"); err != nil {
		return s, err
	}
	if s.call, err = choose(ds, false, w.call, call, "speaker of the call", "--call"); err != nil {
		return s, err
	}
	kind, rec, ok := route(ds)
	switch {
	case w.into != "":
		if s.into, err = choose(ds, false, w.into, "", "playback device", "--into"); err != nil {
			return s, err
		}
		if kind, rec, err = end(s.into, ds); err != nil {
			return s, err
		}
		if kind == loopCable { // a cable from its output to an input
			s.records = "the input where the cable of \"" + s.into.name + "\" ends"
		}
	case !ok:
		return s, fault{errNoRoute, "this computer has no way that is ready to bring the call into a recording device", "run se tool call-listener check, which says what to do for each way"}
	default:
		if s.into, ok = pair(rec, ds); !ok {
			return s, fault{errNoRoute, "no playback device that is on belongs to \"" + rec.name + "\"", "run se tool call-listener check, which says what to do for it"}
		}
		if kind == stereoMix && s.call.card == rec.card { // your voice goes where the call plays: headphones, not the speaker beside the microphone
			s.into = s.call
		}
	}
	if s.records == "" {
		s.records = "\"" + rec.name + "\""
	}
	s.aloud = kind == stereoMix
	switch {
	case s.mic.id == rec.id && rec.id != "":
		return s, loop("the microphone \""+s.mic.name+"\" is the device that the mix goes to, so it would hear itself without end",
			"name your real microphone with --mic, or select it in Windows")
	case s.call.id == s.into.id && kind != stereoMix:
		return s, loop("the call plays on \""+s.call.name+"\", the device that the mix goes to, so it would hear itself without end",
			"let the call app play on your headset or speaker")
	case kind == stereoMix && s.call.card == s.into.card:
		s.nearOnly = true
		s.say = append(s.say, "The call plays on the same sound card, so you will hear your own voice; on a speaker your microphone hears it again, and the others hear an echo. A headset that is not on this card, or a virtual cable, avoids both.")
	case kind == stereoMix:
		s.say = append(s.say, "\""+s.into.name+"\" plays the call aloud, with your own voice. A microphone beside it hears both again, and that echoes without end: plug something into the headphone jack of this computer, or mute that speaker in Windows; when Stereo Mix is silent then, use the jack. A virtual cable avoids it.")
	}
	return s, nil
}

// loop is the fault of a tool that hears itself.
func loop(what, remedy string) fault { return fault{errLoop, what, remedy} }

// echo is the fault of an echo without end during the call.
func (s setup) echo() fault {
	remedy := "mute \"" + s.into.name + "\" in Windows, plug something into the headphone jack, or use a virtual cable; then start again"
	if s.nearOnly { // the person hears the call there
		remedy = "hear the call on headphones or on a headset that is not on this sound card, or use a virtual cable; then start again"
	}
	return loop("\""+s.mic.name+"\" was at its limit for 5 seconds without a pause, as when it hears \""+s.into.name+"\" again and again, so it stopped", remedy)
}

// route gives the way that start takes: a virtual cable that is ready before Stereo Mix, for it makes no sound. With none
// that is ready it gives one whose recording device alone is on.
func route(ds []device) (kind string, rec device, ok bool) {
	for _, k := range []string{cable, stereoMix} {
		d, there := find(k, ds)
		if !there || d.state != isOn {
			continue
		}
		if _, plays := pair(d, ds); plays {
			return k, d, true
		}
		if !ok {
			kind, rec, ok = k, d, true
		}
	}
	return kind, rec, ok
}

// end gives the recording device where the sound of the playback device into comes in: the other end of a virtual cable, or
// Stereo Mix of its card. It is a loop cable when Windows shows none.
func end(into device, ds []device) (kind string, rec device, err error) {
	for _, k := range []string{cable, stereoMix} {
		var ends []device
		for _, d := range ds {
			if d.records && d.card != "" && d.card == into.card && marked(k, d) != "" {
				ends = append(ends, d)
			}
		}
		if len(ends) == 0 {
			continue
		}
		// one with the same name before all others, for a driver can give each of its cables one card; then one that is on
		slices.SortStableFunc(ends, func(a, b device) int {
			rank := func(d device) int {
				switch {
				case d.name == into.name:
					return 0
				case d.state == isOn:
					return 1
				}
				return 2
			}
			return rank(a) - rank(b)
		})
		switch rec := ends[0]; {
		case rec.state == isOn:
			return k, rec, nil
		case k == cable:
			return "", device{}, fault{errNoRoute, "\"" + rec.name + "\", the other end of the cable, is not on", "switch it on in the sound settings, on the page Recording"}
		}
	}
	return loopCable, device{}, nil
}

// pair gives the playback device whose sound comes in at the recording device rec: one that is on, of the same card. Of
// several it takes the one with the same name, then the input of a cable, or the speaker, before a digital output.
func pair(rec device, ds []device) (device, bool) {
	rank := func(d device) int {
		name := strings.ToLower(d.name)
		has := func(words ...string) bool {
			return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(name, w) })
		}
		switch {
		case d.name == rec.name:
			return -1
		case has("digital", "spdif", "s/pdif", "hdmi", "optical", "16ch"):
			return 2
		case has("input", "speaker", "lautsprecher", "haut-parleur", "headphone", "kopfhörer", "altavoz"):
			return 0
		}
		return 1
	}
	var best []device
	for _, d := range ds {
		if !d.records && d.state == isOn && d.card != "" && d.card == rec.card {
			best = append(best, d)
		}
	}
	slices.SortStableFunc(best, func(a, b device) int { return rank(a) - rank(b) })
	if len(best) == 0 {
		return device{}, false
	}
	return best[0], true
}

// choose gives the device that is on and whose name has the text name; with no name the one with the id.
func choose(ds []device, records bool, name, id, what, option string) (device, error) {
	var on, met []device
	for _, d := range ds {
		if d.records != records || d.state != isOn {
			continue
		}
		on = append(on, d)
		switch {
		case name == "" && d.id == id, name != "" && strings.EqualFold(d.name, name):
			return d, nil
		case name != "" && strings.Contains(strings.ToLower(d.name), strings.ToLower(name)):
			met = append(met, d)
		}
	}
	if len(met) == 1 {
		return met[0], nil
	}
	of := func(ds []device) string {
		var names []string
		for _, d := range ds {
			names = append(names, "\""+d.name+"\"")
		}
		return strings.Join(names, ", ")
	}
	switch {
	case len(on) == 0:
		return device{}, fault{errDevice, "no " + what + " is on", "plug one in, or switch it on in the sound settings"}
	case name == "":
		return device{}, fault{errDevice, "Windows names no " + what + " for calls", fmt.Sprintf("name one with %s: %s", option, of(on))}
	case len(met) > 1:
		return device{}, fault{errDevice, fmt.Sprintf("%q names %d devices: %s", name, len(met), of(met)), "write more of the name"}
	}
	return device{}, fault{errDevice, fmt.Sprintf("no %s that is on has %q in its name", what, name), "use a part of one of these names: " + of(on)}
}

// The reasons of Windows that a person can act on. The door of Windows gives them, whatever its numbers are.
var (
	errBlocked = errors.New("Windows does not let programs use the microphone")
	errHeld    = errors.New("another program has the device for itself alone")
	errGone    = errors.New("the device went away")
)

// refusal gives the fault for an error of the device name.
func refusal(name string, err error) error {
	switch {
	case errors.Is(err, errBlocked):
		return fault{errOpen, "Windows does not let programs use \"" + name + "\"", "Settings, Privacy & security, Microphone: switch on the access of desktop apps"}
	case errors.Is(err, errHeld):
		return fault{errOpen, "another program has \"" + name + "\" for itself alone", "close that program; or in the sound settings, properties of the device, Advanced, switch off exclusive mode"}
	case errors.Is(err, errGone):
		return fault{errLost, "\"" + name + "\" went away", "plug it in, then run se tool call-listener start again"}
	}
	return fault{errOpen, "\"" + name + "\" does not work: " + err.Error(), "check the device in the sound settings, then start again"}
}
