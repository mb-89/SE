package workqueue_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	workqueue "se/components/work-queue"
)

// The recording SE's Python tests answer `se work-queue answer` from (tests/go_answers.py) holds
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
		if !reflect.DeepEqual(entry.Words, []string{"work-queue", "answer"}) {
			t.Fatalf("%s: the recording of work-queue holds `se %v`", name, entry.Words)
		}
		found, err := workqueue.Answer(bytes.NewReader(entry.Request))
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
