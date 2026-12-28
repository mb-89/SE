package checks

import (
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	wstate "se/internal/work/state"
)

// ExampleRule is the rule of a requirement with no example (story 3, F8.c): a warning, so the work goes on.
const ExampleRule = string(errid.RequirementExample)

// noExample gives a finding for each requirement of the file p that names no concrete input or output. The process model says
// which items of which file owe one.
func noExample(_ sio.IO, t *checkRun, p string, b []byte) []Finding {
	return inHolds(t, p, b, func(_ []msg.Hold, h msg.Hold, text string) (out []Finding) {
		for _, l := range wstate.NoExample(h, text) {
			out = append(out, Finding{Line: l.Line, Cause: l.ID + " has no example",
				Remedy: "write in its check one input and the output you expect, with their values; ask the person when you do not know them"})
		}
		return out
	})
}

// offForm gives a finding for each thing that an item of the file p lacks, where the process model asks for it on saving. It says what
// the end of the step says, for it reads the whole output as the step does, and only names the file.
func offForm(_ sio.IO, t *checkRun, p string, b []byte) []Finding {
	return inHolds(t, p, b, func(holds []msg.Hold, h msg.Hold, _ string) (out []Finding) {
		for _, l := range t.savedFaults(holds, h)[p] {
			out = append(out, Finding{Line: l.Line, Cause: l.Says, Remedy: "write it there; the step does not end before"})
		}
		return out
	})
}

// savedFaults gives what the items of the output of h lack, by file (wstate.SavedFaults), read once in a run. The findings of a file
// then rest on every file of the output.
func (t *checkRun) savedFaults(holds []msg.Hold, h msg.Hold) map[string][]wstate.Lack {
	if h.Items == nil || !h.Items.Saved {
		return nil
	}
	file, _ := wstate.PlaceOf(h.In)
	t.rests.output = append(t.rests.output, strings.TrimSuffix(file, "/"))
	key := h.In + " " + h.Items.Prefix
	if found, ok := t.saved[key]; ok {
		return found
	}
	found, err := wstate.SavedFaults(holds, h, t.x.Files)
	if err != nil {
		t.miss(string(errid.RequirementForm), err)
	}
	t.saved[key] = found
	return found
}

// inHolds runs find on the text of the file p for each hold of the process model whose output the file is, or is a part of. The lines
// of the findings count from the start of the file.
func inHolds(t *checkRun, p string, b []byte, find func(holds []msg.Hold, h msg.Hold, text string) []Finding) []Finding {
	if !t.se() {
		return nil
	}
	var out []Finding
	for _, s := range t.steps() { // none when the model cannot be read: that has a finding of its own
		for _, h := range s.Holds {
			file, heading := wstate.PlaceOf(h.In)
			if p != file && !(strings.HasSuffix(h.In, "/") && strings.HasPrefix(p, h.In)) {
				continue
			}
			text, before := string(b), 0
			if heading != "" {
				text, before, _ = wstate.Below(text, heading)
			}
			for _, f := range find(s.Holds, h, text) {
				f.Line += before
				out = append(out, f)
			}
		}
	}
	return out
}

// level gives the level of the rule in the settings of the project (rule.<id>.level), else the given one, and false for off.
func (t *checkRun) level(rule, given string) (string, bool) { return LevelOf(t.x, rule, given) }

// LevelOf gives the level of the rule in the settings of the project of x (rule.<id>.level), else the given one, and false
// for off.
func LevelOf(x sio.IO, rule, given string) (string, bool) {
	p, err := portOf(x)
	if err != nil || p == nil {
		return given, true
	}
	v, err := p.Read(SettingsName)
	if err != nil {
		return given, true
	}
	return api.LevelOf(v, rule, given)
}
