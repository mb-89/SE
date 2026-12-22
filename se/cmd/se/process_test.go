package main

import (
	"testing"
	"time"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/testkit/fakehub"
)

// T5 (PS1.5): the steps part writes the steps of a project's model at open, and again after items/changed names a
// changed file of the model.
func TestProcessPartWritesSteps(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	seed := func(src string) {
		if err := tree.Seed("process/model.cue", []byte(src)); err != nil {
			t.Fatal(err)
		}
	}
	seed(sampleModel("a"))
	h := fakehub.New(t, process.ModuleName)
	stop := startSteps(tree, h.Hub())
	defer stop()
	ids := func() []string {
		var out []string
		for _, m := range h.Read("steps/resolved").Messages {
			out = append(out, m.(*msg.Step).ID)
		}
		return out
	}
	if got := ids(); len(got) == 0 || got[0] != "a" {
		t.Fatalf("steps at open %v; want the step a", got)
	}
	seed(sampleModel("b"))
	h.GivenMessages("items/changed", &msg.Item{Type: "item", V: msg.Version("item"), Path: "process/model.cue",
		Template: "", Hash: "h2", Fields: map[string]any{}})
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if got := ids(); len(got) > 0 && got[0] == "b" {
			return
		}
	}
	t.Errorf("steps after the change %v; want the step b", ids())
}

// A model that does not load has no steps, and findings/process says why: the steps of the last good model do not stay.
func TestABrokenModelHasNoSteps(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	h := fakehub.New(t, process.ModuleName)
	for _, c := range []struct {
		src           string
		steps, faults int
	}{{sampleModel("a"), 1, 0}, {"broken {", 0, 1}, {sampleModel("a"), 1, 0}} {
		if err := tree.Seed("process/model.cue", []byte(c.src)); err != nil {
			t.Fatal(err)
		}
		startSteps(tree, h.Hub())()
		steps, faults := h.Read("steps/resolved"), h.Read("findings/process")
		if len(steps.Messages) != c.steps || len(faults.Messages) != c.faults {
			t.Errorf("%.8q: %d steps, %d findings; want %d, %d", c.src, len(steps.Messages), len(faults.Messages), c.steps, c.faults)
		}
		for _, m := range faults.Messages {
			if f := m.(*msg.Finding); f.Path != "process/model.cue" {
				t.Errorf("the finding names %q; want the path in the project", f.Path)
			}
		}
	}
}

// sampleModel is a project's process model of one step, id.
func sampleModel(id string) string {
	return `package model

#Kickoff: #StepDef & {
	#params: close({chapter: string})
	with: #params
	tags: {kickoff: true}
	owns: ["\(with.chapter)/goals.md"]
}

uses: {"` + id + `": #Kickoff & {with: chapter: "x"}}
`
}
