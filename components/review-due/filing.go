package reviewdue

// The review's filing stage, shared by both kinds (docs/fleet.md "Retro due"): what a run's
// machine-marked comments say its state is, the comments its report, its outcomes and its
// blessing write, and the filing check's verdict while a run is open. A retro and an overhaul file
// their findings the same way, once the report is in: `work_tickets.py file --finding <run>:<k>`
// files one, `retro.py outcome` records one declined or merged, and the last outcome closes the
// run, so no run can deadlock the filing it holds. SE's Python reads and writes GitHub and asks
// every decision here, through scripts/review_door.py and the verb `se review-filing`.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The phases a run's state comment names, and the state a run without one is in.
const (
	Running = "running"
	Report  = "report"
	Done    = "done"
	Blessed = "blessed"
)

// The kinds of a finding's outcome.
const (
	FiledAs  = "issue"
	Declined = "declined"
	Merged   = "merged"
)

var (
	stateMarker   = regexp.MustCompile(`<!-- se:retro-state (report|done|blessed) findings=(\d+) -->`)
	outcomeMarker = regexp.MustCompile(`<!-- se:retro-outcome finding=(\d+) kind=(issue|declined|merged) value=([A-Za-z0-9._~%-]+) -->`)
	blessedDraft  = regexp.MustCompile(`<!-- se:retro-blessed sha256=([a-f0-9]{64}) -->`)
)

// Outcome is one finding's recorded outcome: its kind and value (an issue number, a reason, the
// finding it merges into).
type Outcome struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

// State is a run's state as its comments record it: its phase (Running before a report, Report,
// Done, Blessed), its report's finding count (nil while running), each finding's outcome, and the
// phase its newest state comment names ("" where none does).
type State struct {
	Phase       string          `json:"phase"`
	Findings    *int            `json:"findings"`
	Outcomes    map[int]Outcome `json:"outcomes"`
	MarkerPhase string          `json:"marker_phase"`
}

// FindingName is how a work issue names a finding of a run of kind: `<kind> #<run> finding <k>`.
func FindingName(kind string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(kind) + ` #(\d+) finding (\d+)\b`)
}

// Names says whether text names finding k of run, a run of kind.
func Names(text, kind string, run, k int) bool {
	for _, m := range FindingName(kind).FindAllStringSubmatch(text, -1) {
		if a, _ := strconv.Atoi(m[1]); a == run {
			if b, _ := strconv.Atoi(m[2]); b == k {
				return true
			}
		}
	}
	return false
}

// RunState is the state a run's comments record; an error where they contradict each other.
func RunState(comments []string) (State, error) {
	var states [][]string
	outcomes := map[int]Outcome{}
	for _, body := range comments {
		if m := stateMarker.FindStringSubmatch(body); m != nil {
			states = append(states, m)
		}
	}
	for _, body := range comments {
		for _, m := range outcomeMarker.FindAllStringSubmatch(body, -1) {
			finding, _ := strconv.Atoi(m[1])
			value, err := url.PathUnescape(m[3])
			if err != nil {
				value = m[3]
			}
			got := Outcome{m[2], value}
			if previous, ok := outcomes[finding]; ok && previous != got {
				return State{}, fmt.Errorf("Retro finding %d has conflicting recorded outcomes", finding)
			}
			outcomes[finding] = got
		}
	}
	if len(states) == 0 {
		if len(outcomes) > 0 {
			return State{}, fmt.Errorf("Retro finding outcomes exist without a recorded report state")
		}
		return State{Phase: Running, Outcomes: map[int]Outcome{}}, nil
	}
	newest := states[len(states)-1]
	phase := newest[1]
	total, err := strconv.Atoi(newest[2])
	if err != nil {
		return State{}, fmt.Errorf("The retro report state has a finding count out of range")
	}
	var outside []string
	for _, finding := range sortedKeys(outcomes) {
		if finding < 1 || finding > total {
			outside = append(outside, strconv.Itoa(finding))
		}
	}
	if len(outside) > 0 {
		return State{}, fmt.Errorf("Retro finding outcome(s) %s are outside the report's 1..%d findings", strings.Join(outside, ", "), total)
	}
	if phase == Done && len(outcomes) != total {
		return State{}, fmt.Errorf("The retro is marked done with %d of %d finding outcomes", len(outcomes), total)
	}
	s := State{Findings: &total, Outcomes: outcomes, MarkerPhase: phase}
	switch {
	case phase == Blessed:
		s.Phase = Blessed
	case phase == Done || len(outcomes) == total:
		s.Phase = Done
	default:
		s.Phase = Report
	}
	return s, nil
}

