// Package replay is the benchmark's replay (BM1.1): it runs a recorded session through today's hook client and
// the responders SE has, in memory, with no model and no container. Per tool call it compares today's verdict with
// the verdict the session's log recorded, and it times each hook call against the budget of 50 ms (DEC-10g, Q2).
// The report says plainly what it found and what a replay cannot see.
package replay

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/agent/bridgehead"
	"se/internal/agent/doors"
	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/harness"
	selog "se/internal/log"
	"se/internal/msg"
	"se/internal/settings"
)

// Instance is the element instance of the benchmark in the wiring.
const Instance = "benchmark"

// Format is the format of the report.
const Format = "replay/1"

// Budget is the time of one hook call (AB1.2's card, Q2).
const Budget = 50 * time.Millisecond

// The files of a recording folder (B3): the hook events, and the session's log as <session>.log.
const (
	EventsFile = "events.jsonl"
	LogSuffix  = ".log"
)

// Responder starts one responder on the replay's bus and gives its stop.
type Responder func(b *hub.Bus) (stop func(), err error)

// Responders are the responders of today's SE that the replay starts beside the Log (B5). No sentinel is
// among them yet: the program that runs the benchmark adds it here (BM1.3 #2632), and then the replay measures it.
func Responders() []Responder { return nil }

// Options are the replay's clocks, its log stream and its version.
type Options struct {
	// Clock times each hook call; the program gives the real clock, a test a fake (B8).
	Clock sio.Clock
	// BusClock is the clock of the in-memory bus and the Log; Clock when nil.
	BusClock sio.Clock
	// Store takes the replay's own log line (B9): the fake log stream in memory when nil (LOG1.4 L7).
	Store hub.Stream
	// Version is SE's version, from the build.
	Version string
	// Responders run on the bus beside the Log; the program gives Responders().
	Responders []Responder
	// Port, when set, is the port the replay reads the log and appends its line through, in place of the bus's
	// port of the instance benchmark (the contract tests give the test hub's).
	Port sio.HubPort
}

// Recording is a recorded session: its id, its hook events in order and its log file.
type Recording struct {
	Session string
	Events  [][]byte
	Log     string
}

// refusal gives a Q5 refusal of a bad recording.
func refusal(cause string) error {
	return msg.Refuse(errid.BenchmarkRecording, cause,
		"a recording folder with "+EventsFile+" (one hook event per line) and <session>"+LogSuffix+
			" (the session's log, se-log/1)",
		"record the session again, or copy its log from the state folder (se-log) into the folder")
}

// Load reads a recording folder. A missing or empty events file, an event line SE cannot read, or a missing log is
// refused with Q5.
func Load(fsys fs.FS) (*Recording, error) {
	b, err := fs.ReadFile(fsys, EventsFile)
	if err != nil {
		return nil, refusal("the recording has no " + EventsFile + ": " + err.Error())
	}
	rec := &Recording{}
	for i, line := range bytes.Split(b, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var ev struct {
			Hook    string `json:"hook_event_name"`
			Session string `json:"session_id"`
		}
		if err := json.Unmarshal(line, &ev); err != nil || ev.Hook == "" {
			why := "no hook_event_name"
			if err != nil {
				why = err.Error()
			}
			return nil, refusal(fmt.Sprintf("line %d of %s is no hook event: %s", i+1, EventsFile, why))
		}
		if rec.Session == "" {
			rec.Session = ev.Session
		}
		rec.Events = append(rec.Events, slices.Clone(line))
	}
	if len(rec.Events) == 0 {
		return nil, refusal(EventsFile + " holds no hook event")
	}
	if rec.Session == "" || !fs.ValidPath(rec.Session+LogSuffix) || strings.Contains(rec.Session, "/") {
		return nil, refusal(fmt.Sprintf("the first event names no session that can be a file name (%q)", rec.Session))
	}
	l, err := fs.ReadFile(fsys, rec.Session+LogSuffix)
	if err != nil {
		return nil, refusal("the recording has no log of session " + rec.Session + ": " + err.Error())
	}
	rec.Log = string(l)
	return rec, nil
}

