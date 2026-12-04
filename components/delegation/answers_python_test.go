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
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"kern/v4/git"
)

// The issues commands answer as their Python original did: each file of testdata/python-answers/
// holds what scripts/work_tickets.py's commands printed, exited with and left in the worktree,
// step by step on one fixture checkout, with every REST call they made through gh and the answer
// GitHub gave, recorded once over a fake GitHub before the original went (work issue
// issues-group-to-go). This test runs every step through the Go commands on the same fixture, its
// gh answering each call from the recording, and holds each call and each answer word for word.

type recordedCall struct {
	Method string          `json:"method"`
	Path   string          `json:"path"`
	Host   string          `json:"host"`
	Body   json.RawMessage `json:"body"`
	Code   int             `json:"code"`
	Answer json.RawMessage `json:"answer"`
}

type recordedGit struct {
	Dir    string   `json:"dir"`
	Args   []string `json:"args"`
	Code   int      `json:"code"`
	Stdout string   `json:"stdout"`
}

type recordedGate struct {
	Step    string          `json:"step"`
	Request json.RawMessage `json:"request"`
	Answer  json.RawMessage `json:"answer"`
	Error   *string         `json:"error"`
	Printed string          `json:"printed"`
	Stderr  string          `json:"stderr"`
}

// replayGate answers each step of the filing gate from the recording, in order, and fails the test
// at a request that differs.
type replayGate struct {
	t              *testing.T
	step           int
	events         []recordedGate
	next           int
	norm, fill     func(string) string
	stdout, stderr io.Writer
}

func (r *replayGate) Ask(_ context.Context, step string, request *Obj) (*Obj, error) {
	if r.next >= len(r.events) {
		r.t.Fatalf("step %d: an unrecorded gate step %s %s", r.step, step, Dumps(request, false))
	}
	want := r.events[r.next]
	r.next++
	got := r.norm(Dumps(request, false))
	if step != want.Step || !sameJSON(r.t, got, string(want.Request)) {
		r.t.Fatalf("step %d: gate step %d is %s %s, the recording's %s %s", r.step, r.next, step, got, want.Step, want.Request)
	}
	fmt.Fprint(r.stdout, r.fill(want.Printed))
	fmt.Fprint(r.stderr, r.fill(want.Stderr))
	if want.Error != nil {
		return nil, &Refusal{r.fill(*want.Error)}
	}
	v, err := Loads(r.fill(string(want.Answer)))
	if err != nil {
		r.t.Fatal(err)
	}
	return v.(*Obj), nil
}

type recordedStep struct {
	Gate   []recordedGate    `json:"gate"`
	Argv   []string          `json:"argv"`
	Usable bool              `json:"usable"`
	Inputs map[string]string `json:"inputs"`
	Code   int               `json:"code"`
	Stdout string            `json:"stdout"`
	Stderr string            `json:"stderr"`
	Files  map[string]string `json:"files"`
	Calls  []recordedCall    `json:"calls"`
	Git    []recordedGit     `json:"git"`
}

// replayGit answers the git a step ran from its recording.
type replayGit struct {
	t    *testing.T
	base string
	se   string
	runs []recordedGit
}

func (r *replayGit) Run(_ context.Context, c git.Command) (string, error) {
	norm := placeholders(r.base, r.se)
	got := norm(strings.Join(c.Args, "\x00"))
	dir := norm(c.Dir)
	for _, run := range r.runs {
		if strings.Join(run.Args, "\x00") == got && (run.Dir == "" || run.Dir == dir) {
			out := strings.ReplaceAll(run.Stdout, "<base>", r.base)
			if run.Code != 0 {
				return out, &git.Error{Command: c, Code: run.Code, Err: errors.New("exit status")}
			}
			return out, nil
		}
	}
	return "", &git.Error{Command: c, Code: 128, Stderr: "unrecorded: " + c.String(), Err: errors.New("unrecorded")}
}

// replayGh answers each `gh api` call of a step from its recording, in order, and fails the test
// at one that differs.
type replayGh struct {
	t      *testing.T
	step   int
	usable bool
	calls  []recordedCall
	next   int
}

