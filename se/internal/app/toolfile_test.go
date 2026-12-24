package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/toolfile"
)

// withSample gives an SE project with the sample tool file, called greeter.
func withSample(t *testing.T) (doorset.IO, func(path, text string)) {
	t.Helper()
	x, tree := world(t, true)
	b, err := os.ReadFile("../toolfile/testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	seed := func(path, text string) {
		if err := tree.Seed(path, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	sum := sha256.Sum256(b)
	seed("tools/greeter.html", string(b))
	seed("se.yaml", "project: {}\ncomponents:\n  greeter:\n    source: tools/greeter.html\n    version: 1.2.0\n    sha256: "+hex.EncodeToString(sum[:])+"\n")
	x.Calls = doorset.Calls{toolfile.Call: toolfile.Of(nil)}
	x.Programs.(*programs.Fake).TeachProgram("node", func(args []string, _ string) sio.Result {
		return sio.Result{Stdout: "ran " + strings.Join(args, " ") + "\n", Exit: 5}
	})
	return x, seed
}

// agentTools gives the tools of the agent, and what the call of one gives.
func agentTools(t *testing.T, x doorset.IO, call string) (names []string, answer string, refused bool) {
	t.Helper()
	in := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}` + "\n" + `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":` + call + "}\n"
	code, out, errs := run(x, in, "mcp")
	ls := strings.Split(strings.TrimSpace(out), "\n")
	if code != 0 || len(ls) != 2 {
		t.Fatalf("se mcp: %d %q %q", code, out, errs)
	}
	var list struct {
		Result struct{ Tools []struct{ Name string } }
	}
	var said struct {
		Result struct {
			Content []struct{ Text string }
			IsError bool
		}
	}
	if err := json.Unmarshal([]byte(ls[0]), &list); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(ls[1]), &said); err != nil {
		t.Fatal(err)
	}
	for _, tl := range list.Result.Tools {
		names = append(names, tl.Name)
	}
	if len(said.Result.Content) > 0 {
		answer = said.Result.Content[0].Text
	}
	return names, answer, said.Result.IsError
}

// T2 of TF2 (F66.b): the commands of a tool file stand in the shell, in the help and among the tools of the agent; one that
// is only the person's is no tool of the agent, and an agent's shell does not run it.
// serves: F66.b
func TestCommandsInEachPlace(t *testing.T) {
	x, seed := withSample(t)
	if code, out, errs := run(x, "", "tool", "greeter", "greet", "bob", "-x"); code != 5 || out != "ran tools/greeter.html greet bob -x\n" {
		t.Errorf("se tool greeter greet: %d %q %q", code, out, errs)
	}
	for _, args := range [][]string{{"-h"}, {"tool", "greeter", "-h"}} {
		_, out, _ := run(x, "", args...)
		if !strings.Contains(out, "tool greeter greet") || !strings.Contains(out, "Greets the name") || strings.Contains(out, "tool greeter serve") {
			t.Errorf("se %v lists:\n%s", args, out)
		}
	}
	if _, out, _ := run(x, "", "tool", "greeter", "greet", "-h"); !strings.Contains(out, "Usage: greet <name>") {
		t.Errorf("the help of the command:\n%s", out)
	}
	if code, out, _ := run(x, "", "tool", "greeter", "sign"); code != 5 || !strings.Contains(out, "sign") {
		t.Errorf("the person's own command: %d %q", code, out)
	}
	p, err := busOf(t, x).Port(toolfile.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := p.Answer(toolfile.RunName, func(ask msg.Message) ([]msg.Message, error) {
		b, _ := json.Marshal(ask.(*msg.Request).Args)
		return []msg.Message{&msg.Answer{Text: string(b)}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	const call = `{"name":"se_tool_greeter_greet","arguments":{"args":["bob"]}}`
	names, answer, refused := agentTools(t, x, call)
	if refused || answer != `{"args":["bob"],"command":"greet","tool":"greeter"}` {
		t.Errorf("the call of the agent: %q %v", answer, refused)
	}
	if !slices.Contains(names, "se_tool_greeter_greet") || slices.Contains(names, "se_tool_greeter_sign") || slices.Contains(names, "se_tool_greeter_serve") {
		t.Errorf("the tools of the agent: %v", names)
	}
	seed(".mcp.json", `{"mcpServers": {"greeter": {"command": "node", "args": ["tools/greeter.html", "mcp"]}}}`)
	if names, _, _ := agentTools(t, x, call); slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "se_tool_greeter") }) {
		t.Errorf("the agent has the commands twice: %v", names)
	}
	x.Env = harness.WithChat(x.Env, "c1")
	if code, out, errs := run(x, "", "tool", "greeter", "sign"); code == 0 || code == 5 || !strings.Contains(errs, "only the person runs se tool greeter sign") {
		t.Errorf("an agent signs: %d %q %q", code, out, errs)
	}
}

// F66.d in the shell: a file with another hash says so at each call, and the other commands of SE go on.
func TestARefusedToolFileSaysWhy(t *testing.T) {
	x, seed := withSample(t)
	seed("tools/greeter.html", "another file")
	if code, _, errs := run(x, "", "tool", "greeter", "greet"); code == 0 || !strings.Contains(errs, "has the hash") {
		t.Errorf("se tool greeter greet: %d %q", code, errs)
	}
	if code, out, errs := run(x, "", "-h"); code != 0 || !strings.Contains(out, "note") || !strings.Contains(out, "tool greeter") {
		t.Errorf("se -h: %d %q %q", code, out, errs)
	}
}
