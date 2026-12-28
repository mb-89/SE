package checks

import (
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	wstate "se/internal/work/state"
)

// ExampleRule is the rule of a requirement with no example (story 3, F8.c): a warning, so the work goes on.
const ExampleRule = string(errid.RequirementExample)

// noExample gives a finding for each requirement of the file p that names no concrete input or output. The process model says
// which items of which file owe one.
func noExample(x sio.IO, t *checkRun, p string, b []byte) []Finding {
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
			for _, l := range wstate.NoExample(h, text) {
				out = append(out, Finding{Line: before + l.Line, Cause: l.ID + " has no example",
					Remedy: "write in its check one input and the output you expect, with their values; ask the person when you do not know them"})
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
