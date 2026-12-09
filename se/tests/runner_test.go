// Package tests runs the case tables in cases/ (7.2). See README.md for the case format and the two modes.
//
//	go test ./tests/                    every ready case, in memory against the fakes; each must pass, or answer
//	                                    "not implemented" (skipped: not built yet); any other failure fails
//	SE_RED=1 go test ./tests/           every ready case must fail, and only with "not implemented" (7.4)
//	SE_MODE=real go test ./tests/       the same tables against the spawned binary, a temp folder and real git
//	SE_CASES=C04,E2 go test ./tests/    only these case files
//	SE_WAVE=1 go test ./tests/          only the cases of waves up to 1 (7.3)
//
// Add -v to see the counts.
package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/io/files"
	"se/internal/io/harness"
)

type Case struct {
	ID     string           `json:"id"`
	Source string           `json:"source"`
	Reqs   []string         `json:"reqs"`
	Needs  []string         `json:"needs"`
	Kind   string           `json:"kind"`
	Wave   *int             `json:"wave"`
	Setup  []map[string]any `json:"setup"`
	Run    json.RawMessage  `json:"run"`
	Want   map[string]any   `json:"want"`
	Status string           `json:"status"`
	Note   string           `json:"note"`
	// RealOnly: the case needs what only the real world has (the real go program); in memory it is skipped
	RealOnly bool              `json:"real_only"`
	extra    map[string]string // env from setup
	chat     string            // the chat of the last chat step
	agent    map[string]string // the variables the chat's session start left for the agent's shell calls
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

// notImplemented: the stand-in answer (app.Run exit 3, internal/api ErrNotImplemented).
func (r result) notImplemented() bool {
	return (r.exit == 3 && strings.Contains(r.stderr, "se: not implemented")) || errors.Is(r.err, api.ErrNotImplemented)
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// world is where a case runs: the fakes in memory (memory_test.go) or a temp folder with the spawned binary and
// real git (real_test.go). Both read the same tables.
type world interface {
	setup(c *Case, step string, v any) error // errRealOnly: the step has no fake
	run(t *testing.T, c *Case, r Run) result
	file(path string) (string, bool)
	gitLog() string // the messages of HEAD's log, as git log --format=%B
}

// errRealOnly marks a setup step the fakes cannot build. The case runs in real mode only; in memory it is skipped
// and counted, never passed.
var errRealOnly = errors.New("real-mode only")

var (
	realMode = os.Getenv("SE_MODE") == "real"
	disk     = files.Real{Root: "."} // the tables and the recorded events, read through the files module
	events   *harness.Fake           // makes hook payloads from the recorded events, in both modes
)

func TestMain(m *testing.M) {
	rec, err := harness.Load(disk, "events/claude")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	events = harness.NewFake(rec)
	if realMode {
		os.Exit(realMain(m))
	}
	os.Exit(m.Run())
}

func load(t *testing.T) []Case {
	names, err := disk.List("cases")
	if err != nil {
		t.Fatal(err)
	}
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
	for _, n := range names {
		if !strings.HasSuffix(n, ".json") || (len(only) > 0 && !only[strings.TrimSuffix(n, ".json")]) {
			continue
		}
		b, err := disk.Read("cases/" + n)
		if err != nil {
			t.Fatal(err)
		}
		var cs []Case
		if err := json.Unmarshal(b, &cs); err != nil {
			t.Fatalf("%s: %v", n, err)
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
	mode := "memory"
	if realMode {
		mode = "real"
	}
	var right, passed, notYet, realOnly []string
	wrong := map[string]string{}
	early := []string{}
	cases := load(t)
	for _, c := range cases {
		c := c
		t.Run(c.ID, func(t *testing.T) {
			var w world
			if realMode {
				w = newReal(t)
			} else {
				w = newMemory(t)
			}
			if c.RealOnly && !realMode {
				realOnly = append(realOnly, c.ID)
				t.Skip("real-only")
			}
			c.extra = map[string]string{}
			for _, st := range c.Setup {
				for k, v := range st {
					err := w.setup(&c, k, v)
					if errors.Is(err, errRealOnly) {
						realOnly = append(realOnly, c.ID)
						t.Skipf("%v", err)
					}
					if err != nil {
						wrong[c.ID] = "setup: " + err.Error()
						t.Fatalf("setup (wrong reason): %v", err) // a setup that fails is never the right red
					}
				}
			}
			var run Run
			if err := json.Unmarshal(c.Run, &run); err != nil {
				wrong[c.ID] = "run: " + err.Error()
				t.Fatalf("run: %v", err)
			}
			r := w.run(t, &c, run)
			fails := check(w, c, r)
			switch {
			case red && len(fails) == 0:
				early = append(early, c.ID)
				t.Errorf("passes before the build: the case checks nothing the stand-in lacks")
			case red && !r.notImplemented():
				wrong[c.ID] = fmt.Sprintf("exit %d, stderr %q, err %v", r.exit, r.stderr, r.err)
				t.Errorf("red for the wrong reason: exit %d, stderr %q, err %v; fails: %v", r.exit, r.stderr, r.err, fails)
			case red:
				right = append(right, c.ID)
			case len(fails) > 0 && r.notImplemented():
				notYet = append(notYet, c.ID)
				t.Skipf("not built yet: %s", strings.TrimSpace(r.stderr+errText(r.err)))
			case len(fails) > 0:
				t.Errorf("%s (%s)\n  %s", c.ID, c.Source, strings.Join(fails, "\n  "))
			default:
				passed = append(passed, c.ID)
			}
		})
	}
	ids := make([]string, 0, len(wrong))
	for id, why := range wrong {
		ids = append(ids, id+" ("+why+")")
	}
	sort.Strings(ids)
	t.Logf("%s mode: %d ready cases", mode, len(cases))
	if red {
		t.Logf("red for the right reason: %d", len(right))
		t.Logf("red for the wrong reason: %d %v", len(wrong), ids)
		t.Logf("early pass: %d %v", len(early), early)
	} else {
		t.Logf("pass: %d; not built yet (skipped): %d; fail: %d", len(passed), len(notYet), len(cases)-len(passed)-len(notYet)-len(realOnly))
	}
	t.Logf("real-mode only (skipped in memory): %d %v", len(realOnly), realOnly)
}

// chatFiles builds what `/se-config set` leaves for each setting of a chat step: the chat file and one op-log
// line per setting with the file's hash (C04, C06). A test sets a chat setting this way, never by writing the chat
// file: C04 flags a chat file that se config did not log. When E2 and E9 fix the formats, this follows them.
func chatFiles(chat string, set map[string]any, now time.Time) (chatFile, chatText, logLine string) {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var text, log strings.Builder
	chatFile = ".se/sessions/" + chat + ".toml"
	for _, k := range keys {
		v := set[k]
		if s, ok := v.(string); ok {
			fmt.Fprintf(&text, "%s = %q\n", k, s)
		} else {
			fmt.Fprintf(&text, "%s = %v\n", k, v)
		}
		h := sha256.Sum256([]byte(text.String()))
		fmt.Fprintf(&log, "%s\tprompt\t/se-config set %s %v\tok\t%s sha256=%s\n",
			now.UTC().Format(time.RFC3339), k, v, chatFile, hex.EncodeToString(h[:]))
	}
	return chatFile, text.String(), log.String()
}

// The chat step starts the chat as the harness does: it sends the session start event (session_id = the chat id) to
// `se hook SessionStart` with CLAUDE_ENV_FILE naming a file outside the repository. The variables SE leaves in that
// file go only to the agent's runs (C39 caller: a shell call of the agent carries its chat).

// sessionStart gives the args and stdin of the session start of the chat; cwd is the folder the world runs in.
func sessionStart(chat, cwd string) ([]string, string, error) {
	b, err := events.Make("SessionStart", map[string]any{"session_id": chat, "hook_event_name": "SessionStart",
		"source": "startup", "cwd": cwd})
	return []string{"hook", "SessionStart"}, string(b), err
}

// transcriptStep reads a transcript step: the chat and the lines of its transcript.
func transcriptStep(v any) (chat string, lines []string) {
	m, _ := v.(map[string]any)
	ls, _ := m["lines"].([]any)
	for _, l := range ls {
		lines = append(lines, fmt.Sprint(l))
	}
	return fmt.Sprint(m["chat"]), lines
}

// envVars reads the `export K=V` lines of an env file. None is an error: the session start did not name the chat.
func envVars(text string) (map[string]string, error) {
	vars := map[string]string{}
	for _, l := range strings.Split(text, "\n") {
		w := splitArgs(strings.TrimSpace(l))
		if len(w) == 2 && w[0] == "export" {
			if k, v, ok := strings.Cut(w[1], "="); ok {
				vars[k] = v
			}
		}
	}
	if len(vars) == 0 {
		return nil, fmt.Errorf("the session start left no variable in CLAUDE_ENV_FILE (%q)", text)
	}
	return vars, nil
}

// by gives who makes a run: a cmd run is the person's unless "by" says "agent"; an api call is made as the agent (an
// element's call inside an agent's se call) unless "by" says "person".
func (r Run) by() string {
	switch {
	case r.By != "":
		return r.By
	case r.Call != "":
		return "agent"
	}
	return "person"
}

// chatStep reads a chat step: {"chat": "c1"} or {"chat": {"id": "c1", "set": {"key": value}}}.
func chatStep(v any) (string, map[string]any) {
	if m, ok := v.(map[string]any); ok {
		set, _ := m["set"].(map[string]any)
		return fmt.Sprint(m["id"]), set
	}
	return fmt.Sprint(v), nil
}

// hookStdin builds the payload of a prompt or hook run from the recorded event of that kind (the case's fields
// over it). cwd is the folder the world runs in; {root} in the event stands for it. A prompt is typed in the chat.
func hookStdin(t *testing.T, c *Case, r Run, cwd string) (args []string, stdin string) {
	var name string
	fields := map[string]any{}
	if r.Prompt != "" {
		n, a, _ := strings.Cut(strings.TrimPrefix(r.Prompt, "/"), " ")
		name, args = "UserPromptExpansion", []string{"hook", "prompt"}
		fields = map[string]any{"session_id": c.chat, "prompt": r.Prompt, "command_name": n, "command_args": a}
	} else {
		name, args = r.Hook, []string{"hook", r.Hook}
		root, _ := json.Marshal(cwd)
		event := strings.ReplaceAll(string(r.Event), "{root}", strings.Trim(string(root), `"`))
		if err := json.Unmarshal([]byte(event), &fields); err != nil {
			t.Fatalf("run.event: %v", err)
		}
	}
	if _, ok := fields["cwd"]; !ok {
		fields["cwd"] = cwd
	}
	b, err := events.Make(name, fields)
	if err != nil {
		t.Fatal(err)
	}
	return args, string(b)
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

// seArgs reads run.cmd, which must start with se.
func seArgs(t *testing.T, cmd string) []string {
	a := splitArgs(cmd)
	if len(a) == 0 || a[0] != "se" {
		t.Fatalf("run.cmd must start with se: %q", cmd)
	}
	return a[1:]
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

func check(w world, c Case, r result) []string {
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
				text, ok := w.file(p)
				switch {
				case want == nil && ok:
					fails = append(fails, "file exists: "+p)
				case want != nil && !ok:
					fails = append(fails, "no file: "+p)
				case want != nil && !strings.Contains(text, fmt.Sprint(want)):
					fails = append(fails, fmt.Sprintf("file %s lacks %q", p, want))
				}
			}
		case "git_log_contains":
			log := w.gitLog()
			for _, s := range strs(v) {
				if !strings.Contains(log, s) {
					fails = append(fails, fmt.Sprintf("git log lacks %q", s))
				}
			}
		case "result":
			got, _ := json.Marshal(r.value)
			if wl, ok := v.([]any); ok {
				// A list answer: the same items in the same order.
				var gl []any
				_ = json.Unmarshal(got, &gl)
				if fmt.Sprint(gl) != fmt.Sprint(wl) {
					fails = append(fails, fmt.Sprintf("result = %v, want %v", gl, wl))
				}
				if r.err != nil {
					fails = append(fails, "error: "+r.err.Error())
				}
				break
			}
			var gm map[string]any
			_ = json.Unmarshal(got, &gm)
			m, _ := v.(map[string]any)
			for f, want := range m {
				if fmt.Sprint(gm[f]) != fmt.Sprint(want) {
					fails = append(fails, fmt.Sprintf("result.%s = %v, want %v", f, gm[f], want))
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
