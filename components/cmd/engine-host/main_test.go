// se:template se/go-package 1.0.0

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"kern/v4/git"
)

// A call the host does not run is answered as the binary's usage error, and the host goes on to
// the next call until its input ends.
func TestServeAnswersEachCallUntilTheInputEnds(t *testing.T) {
	var out strings.Builder
	in := `{"args": ["review-due", "x"]}` + "\n" + "not json\n"
	if err := serve(strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("want two answers, got %q", out.String())
	}
	for i, want := range []string{"only `se template <verb>`", "the call is no JSON object"} {
		var got struct{ Answer reply }
		if err := json.Unmarshal([]byte(lines[i]), &got); err != nil {
			t.Fatal(err)
		}
		if got.Answer.Code != 2 || !strings.Contains(got.Answer.Stderr, want) {
			t.Errorf("answer %d = %+v, want code 2 naming %q", i, got.Answer, want)
		}
	}
}

// A git command the engine runs is asked of the caller, whose answer is the command's.
func TestGitIsAskedOfTheCaller(t *testing.T) {
	asked, answers := io.Pipe()
	var out strings.Builder
	go func() {
		io.WriteString(answers, `{"code": 128, "stdout": "", "stderr": "fatal: no"}`+"\n")
	}()
	b := callerGit{caller{in: bufio.NewReader(asked), out: &out}}
	_, err := b.Run(context.Background(), git.Command{Dir: "d", Args: []string{"status"}})
	var failed *git.Error
	if !errors.As(err, &failed) || failed.Code != 128 || failed.Stderr != "fatal: no" {
		t.Fatalf("err = %v, want git's exit 128", err)
	}
	var question struct {
		Git struct {
			Dir  string
			Args []string
		}
	}
	if err := json.Unmarshal([]byte(out.String()), &question); err != nil || question.Git.Dir != "d" || question.Git.Args[0] != "status" {
		t.Fatalf("asked %q", out.String())
	}
}
