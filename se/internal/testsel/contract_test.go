package testsel

import (
	"encoding/json"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// The contract tests of programs/run for its caller, the instance checks (verification.md, CK3.1: programs/run 2).

// reply is a scripted answer of programs/run with the text.
func reply(t *testing.T, text string) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(map[string]any{"answer": map[string]any{"type": "answer", "v": msg.Version("answer"),
		"text": text, "needs_person": false}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// selectOnHub runs a one-file change with the programs of x sent as programs/run on a fake hub, as the instance
// checks. The door under ViaHub knows no program: every run must go through the hub.
func selectOnHub(t *testing.T) (*fakehub.Hub, Outcome, error) {
	t.Helper()
	x, tree, _, _ := goWorld(t)
	h := fakehub.New(t, "checks")
	list, _ := json.Marshal(map[string]any{"args": map[string]any{"program": "go", "args": goListArgs()}})
	run, _ := json.Marshal(map[string]any{"args": map[string]any{"program": "go",
		"args": []string{"test", "-json", "-count=1", "-run", "^(TestB)$", "m/b"}}})
	h.Script(fakehub.Call{Name: "programs/run", Ask: list, Reply: reply(t, goList)},
		fakehub.Call{Name: "programs/run", Ask: run, Reply: reply(t, `{"Action":"pass","Package":"m/b","Test":"TestB"}`+"\n")})
	x.Programs = ViaHub(programs.NewFake(), h.Port())
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t1")
	return h, o, err
}

// Sends within assume: each ask the instance sends is one PR1's Runner takes, which refuses any ask outside
// assume before it runs (close({program: go | vale | git-cliff | jj, args: [...string]})).
func TestContractProgramsRunSendsWithinAssume(t *testing.T) {
	h, _, err := selectOnHub(t)
	if err != nil {
		t.Fatal(err)
	}
	made := h.Made()
	if len(made) != 2 {
		t.Fatalf("%d calls, want go list and go test: %+v", len(made), made)
	}
	door := programs.NewFake()
	door.TeachProgram("go", func([]string, string) sio.Result { return sio.Result{} })
	r := programs.NewRunner(door)
	for _, c := range made {
		var q msg.Request
		if err := json.Unmarshal(c.Ask, &q); err != nil {
			t.Fatalf("ask %s: %v", c.Ask, err)
		}
		if _, err := r.Run(&q); err != nil {
			t.Errorf("outside assume: %s: %v", c.Ask, err)
		}
	}
}

// Takes the answer of example "vale on the changed prose": the scripted answers of programs/run are taken; the
// caller does not fail and reads the result from the answer's text.
func TestContractProgramsRunTakesTheAnswer(t *testing.T) {
	h, o, err := selectOnHub(t)
	if err != nil || o.Passed != 1 || len(o.Tests) != 1 || o.Tests[0].ID != "b/b_test.go::TestB" {
		t.Fatalf("%+v %v", o, err)
	}
	h.Done()
	// A refusal of programs/run is a note with the refusal's cause: in doubt, no Go test is affected (F29).
	x, tree, _, _ := goWorld(t)
	h = fakehub.New(t, "checks")
	h.Script(fakehub.Call{Name: "programs/run", Reply: json.RawMessage(
		`{"refused": {"cause": "go is not installed", "expectation": "go on the PATH", "remedy": "RUNME setup repair"}}`)})
	x.Programs = ViaHub(programs.NewFake(), h.Port())
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	o, err = SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t2")
	if err != nil || o.Selected != 0 || !strings.Contains(strings.Join(noteCauses(o), " "), "go is not installed") {
		t.Errorf("refused: %+v %v", o, err)
	}
	h.Done()
}

func noteCauses(o Outcome) []string {
	var out []string
	for _, n := range o.Notes {
		out = append(out, n.Cause)
	}
	return out
}
