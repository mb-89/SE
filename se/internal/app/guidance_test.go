package app

import (
	"slices"
	"strings"
	"testing"

	"se/internal/agent"
	"se/internal/module/modname"
	"se/internal/msg"
	"se/internal/process"
)

// F8.a, F9: the session gets the guidance of the step in work from the installed process, each note with its text, and
// no note of another step.
func TestASessionHoldsTheGuidanceOfItsStep(t *testing.T) {
	x, _ := world(t, true)
	installed, fs := process.InstalledGuidance(process.Full)
	if len(fs) > 0 {
		t.Fatalf("the installed process: %v", fs)
	}
	steps := installed.Steps()
	b := busOf(t, x)
	write := func(module, name string, ms ...msg.Message) {
		t.Helper()
		p, err := b.Port(module)
		if err == nil {
			err = p.Write(name, ms...)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	ms, notes := make([]msg.Message, len(steps)), map[string]bool{}
	for i := range steps {
		ms[i] = &steps[i]
		for n := range steps[i].Texts {
			notes[n] = true
		}
	}
	if len(notes) < 2 {
		t.Fatalf("the installed process has the notes %v: this test compares nothing", notes)
	}
	write(modname.Process, agent.StepsName, ms...)
	p, err := b.Port(modname.Agent)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range steps {
		write(modname.Work, agent.StateName, &msg.State{Type: "state", V: msg.Version("state"), Kind: "status", Values: map[string]any{"step": s.ID}})
		at, lines, err := agent.StepContext(p)
		if err != nil || at != s.ID || len(lines) == 0 {
			t.Fatalf("step %s: %q %q %v", s.ID, at, lines, err)
		}
		for n := range notes {
			if _, own := s.Texts[n]; slices.Contains(lines, n+":") != own {
				t.Errorf("step %s: its own note %s: %v; its context:\n%s", s.ID, n, own, strings.Join(lines, "\n"))
			}
		}
	}
}
