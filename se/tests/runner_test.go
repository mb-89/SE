// Package tests runs the case tables in cases/ (7.2). See README.md for the case format and the modes.
//
//	go test ./tests/                    every ready case, in memory against the fakes; each must pass, or answer
//	                                    "not implemented" (skipped: not built yet); any other failure fails
//	SE_MODE=real go test ./tests/       the same tables against the spawned binary, a temp folder and real git
//	SE_RED=1 go test ./tests/           every ready case must fail, and only with "not implemented" (7.4)
//	SE_WRONG=1 go test ./tests/         each passing case is checked once more against a wrong answer: its want
//	                                    must fail (7.4 step 3); a want that still holds is "want cannot fail"
//	SE_SUITE=1 go test ./tests/         the release suite too: the judged tests (a grader, claude -p, judges each
//	                                    against its rubric) and, with SE_MODE=real, the agent runs (claude -p,
//	                                    headless); they cost model calls. Without it they are skipped and counted
//	SE_CASES=C04,E2 go test ./tests/    only these case files
//	SE_WAVE=1 go test ./tests/          only the cases of waves up to 1 (7.3)
//
// Add -v to see the counts and the lists of skipped cases.
package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"slices"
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
	Text   string           `json:"text"`
	Reqs   []string         `json:"reqs"`
	Needs  []string         `json:"needs"`
	Kind   string           `json:"kind"`
	Wave   *int             `json:"wave"`
	Setup  []map[string]any `json:"setup"`
	Run    json.RawMessage  `json:"run"`
	Want   map[string]any   `json:"want"`
	Status string           `json:"status"` // ready or judged
	Note   string           `json:"note"`
	// Todo: the case is not written yet (what the old note said); the runner skips it and lists it
	Todo string `json:"todo"`
	// Serves: the units the case serves (story row, verification sentence, contract line, design behaviour)
	Serves []string `json:"serves"`
	Claims []string `json:"claims"`
	// Rubric and Pass: a judged test's criteria (one sentence each) and its pass rule ("all" or a number)
	Rubric []string `json:"rubric"`
	Pass   any      `json:"pass"`
	// RealOnly: the case measures the real system, which no fake can give (the wall time of the real suite or of a
	// real install): it runs in real mode only (CR-13 #836). An agent run is real mode only without it
	RealOnly bool `json:"real_only"`
	// Suite: a suite-only case that is not an agent run, such as a timed test (C6): it runs only in the release
	// suite (SE_SUITE=1); otherwise it is skipped and listed with the release suite
	Suite bool              `json:"suite"`
	extra map[string]string // env from setup
	chat  string            // the chat of the last chat step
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
	// Agent: a prompt for the real harness, run headless (claude -p) in the case folder; real mode and SE_SUITE=1
	Agent    string   `json:"agent"`
	MaxTurns int      `json:"max_turns"`
	Model    string   `json:"model"` // the model of the agent run (claude --model), CR-13 #835; "": the harness default
	Allow    []string `json:"allow"` // the tools the agent may use without asking (--allowedTools); none by default
	// File: an edit between two commands of the steps (the agent or the person changes a file). The path is in the
	// case folder; {install} is the installed SE (C01), {home} the scratch home
	File map[string]any `json:"file"`
	// Shell: a command line the person or the harness runs outside se (the installed hook script, a hand git push),
	// real mode only (the case is real_only). NoSE: se is not on its PATH (SE is down, C25.u2)
	Shell string `json:"shell"`
	NoSE  bool   `json:"no_se"`
	Steps []Run  `json:"steps"`
	// Suite and Test: one case of an I/O module's contract suite (suite_test.go): the fake in memory, the real
	// module in real mode
	Suite string `json:"suite"`
	Test  string `json:"test"`
	// Exit: the exit code a step of the steps must give. A step before the last that states none must exit 0
	Exit *int `json:"exit"`
}

// hasAgent says whether the run or one of its steps is an agent run.
// realCase says whether the case runs in real mode: an agent run (a real model), or a measurement of the real system
// (real_only). Every other case runs in memory, with the fakes; the I/O suites check the fakes against the outside
// once (C9, SE_REAL=1). A case runs in one mode only (CR-13 #836).
func realCase(c *Case, r Run) bool { return c.RealOnly || r.hasAgent() }

// tier gives the tier of a case (CR-13 #837): "overhaul" for a timed test (SE_OVERHAUL=1: measurements, at
// overhauls), "release" for an agent run or a judged test (SE_SUITE=1, at releases), else "work". Neither of the
// two runs during work or at gates.
func tier(c *Case, r Run) string {
	switch {
	case c.Status == "judged" || r.hasAgent():
		return "release"
	case c.Suite:
		return "overhaul"
	}
	return "work"
}

