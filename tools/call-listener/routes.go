// serves: F60

package main

import (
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

// The routes: the ways that bring what is played on this computer into a recording device, so that a dictation app can
// record it. None needs administrator rights at the time of the call.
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

// find gives the recording device of a route, one that is on before one that is not; false when the computer has none.
func find(kind string, ds []device) (device, bool) {
	var best device
	found := false
	for _, d := range ds {
		if !d.records || marked(kind, d) == "" {
			continue
		}
		if !found || best.state != isOn && d.state == isOn {
			best, found = d, true
		}
	}
	return best, found
}

// report gives a line for each route, with what a person can do for it, and whether one is ready.
func report(ds []device) (lines []string, ready bool) {
	for _, r := range []struct{ kind, about, off, none string }{
		{stereoMix, "a recording device of many sound cards",
			"switch it on: Settings, System, Sound, More sound settings, Recording, right-click in the list, Show Disabled Devices, right-click it, Enable",
			"this sound card offers none"},
		{cable, "a driver with a recording device and a playback device",
			"switch it on in the sound settings, on the page Recording", "your IT can install one with a signed driver, such as VB-CABLE"},
	} {
		d, ok := find(r.kind, ds)
		line := r.kind + ", " + r.about + ": "
		switch {
		case !ok:
			line += "not on this computer; " + r.none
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
