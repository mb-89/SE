// serves: F60

package main

import (
	"slices"
	"strings"
)

// device is one audio device as Windows names it.
type device struct {
	id      string
	name    string // as the sound settings show it: "Stereo Mix (Realtek(R) Audio)"
	card    string // the sound card or the driver that it belongs to: "Realtek(R) Audio"
	records bool   // a recording device; else a playback device
	state   state
}

// state says whether a program can use a device now.
type state int

const (
	isOn state = iota
	switchedOff
	unplugged
)

// A route is a way that brings what is played on this computer into a recording device, so that a dictation app can record
// it. Neither way needs administrator rights at the time of the call.
type route struct {
	kind   string
	device device // its recording device; the zero device when the computer has none
}

const (
	stereoMix = "Stereo Mix"
	cable     = "Virtual cable"
	loopCable = "Loop cable"
)

// marks gives parts of the names, in small letters, that tell the recording device of a route. Windows translates the names
// of devices: "Stereomix" is the German one, "Mixage stéréo" the French one.
func marks(kind string) []string {
	return map[string][]string{
		stereoMix: {"stereo mix", "stereomix", "mixage stéréo", "mezcla estéreo", "missaggio stereo", "what u hear", "wave out mix"},
		cable:     {"cable output", "vb-audio", "virtual audio cable", "voicemeeter", "virtual cable"},
	}[kind]
}

// marked gives the part of the device's name that tells the route, "" for none.
func marked(kind string, d device) string {
	name := strings.ToLower(d.name)
	for _, m := range marks(kind) {
		if strings.Contains(name, m) {
			return m
		}
	}
	return ""
}

// find gives the recording device of a route: one that is ready before one that is on, and that before one that is not; false
// when the computer has none.
func find(kind string, ds []device) (device, bool) {
	rank := func(d device) int {
		switch p, ok := playerOf(d, ds); {
		case d.state != isOn:
			return 1
		case !ok || p.state != isOn:
			return 2
		}
		return 3
	}
	var of []device
	for _, d := range ds {
		if d.records && marked(kind, d) != "" {
			of = append(of, d)
		}
	}
	if len(of) == 0 {
		return device{}, false
	}
	slices.SortStableFunc(of, func(a, b device) int { return rank(b) - rank(a) })
	return of[0], true
}

// playerOf gives a playback device of the card of the recording device rec, one that is on before one that is not: a way needs
// both. false for none; a device whose card Windows does not name has none that SE can tell.
func playerOf(rec device, ds []device) (device, bool) {
	var best device
	found := false
	for _, d := range ds {
		if d.records || d.card == "" || d.card != rec.card {
			continue
		}
		if !found || best.state != isOn && d.state == isOn {
			best, found = d, true
		}
	}
	return best, found
}

// unknown tells what to do when no recording device has a name that SE knows: Windows translates the name of Stereo Mix, and
// SE does not know every language. It gives the names of those that are there, "" when there is no recording device.
func unknown(ds []device) string {
	var names []string
	for _, d := range ds {
		if d.records && marked(cable, d) == "" {
			names = append(names, "\""+d.name+"\"")
		}
	}
	if len(names) == 0 {
		return ""
	}
	return " under a name that SE knows (English, German, French, Spanish and Italian); the recording devices here are " +
		strings.Join(names, ", ") + "; if one of them is Stereo Mix, SE cannot use it under this name: use a virtual cable"
}

// report gives a line for each route, with what a person can do for it, and whether one is ready.
func report(ds []device) (lines []string, ready bool) {
	for _, r := range []struct{ kind, about, off, none, half string }{
		{stereoMix, "a recording device of many sound cards",
			"switch it on: Settings, System, Sound, More sound settings, Recording, right-click in the list, Show Disabled Devices, right-click it, Enable",
			"this sound card offers none", "install the driver of the sound card again"},
		{cable, "a driver with a recording device and a playback device",
			"switch it on in the sound settings, on the page Recording", "your IT can install one with a signed driver, such as VB-CABLE",
			"install its driver again"},
	} {
		d, ok := find(r.kind, ds)
		line := r.kind + ", " + r.about + ": "
		p, plays := playerOf(d, ds)
		switch {
		case !ok && r.kind == stereoMix && unknown(ds) != "":
			line += "not on this computer" + unknown(ds)
		case !ok:
			line += "not on this computer; " + r.none
		case d.state == isOn && !plays:
			line += "not ready: \"" + d.name + "\" is on, and Windows shows no playback device of its card; " + r.half
		case d.state == isOn && p.state == unplugged:
			line += "not ready: its playback device \"" + p.name + "\" is not plugged in; plug a headphone or a speaker in there"
		case d.state == isOn && p.state != isOn:
			line += "not ready: its playback device \"" + p.name + "\" is switched off; switch it on in the sound settings, on the page Playback"
		case d.state == isOn:
			line, ready = line+"ready ("+d.name+")", true
		case d.state == unplugged:
			line += "not plugged in (" + d.name + ")"
		default:
			line += "switched off (" + d.name + "); " + r.off
		}
		lines = append(lines, line)
	}
	return append(lines, loopCable+", from the headphone output to the line input: no program can see it, so you name its devices yourself"), ready
}