// Difference is one tool call whose verdict today differs from the recorded one.
type Difference struct {
	Call     int    `yaml:"call"` // the place of the tool call in the session, from 1; 0 when a line names no call
	ToolUse  string `yaml:"tool_use,omitempty"`
	Tool     string `yaml:"tool,omitempty"`
	Recorded string `yaml:"recorded"`
	Today    string `yaml:"today"`
}

// Times are the times of the hook calls of one event kind, in milliseconds.
type Times struct {
	Count      int     `yaml:"count"`
	MedianMS   float64 `yaml:"median_ms"`
	P95MS      float64 `yaml:"p95_ms"`
	MaxMS      float64 `yaml:"max_ms"`
	OverBudget int     `yaml:"over_budget"`
}

// Slow is one hook call over the budget.
type Slow struct {
	Event int     `yaml:"event"` // the place of the event in the recording, from 1
	Kind  string  `yaml:"kind"`
	MS    float64 `yaml:"ms"`
}

// Report is the result of one replay, format replay/1.
type Report struct {
	Format    string   `yaml:"format"`
	Version   string   `yaml:"version"`
	Session   string   `yaml:"session"`
	Found     []string `yaml:"found"`
	CannotSee []string `yaml:"cannot_see"`
	Unwatched bool     `yaml:"unwatched"`
	Events    int      `yaml:"events"`
	ToolCalls int      `yaml:"tool_calls"`
	Refused   struct {
		Recorded int `yaml:"recorded"`
		Today    int `yaml:"today"`
	} `yaml:"refused"`
	Overrides   int              `yaml:"overrides"`
	Differences []Difference     `yaml:"differences"`
	BudgetMS    float64          `yaml:"budget_ms"`
	Times       map[string]Times `yaml:"times"`
	Slow        []Slow           `yaml:"slow"`
	Warning     string           `yaml:"warning,omitempty"`
}

// Code is the exit code of the report: 0 with the same verdicts, 1 when they differ (B9). Over budget is no
// failure (B8).
func (r *Report) Code() int {
	if len(r.Differences) > 0 {
		return 1
	}
	return 0
}

// noSentinel is the first line of a report in which no sentinel answered (B5).
const noSentinel = "# no sentinel answered: nothing answers sentinel/check in this replay, so every tool call passed unchecked"

// YAML gives the report. Its first line says so when no sentinel answered.
func (r *Report) YAML() []byte {
	b, err := yaml.Marshal(r)
	if err != nil { // a struct of plain fields always marshals
		panic(err)
	}
	if r.Unwatched {
		b = append([]byte(noSentinel+"\n"), b...)
	}
	return b
}

// cannotSee are the limits of every replay, said in each report (the person's note at the bless).
var cannotSee = []string{
	"No model ran. The replay does not show whether an agent works better, worse, faster or cheaper with SE.",
	"It checks only SE's own decisions: for each tool call, allowed or refused, and by which rule.",
	"It does not compare the cause and remedy texts of a refusal.",
	"The times are hook calls in one process on this machine. A real session also starts the se-hook program for each event, and the hub may be in another process.",
	"Events that the recording does not hold are not replayed.",
}

// call is one tool call of the replay.
type call struct {
	n      int // its place among the tool calls, from 1
	id     string
	tool   string
	key    string   // the action, as a refusal line names it
	today  string   // the rule that refused it today, or ""
	record string   // the rule that refused it in the session, or ""
	off    []string // the rules that somebody had switched off for it
}

// line is a line of the sentinel in the session's log: a refusal, or a call that passed because its rule was off (B4).
type line struct {
	override  bool
	rule, key string
}

// Key gives the action a as a line of the sentinel names it: the tool and its arguments, joined by spaces.
// Example: git push --force origin main.
func Key(a *msg.Action) string { return strings.Join(append([]string{a.Tool}, a.Args...), " ") }

