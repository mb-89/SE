// Package tests runs the case tables in cases/ (7.2). See README.md for the case format.
//
//	go test ./tests/                  every ready case must pass
//	SE_RED=1 go test ./tests/         every ready case must fail, and only with "not implemented" (7.4)
//	SE_CASES=C04,E2 go test ./tests/  only these case files
//	SE_WAVE=1 go test ./tests/        only the cases of waves up to 1 (7.3)
package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"se/internal/api"
)

type Case struct {
	ID     string            `json:"id"`
	Source string            `json:"source"`
	Reqs   []string          `json:"reqs"`
	Needs  []string          `json:"needs"`
	Kind   string            `json:"kind"`
	Wave   *int              `json:"wave"`
	Setup  []map[string]any  `json:"setup"`
	Run    json.RawMessage   `json:"run"`
	Want   map[string]any    `json:"want"`
	Status string            `json:"status"`
	Note   string            `json:"note"`
	extra  map[string]string // env from setup
}

type Run struct {
	Cmd    string          `json:"cmd"`
	Stdin  string          `json:"stdin"`
	By     string          `json:"by"`
	Prompt string          `json:"prompt"`
	Hook   string          `json:"hook"`
	Event  json.RawMessage `json:"event"`
	Call   string          `json:"call"`
	Args   json.RawMessage `json:"args"`
	Steps  []Run           `json:"steps"`
}

type result struct {
	exit           int
	stdout, stderr string
	value          any
	err            error
}

// notImplemented: the stand-in answer (cmd/se exit 3, internal/api ErrNotImplemented).
func (r result) notImplemented() bool {
	return (r.exit == 3 && strings.Contains(r.stderr, "se: not implemented")) || errors.Is(r.err, api.ErrNotImplemented)
}

