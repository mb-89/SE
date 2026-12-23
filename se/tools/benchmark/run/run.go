// Package run is the benchmark's runs (BM1.2): on the person's yes it runs each task of the suite twice, once with
// SE and once as a plain agent with SE switched off, each in its own session, and writes one record into the
// history (F55.a to F55.c, IF7). Without the yes it asks and starts nothing. It also gives the advice to run or to
// skip while a release waits for the person, and answers the history.
//
// The package reaches the world only through the hub port and four ports of its own: the suite (a file system), the clock,
// the start of a session, and its outcome (passed or failed, and the tokens). The lines changed since a version come from a
// function the program gives.
package run

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/vc"
	"se/tools/benchmark"
)

// The names of the hub and the instance in the wiring.
const (
	Instance    = benchmark.ModuleName
	RunName     = "benchmark/run"
	HistoryName = "benchmark/history"
	AdviceName  = "benchmark/advice"
	ReleaseName = "release/status"
)

// Template is the template of a record; HistoryDir is the folder of the records, owned by the benchmark.
const (
	Template   = "benchmark-run"
	HistoryDir = "tools/benchmark/history/"
)

// Threshold is the advice rule: fewer lines of SE's code changed since the last run than this, outside tests,
// gives skip (For the person 5). The person may change it.
const Threshold = 50

// The two arms of a task: with SE and with SE switched off.
const (
	ArmOn  = "on"
	ArmOff = "off"
)

// phaseWaiting is the phase of release/status in which the advice is given.
const phaseWaiting = "waiting for the person"

// Task is one task of the suite: its id (the file name without .md), its bytes as read, and their hash.
type Task struct {
	ID   string
	Text []byte
	Hash string
}

// Outcome is the result of one task in one arm: whether the task's own check passed, and the tokens the session
// used.
type Outcome struct {
	Passed bool
	Tokens int
}

// Outcomes gives the outcome of a started session: it waits for the session's end, runs the task's check and
// counts the tokens of its transcript. The same reader serves both arms, so both are measured alike (F55.b).
type Outcomes interface {
	Outcome(t Task, arm string, s *msg.Session) (Outcome, error)
}

// Options are the benchmark's ports and its facts.
type Options struct {
	// Suite holds the tasks: each .md file at its top is one task (tools/benchmark/suite/).
	Suite fs.FS
	// Clock times each session.
	Clock sio.Clock
	// Version is SE's version, from the build; Model is the model of the run.
	Version string
	Model   string
	// Settings are the harness settings of both arms, written into the record.
	Settings map[string]any
	// Start starts the session of a task in an arm: a plain session of the harness, with SE or with SE switched off, and with
	// the same settings in both arms (F55.b). The program gives it, so the benchmark asks no other element for a session.
	Start func(t Task, arm string) (*msg.Session, error)
	// Outcomes reads the outcome of each session.
	Outcomes Outcomes
	// Lines gives the lines of SE's code outside tests changed since a version; nil when not known.
	Lines func(since string) (int, error)
	// Blessed says whether the person blessed the issue of the step (Ask): a run that no act of a person started needs that
	// bless. nil: nobody can tell, so only the act of a person starts a run.
	Blessed func(step string) (bool, error)
}

// Benchmark is the element instance benchmark on its hub port.
type Benchmark struct {
	o    Options
	port sio.HubPort
}

// New gives the benchmark on port.
func New(port sio.HubPort, o Options) *Benchmark { return &Benchmark{o: o, port: port} }

// link is where the rules of the benchmark are written.
const link = "ch7/i2/packages/BM1.2.md"

// refusal gives a Q5 refusal (DEC-U81).
func refusal(id errid.ID, cause, expectation, remedy string) *msg.Refusal {
	return msg.Refuse(id, cause, expectation, remedy).See(link)
}

// Serve answers benchmark/run and benchmark/history until stop.
func (b *Benchmark) Serve() (stop func(), err error) {
	s1, err := b.port.Answer(RunName, b.Run)
	if err != nil {
		return nil, err
	}
	s2, err := b.port.Answer(HistoryName, b.History)
	if err != nil {
		s1()
		return nil, err
	}
	return func() { s1(); s2() }, nil
}