// tierRuns says whether a case of the tier runs: each tier runs alone (CR-13 #837). SE_SUITE=1 runs the release
// tier, SE_OVERHAUL=1 the overhaul tier, neither the work tests.
func tierRuns(tier string, suite, overhaul bool) bool {
	switch tier {
	case "release":
		return suite
	case "overhaul":
		return overhaul
	}
	return !suite && !overhaul
}

func (r Run) hasAgent() bool {
	return r.Agent != "" || slices.ContainsFunc(r.Steps, Run.hasAgent)
}

type result struct {
	exit           int
	stdout, stderr string
	transcript     string // an agent run's transcript (stream-json lines)
	value          any
	err            error
	elapsed        time.Duration // the run's wall time (the want "within" of a timed suite-only case)
	stepFails      []string      // the steps before the last whose exit is not the one they state (0 by default)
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
	state() *state // the work tree, the refs, HEAD and the remotes, now
}

// ref is a ref of the world: the commit it names, that commit's message, and its history.
type ref struct {
	id, msg string
	log     string            // every message of its history, as git log --format=%B
	ids     map[string]bool   // every commit of its history
	tree    map[string]string // the files its commit holds, path to text (git ls-tree -r, git cat-file)
}

// state is what a case can see of the world: taken before the run and after it.
type state struct {
	files  map[string]string // the work tree (no .git), path to text
	refs   map[string]ref    // full ref names (refs/heads/main, refs/tags/v1, refs/remotes/origin/main) and HEAD
	head   string            // the checked-out branch; "HEAD" when detached; "" with no repository
	remote map[string]ref    // "<remote>/<branch>": the branches on the far side of each remote
	rtags  map[string]ref    // "<remote>/<tag>": the tags on the far side of each remote
	home   map[string]string // the scratch home, path to text: read by a files want "{home}/<path>" only
	inst   map[string]string // the installed SE (C01), path to text: read by a files want "{install}/<path>" only
}

func newState() *state {
	return &state{files: map[string]string{}, refs: map[string]ref{}, remote: map[string]ref{}, rtags: map[string]ref{},
		home: map[string]string{}, inst: map[string]string{}}
}

// find gives a ref by the name a case uses: a full name, HEAD, a branch, a remote branch or a tag.
func (s *state) find(name string) (ref, bool) {
	for _, n := range []string{name, "refs/heads/" + name, "refs/remotes/" + name, "refs/tags/" + name} {
		if r, ok := s.refs[n]; ok {
			return r, true
		}
	}
	return ref{}, false
}

// file gives a file of the work tree, or of the scratch home for a path "{home}/<path>".
func (s *state) file(p string) (string, bool) {
	m, rel := s.place(p)
	t, ok := m[rel]
	return t, ok
}

// place gives the map that holds a path of a want, and the path in it: "{home}/<path>" is in the scratch home (what
// an installer writes there), "{install}/<path>" in the installed SE (C01), any other path in the work tree.
func (s *state) place(p string) (map[string]string, string) {
	if h, ok := strings.CutPrefix(p, "{home}/"); ok {
		return s.home, h
	}
	if h, ok := strings.CutPrefix(p, "{install}/"); ok {
		return s.inst, h
	}
	return s.files, p
}

// under says whether a file lies in the folder p of a want (a "files" want of null on a folder: no file in it).
func (s *state) under(p string) bool {
	m, rel := s.place(strings.TrimSuffix(p, "/"))
	for k := range m {
		if strings.HasPrefix(k, rel+"/") {
			return true
		}
	}
	return false
}

// changed lists what differs between two states: paths of the work tree, refs by full name, HEAD (the branch
// checked out or the commit it names) and remote branches as "<remote>/<branch>".
func changed(a, b *state) []string {
	var out []string
	for p, x := range b.files {
		if y, ok := a.files[p]; !ok || x != y {
			out = append(out, p)
		}
	}
	for p := range a.files {
		if _, ok := b.files[p]; !ok {
			out = append(out, p)
		}
	}
	refs := func(x, y map[string]ref) {
		for n, r := range y {
			if o, ok := x[n]; !ok || o.id != r.id {
				out = append(out, n)
			}
		}
		for n := range x {
			if _, ok := y[n]; !ok {
				out = append(out, n)
			}
		}
	}
	refs(a.refs, b.refs)
	refs(a.remote, b.remote)
	refs(a.rtags, b.rtags)
	if a.head != b.head && !slices.Contains(out, "HEAD") {
		out = append(out, "HEAD")
	}
	sort.Strings(out)
	return slices.Compact(out)
}