// ruled is the text of such a line: the name of the rule, why it did not count for this call, and the action.
var ruled = regexp.MustCompile(`^([a-z][a-z-]*\.[a-z][a-z-]*)( \(.*\))? (.+)$`)

// parse gives the line of a log entry, or false. "git.force-push git push --force origin main" is a refusal. A warning
// ("git.no-verify (warn) git push ...") let the call pass, so it is none.
func parse(e *msg.Log) (line, bool) {
	m := ruled.FindStringSubmatch(e.Text)
	if m == nil || e.Kind != "override" && (e.Kind != "finding" || m[2] != "") {
		return line{}, false
	}
	return line{override: e.Kind == "override", rule: m[1], key: m[3]}, true
}

// split is the Log's stream in the replay: the recorded session reads the recording's log; every append goes to the
// replay's stream.
type split struct {
	rec   *Recording
	store hub.Stream
}

func (s split) Append(subject, data string) (uint64, error) { return s.store.Append(subject, data) }
func (s split) Read(subject string, fn func(string) error) error {
	if subject == selog.Subject(s.rec.Session) {
		for _, line := range strings.Split(s.rec.Log, "\n") {
			if line == "" {
				continue
			}
			if err := fn(line); err != nil {
				return err
			}
		}
		return nil
	}
	return s.store.Read(subject, fn)
}

// busHub is a sio.Hub over the replay's bus; the replay closes the bus.
type busHub struct{ b *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h busHub) Close()                             {}

// noFiles is the replay's files: an se.yaml, for the recorded session is of an SE project, and no other file, so a
// start answers as in a session with no installed SE (AB1.3). The replay times the call; it does not judge the
// identity.
type noFiles struct{ sio.Files }

func (noFiles) Read(p string) ([]byte, error) {
	if p == settings.ProjectFile {
		return []byte("project: {}\n"), nil
	}
	return nil, errors.New("the replay reads no file: " + p)
}

// Rel gives no path: no file of the recorded project is here, so an edit has no text to judge.
func (noFiles) Rel(p string) (string, error) {
	return "", errors.New("the replay knows no path: " + p)
}

// logStream opens the log of a replay on the connection conn, as the module log keeps it.
func logStream(conn hub.Conn) (hub.Stream, error) {
	n := selog.Records("replay")
	return conn.Stream(n.Stream, n.Subjects, hub.StreamLimits{MaxBytes: n.MaxBytes})
}