// checked checks that ask is a request of kind whose args are only the names in allowed.
func checked(ask msg.Message, kind string, allowed ...string) (*msg.Request, error) {
	r, ok := ask.(*msg.Request)
	if !ok || (r.Kind != "" && r.Kind != kind) {
		return nil, refusal(errid.MsgType, "the ask is not a request of "+kind,
			"the benchmark answers "+kind+" here", "ask the element that answers it")
	}
	for k := range r.Args {
		if !slices.Contains(allowed, k) {
			return nil, refusal(errid.BenchmarkBadAsk, kind+" takes no arg "+k,
				"the contract of "+kind+" takes "+strings.Join(allowed, " and "), "leave out "+k)
		}
	}
	return r, nil
}

// Run answers benchmark/run. Without no_ask it asks the person and starts nothing (F55.a). With it, it runs each
// task in both arms and writes the record.
func (b *Benchmark) Run(ask msg.Message) ([]msg.Message, error) {
	r, err := checked(ask, RunName, "no_ask")
	if err != nil {
		return nil, err
	}
	if v, ok := r.Args["no_ask"]; ok && v != true {
		return nil, refusal(errid.BenchmarkBadAsk, fmt.Sprintf("no_ask is %v", v),
			"no_ask is true, or not given", "give --no-ask for a run, or leave it out for the question")
	}
	if r.Args["no_ask"] != true {
		return []msg.Message{&msg.Answer{Text: "Run the benchmark on " + b.o.Version + "?", NeedsPerson: true}}, nil
	}
	if r.Actor != "person" || r.Proof == "" {
		if err := b.blessed(); err != nil {
			return nil, err
		}
	}
	a, err := b.run()
	if err != nil {
		return nil, err
	}
	return []msg.Message{a}, nil
}

// blessed refuses a run for which nobody can show the yes of the person.
func (b *Benchmark) blessed() error {
	const only = "a run starts only on the yes of the person"
	if b.o.Blessed == nil {
		return refusal(errid.ProcessPersonOnly, "nothing here can say who blessed the benchmark run on "+b.o.Version, only, "the person starts the run")
	}
	yes, err := b.o.Blessed(b.step())
	if err == nil && !yes {
		err = refusal(errid.ProcessPersonOnly, "nobody blessed the benchmark run on "+b.o.Version, only,
			"hand in the issue "+b.step()+", and run again after its bless")
	}
	return err
}

// step names the question of a run on this version.
func (b *Benchmark) step() string { return vc.AskBenchmark + b.o.Version }

// Ask gives the issue that asks the person for a run on this version (F55.a): the recommendation with its reasons, and what the
// last run was. It starts nothing. The bless is the yes; for a no the person closes the issue.
func (b *Benchmark) Ask() (vc.Ask, error) {
	rs, err := b.records()
	if err != nil {
		return vc.Ask{}, err
	}
	advice, err := b.advice(rs)
	if err != nil {
		return vc.Ask{}, err
	}
	last := "no earlier run is recorded"
	if len(rs) > 0 {
		last = fmt.Sprintf("the last run was on %s with %s: %s", rs[0].Version, rs[0].Model, rs[0].summary())
	}
	return vc.Ask{ID: b.step(), Step: b.step(), Name: "Benchmark run on " + b.o.Version, Event: "a release asks for it",
		Outcome: "the benchmark runs once on " + b.o.Version + ", each task with SE and without it, and the result is in the history.",
		Result:  advice, Check: last,
		Bottom: advice + " A bless starts the run, which costs model calls; close the issue to skip it."}, nil
}

// LoadSuite reads the tasks of the suite, sorted by id, and the suite's hash: the hash of the sorted task hashes.
// A suite with no task is refused (benchmark.empty-suite).
func LoadSuite(fsys fs.FS) ([]Task, string, error) {
	if fsys == nil {
		return nil, "", emptySuite()
	}
	names, err := fs.Glob(fsys, "*.md")
	if err != nil {
		return nil, "", refusal(errid.BenchmarkSuiteUnreadable, "the suite cannot be read: "+err.Error(),
			"tools/benchmark/suite/ holds one .md file per task", "check the folder tools/benchmark/suite/")
	}
	sort.Strings(names)
	var tasks []Task
	var sums []string
	for _, n := range names {
		data, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, "", refusal(errid.BenchmarkSuiteUnreadable, "the task "+n+" cannot be read: "+err.Error(),
				"each task of tools/benchmark/suite/ can be read", "check the file tools/benchmark/suite/"+n)
		}
		h := sha256.Sum256(data)
		t := Task{ID: strings.TrimSuffix(n, ".md"), Text: data, Hash: hex.EncodeToString(h[:])}
		tasks = append(tasks, t)
		sums = append(sums, t.Hash)
	}
	if len(tasks) == 0 {
		return nil, "", emptySuite()
	}
	sort.Strings(sums)
	all := sha256.Sum256([]byte(strings.Join(sums, "\n")))
	return tasks, hex.EncodeToString(all[:]), nil
}