func sortedKeys(m map[int]Outcome) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

// StateComment is the machine-readable state comment of a run.
func StateComment(phase string, findings int) string {
	return fmt.Sprintf("<!-- se:retro-state %s findings=%d -->", phase, findings)
}

// escape is Python's urllib.parse.quote with safe="": every byte but letters, digits and `_.-~`
// as %XX.
func escape(value string) string {
	var b strings.Builder
	for _, c := range []byte(value) {
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("_.-~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// OutcomeComment is the machine-readable record and the readable text of one finding's outcome.
func OutcomeComment(finding int, kind, value string) string {
	var detail string
	switch kind {
	case FiledAs:
		detail = fmt.Sprintf("Finding %d: filed as %s.", finding, IssueRef(value))
	case Declined:
		detail = fmt.Sprintf("Finding %d: declined — %s.", finding, value)
	default:
		detail = fmt.Sprintf("Finding %d: merged into finding %s.", finding, value)
	}
	return fmt.Sprintf("<!-- se:retro-outcome finding=%d kind=%s value=%s -->\n%s", finding, kind, escape(value), detail)
}

// Step is one write a filing decision asks: a comment's body, or the run's close.
type Step struct {
	Comment string `json:"comment,omitempty"`
	Close   bool   `json:"close,omitempty"`
}

// ReportSteps is what follows the parts of run number's report, a run of kind with findings
// findings: its state, which opens `file --finding` for its findings. Where the kind's report is
// its blessing (Blesses: an overhaul's), it holds no filing from then on and stays open for its
// findings until the last outcome closes it; otherwise (a retro's) it is in report state until its
// blessing or its last outcome. A report with no finding is done at once and closes the run.
func ReportSteps(number int, findings int, blesses bool) []Step {
	if blesses && findings > 0 {
		return []Step{{Comment: StateComment(Blessed, findings) + "\n" + fmt.Sprintf(
			"The report is in and blesses the overhaul; the filing gate is open. File each of its %d findings with `work_tickets.py file --finding %d:<k>`, or record it with `retro.py outcome`; the last outcome closes it.", findings, number)}}
	}
	steps := []Step{{Comment: StateComment(Report, findings) + "\n" + fmt.Sprintf(
		"The report is in; record an outcome for each of its %d findings.", findings)}}
	if findings == 0 {
		steps = append(steps, Step{Comment: StateComment(Done, findings)}, Step{Close: true})
	}
	return steps
}

// WorkIssue is a work issue as a filing decision reads it: its body and its comments, either of
// which may name the finding it takes (a finding that rides along on an existing issue).
type WorkIssue struct {
	State    string   `json:"state"`
	Labels   []string `json:"labels"`
	Body     string   `json:"body"`
	Comments []string `json:"comments"`
}

// IssueRef is how an outcome names its issue: `#<n>` in the run's repository, or the value as
// written, `<owner>/<repo>#<n>`, in another served repository.
func IssueRef(value string) string {
	if strings.Contains(value, "#") {
		return value
	}
	return "#" + value
}

// OutcomeRequest is one finding's outcome to record: finding Finding of run Run, a run of Kind,
// open or not, with its comments; Outcome and Value as RunState reads them; for an outcome FiledAs,
// the work issue it names (nil: none exists).
type OutcomeRequest struct {
	Run      int        `json:"run"`
	Kind     string     `json:"kind"`
	Open     bool       `json:"open"`
	Comments []string   `json:"comments"`
	Finding  int        `json:"finding"`
	Outcome  string     `json:"outcome"`
	Value    string     `json:"value"`
	Issue    *WorkIssue `json:"issue"`
}

// OutcomeAnswer is the writes that record it, in order, and what the run is then; no step where
// the finding already has this outcome.
type OutcomeAnswer struct {
	Steps []Step `json:"steps"`
	Then  string `json:"then"`
}

// RecordOutcome is the writes that record one finding's outcome on its run, closing the run after
// its last outcome; an error naming what refuses it.
func RecordOutcome(req OutcomeRequest) (OutcomeAnswer, error) {
	state, err := RunState(req.Comments)
	if err != nil {
		return OutcomeAnswer{}, err
	}
	run := fmt.Sprintf("%s #%d", req.Kind, req.Run)
	if state.Findings == nil {
		return OutcomeAnswer{}, fmt.Errorf("retro.py outcome: %s is still running; its report must be in before recording outcomes", run)
	}
	total := *state.Findings
	if req.Finding > total {
		return OutcomeAnswer{}, fmt.Errorf("retro.py outcome: finding %d is not in %s's report (1..%d)", req.Finding, run, total)
	}
	switch req.Outcome {
	case FiledAs:
		ref := IssueRef(req.Value)
		if req.Issue == nil {
			return OutcomeAnswer{}, fmt.Errorf("retro.py outcome: work issue %s does not exist", ref)
		}
		work := false
		for _, l := range req.Issue.Labels {
			work = work || strings.EqualFold(l, Work)
		}
		named := Names(req.Issue.Body, req.Kind, req.Run, req.Finding)
		for _, c := range req.Issue.Comments {
			named = named || Names(c, req.Kind, req.Run, req.Finding)
		}
		if !strings.EqualFold(req.Issue.State, "open") || !work || !named {
			return OutcomeAnswer{}, fmt.Errorf("retro.py outcome: %s must be an open work issue whose body or a comment names `%s finding %d`", ref, run, req.Finding)
		}
	case Merged:
		target, _ := strconv.Atoi(req.Value)
		if target == req.Finding || target > total {
			return OutcomeAnswer{}, fmt.Errorf("retro.py outcome: finding %d must merge into a different finding in 1..%d", req.Finding, total)
		}
	case Declined:
	default:
		return OutcomeAnswer{}, fmt.Errorf("retro.py outcome: %q is no outcome (issue, declined, merged)", req.Outcome)
	}
	desired := Outcome{req.Outcome, req.Value}
	previous, had := state.Outcomes[req.Finding]
	if had && previous != desired {
		return OutcomeAnswer{}, fmt.Errorf("retro.py outcome: finding %d already has outcome %s %s", req.Finding, previous.Kind, pyRepr(previous.Value))
	}
	steps := []Step{}
	count := len(state.Outcomes)
	if !had {
		steps = append(steps, Step{Comment: OutcomeComment(req.Finding, req.Outcome, req.Value)})
		count++
	}
	complete := count == total
	if complete { // a blessed run still open (an overhaul) closes on its last outcome too
		if state.MarkerPhase != Done && state.MarkerPhase != Blessed {
			steps = append(steps, Step{Comment: StateComment(Done, total)})
		}
		if req.Open {
			steps = append(steps, Step{Close: true})
		}
	}
	if len(steps) == 0 {
		return OutcomeAnswer{Steps: steps, Then: fmt.Sprintf("%s finding %d already has this outcome", strings.ToUpper(run[:1])+run[1:], req.Finding)}, nil
	}
	then := fmt.Sprintf("%s remains open for its other findings", run)
	switch {
	case complete && req.Open:
		then = fmt.Sprintf("%s is done and closed", run)
	case state.MarkerPhase == Blessed:
		then = fmt.Sprintf("%s stays blessed; filing gate open", run)
	case complete:
		then = fmt.Sprintf("%s is done and closed", run)
	}
	return OutcomeAnswer{Steps: steps, Then: then}, nil
}

// pyRepr is a string as Python's repr writes it, as the refusals quote a value.
func pyRepr(s string) string {
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		return `"` + s + `"`
	}
	return "'" + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), "'", `\'`) + "'"
}