// Run replays rec. It refuses only when the bus or the Log cannot start, or the log cannot be read.
func Run(rec *Recording, o Options) (*Report, error) {
	if o.Clock == nil {
		o.Clock = clock.Real{}
	}
	if o.BusClock == nil {
		o.BusClock = o.Clock
	}
	if o.Store == nil {
		conn := hub.NewStatic(clock.Real{}).Conn()
		defer conn.Close()
		st, err := logStream(conn)
		if err != nil {
			return nil, err
		}
		o.Store = st
	}
	c, err := hub.Embedded()
	if err != nil {
		return nil, err
	}
	b, err := hub.OpenStatic(hub.NewStatic(clock.Real{}), o.BusClock, "replay", c, hub.Options{Wait: bridgehead.Wait})
	if err != nil {
		return nil, err
	}
	defer b.Close()
	lp, err := b.Port("log")
	if err != nil {
		return nil, err
	}
	stop, err := selog.New(split{rec, o.Store}, o.BusClock).Serve(lp)
	if err != nil {
		return nil, err
	}
	defer stop()
	for _, r := range o.Responders {
		stop, err := r(b)
		if err != nil {
			return nil, err
		}
		defer stop()
	}
	port := o.Port
	if port == nil {
		if port, err = b.Port(Instance); err != nil {
			return nil, err
		}
	}
	lines, err := read(port, rec.Session)
	if err != nil {
		return nil, err
	}

	r := &Report{Format: Format, Version: o.Version, Session: rec.Session, CannotSee: cannotSee,
		Events: len(rec.Events), BudgetMS: ms(Budget), Times: map[string]Times{}, Differences: []Difference{},
		Slow: []Slow{}}
	var calls []*call
	durations := map[string][]time.Duration{}
	h := busHub{b}
	for i, raw := range rec.Events {
		ev, err := harness.Real{}.Event(raw)
		if err != nil { // an event SE does not read (PermissionRequest): the client passes it
			ev = sio.Event{Kind: "unknown"}
		}
		start := o.Clock.Now()
		said := bridgehead.Place{Hub: h, Files: noFiles{}}.Answer(ev, nil) // what the hook route asks too
		d := o.Clock.Now().Sub(start)
		durations[ev.Kind] = append(durations[ev.Kind], d)
		if d > Budget {
			r.Slow = append(r.Slow, Slow{Event: i + 1, Kind: ev.Kind, MS: ms(d)})
		}
		a, ok := doors.Action(ev)
		if !ok {
			continue
		}
		c := &call{n: len(calls) + 1, id: toolUse(ev.Raw), tool: ev.Name, key: Key(a)}
		if said.Refuse {
			c.today = refuser(said.Reason)
			r.Refused.Today++
		}
		calls = append(calls, c)
	}
	r.ToolCalls = len(calls)
	// The bridgehead passes a call silently when no sentinel answers (DEC-U84): one ask of sentinel/check of the replay's
	// own tells whether any answered.
	if ap, err := b.Port(bridgehead.Instance); err != nil {
		r.Unwatched = true
	} else if len(calls) > 0 {
		if _, err := ap.Call(doors.CheckName, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook",
			Tool: "replay-probe", Args: []string{}, Paths: []string{}}); err != nil {
			r.Unwatched = true
		}
	}
	for k, ds := range durations {
		r.Times[k] = times(ds)
	}
	compare(r, calls, lines)
	r.Found = found(r)
	text := fmt.Sprintf("replay of %s on %s: %d tool calls, %d differences, %d hook calls over %s",
		rec.Session, o.Version, r.ToolCalls, len(r.Differences), len(r.Slow), Budget)
	if _, err := port.Call(selog.Name, &msg.Log{Type: "log", V: 1, Session: "replay-" + rec.Session,
		Kind: "operation", Text: text}); err != nil {
		r.Warning = "the replay's log line was not written: " + err.Error()
	}
	return r, nil
}

// read gives the lines of the sentinel of the session's log, in file order, through log/read.
func read(p sio.HubPort, session string) ([]line, error) {
	ms, err := p.Call(selog.ReadName, &msg.Request{Type: "request", V: 1, Kind: selog.ReadName,
		Args: map[string]any{"session": session}, Actor: "agent", Session: session})
	if err != nil {
		return nil, err
	}
	var out []line
	for _, m := range ms {
		e, ok := m.(*msg.Log)
		if !ok {
			continue
		}
		if l, ok := parse(e); ok {
			out = append(out, l)
		}
	}
	return out, nil
}

// toolUse gives the tool use id of a hook event, or "".
func toolUse(raw []byte) string {
	var m struct {
		ID string `json:"tool_use_id"`
	}
	_ = json.Unmarshal(raw, &m)
	return m.ID
}

// refuser gives the rule that the reason of a refusal names ("git.force-push: cause"), or "?".
func refuser(reason string) string {
	r, _, _ := strings.Cut(strings.TrimSpace(reason), ":")
	if strings.Contains(r, ".") && !strings.ContainsAny(r, " \n") {
		return r
	}
	return "?"
}

