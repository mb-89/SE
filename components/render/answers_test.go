package render

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The recording SE's Python tests answer `se render finding-note` from (tests/go_answers.py) holds
// the component's answers and refusals: each recorded request, answered again, gives its recorded
// answer, or its recorded exit code and stderr, so a Python test never stands on an answer the
// component does not give.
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
			Code    int             `json:"code"`
			Refused *string         `json:"refused"`
		} `json:"answers"`
	}
	if err := json.Unmarshal(data, &recording); err != nil {
		t.Fatal(err)
	}
	if len(recording.Answers) == 0 {
		t.Fatal("the recording holds no answer")
	}
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	for name, entry := range recording.Answers {
		if !reflect.DeepEqual(entry.Words, []string{"render", "finding-note"}) {
			t.Fatalf("%s: the recording of render holds `se %v`", name, entry.Words)
		}
		var out, errs bytes.Buffer
		code := Run(context.Background(), []string{"finding-note", "--se", se}, bytes.NewReader(entry.Request), &out, &errs)
		if entry.Refused != nil {
			if code != entry.Code || errs.String() != *entry.Refused {
				t.Fatalf("%s: the component answers %d %q, the recording holds %d %q", name, code, errs.String(), entry.Code, *entry.Refused)
			}
			continue
		}
		var got any
		if code != 0 || json.Unmarshal(out.Bytes(), &got) != nil || !reflect.DeepEqual(got, entry.Answer) {
			t.Fatalf("%s: the component answers %d\n%s%s\nand the recording holds\n%v\nrecord it anew with `uv run python tests/go_answers.py record`",
				name, code, out.String(), errs.String(), entry.Answer)
		}
	}
}

func TestACallIsParsedAsArgparseReadsItAndRefusedNamingItsUsage(t *testing.T) {
	c, err := parse([]string{"deck", "build", "--destination=d.html", "notes", "--host", "local"})
	if err != nil || c.positional[0] != "notes" || c.value("destination") != "d.html" || c.value("host") != "local" {
		t.Fatalf("%+v %v", c, err)
	}
	for _, args := range [][]string{{"deck", "build", "notes"}, {"deck", "build", "--destination", "d", "--bogus", "x", "notes"},
		{"story-check"}, {"story-check", "a", "b"}, {"nothing"}, {"look", "p", "--shots"}} {
		if _, err := parse(args); err == nil {
			t.Errorf("%v parses", args)
		}
	}
	if c, err := parse([]string{"docs", "--install-html"}); err != nil || !c.on["install-html"] {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestEveryLeadIsACommandOfTheCoreAndSEsCheckoutIsNamedOrRefused(t *testing.T) {
	if len(commands()) != len(leads)+1 {
		t.Fatalf("%d parts for %d leads", len(commands()), len(leads))
	}
	var out, errs bytes.Buffer
	if code := Run(context.Background(), []string{"finding-note", "--se", t.TempDir()}, bytes.NewReader(nil), &out, &errs); code != 2 ||
		!bytes.Contains(errs.Bytes(), []byte("is no SE checkout")) {
		t.Fatalf("%d %q", code, errs.String())
	}
}