// BlessRequest is retro Run's blessing: its comments as given, whether it is closed, the report's
// parts to post, its finding count and the answered draft's digest.
type BlessRequest struct {
	Run      int      `json:"run"`
	Comments []string `json:"comments"`
	Closed   bool     `json:"closed"`
	Parts    []string `json:"parts"`
	Findings int      `json:"findings"`
	Digest   string   `json:"digest"`
}

// BlessAnswer is the writes left to bless it, in order (a resumed blessing reposts no part already
// written), or Done where its report closed it with no findings.
type BlessAnswer struct {
	Marker string `json:"marker"`
	Steps  []Step `json:"steps"`
	Done   bool   `json:"done"`
}

// Bless is the writes that bless a retro: its blessing marker, the report's parts not yet posted
// after it, then the close; an error where it was blessed with another draft or closed without it.
func Bless(req BlessRequest) (BlessAnswer, error) {
	marker := StateComment(Blessed, req.Findings) + "\n" +
		fmt.Sprintf("<!-- se:retro-blessed sha256=%s -->\n", req.Digest) +
		"Blessed: the filing gate is open. Finding outcomes are tracked separately."
	var approvals []string
	for _, body := range req.Comments {
		if blessedDraft.MatchString(body) {
			approvals = append(approvals, body)
		}
	}
	if len(approvals) > 0 && approvals[len(approvals)-1] != marker {
		return BlessAnswer{}, fmt.Errorf("bless: retro #%d was blessed with a different draft; restore that answered draft before retrying", req.Run)
	}
	if req.Closed && len(approvals) == 0 {
		if state, err := RunState(req.Comments); err == nil && state.Phase == Done {
			return BlessAnswer{Marker: marker, Steps: []Step{}, Done: true}, nil
		}
		return BlessAnswer{}, fmt.Errorf("bless: retro #%d is already closed without this blessing; nothing was written", req.Run)
	}
	// Resume the same approved report after a partial write, including a lost API response.
	var pending []string
	if len(approvals) > 0 {
		for k, body := range req.Comments {
			if body == marker {
				pending = req.Comments[k+1:]
				break
			}
		}
	}
	steps := []Step{}
	if len(approvals) == 0 {
		steps = append(steps, Step{Comment: marker})
	}
	for _, part := range req.Parts {
		found := false
		for len(pending) > 0 {
			head := pending[0]
			pending = pending[1:]
			if head == part {
				found = true
				break
			}
		}
		if !found {
			steps = append(steps, Step{Comment: part})
		}
	}
	if !req.Closed {
		steps = append(steps, Step{Close: true})
	}
	return BlessAnswer{Marker: marker, Steps: steps}, nil
}

