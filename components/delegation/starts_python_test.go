package delegation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"kern/v4/git"
)

// The starts answer as their Python original did: each starts-<scenario>.json of
// testdata/python-answers/ holds what scripts/work_tickets.py's starts printed, exited with and
// left in the worktree, step by step on one fixture checkout, with every REST call they made through
// gh and GitHub's answer, every git command and its answer, each step they asked of SE's Python
// (the gate) and each scheduled task they fired, recorded once over a fake GitHub and the fake git
// before the original went (work issue starts-to-go). This test runs every step through the Go
// starts, each door answering from the recording, and holds each call and each answer word for word.
// The starts read GitHub and the remote at once where Python read them one after another, so a
// step's calls are matched in any order and its progress lines (`Reading ...`) as a set.

type startStep struct {
	Argv   []string          `json:"argv"`
	Usable bool              `json:"usable"`
	Inputs map[string]string `json:"inputs"`
	Env    map[string]string `json:"env"`
	Cores  int               `json:"cores"`
	Code   int               `json:"code"`
	Stdout string            `json:"stdout"`
	Stderr string            `json:"stderr"`
	Files  map[string]string `json:"files"`
	Calls  []recordedCall    `json:"calls"`
	Git    []startGit        `json:"git"`
	Gate   []recordedGate    `json:"gate"`
	Fires  []startFire       `json:"fires"`
}

type startGit struct {
	Dir    string   `json:"dir"`
	Args   []string `json:"args"`
	Code   int      `json:"code"`
	Stdout string   `json:"stdout"`
	Stderr string   `json:"stderr"`
}

type startFire struct {
	Trigger string          `json:"trigger"`
	Token   string          `json:"token"`
	Text    string          `json:"text"`
	Answer  json.RawMessage `json:"answer"`
	Error   *string         `json:"error"`
}

// unordered answers each call from the first recorded one it equals that no call took yet.
type unordered struct {
	t      *testing.T
	usable bool
	step   int
	mu     sync.Mutex
	calls  []recordedCall
	taken  []bool
	fill   func(string) string
}

