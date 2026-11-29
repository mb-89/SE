package template

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The recording SE's Python tests answer `se template scaffold` from (tests/go_answers.py) holds
// the engine's answers: each recorded request, a dry run of SE's own code templates as its working
// tree holds them, answered again gives its recorded answer, so a Python test never stands on an
// answer the engine does not give.
func TestTheRecordedAnswersAreTheEngines(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "answers.json"))
	if err != nil {
		t.Fatalf("the recording: %v; record it with `uv run python tests/go_answers.py record`", err)
	}
	var recording struct {
		Answers map[string]struct {
			Words   []string        `json:"words"`
			Request json.RawMessage `json:"request"`
			Answer  any             `json:"answer"`
		} `json:"answers"`
	}
	if err := json.Unmarshal(data, &recording); err != nil {
		t.Fatal(err)
	}
	if len(recording.Answers) == 0 {
		t.Fatal("the recording holds no answer")
	}
	serving(t, filepath.Join("..", ".."), SERepository, "", true)
	for name, entry := range recording.Answers {
		if !reflect.DeepEqual(entry.Words, []string{"template", "scaffold"}) {
			t.Fatalf("%s: the recording of template holds `se %v`", name, entry.Words)
		}
		found, err := Ask(context.Background(), "scaffold", bytes.NewReader(entry.Request))
		if err != nil {
			t.Fatalf("%s: the engine refuses the recorded request: %v", name, err)
		}
		out, _ := json.Marshal(found)
		var got any
		_ = json.Unmarshal(out, &got)
		if !reflect.DeepEqual(got, entry.Answer) {
			t.Fatalf("%s: the engine answers\n%s\nand the recording holds\n%v\nrecord it anew with `uv run python tests/go_answers.py record`", name, out, entry.Answer)
		}
	}
}
