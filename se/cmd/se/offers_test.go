package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/agent/typed"
	"se/internal/app"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	side "se/internal/tools"
)

// offer is one thing that SE offers: a command of the shell, a tool of the agent, or a skill (/se:<name>).
type offer struct {
	name string // as the one who calls it writes it
	tool resolve.Tool
	args map[string]any // a value for each input that must be given
}

// words are the words of the offer's command line after se.
func (o offer) words() []string {
	out := strings.Fields(o.tool.Name)
	for _, in := range o.tool.Inputs {
		if v, ok := o.args[in.Name]; ok {
			if !in.Positional {
				out = append(out, "--"+in.Name)
			}
			out = append(out, fmt.Sprint(v))
		}
	}
	return out
}

// offers gives what the manifests offer in the place, each with a value for the inputs it must get. The values need
// not be right: a refusal is an answer.
func offers(t *testing.T, place string) []offer {
	t.Helper()
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	var out []offer
	for _, tool := range reg.In(place) {
		o := offer{name: map[string]string{resolve.PlaceShell: "se " + tool.Name, resolve.PlaceTool: tool.AgentName(),
			resolve.PlaceSession: "/se:" + tool.Name}[place], tool: tool, args: map[string]any{}}
		for _, in := range tool.Inputs {
			switch {
			case !in.Required && in.Name != "name": // se new with a name leaves the project as it is
			case len(in.Values) > 0:
				o.args[in.Name] = in.Values[0]
			default:
				o.args[in.Name] = map[string]string{"prefix": "RSK", "key": "workers.cap", "value": "3"}[in.Name]
				if o.args[in.Name] == "" {
					o.args[in.Name] = "demo"
				}
			}
		}
		out = append(out, o)
	}
	return out
}

// callsOf gives the lines of an agent that calls each tool, and typedOf the event of a person who types the command.
func callsOf(t *testing.T, os []offer) string {
	t.Helper()
	var b strings.Builder
	for i, o := range os {
		line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": i, "method": "tools/call",
			"params": map[string]any{"name": o.name, "arguments": o.args}})
		if err != nil {
			t.Fatal(err)
		}
		b.Write(append(line, '\n'))
	}
	return b.String()
}

// deadEnd is what an offer answers that nothing answers.
func deadEnd() *regexp.Regexp {
	return regexp.MustCompile(`not built|not implemented|no responder answers|no answer of the hub`)
}

// viaAgent checks that the skill of a command that needs the agent sends the agent to something offered.
func viaAgent(t *testing.T, o offer) {
	t.Helper()
	if !o.tool.In(resolve.PlaceTool) && !o.tool.In(resolve.PlaceShell) {
		t.Errorf("%s: the skill names no tool and no shell command that the agent can run", o.name)
	}
}

// SE offers only what works: each command of the shell, each tool of the agent and each skill gives a result or a
// refusal with its remedy, and none says that it is not built. The wiring is se's own with the hub off; the
// repository is in memory. The requests of the module host (the documents) have no answerer without the
// daemon: TestRealOffersAnswer asks them.
func TestOffersAnswer(t *testing.T) {
	dir := t.TempDir()
	var opened []*vcs.Real
	x := modules(dir, map[string]string{hub.OffEnv: "1", "HOME": t.TempDir()}, &opened, hub.NewStatic(clock.Real{}), nil, time.Time{})
	defer closeAll(opened)
	defer x.Hub.Close()
	owned := resolve.BuiltinTable()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(owned.Owners), Local: owned.Local})
	if err := tree.Seed("se.yaml", []byte("project:\n  name: demo\n")); err != nil {
		t.Fatal(err)
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	x.Files, x.VCS = tree, g
	withSideTool(t, &x)
	run := func(stdin string, words ...string) string {
		var out, errs strings.Builder
		app.Run(words, strings.NewReader(stdin), &out, &errs, x)
		return out.String() + errs.String()
	}
	hosted := []string{"doc/create", "doc/patch", "doc/get", "doc/render", "notes/add", "notes/list", "notes/done", "pages/form", "pages/snapshot"} // the module host and the store on disk
	check := func(o offer, got string) {
		t.Helper()
		if m := deadEnd().FindString(got); got == "" || m != "" && !(strings.HasPrefix(m, "no ") && slices.Contains(hosted, o.tool.Request)) {
			t.Errorf("%s is offered and nothing answers it: %q", o.name, got)
		}
	}
	for _, o := range offers(t, resolve.PlaceShell) {
		check(o, run("", o.words()...))
	}
	tools := offers(t, resolve.PlaceTool)
	lines := strings.Split(strings.TrimSpace(run(callsOf(t, tools), "mcp")), "\n")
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
	for _, o := range offers(t, resolve.PlaceSession) {
		if o.tool.NeedsAgent {
			viaAgent(t, o)
			continue
		}
		a, ok := (typed.Hook{Tools: reg, Hub: x.Hub}).Typed(sio.Event{Kind: "typed-command", Chat: "s-1",
			Name: "se:" + o.tool.Name, Args: strings.Join(o.words()[len(strings.Fields(o.tool.Name)):], " ")})
		if !ok {
			t.Errorf("%s: no answer to the person", o.name)
		}
		check(o, fmt.Sprintf("%+v", a))
	}
}

