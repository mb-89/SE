package app

import (
	"slices"
	"strings"
	"testing"

	"se/internal/agent"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/work"
)

// F8.a, F9: the session gets the guidance of the step in work from the installed process, each note with its text, and
// no note of another step. Which notes a step has is held by the tests of the process (TestInstalledPins).
func TestASessionHoldsTheGuidanceOfItsStep(t *testing.T) {
	x, _ := world(t, true)
	installed, fs := process.InstalledGuidance(process.Full)
	if len(fs) > 0 {
		t.Fatalf("the installed process: %v", fs)
	}
	steps := installed.Steps(nil)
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
	write(process.ModuleName, agent.StepsName, ms...)
	p, err := b.Port(agent.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range steps {
		write(work.ModuleName, agent.StateName, &msg.State{Type: "state", V: msg.Version("state"), Kind: "status", Values: map[string]any{"step": s.ID}})
		at, lines, err := agent.StepContext(p)
		if err != nil || at != s.ID || len(lines) == 0 {
			t.Fatalf("step %s: %q %q %v", s.ID, at, lines, err)
		}
		for n := range notes {
			text, own := s.Texts[n]
			if first, _, _ := strings.Cut(strings.TrimSpace(text), "\n"); own && !strings.Contains(strings.Join(lines, "\n"), first) {
				t.Errorf("step %s: the text of its note %s is not in its context", s.ID, n)
			}
			if slices.Contains(lines, n+":") != own {
				t.Errorf("step %s: its own note %s: %v; its context:\n%s", s.ID, n, own, strings.Join(lines, "\n"))
			}
		}
	}
}
