package main

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/testkit/hubkit"
	wstate "se/internal/work/state"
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
	h := hubkit.New(t, process.ModuleName)
	stop := startSteps(tree, nil, h.Hub(), "/home/.se/modules")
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

// F37.b: a new change request stands at its step as soon as its file is there.
func TestTheStepsNameANewChangeRequest(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	_ = tree.Seed("process/model.cue", []byte(sampleModel("a")))
	h := hubkit.New(t, process.ModuleName)
	defer startSteps(tree, nil, h.Hub(), "/home/.se/modules")()
	at := func() []string { return h.Read("steps/resolved").Messages[0].(*msg.Step).Changes }
	if got := at(); got != nil {
		t.Fatalf("at open: %v", got)
	}
	r := wstate.Request{ID: "CR-4", Enters: "a", State: "open", Idea: "an idea"}
	_ = tree.Seed(r.Path(), r.Text())
	h.GivenMessages("items/changed", &msg.Item{Type: "item", V: msg.Version("item"), Path: r.Path(), Hash: "h", Fields: map[string]any{}})
	for end := time.Now().Add(3 * time.Second); len(at()) == 0 && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
	}
	if got := at(); !slices.Equal(got, []string{"CR-4"}) {
		t.Errorf("the step has %v", got)
	}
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
	h := hubkit.New(t, process.ModuleName)
	tell := func(source, value string) {
		h.GivenMessages("settings/effective", &msg.Settings{Type: "settings", V: msg.Version("settings"), Key: process.SizeKey,
			Value: value, Source: source, By: "se", Why: "a test"})
	}
	size("small")
	tell("project", "small")
	defer startSteps(tree, nil, h.Hub(), "/home/.se/modules")()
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

// A project whose commits hold steps of the full process goes on with it. When the person then sets the size small, which is the
// default too, the running SE takes the small one, and the full one again when the line goes.
func TestTheStepsFollowASizeThatIsTheDefault(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	seed := func(p, text string) {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	const none, small = "project:\n  name: p\n", "project:\n  name: p\ncomponents: {se: {config: {process: {process.size: small}}}}\n"
	seed("se.yaml", none)
	seed("ch6/work-packages/a.md", "a\n")
	if _, err := g.Commit("a step", sio.Trailers{{Key: "SE-Step", Value: "6.4"}}, []string{"se.yaml", "ch6/work-packages/a.md"}); err != nil {
		t.Fatal(err)
	}
	h := hubkit.New(t, process.ModuleName)
	tell := func(source string) {
		h.GivenMessages("settings/effective", &msg.Settings{Type: "settings", V: msg.Version("settings"), Key: process.SizeKey,
			Value: "small", Source: source, By: "se", Why: "a test"})
	}
	tell("default")
	defer startSteps(tree, g, h.Hub(), "/home/.se/modules")()
	has := func(id string) bool {
		return slices.ContainsFunc(h.Read("steps/resolved").Messages, func(m msg.Message) bool { return m.(*msg.Step).ID == id })
	}
	if !has("6.4") {
		t.Fatal("the project does not go on with the full process")
	}
	for _, c := range []struct{ yaml, source, step string }{{small, "project", "need"}, {none, "default", "6.4"}} {
		seed("se.yaml", c.yaml)
		tell(c.source)
		for end := time.Now().Add(5 * time.Second); !has(c.step) && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		}
		if !has(c.step) {
			t.Errorf("the size from the %s: no step %s", c.source, c.step)
		}
	}
}

// A model that does not load has no steps, and findings/process says why: the steps of the last good model do not stay.
func TestABrokenModelHasNoSteps(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	h := hubkit.New(t, process.ModuleName)
	for _, c := range []struct {
		src           string
		steps, faults int
	}{{sampleModel("a"), 1, 0}, {"broken {", 0, 1}, {sampleModel("a"), 1, 0}} {
		if err := tree.Seed("process/model.cue", []byte(c.src)); err != nil {
			t.Fatal(err)
		}
		startSteps(tree, nil, h.Hub(), "/home/.se/modules")()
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

// F66.c: an installed module that se.yaml names adds its setting and its help with no new build of SE. A module with a broken
// manifest, or with a key of SE, adds nothing, and a finding names it. A project with no module writes nothing.
func TestAnInstalledModuleAddsItsSettings(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}, Home: "/home", Install: "/home/.se"})
	seed := func(p, text string) {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	manifest := func(name, short, key string) string {
		return "template: manifest/1\nelement: " + name + "\nshort: " + short + "\nparameters:\n  - key: " + key +
			"\n    schema: int | *3\n    help: how often it says it\n"
	}
	seed("se.yaml", "project:\n  name: p\n")
	seed("/home/.se/modules/echo/module.yaml", manifest("echo", "ech", "echo.times"))
	seed("/home/.se/modules/twice/module.yaml", manifest("twice", "twi", "process.size"))
	h := hubkit.New(t, process.ModuleName)
	defer startSteps(tree, nil, h.Hub(), "/home/.se/modules")()
	keys := func() (out []string) {
		for _, m := range h.Read("registry/manifests").Messages {
			ps, _ := m.(*msg.Item).Fields["parameters"].([]any)
			for _, p := range ps {
				if k, _ := p.(map[string]any)["key"].(string); k == "echo.times" || k == "process.size" {
					out = append(out, k)
				}
			}
		}
		return out
	}
	if h.Read("registry/manifests").Provided {
		t.Error("a project with no module has a list of manifests of its own")
	}
	seed("se.yaml", "project:\n  name: p\ncomponents:\n  echo: {version: \"1\"}\n  twice: {version: \"1\"}\n  gone: {version: \"1\"}\n")
	h.GivenMessages("files/changed", &msg.State{Type: "state", V: msg.Version("state"), Kind: "files", Values: map[string]any{"mark": "2"}})
	for end := time.Now().Add(5 * time.Second); len(keys()) < 2 && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
	}
	if got := keys(); !slices.Contains(got, "echo.times") || len(got) != 2 {
		t.Errorf("the keys %v; want the one of echo beside the one of SE", got)
	}
	var said []string
	for _, m := range h.Read("findings/process").Messages {
		if f := m.(*msg.Finding); f.Rule == "prc-016" {
			said = append(said, f.Cause)
		}
	}
	if len(said) != 1 || !strings.Contains(said[0], "the module twice adds nothing") || !strings.Contains(said[0], "process.size") {
		t.Errorf("the findings %q; want one, of twice", said)
	}
}