// OpenRun is an open run as the filing check reads it: its number, its kind and its comments.
type OpenRun struct {
	Number   int      `json:"number"`
	Kind     string   `json:"kind"`
	Comments []string `json:"comments"`
}

// Finding is the finding a filing names (`file --finding <run>:<k>`): its run, a run of Kind ("":
// no run), the run's comments, and the work issue's body that must name it (nil: not checked).
type Finding struct {
	Run      int      `json:"run"`
	Finding  int      `json:"finding"`
	Kind     string   `json:"kind"`
	Comments []string `json:"comments"`
	Body     *string  `json:"body"`
}

// GateRequest is what the filing check reads: the command that files, the open runs, the finding
// it files if any, each kind's countdown (whether one is due and why) and the command that posts
// a retro's report (PostReport, with the draft it reads).
type GateRequest struct {
	Command    string               `json:"command"`
	Runs       []OpenRun            `json:"runs"`
	Finding    *Finding             `json:"finding"`
	Due        map[string]Countdown `json:"due"`
	PostReport string               `json:"post_report"`
}

// GateAnswer is the filing check's verdict: the refusal ("" passes), the kind of the finding it
// checked, and the kind to file first where one is due (FileFirst; the refusal then names it once
// filed, by the placeholder Filed).
type GateAnswer struct {
	Refusal   string `json:"refusal"`
	Kind      string `json:"kind"`
	FileFirst string `json:"file_first"`
}