// allowed says whether a change is in the list of an "unchanged" want: the same name, a path in a named folder
// ("notes/" or "notes"), or a match of a pattern ("notes/*.md").
func allowed(change string, list []string) bool {
	for _, a := range list {
		d := strings.TrimSuffix(a, "/")
		if change == d || strings.HasPrefix(change, d+"/") {
			return true
		}
		if change == "refs/remotes/"+d { // a remote branch (origin/main) moves its tracking ref with it
			return true
		}
		if ok, _ := path.Match(a, change); ok {
			return true
		}
	}
	return false
}

// errRealOnly marks a setup step the fakes cannot build. The case runs in real mode only; in memory it is skipped
// and counted, never passed.
var errRealOnly = errors.New("real-mode only")

// errMemoryOnly marks a setup step only the fakes can build (an operating system or a release source that the test
// names, C44, C22). The case runs in memory only; in real mode it is skipped and counted, never passed.
var errMemoryOnly = errors.New("memory only")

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

// load reads the cases to run: status ready or judged. Any other status is an error (R2: no case needs a person).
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
			if c.Status != "ready" && c.Status != "judged" {
				t.Errorf("%s: status %q: a case is ready or judged", c.ID, c.Status)
				continue
			}
			if maxWave >= 0 && (c.Wave == nil || *c.Wave > maxWave) {
				continue
			}
			all = append(all, c)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	return all
}

// tally keeps the lists the run reports.
type tally struct {
	passed, notYet, realOnly, memMode, memOnly, todo, overhaul, workTier, suite, right, early, defaultExit []string
	failed, cannotFail                                                                                     []string
	wrongNA                                                                                                int
	wrong                                                                                                  map[string]string
	judged                                                                                                 []judgedResult
}

func (l *tally) add(list *[]string, id string) { *list = append(*list, id) }

func TestCases(t *testing.T) {
	red := os.Getenv("SE_RED") != ""
	wrongMode := os.Getenv("SE_WRONG") != ""
	suiteOn := os.Getenv("SE_SUITE") == "1"       // the release tier: judged tests and agent runs
	overhaulOn := os.Getenv("SE_OVERHAUL") == "1" // the overhaul tier: the timed tests (CR-13 #837)
	mode := "memory"
	if realMode {
		mode = "real"
	}
	l := &tally{wrong: map[string]string{}}
	cases := load(t)
	for _, c := range cases {
		c := c
		t.Run(c.ID, func(t *testing.T) {
			var run Run
			if err := json.Unmarshal(c.Run, &run); err != nil && c.Todo == "" {
				l.wrong[c.ID] = "run: " + err.Error()
				t.Fatalf("run: %v", err)
			}
			switch {
			case c.Todo != "":
				l.add(&l.todo, c.ID)
				t.Skip("todo: " + c.Todo)
			case tier(&c, run) == "release" && (!tierRuns("release", suiteOn, overhaulOn) || red):
				l.add(&l.suite, c.ID)
				t.Skip("judged test or agent run, release tier: set SE_SUITE=1 (it costs model calls)")
			case tier(&c, run) == "overhaul" && (!tierRuns("overhaul", suiteOn, overhaulOn) || red):
				l.add(&l.overhaul, c.ID)
				t.Skip("timed test, overhaul tier: set SE_OVERHAUL=1")
			case tier(&c, run) == "work" && !tierRuns("work", suiteOn, overhaulOn):
				l.add(&l.workTier, c.ID)
				t.Skip("work test: a tier run (SE_SUITE=1 or SE_OVERHAUL=1) runs its tier only")
			case realCase(&c, run) && !realMode:
				l.add(&l.realOnly, c.ID)
				t.Skip("real mode only: real_only or an agent run (SE_MODE=real)")
			case !realCase(&c, run) && realMode:
				l.add(&l.memMode, c.ID)
				t.Skip("runs in memory, not in real mode (CR-13 #836)")
			}
			if c.Status == "judged" {
				if err := rubricOK(c); err != nil {
					l.add(&l.failed, c.ID)
					t.Fatalf("judged test: %v", err)
				}
			}
			var w world
			if realMode {
				w = newReal(t)
			} else {
				w = newMemory(t)
			}
			c.extra = map[string]string{}
			for _, st := range c.Setup {
				for k, v := range st {
					err := w.setup(&c, k, v)
					if errors.Is(err, errRealOnly) { // a case that runs in one mode only must say so (CR-13 #836)
						l.wrong[c.ID] = "setup: " + err.Error() + "; mark the case real_only"
						t.Fatalf("setup needs the real world: %v; mark the case real_only", err)
					}
					if errors.Is(err, errMemoryOnly) {
						l.add(&l.memOnly, c.ID)
						t.Skipf("%v", err)
					}
					if err != nil {
						l.wrong[c.ID] = "setup: " + err.Error()
						t.Fatalf("setup (wrong reason): %v", err) // a setup that fails is never the right red
					}
				}
			}
			before := w.state()
			start := time.Now()
			r := w.run(t, &c, run)
			if r.elapsed == 0 { // a run of steps times its last step
				r.elapsed = time.Since(start)
			}
			after := w.state()
			if c.Status == "judged" {
				e := gradeCase(t, c, run, r, before, after)
				l.judged = append(l.judged, e)
				if !e.Passed {
					l.add(&l.failed, c.ID)
					t.Errorf("judged %s: %d of %d criteria pass, rule %v; %s", c.ID, e.Count, len(c.Rubric), c.Pass, e.Error)
				} else {
					l.add(&l.passed, c.ID)
				}
				return
			}
			if defaultExit(c) {
				l.add(&l.defaultExit, c.ID)
			}
			fails := check(c, before, after, r)
			switch {
			case red && len(fails) == 0:
				l.add(&l.early, c.ID)
				t.Errorf("passes before the build: the case checks nothing the stand-in lacks")
			case red && !r.notImplemented():
				l.wrong[c.ID] = fmt.Sprintf("exit %d, stderr %q, err %v", r.exit, r.stderr, r.err)
				t.Errorf("red for the wrong reason: exit %d, stderr %q, err %v; fails: %v", r.exit, r.stderr, r.err, fails)
			case red:
				l.add(&l.right, c.ID)
			case len(fails) > 0 && r.notImplemented():
				l.add(&l.notYet, c.ID)
				t.Skipf("not built yet: %s", strings.TrimSpace(r.stderr+errText(r.err)))
			case len(fails) > 0:
				l.add(&l.failed, c.ID)
				t.Errorf("%s (%s)\n  %s", c.ID, c.Source, strings.Join(fails, "\n  "))
				if os.Getenv("SE_DEBUG") != "" {
					t.Logf("stdout %q stderr %q", r.stdout, r.stderr)
				}
			default:
				l.add(&l.passed, c.ID)
				if wrongMode {
					for _, why := range cannotFail(c, before, after, r, &l.wrongNA) {
						l.add(&l.cannotFail, c.ID+" ("+why+")")
						t.Errorf("want cannot fail: %s", why)
					}
				}
			}
		})
	}
	report(t, mode, len(cases), l, red, wrongMode, suiteOn)
}