// sideTool is the tool of SE's copy that the manifests offer.
const sideTool = "call-listener"

// withSideTool gives x a copy of SE with the source of the side tool, and programs that build it and answer for it.
func withSideTool(t *testing.T, x *doorset.IO) {
	t.Helper()
	src := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{side.Cache: side.Owner}})
	if err := src.Seed("tools/"+sideTool+"/go.mod", []byte("module "+sideTool+"\n")); err != nil {
		t.Fatal(err)
	}
	x.Copy = t.TempDir()
	p := programs.NewFake()
	p.Tools = filepath.Join(x.Copy, filepath.FromSlash(side.Cache))
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if slices.Contains(args, "env") {
			return sio.Result{Stdout: "go1.27.0\nlinux\namd64\n"}
		}
		return sio.Result{}
	})
	p.TeachTool(sideTool, func(args []string, _ string) sio.Result {
		return sio.Result{Stdout: "got " + strings.Join(args, " ") + "\n"}
	})
	x.Programs, x.CopyFiles = p, src
}

// The same of the built program with a daemon that it started: here every request has its answerer (SE_REAL=1).
func TestRealOffersAnswer(t *testing.T) {
	d := startWorld(t)
	if err := os.CopyFS(filepath.Join(filepath.Dir(d.bin), "tools", sideTool), os.DirFS("../../../tools/"+sideTool)); err != nil {
		t.Fatal(err) // the copy of SE is the folder above that of the program
	}
	d.commit(t)
	free, port := listen(t)
	free.Close()
	d.door(t, port)
	for i := 0; i < 60 && deadEnd().MatchString(d.run("", d.se, "next")); i++ { // the daemon starts its module host
		<-clock.Real{}.After(500 * time.Millisecond)
	}
	check := func(o offer, got string) {
		t.Helper()
		t.Logf("%s: %q", o.name, got[:min(len(got), 160)])
		if got == "" && o.tool.Name != "pre-push" || deadEnd().MatchString(got) { // pre-push says nothing when nothing stops the push
			t.Errorf("%s is offered and nothing answers it: %q", o.name, got)
		}
	}
	for _, o := range offers(t, resolve.PlaceShell) {
		if o.tool.Name == "showcase" { // it starts the agent of this machine; the smoke test of the stories has a stand-in for it
			continue
		}
		check(o, d.run("", d.se, o.words()...))
	}
	tools := offers(t, resolve.PlaceTool)
	lines := strings.Split(strings.TrimSpace(d.run(callsOf(t, tools), d.se, "mcp")), "\n")
	if len(lines) != len(tools) {
		t.Fatalf("%d answers for %d tools: %q", len(lines), len(tools), lines)
	}
	for i, o := range tools {
		check(o, lines[i])
	}
	hook := d.build(t, "se-hook")
	for _, o := range offers(t, resolve.PlaceSession) {
		if o.tool.NeedsAgent {
			viaAgent(t, o)
			continue
		}
		ev, err := json.Marshal(map[string]any{"session_id": "s-1", "hook_event_name": "UserPromptExpansion", "cwd": d.proj,
			"command_name": "se:" + o.tool.Name, "command_args": strings.Join(o.words()[len(strings.Fields(o.tool.Name)):], " ")})
		if err != nil {
			t.Fatal(err)
		}
		check(o, d.run(string(ev), hook, "--harness", "claude"))
	}
	// The note of the shell and the one that the person typed are open: the retro only shows a note, and closes none. The one of the
	// agent's tool is a third where a session started this test; else it is that of the shell again.
	if got := d.run("", d.se, "status"); !strings.Contains(got, " N 2 ") && !strings.Contains(got, " N 3 ") {
		t.Errorf("se note answers and se status does not count it: %q", got)
	}
	d.proj = t.TempDir() // se new makes a project of an empty folder, and refuses a project
	if err := os.WriteFile(filepath.Join(d.home, ".gitconfig"), []byte("[user]\n\tname = t\n\temail = t@example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := d.run("", d.se, "new", "demo")
	if _, err := os.Stat(filepath.Join(d.proj, "se.yaml")); err != nil {
		t.Errorf("se new demo made no project: %v: %q", err, got)
	}
}