// compare places the recorded lines on the tool calls and gives the differences (B4, B6, B7). A line takes the next call with
// its action. A refusal whose action the log shortened takes the next call that today's SE refuses with the same rule.
func compare(r *Report, calls []*call, lines []line) {
	next := 0
	for _, l := range lines {
		rest := calls[min(next, len(calls)):]
		i := slices.IndexFunc(rest, func(c *call) bool { return c.key == l.key })
		if i < 0 && !l.override {
			i = slices.IndexFunc(rest, func(c *call) bool { return c.today == l.rule })
		}
		if l.override {
			r.Overrides++
		} else {
			r.Refused.Recorded++
		}
		if i < 0 {
			if !l.override {
				r.Differences = append(r.Differences, Difference{Recorded: verdict(l.rule) + " (no tool call matches the line)", Today: "no such call"})
			}
			continue
		}
		i += next
		if l.override { // the same call can have a line for another rule
			calls[i].off, next = append(calls[i].off, l.rule), i
			continue
		}
		calls[i].record, next = l.rule, i+1
	}
	for _, c := range calls {
		today := c.today
		if slices.Contains(c.off, today) {
			today = ""
		}
		if today != c.record {
			r.Differences = append(r.Differences, Difference{Call: c.n, ToolUse: c.id, Tool: c.tool,
				Recorded: verdict(c.record), Today: verdict(today)})
		}
	}
	slices.SortStableFunc(r.Differences, func(a, b Difference) int { return a.Call - b.Call })
}

// verdict says a verdict in the report.
func verdict(rule string) string {
	if rule == "" {
		return "allowed"
	}
	return "refused by " + rule
}

// ms gives d in milliseconds, to the microsecond: an in-process hook call takes well under a millisecond.
func ms(d time.Duration) float64 { return math.Round(float64(d)/float64(time.Microsecond)) / 1000 }

// times gives the count, the median, the 95th percentile and the maximum of ds (nearest rank).
func times(ds []time.Duration) Times {
	s := slices.Clone(ds)
	slices.Sort(s)
	rank := func(p float64) time.Duration { return s[max(0, int(math.Ceil(p*float64(len(s))))-1)] }
	t := Times{Count: len(s), MedianMS: ms(rank(0.5)), P95MS: ms(rank(0.95)), MaxMS: ms(s[len(s)-1])}
	for _, d := range s {
		if d > Budget {
			t.OverBudget++
		}
	}
	return t
}

// found says what the replay found, in plain sentences.
func found(r *Report) []string {
	out := []string{fmt.Sprintf("Replayed %d hook events of session %s; %d of them were tool calls.", r.Events, r.Session, r.ToolCalls)}
	if r.Unwatched {
		out = append(out, "No sentinel answered: every tool call passed unchecked. Each refusal that the session recorded then shows as a difference.")
	}
	if n := len(r.Differences); n == 0 {
		out = append(out, fmt.Sprintf("Same verdicts as recorded on all %d tool calls (%d refused).", r.ToolCalls, r.Refused.Recorded))
	} else {
		out = append(out, fmt.Sprintf("Tool calls with another verdict than the recorded one: %d of %d; see differences.", n, r.ToolCalls))
	}
	if r.Overrides > 0 {
		out = append(out, fmt.Sprintf("A rule was switched off for %d calls of the session; the replay lets the same calls pass.", r.Overrides))
	}
	if n := len(r.Slow); n == 0 {
		out = append(out, fmt.Sprintf("Every hook call was within the %v ms budget on this machine.", r.BudgetMS))
	} else {
		out = append(out, fmt.Sprintf("Hook calls over the %v ms budget on this machine: %d; see slow. This is not a failure.", r.BudgetMS, n))
	}
	return out
}

// Command replays the recording folder fsys and writes the report on stdout: exit 0 with the same verdicts, 1 when
// they differ, 2 on an error, with cause, expectation and remedy on stderr.
func Command(fsys fs.FS, o Options, stdout, stderr io.Writer) int {
	rec, err := Load(fsys)
	if err == nil {
		var r *Report
		if r, err = Run(rec, o); err == nil {
			_, _ = stdout.Write(r.YAML())
			if r.Warning != "" {
				fmt.Fprintln(stderr, "warning: "+r.Warning)
			}
			return r.Code()
		}
	}
	var q *msg.Refusal
	if !errors.As(err, &q) {
		q = msg.Refuse(errid.BenchmarkReplay, err.Error(), "the replay's bus and Log start in this process",
			"report the cause; the replay needs no network and no container")
	}
	fmt.Fprintf(stderr, "cause: %s\nexpected: %s\nremedy: %s\n", q.Cause, q.Expectation, q.Remedy)
	return 2
}
