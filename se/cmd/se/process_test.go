package main

import (
	"errors"
	"slices"
	"strconv"
	"strings"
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
	stop := startSteps(tree, nil, h.Hub())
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

// PS1.4, C42: the size of the process changes while the daemon runs, and the steps are then those of the new size: the
// chapters come with full, and go with small. A setting of a session, and one of another key, change nothing.
func TestTheStepsFollowTheSize(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	size := func(s string) {
		if err := tree.Seed("se.yaml", []byte("project:\n  name: p\ncomponents: {se: {config: {process: {process.size: "+s+"}}}}\n")); err != nil {
			t.Fatal(err)
		}
	}
	h := fakehub.New(t, process.ModuleName)
	tell := func(source, value string) {
		h.GivenMessages("settings/effective", &msg.Settings{Type: "settings", V: msg.Version("settings"), Key: process.SizeKey,
			Value: value, Source: source, By: "se", Why: "a test"})
	}
	size("small")
	tell("project", "small")
	defer startSteps(tree, nil, h.Hub())()
	has := func(id string) bool {
		return slices.ContainsFunc(h.Read("steps/resolved").Messages, func(m msg.Message) bool { return m.(*msg.Step).ID == id })
	}
	if !has("need") || has("5.1") {
		t.Fatal("the small process has the step need, and no step 5.1")
	}
	for _, c := range []struct{ size, step, gone string }{{"full", "5.1", "need"}, {"small", "need", "7.4"}} {
		size(c.size)
		tell("project", c.size)
		for end := time.Now().Add(5 * time.Second); !(has(c.step) && !has(c.gone)) && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		}
		if !has(c.step) || has(c.gone) {
			t.Errorf("size %s: step %s is there: %t, step %s: %t; want the first only", c.size, c.step, has(c.step), c.gone, has(c.gone))
		}
		// the gates as they are defined, each with its preparation and the folder of its report (F61.a, F61.c)
		gates := h.Read("steps/gates").Messages
		if want := map[string]int{"full": 7}[c.size]; len(gates) != want {
			t.Errorf("size %s: %d gates; want %d", c.size, len(gates), want)
		}
		for i, m := range gates {
			g, prep := m.(*msg.Step), []string{"1.10", "2.4", "3.5", "4.5", "5.7", "6.9", "7.5"}[i]
			if n := strconv.Itoa(i + 1); g.ID != "gate-"+n || g.State != "" || !slices.Equal(g.Inputs, []string{prep}) || !slices.Equal(g.Owns, []string{"ch" + n + "/gate/"}) {
				t.Errorf("gate %d: %+v", i+1, g)
			}
		}
	}
}

// The person names another place for the output of a step, and the steps follow with no edit of the process.
func TestTheStepsFollowThePlaces(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	h := fakehub.New(t, process.ModuleName)
	defer startSteps(tree, nil, h.Hub())()
	owns := func() string {
		for _, m := range h.Read("steps/resolved").Messages {
			if s := m.(*msg.Step); s.ID == "need" {
				return strings.Join(s.Owns, ",")
			}
		}
		return ""
	}
	if got := owns(); got != "docs/need.md" {
		t.Fatalf("with no setting: %q", got)
	}
	if err := tree.Seed("se.yaml", []byte("project: {}\nprocess:\n  outputs: need = requirements/\n")); err != nil {
		t.Fatal(err)
	}
	h.GivenMessages("settings/effective", &msg.Settings{Type: "settings", V: msg.Version("settings"), Key: process.OutputsKey,
		Value: "need = requirements/", Source: "project", By: "se", Why: "a test"})
	for end := time.Now().Add(5 * time.Second); owns() != "requirements/" && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
	}
	if got := owns(); got != "requirements/" {
		t.Errorf("after the setting: %q", got)
	}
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
		startSteps(tree, nil, h.Hub())()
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

// noRead is a file door on which each read of a file fails.
type noRead struct{ *files.Fake }

func (noRead) Read(string) ([]byte, error) { return nil, errors.New("planted") }

// T3 of PS1.6: the digest that starts a new write of the steps follows the files of the model, not each file of
// process/. A model that cannot be read has a digest of its own, so a later good read writes the steps.
func TestModelSumFollowsCUEOnly(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	sum := func(p, text string) string {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
		return modelSum(tree)
	}
	first := sum("process/a.cue", "a")
	if sum("process/README.md", "one") != first || sum("process/README.md", "two") != first {
		t.Error("a changed process/README.md changes the digest")
	}
	if modelSum(noRead{tree}) == first {
		t.Error("a model that cannot be read has the digest of the good one")
	}
	if sum("process/a.cue", "b") == first {
		t.Error("a changed process/a.cue keeps the digest")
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
