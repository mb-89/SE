package fleet_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"se/components/fleet"
)

// The recording SE's Python tests answer `se fleet check` from (tests/go_answers.py) holds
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
		if !reflect.DeepEqual(entry.Words, []string{"fleet", "check"}) {
			t.Fatalf("%s: the recording of fleet holds `se %v`", name, entry.Words)
		}
		found, err := fleet.Answer(bytes.NewReader(entry.Request))
		if err != nil {
			t.Fatalf("%s: the component refuses the recorded request: %v", name, err)
		}
		out, _ := json.Marshal(found)
		var got any
		_ = json.Unmarshal(out, &got)
		if !reflect.DeepEqual(got, entry.Answer) {
			t.Fatalf("%s: the component answers\n%s\nand the recording holds\n%v\nrecord it anew with `uv run python tests/go_answers.py record`", name, out, entry.Answer)
		}
	}
}

// The verb reads its request whole: a request that is no JSON, names a moment that is no RFC 3339
// time or a Started key that is no issue number, is refused, naming why.
func TestTheVerbRefusesARequestItCannotRead(t *testing.T) {
	if _, err := fleet.Answer(bytes.NewReader([]byte("{"))); err == nil {
		t.Fatal("a request that is no JSON answers, and wants its refusal")
	}
	if _, err := fleet.Answer(bytes.NewReader([]byte(`{"now": "yesterday"}`))); err == nil {
		t.Fatal("a now that is no time answers, and wants its refusal")
	}
	if _, err := fleet.Answer(bytes.NewReader([]byte(`{"started": {"x": {}}}`))); err == nil {
		t.Fatal("a Started key that is no number answers, and wants its refusal")
	}
}