func report(t *testing.T, mode string, n int, l *tally, red, wrongMode, suiteOn bool) {
	ids := make([]string, 0, len(l.wrong))
	for id, why := range l.wrong {
		ids = append(ids, id+" ("+why+")")
	}
	sort.Strings(ids)
	t.Logf("%s mode: %d cases (ready and judged)", mode, n)
	if red {
		t.Logf("red for the right reason: %d", len(l.right))
		t.Logf("red for the wrong reason: %d %v", len(l.wrong), ids)
		t.Logf("early pass: %d %v", len(l.early), l.early)
	} else {
		t.Logf("pass: %d; fail: %d; not built yet (skipped): %d", len(l.passed), len(l.failed)+len(l.wrong), len(l.notYet))
		if len(l.failed) > 0 || len(l.wrong) > 0 {
			t.Logf("failed: %v %v", l.failed, ids)
		}
	}
	t.Logf("skipped, todo (not written yet): %d %v", len(l.todo), l.todo)
	if mode == "real" {
		t.Logf("skipped, memory mode (go test ./tests/ runs them): %d", len(l.memMode))
	} else {
		t.Logf("skipped, real mode only (SE_MODE=real runs them): %d %v", len(l.realOnly), l.realOnly)
	}
	t.Logf("skipped, memory only (a faked operating system or release source): %d %v", len(l.memOnly), l.memOnly)
	t.Logf("skipped, release tier (SE_SUITE=1: judged tests, agent runs): %d %v", len(l.suite), l.suite)
	t.Logf("skipped, overhaul tier (SE_OVERHAUL=1: timed tests): %d %v", len(l.overhaul), l.overhaul)
	if len(l.workTier) > 0 {
		t.Logf("skipped, work tests (a tier run runs its tier only): %d", len(l.workTier))
	}
	t.Logf("ran with the default exit 0 (no exit in want): %d", len(l.defaultExit))
	if wrongMode {
		t.Logf("want cannot fail: %d %v", len(l.cannotFail), l.cannotFail)
		t.Logf("wrong exit not checked (an api case with no exit in want): %d", l.wrongNA)
	}
	if suiteOn {
		writeJudged(t, l.judged)
	}
}