func emptySuite() error {
	return refusal(errid.BenchmarkEmptySuite, "the suite holds no task",
		"tools/benchmark/suite/ holds one .md file per task", "add the tasks of the suite, then run again")
}

// unchanged refuses when a task's bytes differ from those read at the start (IF7.a).
func (b *Benchmark) unchanged(tasks []Task, hash string) error {
	now, h, err := LoadSuite(b.o.Suite)
	if err == nil && h == hash {
		return nil
	}
	changed := "a task"
	for _, t := range tasks {
		i := slices.IndexFunc(now, func(n Task) bool { return n.ID == t.ID })
		if i < 0 || now[i].Hash != t.Hash {
			changed = t.ID
			break
		}
	}
	return refusal(errid.BenchmarkTaskChanged, "the task "+changed+" changed during the run",
		"the tasks are read unchanged for the whole run (IF7.a)",
		"leave tools/benchmark/suite/ alone while a run goes, then run again; no record was written")
}

// arm is one row of a record: one task in one arm.
type arm struct {
	ID      string
	Arm     string
	Passed  bool
	Seconds float64
	Tokens  int
	Fault   string // the harness fault that ended it; "" for none
}

// run runs the suite in both arms and writes the record.
func (b *Benchmark) run() (*msg.Answer, error) {
	tasks, hash, err := LoadSuite(b.o.Suite)
	if err != nil {
		return nil, err
	}
	if b.o.Outcomes == nil || b.o.Clock == nil || b.o.Start == nil {
		return nil, refusal(errid.BenchmarkNoOutcomes, "this SE cannot start a session or read its outcome",
			"the benchmark has a clock, a start of sessions and a reader of their outcomes", "run the benchmark from an SE that has them")
	}
	at := b.o.Clock.Now().UTC().Format(time.RFC3339)
	earlier, err := b.records()
	if err != nil {
		return nil, err
	}
	same := ofModel(earlier, b.o.Model)
	var rows []arm
	harness := ""
	faults := guard{}
	for _, t := range tasks {
		for _, a := range []string{ArmOn, ArmOff} {
			if err := b.unchanged(tasks, hash); err != nil {
				return nil, err
			}
			start := b.o.Clock.Now()
			var out Outcome
			s, err := b.start(t, a)
			if err == nil {
				harness = cmp.Or(harness, s.Harness)
				out, err = b.o.Outcomes.Outcome(t, a, s)
			}
			row := arm{ID: t.ID, Arm: a, Passed: out.Passed, Tokens: out.Tokens}
			if err != nil {
				row = arm{ID: t.ID, Arm: a}
				if row.Fault, err = faults.fault(t, a, err); err != nil {
					return nil, err
				}
			}
			row.Seconds = b.o.Clock.Now().Sub(start).Seconds()
			rows = append(rows, row)
		}
	}
	if err := b.unchanged(tasks, hash); err != nil {
		return nil, err
	}
	rec := record{Version: b.o.Version, Model: b.o.Model, Harness: harness, Settings: b.o.Settings, Suite: hash,
		Baseline: len(same) == 0, At: at, Status: "unreleased", Tasks: rows}
	p := HistoryDir + b.o.Version + "-" + slug(b.o.Model) + "-" + hash[:8] + ".md"
	put := &msg.Request{Type: "request", V: msg.Version("request"), Kind: "items/put",
		Actor: "agent", Args: map[string]any{"path": p, "template": Template, "fields": rec.fields(),
			"body": "One benchmark run (BM1.2). SE's history of runs owns these numbers.\n"}}
	ms, err := b.port.Call("items/put", put)
	if err != nil {
		return nil, err
	}
	if len(ms) == 1 {
		if it, ok := ms[0].(*msg.Item); ok && it.Path != "" {
			p = it.Path
		}
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Benchmark %s on %s (%s): %s.", rec.Version, rec.Model, rec.Harness, rec.summary())
	if rec.Baseline {
		fmt.Fprintf(&text, " A new baseline for %s.", rec.Model)
	} else if base := baseline(same); base != nil {
		fmt.Fprintf(&text, " Baseline %s: %s.", base.Version, base.summary())
	}
	fmt.Fprintf(&text, " Record: %s, committed by the release step.", p)
	return &msg.Answer{Text: text.String()}, nil
}

// start starts the session of task t in arm a.
func (b *Benchmark) start(t Task, a string) (*msg.Session, error) {
	s, err := b.o.Start(t, a)
	if err == nil && (s == nil || s.Session == "") {
		return nil, refusal(errid.BenchmarkNoSession, "the harness gave no session for "+t.ID+"/"+a,
			"each task gets a session of its own", "check that the agent runs by itself, then run again")
	}
	return s, err
}

// slug gives model as a part of a file name.
func slug(model string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(model) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	if b.Len() == 0 {
		return "unknown"
	}
	return b.String()
}

// record is the front matter of one record (IF7.b).
type record struct {
	Path     string
	Version  string
	Model    string
	Harness  string
	Settings map[string]any
	Suite    string
	Baseline bool
	At       string
	Status   string
	Tasks    []arm
}

func (r record) fields() map[string]any {
	tasks := make([]any, 0, len(r.Tasks))
	for _, t := range r.Tasks {
		row := map[string]any{"id": t.ID, "arm": t.Arm, "passed": t.Passed, "seconds": t.Seconds, "tokens": t.Tokens}
		if t.Fault != "" {
			row["fault"] = t.Fault
		}
		tasks = append(tasks, row)
	}
	settings := r.Settings
	if settings == nil {
		settings = map[string]any{}
	}
	return map[string]any{"version": r.Version, "model": r.Model, "harness": r.Harness, "settings": settings,
		"suite": r.Suite, "baseline": r.Baseline, "at": r.At, "status": r.Status, "tasks": tasks}
}

// parse gives the record of an item of the template; ok is false for any other item.
func parse(it *msg.Item) (record, bool) {
	if !strings.HasPrefix(it.Template, Template) {
		return record{}, false
	}
	f := it.Fields
	s := func(k string) string { v, _ := f[k].(string); return v }
	r := record{Path: it.Path, Version: s("version"), Model: s("model"), Harness: s("harness"), Suite: s("suite"),
		At: s("at"), Status: s("status")}
	r.Baseline, _ = f["baseline"].(bool)
	r.Settings, _ = f["settings"].(map[string]any)
	ts, _ := f["tasks"].([]any)
	for _, x := range ts {
		m, _ := x.(map[string]any)
		id, _ := m["id"].(string)
		a, _ := m["arm"].(string)
		p, _ := m["passed"].(bool)
		sec, _ := number(m["seconds"])
		tok, _ := number(m["tokens"])
		fault, _ := m["fault"].(string)
		r.Tasks = append(r.Tasks, arm{ID: id, Arm: a, Passed: p, Seconds: sec, Tokens: int(tok), Fault: fault})
	}
	return r, true
}

// number gives a JSON or Go number as a float64.
func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}