// Filed is the placeholder of a refusal that files a due run first: the filing's line.
const Filed = "{filed}"

// Gate is the filing check (docs/fleet.md "Retro due"), which every issue SE files passes first:
// while a run is open, refuse, naming it, unless it is the one open run, its report is in and the
// finding is one of its findings without an outcome; a blessed run holds nothing. Where one is
// due, it is filed first (the retro first, as an overhaul reads the closed retros) and the filing
// is refused, naming it. Running work goes on: only filing is held.
func Gate(req GateRequest) (GateAnswer, error) {
	held := fmt.Sprintf("%s files no other issue until every finding has an outcome and the run is done; running work goes on (docs/fleet.md \"Retro due\")", req.Command)
	type open struct {
		run   OpenRun
		state State
	}
	var holding []open
	for _, r := range req.Runs {
		s, err := RunState(r.Comments)
		if err != nil {
			return GateAnswer{}, err
		}
		if s.MarkerPhase != Blessed {
			holding = append(holding, open{r, s})
		}
	}
	var names []string
	for _, h := range holding {
		names = append(names, fmt.Sprintf("%s #%d", h.run.Kind, h.run.Number))
	}
	named := strings.Join(names, ", ")
	if named == "" {
		named = "none"
	}
	refuse := func(format string, a ...any) (GateAnswer, error) {
		return GateAnswer{Refusal: fmt.Sprintf(format, a...)}, nil
	}
	if f := req.Finding; f != nil {
		ref := fmt.Sprintf("%d:%d", f.Run, f.Finding)
		if req.Command != "file" {
			return refuse("work_tickets.py %s: --finding is supported only by file", req.Command)
		}
		state, err := RunState(f.Comments)
		if err != nil {
			return GateAnswer{}, err
		}
		if f.Kind == "" {
			return refuse("work_tickets.py file --finding %s: #%d is no run of retro or overhaul", ref, f.Run)
		}
		if state.MarkerPhase != Blessed && !(len(holding) == 1 && holding[0].run.Number == f.Run) {
			return refuse("work_tickets.py file --finding %s: %s #%d is not the only open run (%s)", ref, f.Kind, f.Run, named)
		}
		if (state.Phase != Report && state.Phase != Blessed) || state.Findings == nil {
			return refuse("work_tickets.py file --finding %s: %s #%d is %s, not in report state", ref, f.Kind, f.Run, state.Phase)
		}
		if f.Finding > *state.Findings {
			return refuse("work_tickets.py file --finding %s: finding %d is not in the report (1..%d)", ref, f.Finding, *state.Findings)
		}
		if o, ok := state.Outcomes[f.Finding]; ok {
			return refuse("work_tickets.py file --finding %s: already recorded as %s %s", ref, o.Kind, pyRepr(o.Value))
		}
		if f.Body != nil && !Names(*f.Body, f.Kind, f.Run, f.Finding) {
			return refuse("file --finding %s: the work issue body must name exactly `%s #%d finding %d`", ref, f.Kind, f.Run, f.Finding)
		}
		return GateAnswer{Kind: f.Kind}, nil
	}
	if len(holding) > 0 {
		if len(holding) == 1 {
			h := holding[0]
			if h.state.Phase == Report {
				return refuse("work_tickets.py %s: %s is in report state; file only its findings with `work_tickets.py file --finding %d:<k>`, or record declined/merged outcomes with `retro.py outcome`; %s", req.Command, named, h.run.Number, held)
			}
			if h.run.Kind == Retro {
				return refuse("work_tickets.py %s: the retro #%d is open and its report is not in; post it with %s, then file its findings with `--finding %d:<k>`; %s", req.Command, h.run.Number, strings.ReplaceAll(req.PostReport, "{run}", strconv.Itoa(h.run.Number)), h.run.Number, held)
			}
		}
		verb := "are"
		if len(holding) == 1 {
			verb = "is"
		}
		return refuse("work_tickets.py %s: the %s %s open; %s", req.Command, named, verb, held)
	}
	for _, kind := range []string{Retro, Overhaul} {
		if c := req.Due[kind]; c.Due {
			article := "a"
			if kind == Overhaul {
				article = "an"
			}
			return GateAnswer{FileFirst: kind, Refusal: fmt.Sprintf("work_tickets.py %s: %s %s is due (%s), filed first: %s; %s", req.Command, article, kind, c.Reason, Filed, held)}, nil
		}
	}
	return GateAnswer{}, nil
}