// exitKinds are the kinds of run whose exit code a case checks, 0 when its want names none.
var exitKinds = []string{"cli", "prompt", "hook", "suite"}

// defaultExit says whether the case relies on the default exit 0.
func defaultExit(c Case) bool {
	_, ok := c.Want["exit"]
	return !ok && slices.Contains(exitKinds, c.Kind)
}

// cannotFail checks a passing case's want once more against two wrong answers (7.4 step 3). (a) The same run with
// the wrong exit code (0 -> 2, any other -> 0). (b) Nothing done: the state before the run, no output, the same
// exit code. The want must fail both; each that it does not fail is a finding. A case whose want checks no exit
// code (an api case) skips (a) and counts it in na.
func cannotFail(c Case, before, after *state, r result, na *int) []string {
	var out []string
	_, hasExit := c.Want["exit"]
	if hasExit || defaultExit(c) {
		wr := r
		wr.exit = map[bool]int{true: 2, false: 0}[r.exit == 0]
		if len(check(c, before, after, wr)) == 0 {
			out = append(out, fmt.Sprintf("holds with exit %d", wr.exit))
		}
	} else {
		*na++
	}
	if silent(c) || c.Kind == "suite" {
		// the words ask that SE does nothing here: doing nothing is not a wrong answer; a suite case's want is the
		// suite case's own checks, so only its result (the exit) can be wrong
		*na++
	} else if len(check(c, before, before, result{exit: r.exit})) == 0 {
		out = append(out, "holds when SE does nothing")
	}
	return out
}

