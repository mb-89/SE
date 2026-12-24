package checks

import (
	"strings"

	"se/internal/checks/finds"
	"se/internal/errid"
	sio "se/internal/io"
	wstate "se/internal/work/state"
)

// ExampleRule is the rule of a requirement with no example (story 3, F8.c): a warning, so the work goes on.
const ExampleRule = string(errid.RequirementExample)

// noExample gives a finding for each requirement of the file p that names no concrete input or output. The process model says
// which items of which file owe one.
func noExample(x sio.IO, t *checkRun, p string, b []byte) []finds.Finding {
	if !t.IsSE() {
		return nil
	}
	var out []finds.Finding
	for _, s := range t.Steps() { // none when the model cannot be read: that has a finding of its own
		for _, h := range s.Holds {
			if p != h.In && !(strings.HasSuffix(h.In, "/") && strings.HasPrefix(p, h.In)) {
				continue
			}
			for _, l := range wstate.NoExample(h, string(b)) {
				out = append(out, finds.Finding{Line: l.Line, Cause: l.ID + " has no example",
					Remedy: "write in its check one input and the output you expect, with their values; ask the person when you do not know them"})
			}
		}
	}
	return out
}

// level gives the level of the rule in the settings of the project (rule.<id>.level), else the given one, and false for off. The
// run reads the settings once.
func (t *checkRun) level(rule, given string) (string, bool) {
	if t.levels == nil {
		t.levels = finds.LevelsOf(t.X)
	}
	return t.levels(rule, given)
}
