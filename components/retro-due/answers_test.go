package retrodue_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	retrodue "se/components/retro-due"
)

// The recording SE's Python tests answer `se retro-due count` from (tests/go_answers.py) holds
// the component's answers: each recorded request, answered again, gives its recorded answer, so a
// Python test never stands on an answer the component does not give.
func TestTheRecordedAnswersAreTheComponents(t *testing.T) {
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
	for name, entry := range recording.Answers {
		if !reflect.DeepEqual(entry.Words, []string{"retro-due", "count"}) {
			t.Fatalf("%s: the recording of retro-due holds `se %v`", name, entry.Words)
		}
		due, err := retrodue.Answer(bytes.NewReader(entry.Request))
		if err != nil {
			t.Fatalf("%s: the component refuses the recorded request: %v", name, err)
		}
		out, _ := json.Marshal(due)
		var got any
		_ = json.Unmarshal(out, &got)
		if !reflect.DeepEqual(got, entry.Answer) {
			t.Fatalf("%s: the component answers\n%s\nand the recording holds\n%v\nrecord it anew with `uv run python tests/go_answers.py record`", name, out, entry.Answer)
		}
	}
}

// The verb reads its request whole: a request that is no JSON, or names a moment that is no RFC
// 3339 time, is refused, naming why.
func TestTheVerbRefusesARequestItCannotRead(t *testing.T) {
	if _, err := retrodue.Answer(bytes.NewReader([]byte("{"))); err == nil {
		t.Fatal("a request that is no JSON answers, and wants its refusal")
	}
	if _, err := retrodue.Answer(bytes.NewReader([]byte(`{"now": "yesterday"}`))); err == nil {
		t.Fatal("a now that is no time answers, and wants its refusal")
	}
}