// silent is a want whose words ask that SE says nothing and changes nothing (a guardrail that does not fire in a
// foreign project, UC6): "unchanged": true, and no key that wants output or a place to exist.
func silent(c Case) bool {
	if c.Want["unchanged"] != true {
		return false
	}
	for k := range c.Want {
		if k != "unchanged" && k != "exit" && !strings.HasSuffix(k, "_not_contains") && !strings.HasSuffix(k, "_empty") {
			return false
		}
	}
	return true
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
// `se hook SessionStart`. A shell call of the agent carries its chat only through the shell door (CR-11 K3, C29,
// C39): a run "by": "agent" first sends the command to the door (`se hook PreToolUse`), then runs the command the
// door gives back (agentCmd). A call without the chat ID is the person's.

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

// doorEvent is the door's event for a shell call of the agent: the command, in the chat of the case.
func doorEvent(c *Case, cmd string) Run {
	e := map[string]any{"hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_input": map[string]any{"command": cmd},
		"tool_use_id": "toolu_runner"}
	if c.chat != "" {
		e["session_id"] = c.chat
	}
	b, _ := json.Marshal(e)
	return Run{Hook: "PreToolUse", Event: b}
}

// rewritten reads the door's answer: the command it gives back (Claude Code: hookSpecificOutput.updatedInput.command),
// or the command as it was when the door does not rewrite it. deny: the door refused the call (a deny decision).
func rewritten(stdout, cmd string) (out string, deny bool) {
	var a struct {
		Decision string `json:"decision"`
		Hook     struct {
			Decision string `json:"permissionDecision"`
			Updated  struct {
				Command string `json:"command"`
			} `json:"updatedInput"`
		} `json:"hookSpecificOutput"`
	}
	if json.Unmarshal([]byte(strings.TrimSpace(stdout)), &a) != nil {
		return cmd, false
	}
	if a.Hook.Decision == "deny" || a.Decision == "block" {
		return cmd, true
	}
	if a.Hook.Updated.Command != "" {
		return a.Hook.Updated.Command, false
	}
	return cmd, false
}

// shellVars splits a command line into the variables it sets before the program (`export K=V; ` or `K=V `) and the
// rest. The door no longer sets variables (CR-13 #815); a case's own command line still may.
func shellVars(line string) (map[string]string, string) {
	vars := map[string]string{}
	for {
		line = strings.TrimSpace(line)
		head, rest, _ := strings.Cut(line, ";")
		w := splitArgs(head)
		if len(w) == 2 && w[0] == "export" && strings.Contains(w[1], "=") {
			k, v, _ := strings.Cut(w[1], "=")
			vars[k] = v
			line = rest
			continue
		}
		w = splitArgs(line)
		if len(w) > 0 && strings.Contains(w[0], "=") && !strings.HasPrefix(w[0], "=") {
			k, v, _ := strings.Cut(w[0], "=")
			vars[k] = v
			line = strings.TrimSpace(strings.TrimPrefix(line, strings.SplitN(line, " ", 2)[0]))
			continue
		}
		return vars, line
	}
}

// agentCmd runs a command of the agent as the harness does: the door's event first (send), then, unless the door
// refused or is not built, the command it gives back, with the variables the rewrite sets (exec).
func agentCmd(c *Case, cmd string, send func(Run) result, exec func(cmd string, vars map[string]string) result) result {
	d := send(doorEvent(c, cmd))
	if d.notImplemented() || d.exit != 0 {
		return d
	}
	line, deny := rewritten(d.stdout, cmd)
	if deny {
		return d
	}
	vars, rest := shellVars(line)
	// CR-13 #815: the door gives the chat as se's own argument (`se --chat <id> ...`); se reads it itself, and an
	// element's call inside that se call (an api step "by agent") gets it as the chat variable
	if w := splitArgs(rest); len(w) >= 3 && w[0] == "se" && w[1] == "--chat" {
		vars["SE_CHAT"] = w[2]
	}
	return exec(rest, vars)
}

// stepExit checks the exit of a step before the last: the step's own exit, else 0 (lookback-1 #24).
func stepExit(i int, s Run, r result) string {
	want := 0
	if s.Exit != nil {
		want = *s.Exit
	}
	if r.exit != want && !r.notImplemented() {
		return fmt.Sprintf("step %d exit %d, want %d (stderr %q)", i+1, r.exit, want, strings.TrimSpace(r.stderr))
	}
	return ""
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
// over it). cwd is the folder the world runs in; {root} in the event stands for it, {tmp} for the temp folder. A
// prompt is typed in the chat.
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
		tmp, _ := json.Marshal(map[bool]string{false: "/fake/tmp", true: os.TempDir()}[realMode]) // the temp folder (C36)
		event = strings.ReplaceAll(event, "{tmp}", strings.Trim(string(tmp), `"`))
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

// program splits a run.cmd into its program, se or RUNME (C21: `RUNME setup` runs E1's own program), and its
// arguments.
func program(t *testing.T, cmd string) (string, []string) {
	a := splitArgs(cmd)
	if len(a) == 0 || (a[0] != "se" && a[0] != "RUNME") {
		t.Fatalf("run.cmd must start with se or RUNME: %q", cmd)
	}
	return a[0], a[1:]
}

// fakeStep reads a fake setup step: {"fake": "claude"}, or {"fake": {"name": "claude", "version": "1.9.0 (Claude
// Code)"}}: the harness program answers --version with that text.
func fakeStep(v any) (name, version string) {
	if m, ok := v.(map[string]any); ok {
		if s, ok := m["version"].(string); ok {
			version = s
		}
		return fmt.Sprint(m["name"]), version
	}
	return fmt.Sprint(v), ""
}

// osStep reads an os setup step: the name of the operating system the OS door's fake plays (linux or windows), and
// the package operations it is told to fail ("install git", "remove git") (C44 fake). "fail" is a list, or a map
// from the operation to the output the package manager gives when it fails (osFailOutput).
func osStep(v any) (name string, fail []string) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	m, _ := v.(map[string]any)
	if fm, ok := m["fail"].(map[string]any); ok {
		for op := range fm {
			fail = append(fail, op)
		}
		sort.Strings(fail)
		return fmt.Sprint(m["name"]), fail
	}
	return fmt.Sprint(m["name"]), strs(m["fail"])
}

// osFailOutput reads the output each failing package operation of an os step gives: {"fail": {"install git":
// "E: Unable to locate package git\n..."}} (C44 fake, C21.e2: SE reports its first meaningful line).
func osFailOutput(v any) map[string]string {
	m, _ := v.(map[string]any)
	fm, _ := m["fail"].(map[string]any)
	out := map[string]string{}
	for op, text := range fm {
		out[op] = fmt.Sprint(text)
	}
	return out
}

// osTakes reads the fake seconds each package operation of an os step takes on the fake clock (C44 fake, C43.u8):
// {"os": {"name": "linux", "takes": {"install git": 130}}}.
func osTakes(v any) map[string]any {
	m, _ := v.(map[string]any)
	t, _ := m["takes"].(map[string]any)
	return t
}

// osMachine reads the rest of an os step (C44 fake): the packages already installed, with their versions, and
// "manager": "none" for a machine with no system package manager.
func osMachine(v any) (installed map[string]any, manager string) {
	m, _ := v.(map[string]any)
	installed, _ = m["installed"].(map[string]any)
	if s, ok := m["manager"].(string); ok {
		manager = s
	}
	return installed, manager
}

// fileStep reads a file edit of the steps: its path (with {install} and {home} replaced) and its text.
func fileStep(f map[string]any, install, home string) (p, text string) {
	p = strings.NewReplacer("{install}", install, "{home}", home).Replace(fmt.Sprint(f["path"]))
	return p, fmt.Sprint(f["text"])
}

// deletes says whether a file step removes its file ("text": null).
func deletes(f map[string]any) bool {
	t, ok := f["text"]
	return ok && t == nil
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

// textsIn checks that each text is in s.
func textsIn(fails *[]string, what, s string, texts []string) {
	for _, x := range texts {
		if !strings.Contains(s, x) {
			*fails = append(*fails, fmt.Sprintf("%s lacks %q", what, x))
		}
	}
}

// remedies gives the texts that follow "remedy:" in the output, one per line that has it.
func remedies(out string) []string {
	var rs []string
	for _, l := range strings.Split(out, "\n") {
		if _, rest, ok := strings.Cut(l, "remedy:"); ok {
			rs = append(rs, strings.TrimSpace(rest))
		}
	}
	return rs
}

// check gives what of the case's want does not hold, against the run's answer and the states before and after.
func check(c Case, before, after *state, r result) []string {
	var fails []string
	want := c.Want
	if defaultExit(c) {
		want = map[string]any{"exit": float64(0)}
		for k, v := range c.Want {
			want[k] = v
		}
	}
	for k, v := range want {
		switch k {
		case "exit":
			if n, ok := v.(float64); !ok || int(n) != r.exit {
				fails = append(fails, fmt.Sprintf("exit %d, want %v (stderr %q)", r.exit, v, strings.TrimSpace(r.stderr)))
			}
		case "stdout_contains", "stderr_contains", "stdout_not_contains", "stderr_not_contains", "transcript_contains":
			out := r.stdout
			switch k {
			case "stderr_contains", "stderr_not_contains":
				out = r.stderr
			case "transcript_contains":
				out = r.transcript
			}
			for _, s := range strs(v) {
				if strings.Contains(out, s) == strings.HasSuffix(k, "_not_contains") {
					fails = append(fails, fmt.Sprintf("%s %q", k, s))
				}
			}
		case "within":
			if n, ok := v.(float64); !ok || r.elapsed > time.Duration(n*float64(time.Second)) {
				fails = append(fails, fmt.Sprintf("took %s, want within %v s", r.elapsed.Round(time.Millisecond), v))
			}
		case "stdout_ends":
			if !strings.HasSuffix(strings.TrimRight(r.stdout, "\n "), fmt.Sprint(v)) {
				fails = append(fails, fmt.Sprintf("stdout does not end with %q", v))
			}
		case "stdout_starts":
			if !strings.HasPrefix(strings.TrimLeft(r.stdout, "\n"), fmt.Sprint(v)) {
				fails = append(fails, fmt.Sprintf("stdout does not start with %q (first line %q)", v, strings.SplitN(strings.TrimLeft(r.stdout, "\n"), "\n", 2)[0]))
			}
		case "remedy":
			rs := remedies(r.stderr + "\n" + r.stdout)
			if !slices.ContainsFunc(rs, func(x string) bool { return strings.Contains(x, fmt.Sprint(v)) }) {
				fails = append(fails, fmt.Sprintf("no remedy %q after \"remedy:\" (remedies: %q)", v, rs))
			}
		case "files":
			m, _ := v.(map[string]any)
			for p, want := range m {
				text, ok := after.file(p)
				switch {
				case want == nil && ok:
					fails = append(fails, "file exists: "+p)
				case want == nil && after.under(p):
					fails = append(fails, "the folder holds files: "+p)
				case want != nil && !ok:
					fails = append(fails, "no file: "+p)
				case want != nil:
					textsIn(&fails, "file "+p, text, strs(want)) // a text, or a list: each text
				}
			}
		case "files_not_contains":
			// {"path": "text" or ["text", ...]}: the file holds none of the texts, or does not exist
			m, _ := v.(map[string]any)
			for p, not := range m {
				text, _ := after.file(p)
				for _, x := range strs(not) {
					if strings.Contains(text, x) {
						fails = append(fails, fmt.Sprintf("file %s holds %q", p, x))
					}
				}
			}
		case "commit_files":
			// {"<ref>": ["path", ...]} or {"<ref>": {"path": true, "other": null, "third": "text"}}: the commit the
			// ref names holds (true, or listed) or does not hold (null) each file; a text (or a list): the file
			// there holds it
			m, _ := v.(map[string]any)
			for n, want := range m {
				got, ok := after.find(n)
				if !ok {
					fails = append(fails, "no ref: "+n)
					continue
				}
				paths := map[string]any{}
				if pm, isMap := want.(map[string]any); isMap {
					paths = pm
				} else {
					for _, p := range strs(want) {
						paths[p] = true
					}
				}
				for p, w := range paths {
					text, holds := got.tree[p]
					switch {
					case w == nil && holds:
						fails = append(fails, fmt.Sprintf("the commit of %s holds %s", n, p))
					case w != nil && !holds:
						fails = append(fails, fmt.Sprintf("the commit of %s does not hold %s", n, p))
					case w != nil && w != true:
						textsIn(&fails, fmt.Sprintf("%s in the commit of %s", p, n), text, strs(w))
					}
				}
			}
		case "stdout_empty", "stderr_empty":
			out := map[bool]string{true: r.stdout, false: r.stderr}[k == "stdout_empty"]
			if (strings.TrimSpace(out) == "") != (v == true) {
				fails = append(fails, fmt.Sprintf("%s %v: the stream is %q", k, v, out))
			}
		case "count":
			// {"stdout": {"text": n}, "stderr": {...}, "<path>": {...}}: the text is in the stream or file n times
			m, _ := v.(map[string]any)
			for where, texts := range m {
				in, ok := map[string]string{"stdout": r.stdout, "stderr": r.stderr}[where]
				if !ok {
					in, _ = after.file(where)
				}
				tm, _ := texts.(map[string]any)
				for x, n := range tm {
					if got := strings.Count(in, x); float64(got) != n {
						fails = append(fails, fmt.Sprintf("%s holds %q %d times, want %v", where, x, got, n))
					}
				}
			}
		case "git_log_contains":
			textsIn(&fails, "git log of HEAD", after.refs["HEAD"].log, strs(v))
		case "refs":
			m, _ := v.(map[string]any)
			for n, want := range m {
				got, ok := after.find(n)
				switch {
				case want == nil && ok:
					fails = append(fails, "ref exists: "+n)
				case want != nil && !ok:
					fails = append(fails, "no ref: "+n)
				case want != nil && want != true && !strings.Contains(got.msg, fmt.Sprint(want)):
					fails = append(fails, fmt.Sprintf("the commit of %s lacks %q in its message (%q)", n, want, got.msg))
				}
			}
		case "branch_log":
			m, _ := v.(map[string]any)
			for n, want := range m {
				got, ok := after.find(n)
				if !ok {
					fails = append(fails, "no ref: "+n)
					continue
				}
				textsIn(&fails, "git log of "+n, got.log, strs(want))
			}
		case "tags":
			m, _ := v.(map[string]any)
			for n, want := range m {
				got, ok := after.refs["refs/tags/"+n]
				switch {
				case want == nil && ok:
					fails = append(fails, "tag exists: "+n)
				case want != nil && !ok:
					fails = append(fails, "no tag: "+n)
				case want != nil && want != true:
					on, _ := want.(map[string]any)
					if b, set := on["at"]; set {
						if r, found := after.find(fmt.Sprint(b)); !found || r.id != got.id {
							fails = append(fails, fmt.Sprintf("tag %s is not at the tip of %v", n, b))
						}
					}
					if rm, set := on["remote"]; set {
						if rt, found := after.rtags[fmt.Sprint(rm)+"/"+n]; !found || rt.id != got.id {
							fails = append(fails, fmt.Sprintf("the remote %v has no tag %s on the same commit", rm, n))
						}
					}
					if b, set := on["on"]; set {
						r, found := after.find(fmt.Sprint(b))
						if !found || !r.ids[got.id] {
							fails = append(fails, fmt.Sprintf("tag %s is not in the history of %v", n, b))
						}
					}
					if b, set := on["not_on"]; set {
						if r, found := after.find(fmt.Sprint(b)); found && r.ids[got.id] {
							fails = append(fails, fmt.Sprintf("tag %s is in the history of %v", n, b))
						}
					}
				}
			}
		case "remote":
			m, _ := v.(map[string]any)
			for n, want := range m {
				got, ok := after.remote[n]
				switch {
				case want == nil && ok:
					fails = append(fails, "the remote has the branch: "+n)
				case want != nil && !ok:
					fails = append(fails, "the remote has no branch: "+n)
				case want != nil:
					textsIn(&fails, "the remote's log of "+n, got.log, strs(want))
				}
			}
		case "head":
			if after.head != fmt.Sprint(v) {
				fails = append(fails, fmt.Sprintf("head %q, want %q", after.head, v))
			}
		case "unchanged":
			var ok []string
			if v != true {
				ok = strs(v)
			}
			for _, ch := range changed(before, after) {
				if !allowed(ch, ok) {
					fails = append(fails, "changed: "+ch)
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
	fails = append(fails, r.stepFails...)
	if len(c.Want) == 0 && c.Status != "judged" {
		fails = append(fails, "no want")
	}
	sort.Strings(fails)
	return fails
}