// NamesRequest asks which run kind a text names finding Finding of run Run as.
type NamesRequest struct {
	Text    string `json:"text"`
	Run     int    `json:"run"`
	Finding int    `json:"finding"`
}

// Named is the first run kind, retro then overhaul, whose finding name in req.Text is finding
// req.Finding of run req.Run; "" where none is.
func Named(req NamesRequest) map[string]string {
	for _, kind := range []string{Retro, Overhaul} {
		if Names(req.Text, kind, req.Run, req.Finding) {
			return map[string]string{"kind": kind}
		}
	}
	return map[string]string{"kind": ""}
}

// FilingRequest is one request of the verb `se review-filing`: Ask names the decision (state,
// report, outcome, bless, gate, names) and the field of that name holds its request.
type FilingRequest struct {
	Ask      string   `json:"ask"`
	Comments []string `json:"comments"`
	Report   *struct {
		Number   int  `json:"number"`
		Findings int  `json:"findings"`
		Blesses  bool `json:"blesses"`
	} `json:"report"`
	Outcome *OutcomeRequest `json:"outcome"`
	Bless   *BlessRequest   `json:"bless"`
	Gate    *GateRequest    `json:"gate"`
	Names   *NamesRequest   `json:"names"`
}

// ServeFiling answers one filing request read as JSON from in with its answer's JSON on out: the
// verb `se review-filing` and its stand-alone command.
func ServeFiling(in io.Reader, out io.Writer) error {
	var req FilingRequest
	if err := json.NewDecoder(in).Decode(&req); err != nil {
		return fmt.Errorf("the request is no review-filing request: %v", err)
	}
	var answer any
	var err error
	switch {
	case req.Ask == "state":
		answer, err = RunState(req.Comments)
	case req.Ask == "report" && req.Report != nil:
		answer = ReportSteps(req.Report.Number, req.Report.Findings, req.Report.Blesses)
	case req.Ask == "outcome" && req.Outcome != nil:
		answer, err = RecordOutcome(*req.Outcome)
	case req.Ask == "bless" && req.Bless != nil:
		answer, err = Bless(*req.Bless)
	case req.Ask == "gate" && req.Gate != nil:
		answer, err = Gate(*req.Gate)
	case req.Ask == "names" && req.Names != nil:
		answer = Named(*req.Names)
	default:
		err = fmt.Errorf("the request asks %q with no request of that name; ask state, report, outcome, bless, gate or names", req.Ask)
	}
	if err != nil {
		return err
	}
	data, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s\n", data)
	return err
}