func (r *replayGh) run(_ context.Context, _ string, argv []string, stdin string) (string, string, int, error) {
	words := argv[1:]
	if strings.Join(words, " ") == "auth status" {
		return "", "not logged in", 1, nil
	}
	if strings.Join(words, " ") == "api rate_limit" {
		return "{}", "", 0, nil
	}
	method, path, host := "GET", "", ""
	for i := 1; i < len(words); i++ {
		switch words[i] {
		case "-X":
			method = words[i+1]
			i++
		case "--hostname":
			host = words[i+1]
			i++
		case "--input":
			i++
		default:
			path = words[i]
		}
	}
	if r.next >= len(r.calls) {
		r.t.Fatalf("step %d: an unrecorded call %s %s %s", r.step, method, path, stdin)
	}
	want := r.calls[r.next]
	r.next++
	body := "null"
	if stdin != "" {
		body = stdin
	}
	if method != want.Method || path != want.Path || host != want.Host || !sameJSON(r.t, body, string(want.Body)) {
		r.t.Fatalf("step %d: call %d is %s %s %q %s, the recording's %s %s %q %s", r.step, r.next,
			method, path, host, body, want.Method, want.Path, want.Host, want.Body)
	}
	if want.Code != 0 {
		var text string
		_ = json.Unmarshal(want.Answer, &text)
		return "", text, want.Code, nil
	}
	return string(want.Answer), "", 0, nil
}

func sameJSON(t *testing.T, a, b string) bool {
	var x, y any
	if err := json.Unmarshal([]byte(a), &x); err != nil {
		t.Fatalf("no JSON %q: %v", a, err)
	}
	if err := json.Unmarshal([]byte(b), &y); err != nil {
		t.Fatalf("no JSON %q: %v", b, err)
	}
	return reflect.DeepEqual(x, y)
}

func worktreeFiles(t *testing.T, dir, base, se string) map[string]string {
	t.Helper()
	files := map[string]string{}
	_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.ToSlash(rel)] = placeholders(base, se)(string(data))
		return nil
	})
	return files
}

// placeholderPath is a path under a placeholder, up to the next space, quote, comma or NUL.
var placeholderPath = regexp.MustCompile(`<(base|se)>[^\s'",\x00]*`)

// setHome makes dir the home a command reads: HOME, and on Windows USERPROFILE, which
// os.UserHomeDir and Python's Path.home read there.
func setHome(t *testing.T, dir string) {
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
}