// summary gives the arms of r: passed of all with the faults, the seconds and the tokens, with SE first.
func (r record) summary() string {
	var parts []string
	for _, a := range []string{ArmOn, ArmOff} {
		n, passed, faults, sec, tok := 0, 0, 0, 0.0, 0
		for _, t := range r.Tasks {
			if t.Arm != a {
				continue
			}
			n++
			sec += t.Seconds
			tok += t.Tokens
			if t.Passed {
				passed++
			}
			if t.Fault != "" {
				faults++
			}
		}
		name := "with SE"
		if a == ArmOff {
			name = "without SE"
		}
		parts = append(parts, fmt.Sprintf("%s %d/%d passed%s, %.0f s, %d tokens", name, passed, n, faulted(faults), sec, tok))
	}
	return strings.Join(parts, "; ")
}

// records gives the records of the history, newest first.
func (b *Benchmark) records(filter ...string) ([]record, error) {
	args := map[string]any{"template": Template}
	if len(filter) > 0 && filter[0] != "" {
		args["filter"] = filter[0]
	}
	ms, err := b.port.Call("items/query", &msg.Request{Type: "request",
		V: msg.Version("request"), Kind: "items/query", Actor: "agent", Args: args})
	if err != nil {
		return nil, err
	}
	var out []record
	for _, m := range ms {
		if it, ok := m.(*msg.Item); ok {
			if r, ok := parse(it); ok {
				out = append(out, r)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].At != out[j].At {
			return out[i].At > out[j].At
		}
		return out[i].Path > out[j].Path
	})
	return out, nil
}