func (u *unordered) run(_ context.Context, _ string, argv []string, stdin string) (string, string, int, error) {
	words := argv[1:]
	switch strings.Join(words, " ") {
	case "auth status":
		return "", "not logged in", 1, nil
	case "api rate_limit":
		if !u.usable {
			return "", "HTTP 401: Bad credentials", 1, nil
		}
		return "{}", "", 0, nil
	}
	method, path, host := "GET", "", ""
	for i := 1; i < len(words); i++ {
		switch words[i] {
		case "-X":
			method, i = words[i+1], i+1
		case "--hostname":
			host, i = words[i+1], i+1
		case "--input":
			i++
		default:
			path = words[i]
		}
	}
	body := "null"
	if stdin != "" {
		body = stdin
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	for i, want := range u.calls {
		if u.taken[i] || method != want.Method || path != want.Path || host != want.Host || !sameJSON(u.t, body, u.fill(string(want.Body))) {
			continue
		}
		u.taken[i] = true
		if want.Code != 0 {
			var text string
			_ = json.Unmarshal(want.Answer, &text)
			return "", u.fill(text), want.Code, nil
		}
		return u.fill(string(want.Answer)), "", 0, nil
	}
	u.t.Errorf("step %d: an unrecorded call %s %s %s %s", u.step, method, path, host, body)
	return "", "unrecorded", 1, nil
}

func (u *unordered) left() []string {
	var left []string
	for i, c := range u.calls {
		if !u.taken[i] {
			left = append(left, c.Method+" "+c.Path)
		}
	}
	return left
}

// startGits answers each git command from the first recorded one of its words and folder no
// command took yet, else from the last that took them.
type startGits struct {
	t     *testing.T
	step  int
	mu    sync.Mutex
	runs  []startGit
	taken []bool
	norm  func(string) string
	fill  func(string) string
}

func (r *startGits) Run(_ context.Context, c git.Command) (string, error) {
	got := r.norm(strings.Join(c.Args, "\x00"))
	dir := r.norm(c.Dir)
	r.mu.Lock()
	defer r.mu.Unlock()
	found := -1
	for i, run := range r.runs {
		if strings.Join(run.Args, "\x00") != got || (run.Dir != "" && run.Dir != dir) {
			continue
		}
		if !r.taken[i] {
			found = i
			break
		}
		found = i
	}
	if found < 0 {
		r.t.Errorf("step %d: an unrecorded git command in %s: git %s", r.step, dir, strings.Join(c.Args, " "))
		return "", &git.Error{Command: c, Code: 128, Stderr: "unrecorded", Err: errors.New("unrecorded")}
	}
	r.taken[found] = true
	run := r.runs[found]
	if len(c.Args) >= 5 && c.Args[0] == "worktree" && c.Args[1] == "add" && run.Code == 0 {
		_ = os.MkdirAll(c.Args[4], 0o755) // what git leaves on disk: the new worktree's folder
	}
	if run.Code != 0 {
		return r.fill(run.Stdout), &git.Error{Command: c, Code: run.Code, Stderr: r.fill(run.Stderr), Err: errors.New("exit status")}
	}
	return r.fill(run.Stdout), nil
}

// startGate answers each step asked of SE's Python from the first recorded one of its step and
// request no step took yet: the turn start asks its steps at once.
type startGate struct {
	t              *testing.T
	step           int
	mu             sync.Mutex
	events         []recordedGate
	taken          []bool
	norm, fill     func(string) string
	stdout, stderr io.Writer
}

func (g *startGate) Ask(_ context.Context, step string, request *Obj) (*Obj, error) {
	got := g.norm(Dumps(request, false))
	g.mu.Lock()
	defer g.mu.Unlock()
	for i, want := range g.events {
		if g.taken[i] || want.Step != step || !sameJSON(g.t, got, string(want.Request)) {
			continue
		}
		g.taken[i] = true
		fmt.Fprint(g.stdout, g.fill(want.Printed))
		fmt.Fprint(g.stderr, g.fill(want.Stderr))
		if want.Error != nil {
			return nil, &Refusal{g.fill(*want.Error)}
		}
		v, err := Loads(g.fill(string(want.Answer)))
		if err != nil {
			g.t.Fatal(err)
		}
		return v.(*Obj), nil
	}
	g.t.Errorf("step %d: an unrecorded step asked of Python: %s %s", g.step, step, got)
	return nil, &Refusal{"unrecorded"}
}

func (g *startGate) asked() int {
	n := 0
	for _, taken := range g.taken {
		if taken {
			n++
		}
	}
	return n
}

// splitProgress is text without its progress lines (`Reading <what>: ...`), and those sorted.
func splitProgress(text string) (string, []string) {
	var kept, progress []string
	for _, line := range strings.SplitAfter(text, "\n") {
		if strings.HasPrefix(line, "Reading GitHub: ") {
			continue
		}
		if strings.HasPrefix(line, "Reading ") {
			progress = append(progress, line)
			continue
		}
		kept = append(kept, line)
	}
	sort.Strings(progress)
	return strings.Join(kept, ""), progress
}

// lockedBuffer is a buffer goroutines write to at once.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

func TestTheStartsAnswerAsPython(t *testing.T) {
	scenarios, err := filepath.Glob(filepath.Join("testdata", "python-answers", "starts-*.json"))
	if err != nil || len(scenarios) == 0 {
		t.Fatalf("testdata/python-answers holds no recording of the starts: %v", err)
	}
	se, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range scenarios {
		t.Run(strings.TrimSuffix(strings.TrimPrefix(filepath.Base(scenario), "starts-"), ".json"), func(t *testing.T) {
			replayStarts(t, scenario, se)
		})
	}
}

func replayStarts(t *testing.T, scenario, se string) {
	data, err := os.ReadFile(scenario)
	if err != nil {
		t.Fatal(err)
	}
	var recorded struct {
		Steps []startStep `json:"steps"`
	}
	if err := json.Unmarshal([]byte(expanded(t, string(data))), &recorded); err != nil {
		t.Fatal(err)
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", filepath.Join(base, "home"))
	root := filepath.Join(base, "worktree")
	// the fixture's checkout is a clone, its .git a folder: the main checkout a start's worktree
	// root stands beside
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	fill := func(text string) string {
		return strings.ReplaceAll(strings.ReplaceAll(text, "<base>", base), "<se>", se)
	}
	norm := func(text string) string {
		return strings.ReplaceAll(strings.ReplaceAll(text, base, "<base>"), se, "<se>")
	}
	for n, step := range recorded.Steps {
		names := make([]string, 0, len(step.Inputs))
		for name := range step.Inputs {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			path := filepath.Join(base, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(fill(step.Inputs[name])), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		gits := &startGits{t: t, step: n, runs: step.Git, taken: make([]bool, len(step.Git)), norm: norm, fill: fill}
		restore := git.Use(gits)
		gh := &unordered{t: t, usable: step.Usable, step: n, calls: step.Calls, taken: make([]bool, len(step.Calls)), fill: fill}
		door := &Gh{Root: root, Run: gh.run, look: func(string) (string, error) { return "gh", nil }}
		stdout, stderr := &lockedBuffer{}, &lockedBuffer{}
		words := make([]string, len(step.Argv))
		for i, w := range step.Argv {
			words[i] = fill(w)
		}
		command := words[0]
		if command == "message" {
			command, words = "message "+words[1], words[1:]
		}
		gate := &startGate{t: t, step: n, events: step.Gate, taken: make([]bool, len(step.Gate)), norm: norm, fill: fill, stdout: stdout, stderr: stderr}
		fired := 0
		env := Env{SE: se, Door: door, Gate: gate, Stdout: stdout, Stderr: stderr,
			Now:    func() time.Time { return time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC) },
			Getenv: func(name string) string { return step.Env[name] },
			Cores:  func() int { return step.Cores },
			Fire: func(_ context.Context, trigger, token, text string) (*Obj, error) {
				if fired >= len(step.Fires) {
					t.Fatalf("step %d: an unrecorded fire of %s", n, trigger)
				}
				want := step.Fires[fired]
				fired++
				if trigger != want.Trigger || token != want.Token || text != want.Text {
					t.Fatalf("step %d: fired %s %s %q, the recording %s %s %q", n, trigger, token, text, want.Trigger, want.Token, want.Text)
				}
				if want.Error != nil {
					return nil, &Refusal{*want.Error}
				}
				v, err := Loads(string(want.Answer))
				if err != nil {
					t.Fatal(err)
				}
				return v.(*Obj), nil
			}}
		code := RunStart(context.Background(), env, command, words[1:])
		restore()
		gotErr, gotProgress := splitProgress(norm(stderr.String()))
		wantErr, wantProgress := splitProgress(step.Stderr)
		got := map[string]any{"code": code, "stdout": norm(stdout.String()), "stderr": gotErr, "progress": gotProgress,
			"files": worktreeFiles(t, root, base, se), "calls left": gh.left(), "gate": gate.asked(), "fires": fired}
		want := map[string]any{"code": step.Code, "stdout": step.Stdout, "stderr": wantErr, "progress": wantProgress,
			"files": step.Files, "calls left": []string(nil), "gate": len(step.Gate), "fires": len(step.Fires)}
		if want["files"] == nil {
			want["files"] = map[string]string{}
		}
		if !reflect.DeepEqual(got, want) {
			var differ []string
			for key := range want {
				if !reflect.DeepEqual(got[key], want[key]) {
					differ = append(differ, key)
				}
			}
			sort.Strings(differ)
			if len(differ) == 0 {
				t.Fatalf("step %d %q: answers differ:\n%#v\nPython answered\n%#v", n, step.Argv, got, want)
			}
			for _, key := range differ {
				if files, ok := want[key].(map[string]string); ok {
					gotFiles := got[key].(map[string]string)
					for name := range union(files, gotFiles) {
						mine, wrote := gotFiles[name]
						theirs, python := files[name]
						if mine != theirs || wrote != python {
							t.Errorf("step %d %q: file %s is (%v)\n%q\nPython wrote (%v)\n%q", n, step.Argv, name, wrote, mine, python, theirs)
						}
					}
					continue
				}
				t.Errorf("step %d %q: %s is\n%v\nPython answered\n%v", n, step.Argv, key, fmt.Sprint(got[key]), fmt.Sprint(want[key]))
			}
			t.FailNow()
		}
		if t.Failed() {
			t.Fatalf("step %d %q failed", n, step.Argv)
		}
	}
}