// placeholders is the norm that names base and se by their placeholders, as the recordings, made
// on Linux, do: each also where a repr or JSON doubles its backslashes or a path is written with /,
// and on Windows the native separators of a path under one as /.
func placeholders(base, se string) func(string) string {
	return func(text string) string {
		for _, p := range [][2]string{{base, "<base>"}, {se, "<se>"}} {
			text = strings.ReplaceAll(text, strings.ReplaceAll(p[0], `\`, `\\`), p[1])
			text = strings.ReplaceAll(text, p[0], p[1])
			text = strings.ReplaceAll(text, filepath.ToSlash(p[0]), p[1])
		}
		if filepath.Separator != '\\' {
			return text
		}
		return placeholderPath.ReplaceAllStringFunc(text, func(path string) string {
			return strings.ReplaceAll(strings.ReplaceAll(path, `\\`, "/"), `\`, "/")
		})
	}
}

func union(a, b map[string]string) map[string]bool {
	keys := map[string]bool{}
	for k := range a {
		keys[k] = true
	}
	for k := range b {
		keys[k] = true
	}
	return keys
}

func withoutReading(text string) string {
	var kept []string
	for _, line := range strings.SplitAfter(text, "\n") {
		if !strings.HasPrefix(line, "Reading GitHub: ") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "")
}

func TestTheIssuesCommandsAnswerAsPython(t *testing.T) {
	scenarios, err := filepath.Glob(filepath.Join("testdata", "python-answers", "*.json"))
	if err != nil || len(scenarios) == 0 {
		t.Fatalf("testdata/python-answers holds no recording: %v", err)
	}
	se, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range scenarios {
		if strings.HasPrefix(filepath.Base(scenario), "starts-") {
			continue // the starts' recordings: starts_python_test.go
		}
		t.Run(strings.TrimSuffix(filepath.Base(scenario), ".json"), func(t *testing.T) {
			replay(t, scenario, se)
		})
	}
}

// expanded is a recording with each value it keeps once, by its digest (`"values"`), written out
// where it is named, `{"$": <digest>}`, its keys in their order.
func expanded(t *testing.T, text string) string {
	t.Helper()
	v, err := Loads(text)
	if err != nil {
		t.Fatal(err)
	}
	file := v.(*Obj)
	values, _ := file.Get("values").(*Obj)
	var expand func(any) any
	expand = func(v any) any {
		switch v := v.(type) {
		case *Obj:
			if keys := v.Keys(); len(keys) == 1 && keys[0] == "$" {
				named := Str(v.Get("$"))
				if !values.Has(named) {
					t.Fatalf("the recording names no value %s", named)
				}
				return expand(values.Get(named))
			}
			o := O()
			for _, k := range v.Keys() {
				o.Set(k, expand(v.Get(k)))
			}
			return o
		case []any:
			list := make([]any, len(v))
			for i, x := range v {
				list[i] = expand(x)
			}
			return list
		}
		return v
	}
	return Dumps(O("steps", expand(file.Get("steps"))), false)
}

func replay(t *testing.T, scenario, se string) {
	data, err := os.ReadFile(scenario)
	if err != nil {
		t.Fatal(err)
	}
	var recorded struct {
		Steps []recordedStep `json:"steps"`
	}
	if err := json.Unmarshal([]byte(expanded(t, string(data))), &recorded); err != nil {
		t.Fatal(err)
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	setHome(t, filepath.Join(base, "home"))
	root := filepath.Join(base, "worktree")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".se/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fill := func(text string) string {
		return strings.ReplaceAll(strings.ReplaceAll(text, "<base>", base), "<se>", se)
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
		restore := git.Use(&replayGit{t, base, se, step.Git})
		gh := &replayGh{t: t, step: n, usable: step.Usable, calls: step.Calls}
		door := &Gh{Root: root, Run: gh.run, look: func(string) (string, error) {
			if !step.Usable {
				return "", errors.New("not found")
			}
			return "gh", nil
		}}
		var stdout, stderr bytes.Buffer
		words := make([]string, len(step.Argv))
		for i, w := range step.Argv {
			words[i] = fill(w)
		}
		command := words[0]
		if command == "backlog" {
			command, words = "backlog "+words[1], words[1:]
		}
		now := func() time.Time { return time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC) }
		norm := placeholders(base, se)
		gate := &replayGate{t: t, step: n, events: step.Gate, norm: norm, fill: fill, stdout: &stdout, stderr: &stderr}
		code := Run(context.Background(), Env{SE: se, Door: door, Gate: gate, Now: now, Stdout: &stdout, Stderr: &stderr}, command, words[1:])
		restore()
		got := map[string]any{"code": code, "stdout": norm(stdout.String()), "stderr": norm(withoutReading(stderr.String())),
			"files": worktreeFiles(t, root, base, se), "calls": gh.next, "gate": gate.next}
		want := map[string]any{"code": step.Code, "stdout": step.Stdout, "stderr": step.Stderr,
			"files": step.Files, "calls": len(step.Calls), "gate": len(step.Gate)}
		if filepath.Base(scenario) == "filing.json" && n == 25 {
			// The historical recording predates the required worktree in this remedy.
			want["stderr"] = strings.Replace(step.Stderr, "`work_tickets.py part list`",
				"`work_tickets.py part list --worktree <checkout> [--repo <repo>]`", 1)
		}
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
			for _, key := range differ {
				if files, ok := want[key].(map[string]string); ok {
					gotFiles := got[key].(map[string]string)
					for name := range union(files, gotFiles) {
						if files[name] != gotFiles[name] {
							t.Errorf("step %d %q: file %s is\n%q\nPython wrote\n%q", n, step.Argv, name, gotFiles[name], files[name])
						}
					}
					continue
				}
				t.Errorf("step %d %q: %s is\n%v\nPython answered\n%v", n, step.Argv, key, got[key], want[key])
			}
			t.FailNow()
		}
	}
}