// ofModel gives the records of model, in their order.
func ofModel(rs []record, model string) []record {
	var out []record
	for _, r := range rs {
		if r.Model == model {
			out = append(out, r)
		}
	}
	return out
}

// baseline gives the oldest of the records of one model (newest first), or nil.
func baseline(rs []record) *record {
	if len(rs) == 0 {
		return nil
	}
	return &rs[len(rs)-1]
}

// History answers benchmark/history: one row per run, newest first, each compared with the baseline of its model
// among the runs listed. The filter goes to items/query unchanged; head keeps the newest runs.
func (b *Benchmark) History(ask msg.Message) ([]msg.Message, error) {
	r, err := checked(ask, HistoryName, "filter", "head")
	if err != nil {
		return nil, err
	}
	filter, _ := r.Args["filter"].(string)
	if v, ok := r.Args["filter"]; ok && (filter == "" || v == nil) {
		return nil, refusal(errid.BenchmarkBadAsk, "the filter is not a text", "a filter in the filter language",
			"give the filter as a text, for example model: opus*")
	}
	head := 0
	if v, ok := r.Args["head"]; ok {
		n, isNum := number(v)
		if !isNum || n < 1 || n != math.Trunc(n) {
			return nil, refusal(errid.BenchmarkBadAsk, fmt.Sprintf("head is %v", v), "head is a whole number above 0",
				"give --head 3, or leave it out")
		}
		head = int(n)
	}
	rs, err := b.records(filter)
	if err != nil {
		return nil, err
	}
	if len(rs) == 0 {
		text := "No benchmark run is recorded."
		if filter != "" {
			text = "No benchmark run matches " + filter + "."
		}
		return []msg.Message{&msg.Answer{Text: text}}, nil
	}
	shown := rs
	if head > 0 && head < len(rs) {
		shown = rs[:head]
	}
	var lines []string
	for _, x := range shown {
		row := fmt.Sprintf("%s %s (%s, %s): %s", x.Version, x.Model, x.Harness, x.Status, x.summary())
		base := baseline(ofModel(rs, x.Model))
		switch {
		case x.Baseline || base == nil || base.Path == x.Path:
			row += "; baseline"
		default:
			row += fmt.Sprintf("; against baseline %s: %s", base.Version, base.summary())
		}
		lines = append(lines, row)
	}
	return []msg.Message{&msg.Answer{Text: strings.Join(lines, "\n"), Lines: lines}}, nil
}

// Advise writes the advice while a release waits for the person: run or skip, with the reasons. In any other
// phase it writes the empty value, with no call.
func (b *Benchmark) Advise() error {
	v, err := b.port.Read(ReleaseName)
	if err != nil {
		return err
	}
	phase := ""
	if len(v.Messages) == 1 {
		if s, ok := v.Messages[0].(*msg.State); ok {
			phase, _ = s.Values["phase"].(string)
		}
	}
	if phase != phaseWaiting {
		return b.port.Write(AdviceName)
	}
	rs, err := b.records()
	if err != nil {
		return err
	}
	text, err := b.advice(rs)
	if err != nil {
		return err
	}
	return b.port.Write(AdviceName, &msg.Answer{Type: "answer", V: msg.Version("answer"),
		Text: text, NeedsPerson: true})
}

// advice gives the recommendation with its reasons, from the runs so far: run or skip.
func (b *Benchmark) advice(rs []record) (text string, err error) {
	same := ofModel(rs, b.o.Model)
	switch {
	case len(same) == 0:
		text = fmt.Sprintf("Run the benchmark on %s: no earlier run of %s.", b.o.Version, b.o.Model)
	case b.o.Lines == nil:
		text = fmt.Sprintf("Run the benchmark on %s: the size of the change since the last run (%s on %s) is not known.",
			b.o.Version, same[0].Version, b.o.Model)
	default:
		n, err := b.o.Lines(same[0].Version)
		if err != nil {
			return "", err
		}
		verb, rule := "Run", fmt.Sprintf("%d or more", Threshold)
		if n < Threshold {
			verb, rule = "Skip", fmt.Sprintf("fewer than %d", Threshold)
		}
		text = fmt.Sprintf("%s the benchmark on %s: %d lines of SE's code outside tests changed since the last "+
			"run (%s on %s), %s.", verb, b.o.Version, n, same[0].Version, b.o.Model, rule)
	}
	return text, nil
}
