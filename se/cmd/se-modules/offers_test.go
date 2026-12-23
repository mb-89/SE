package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"se/internal/agent/typed"
	"se/internal/app"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	processpart "se/internal/process/part"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
	"se/internal/testkit/offers"
	"se/internal/vc"
	"se/internal/work"
)

// startParts starts the parts of the modules that answer from the folder top alone, on the hub h.
func startParts(t *testing.T, env map[string]string, top string, h sio.Hub) {
	t.Helper()
	stops := []func(){startSettings(disk(nil, env, top), h, clock.Real{}), processpart.Steps(disk(nil, env, top), gitOf(nil, top), h),
		startVCRead(gitOf(nil, top), nil, env, top, h, vc.NewIDs())}
	for _, a := range append(app.Answerers(), pagesAnswers(), helpAnswers()) {
		stops = append(stops, startAnswers(nil, env, top, h, a))
	}
	stops = append(stops, startItems(nil, env, top, h, false), work.Start(top, disk(nil, env, top), h))
	t.Cleanup(func() {
		for _, stop := range slices.Backward(stops) {
			stop()
		}
	})
}

// SE offers only what works: each command of the shell, each tool of the agent and each skill gives a result or a
// refusal with its remedy, and none says that it is not built. The hub is in this process, and the
// repository in memory. Some requests have no answerer here, as the documents: TestRealOffersAnswer asks them.
func TestOffersAnswer(t *testing.T) {
	dir := t.TempDir()
	var opened []*vcs.Real
	env := map[string]string{"HOME": t.TempDir(), "PATH": os.Getenv("PATH")}
	bus, err := hubkit.Machine(t, clock.Real{}).Own(clock.Real{}, "test", hubkit.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer bus.Close()
	hb := hub.Kept(bus) // each command closes the hub that it got
	x := modules(dir, env, &opened, func(string) sio.Hub { return hb }, nil)
	defer closeAll(opened)
	owned := resolve.BuiltinTable()
	tree := files.NewFake(files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local})
	if err := tree.Seed("se.yaml", []byte("project:\n  name: demo\n")); err != nil {
		t.Fatal(err)
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	x.Files, x.VCS, x.Programs = tree, g, programs.NewFake()
	startParts(t, env, dir, hb)
	run := func(stdin string, words ...string) string {
		var out, errs strings.Builder
		app.Run(words, strings.NewReader(stdin), &out, &errs, x)
		return out.String() + errs.String()
	}
	hosted := []string{"doc/create", "doc/patch", "doc/get", "doc/render", "notes/add", "pages/form", "pages/snapshot", "hub/services"} // the documents, the store on disk and the hub itself
	check := func(o offers.Offer, got string) {
		t.Helper()
		if m := offers.DeadEnd().FindString(got); got == "" || m != "" && !(strings.HasPrefix(m, "no ") && slices.Contains(hosted, o.Tool.Request)) {
			t.Errorf("%s is offered and nothing answers it: %q", o.Name, got)
		}
	}
	for _, o := range offers.Of(t, resolve.PlaceShell) {
		check(o, run("", o.Words()...))
	}
	tools := offers.Of(t, resolve.PlaceTool)
	lines := strings.Split(strings.TrimSpace(run(offers.Calls(t, tools), "mcp")), "\n")
	if len(lines) != len(tools) {
		t.Fatalf("%d answers for %d tools: %q", len(lines), len(tools), lines)
	}
	for i, o := range tools {
		check(o, lines[i])
	}
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range offers.Of(t, resolve.PlaceSession) {
		if o.Tool.NeedsAgent {
			offers.ViaAgent(t, o)
			continue
		}
		a, ok := (typed.Hook{Tools: reg, Hub: x.Hub}).Typed(sio.Event{Kind: "typed-command", Chat: "s-1",
			Name: "se:" + o.Tool.Name, Args: strings.Join(o.Words()[len(strings.Fields(o.Tool.Name)):], " ")})
		if !ok {
			t.Errorf("%s: no answer to the person", o.Name)
		}
		check(o, fmt.Sprintf("%+v", a))
	}
}