var bin string // directory with se and the harness stand-ins

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "se-bin-")
	if err != nil {
		panic(err)
	}
	exe := ""
	if runtime.GOOS == "windows" {
		exe = ".exe"
	}
	for _, b := range [][2]string{{"se" + exe, "./cmd/se"}, {"fake" + exe, "./tests/fake"}} {
		c := exec.Command("go", "build", "-o", filepath.Join(dir, b[0]), b[1])
		c.Dir = ".."
		if out, err := c.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "build %s: %v\n%s", b[1], err, out)
			os.Exit(2)
		}
	}
	bin = dir
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func load(t *testing.T) []Case {
	files, _ := filepath.Glob("cases/*.json")
	only := map[string]bool{}
	for _, s := range strings.Split(os.Getenv("SE_CASES"), ",") {
		if s != "" {
			only[s] = true
		}
	}
	maxWave := -1
	if w := os.Getenv("SE_WAVE"); w != "" {
		maxWave, _ = strconv.Atoi(w)
	}
	var all []Case
	for _, f := range files {
		if len(only) > 0 && !only[strings.TrimSuffix(filepath.Base(f), ".json")] {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var cs []Case
		if err := json.Unmarshal(b, &cs); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, c := range cs {
			if c.Status != "ready" || (maxWave >= 0 && (c.Wave == nil || *c.Wave > maxWave)) {
				continue
			}
			all = append(all, c)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	return all
}

func TestCases(t *testing.T) {
	red := os.Getenv("SE_RED") != ""
	for _, c := range load(t) {
		c := c
		t.Run(c.ID, func(t *testing.T) {
			dir := t.TempDir()
			c.extra = map[string]string{}
			if err := setup(dir, &c); err != nil {
				t.Fatalf("setup (wrong reason): %v", err) // a setup that fails is never the right red
			}
			var run Run
			if err := json.Unmarshal(c.Run, &run); err != nil {
				t.Fatalf("run: %v", err)
			}
			r := do(t, dir, &c, run)
			fails := check(dir, c, r)
			switch {
			case red && len(fails) == 0:
				t.Errorf("passes before the build: the case checks nothing the stand-in lacks")
			case red && !r.notImplemented():
				t.Errorf("red for the wrong reason: exit %d, stderr %q, err %v; fails: %v", r.exit, r.stderr, r.err, fails)
			case !red && len(fails) > 0:
				t.Errorf("%s (%s)\n  %s", c.ID, c.Source, strings.Join(fails, "\n  "))
			}
		})
	}
}

func setup(dir string, c *Case) error {
	git := func(args ...string) error {
		cmd := exec.Command("git", append([]string{"-c", "user.name=SE Test", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %v: %v: %s", args, err, out)
		}
		return nil
	}
	for _, st := range c.Setup {
		for k, v := range st {
			var err error
			switch k {
			case "repo", "se_project":
				branch := "main"
				if s, ok := v.(string); ok && s != "" {
					branch = s
				}
				if err = git("init", "-q", "-b", branch); err == nil {
					err = git("commit", "-q", "--allow-empty", "-m", "start")
				}
				if err == nil && k == "se_project" {
					if err = os.WriteFile(filepath.Join(dir, "se.toml"), nil, 0o644); err == nil {
						err = git("add", "se.toml")
						if err == nil {
							err = git("commit", "-q", "-m", "se project")
						}
					}
				}
			case "file":
				m, _ := v.(map[string]any)
				p := filepath.Join(dir, fmt.Sprint(m["path"]))
				if err = os.MkdirAll(filepath.Dir(p), 0o755); err == nil {
					err = os.WriteFile(p, []byte(fmt.Sprint(m["text"])), 0o644)
				}
			case "commit":
				if err = git("add", "-A"); err == nil {
					err = git("commit", "-q", "--allow-empty", "-m", fmt.Sprint(v))
				}
			case "env":
				m, _ := v.(map[string]any)
				for ek, ev := range m {
					c.extra[ek] = fmt.Sprint(ev)
				}
			case "chat":
				c.extra["SE_CHAT_ID"] = fmt.Sprint(v)
			case "fake":
				name := fmt.Sprint(v)
				exe := ""
				if runtime.GOOS == "windows" {
					exe = ".exe"
				}
				b, e := os.ReadFile(filepath.Join(bin, "fake"+exe))
				if e == nil {
					fd := filepath.Join(dir, ".fakebin")
					_ = os.MkdirAll(fd, 0o755)
					e = os.WriteFile(filepath.Join(fd, name+exe), b, 0o755)
				}
				err = e
			case "sh":
				cmd := exec.Command("sh", "-c", fmt.Sprint(v))
				cmd.Dir = dir
				if out, e := cmd.CombinedOutput(); e != nil {
					err = fmt.Errorf("sh %v: %v: %s", v, e, out)
				}
			default:
				err = fmt.Errorf("unknown setup step %q", k)
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func env(dir string, c *Case, by string) []string {
	e := os.Environ()
	e = append(e, "PATH="+filepath.Join(dir, ".fakebin")+string(os.PathListSeparator)+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if by == "agent" {
		e = append(e, "SE_CALLER=agent")
	}
	for k, v := range c.extra {
		e = append(e, k+"="+v)
	}
	return e
}

func se(dir string, c *Case, by, stdin string, args ...string) result {
	cmd := exec.Command(filepath.Join(bin, "se"), args...)
	cmd.Dir, cmd.Env = dir, env(dir, c, by)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr, cmd.Stdin = &o, &e, strings.NewReader(stdin)
	err := cmd.Run()
	r := result{stdout: o.String(), stderr: e.String()}
	var x *exec.ExitError
	if errors.As(err, &x) {
		r.exit = x.ExitCode()
	} else if err != nil {
		r.exit, r.err = -1, err
	}
	return r
}

// promptEvent: the event a harness sends for a typed slash command. Wave 0 records the real one in
// events/claude/UserPromptExpansion.json; this frame is used until then.
func promptEvent(dir, chat, prompt string) string {
	name, args, _ := strings.Cut(strings.TrimPrefix(prompt, "/"), " ")
	ev := map[string]any{"hook_event_name": "UserPromptExpansion", "session_id": chat, "cwd": dir,
		"prompt": prompt, "command_name": name, "command_args": args}
	if b, err := os.ReadFile("events/claude/UserPromptExpansion.json"); err == nil {
		_ = json.Unmarshal(b, &ev)
		ev["session_id"], ev["cwd"], ev["prompt"], ev["command_name"], ev["command_args"] = chat, dir, prompt, name, args
	}
	b, _ := json.Marshal(ev)
	return string(b)
}

func do(t *testing.T, dir string, c *Case, r Run) result {
	switch {
	case len(r.Steps) > 0:
		var last result
		for _, s := range r.Steps {
			last = do(t, dir, c, s)
		}
		return last
	case r.Cmd != "":
		f := strings.Fields(r.Cmd)
		if len(f) == 0 || f[0] != "se" {
			t.Fatalf("run.cmd must start with se: %q", r.Cmd)
		}
		return se(dir, c, r.By, r.Stdin, splitArgs(r.Cmd)[1:]...)
	case r.Prompt != "":
		return se(dir, c, "person", promptEvent(dir, c.extra["SE_CHAT_ID"], r.Prompt), "hook", "prompt")
	case r.Hook != "":
		return se(dir, c, "agent", string(r.Event), "hook", r.Hook)
	case r.Call != "":
		v, err := api.Call(r.Call, r.Args)
		return result{value: v, err: err}
	}
	t.Fatalf("run has no cmd, prompt, hook, call or steps")
	return result{}
}

// splitArgs splits a command line on spaces, keeping "double" and 'single' quoted parts together.
func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	var q rune
	in := false
	for _, ch := range s {
		switch {
		case q != 0 && ch == q:
			q = 0
		case q == 0 && (ch == '"' || ch == '\''):
			q, in = ch, true
		case q == 0 && ch == ' ':
			if in || cur.Len() > 0 {
				out = append(out, cur.String())
			}
			cur.Reset()
			in = false
		default:
			cur.WriteRune(ch)
			in = true
		}
	}
	if in || cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func strs(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		var out []string
		for _, s := range x {
			out = append(out, fmt.Sprint(s))
		}
		return out
	}
	return nil
}

func check(dir string, c Case, r result) []string {
	var fails []string
	for k, v := range c.Want {
		switch k {
		case "exit":
			if n, ok := v.(float64); !ok || int(n) != r.exit {
				fails = append(fails, fmt.Sprintf("exit %d, want %v", r.exit, v))
			}
		case "stdout_contains", "stderr_contains", "stdout_not_contains":
			out := r.stdout
			if k == "stderr_contains" {
				out = r.stderr
			}
			for _, s := range strs(v) {
				if strings.Contains(out, s) == (k == "stdout_not_contains") {
					fails = append(fails, fmt.Sprintf("%s %q", k, s))
				}
			}
		case "files":
			m, _ := v.(map[string]any)
			for p, want := range m {
				b, err := os.ReadFile(filepath.Join(dir, p))
				switch {
				case want == nil && err == nil:
					fails = append(fails, "file exists: "+p)
				case want != nil && err != nil:
					fails = append(fails, "no file: "+p)
				case want != nil && !strings.Contains(string(b), fmt.Sprint(want)):
					fails = append(fails, fmt.Sprintf("file %s lacks %q", p, want))
				}
			}
		case "git_log_contains":
			cmd := exec.Command("git", "log", "--format=%B")
			cmd.Dir = dir
			out, _ := cmd.Output()
			for _, s := range strs(v) {
				if !strings.Contains(string(out), s) {
					fails = append(fails, fmt.Sprintf("git log lacks %q", s))
				}
			}
		case "result":
			got, _ := json.Marshal(r.value)
			var gm map[string]any
			_ = json.Unmarshal(got, &gm)
			m, _ := v.(map[string]any)
			for f, w := range m {
				if fmt.Sprint(gm[f]) != fmt.Sprint(w) {
					fails = append(fails, fmt.Sprintf("result.%s = %v, want %v", f, gm[f], w))
				}
			}
			if r.err != nil {
				fails = append(fails, "error: "+r.err.Error())
			}
		case "error":
			if r.err == nil || !strings.Contains(r.err.Error(), fmt.Sprint(v)) {
				fails = append(fails, fmt.Sprintf("error %v, want %q", r.err, v))
			}
		default:
			fails = append(fails, "unknown want key "+k)
		}
	}
	if len(c.Want) == 0 {
		fails = append(fails, "no want")
	}
	return fails
}
